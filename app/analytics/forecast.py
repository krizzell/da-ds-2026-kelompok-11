"""Monthly one-step forecast of the *reported* central share, using complete weeks only."""
import argparse
import json
import sqlite3
from contextlib import closing
from pathlib import Path

import joblib
import numpy as np
import pandas as pd
from sklearn.base import clone
from sklearn.ensemble import GradientBoostingRegressor, RandomForestRegressor
from sklearn.linear_model import LinearRegression
from sklearn.metrics import mean_absolute_error, mean_squared_error, r2_score
from sklearn.model_selection import ParameterGrid

ROOT = Path(__file__).resolve().parents[2]
DB = ROOT / "data/processed/warehouse_keuangan.db"
MODELS = ROOT / "models"
FEATURES = ["lag1", "lag2", "lag3", "mean3", "month_sin", "month_cos", "sundays"]
SEED = 11


def monthly(db=DB):
    with closing(sqlite3.connect(db.resolve().as_uri()+"?mode=ro", uri=True)) as conn:
        rows = pd.read_sql_query("""
            SELECT huria_id, bulan, pusat_dilaporkan_rp AS amount
            FROM vw_ds_penerimaan_bulanan
            WHERE expected>0 AND reported=expected AND calendar_complete=1
              AND pusat_dilaporkan_rp IS NOT NULL ORDER BY huria_id, bulan
        """, conn)
    return rows


def panel(rows, future=False):
    groups = []
    for owner, group in rows.groupby("huria_id"):
        series = group.set_index(pd.PeriodIndex(group.bulan, freq="M")).amount
        end = series.index.max() + int(future)
        index = pd.period_range(series.index.min(), end, freq="M")
        df = pd.DataFrame({"amount":series.reindex(index)}, index=index)
        for lag in (1,2,3):
            df[f"lag{lag}"] = df.amount.shift(lag)
        df["mean3"] = df.amount.shift(1).rolling(3).mean()
        df["month_sin"] = np.sin(2*np.pi*index.month/12)
        df["month_cos"] = np.cos(2*np.pi*index.month/12)
        df["sundays"] = [len(pd.date_range(m.start_time,m.end_time,freq="W-SUN")) for m in index]
        df["huria_id"], df["bulan"] = owner, index.astype(str)
        groups.append(df)
    if not groups:
        raise ValueError("Belum ada observasi bulanan lengkap")
    return pd.concat(groups,ignore_index=True).dropna(subset=FEATURES)


def scores(actual, prediction):
    observed=np.asarray(actual,dtype=float)
    predicted=np.asarray(prediction,dtype=float)
    nz=observed!=0
    return {"MAPE_percent":round(float(np.mean(np.abs((observed[nz]-predicted[nz])/observed[nz]))*100),4) if nz.any() else None,
            "MAPE_n":int(nz.sum()),
            "R2":round(float(r2_score(observed,predicted)),6) if len(observed)>1 and np.ptp(observed)>0 else None,
            "MAE_Rp":round(float(mean_absolute_error(actual,prediction))),
            "RMSE_Rp":round(float(mean_squared_error(actual,prediction)**0.5))}


def predict_nonnegative(model, data):
    return np.maximum(0, model.predict(data[FEATURES]))


def train():
    rows = panel(monthly()).dropna(subset=["amount"])
    months = sorted(rows.bulan.unique())
    if len(months)<32:
        raise ValueError("Minimal 32 periode target untuk evaluasi temporal")
    validation, test_months = months[-20:-8], months[-8:]
    develop = rows[rows.bulan<test_months[0]]
    test = rows[rows.bulan.isin(test_months)].copy()
    families = {
        "LinearRegression":(LinearRegression(),{}),
        "RandomForest":(RandomForestRegressor(n_estimators=100,random_state=SEED,n_jobs=1),{"min_samples_leaf":[1,3],"max_depth":[3,6]}),
        "GradientBoosting":(GradientBoostingRegressor(random_state=SEED),{"n_estimators":[40,90],"max_depth":[1,2]})
    }
    results, finalists, search = {}, {}, {}
    for name,(base,grid) in families.items():
        candidates = []
        for params in ParameterGrid(grid):
            fold_errors = []
            for offset in range(0,len(validation),4):
                dates = validation[offset:offset+4]
                fit, val = rows[rows.bulan<dates[0]], rows[rows.bulan.isin(dates)]
                model = clone(base).set_params(**params).fit(fit[FEATURES],fit.amount)
                fold_errors.append(float(mean_absolute_error(val.amount,predict_nonnegative(model,val))))
            candidates.append((np.mean(fold_errors),params,[round(e) for e in fold_errors]))
        search[name]=[{"params":p,"MAE":round(float(m)),"folds":f} for m,p,f in candidates]
        loss,params,folds = min(candidates,key=lambda r:r[0])
        model = clone(base).set_params(**params).fit(develop[FEATURES],develop.amount)
        pred = predict_nonnegative(model,test)
        results[name]={"validation_MAE_Rp":float(loss),"fold_MAE_Rp":folds,"params":params,**scores(test.amount,pred)}
        finalists[name]=model
    champion=min(results,key=lambda k:results[k]["validation_MAE_Rp"])
    test["prediction"] = np.round(predict_nonnegative(finalists[champion],test)).astype("int64")
    test["error_Rp"] = test.prediction-test.amount
    final=clone(finalists[champion]).fit(rows[FEATURES],rows.amount)
    MODELS.mkdir(exist_ok=True)
    joblib.dump({"estimator":final,"features":FEATURES,"last_month":months[-1],"winner":champion,
                 "owners":sorted(rows.huria_id.unique())},MODELS/"forecast.joblib",compress=3)
    report={"target":"pusat_dilaporkan_rp (bulan lengkap)","seed":SEED,"features":FEATURES,
            "first_target":months[0],"validation":validation,"test":test_months,
            "train_before_test":len(develop),"test_rows":len(test),"final_fit_rows":len(rows),
            "winner":champion,"models":results,"grid":search,"lag1_reference":scores(test.amount,test.lag1),
            "errors_by_owner":{h:scores(g.amount,g.prediction) for h,g in test.groupby("huria_id")},
            "regime":"Simulasi 2 Huria, rolling one-step; fitur berasal dari bulan sebelum target."}
    (MODELS/"metrics.json").write_text(json.dumps(report,indent=2)+"\n")
    test[["huria_id","bulan","amount","prediction","error_Rp"]].to_csv(MODELS/"holdout.csv",index=False)
    return report


def infer(owner):
    bundle=joblib.load(MODELS/"forecast.joblib")
    if owner not in bundle["owners"]:
        raise ValueError("Huria belum termasuk cakupan model")
    rows=monthly()
    series=rows[rows.huria_id==owner]
    last=series.bulan.max()
    data=panel(series,future=True)
    target=str(pd.Period(last,freq="M")+1)
    forecast=data[data.bulan==target]
    if forecast.empty or last < bundle["last_month"]:
        raise ValueError("Tiga bulan berurutan dari snapshot terbaru dibutuhkan")
    return {"huriaId":owner,"month":target,"through":last,"fitThrough":bundle["last_month"],
            "model":bundle["winner"],"amount":round(float(predict_nonnegative(bundle["estimator"],forecast)[0]))}


if __name__=="__main__":
    parser=argparse.ArgumentParser()
    command=parser.add_mutually_exclusive_group(required=True)
    command.add_argument("--train",action="store_true")
    command.add_argument("--owner")
    args=parser.parse_args()
    print(json.dumps(train() if args.train else infer(args.owner),ensure_ascii=False))
