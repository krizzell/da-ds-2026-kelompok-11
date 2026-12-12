"""Deterministic EDA/DQ from the same private final warehouse for DA and DS."""
from __future__ import annotations
import argparse
from contextlib import closing
import json
from pathlib import Path
import sqlite3
from prepare_final_sources import write_private, PRIVATE
from build_final_warehouse import OUTPUT, require


def analyze(path):
    path=Path(path).resolve()
    with closing(sqlite3.connect(path.as_uri()+'?mode=ro',uri=True)) as db:
        db.row_factory=sqlite3.Row
        meta=dict(db.execute('SELECT key,value FROM metadata').fetchall());require(meta.get('schema')=='HKBP-S4-DW-1','Warehouse bukan S4')
        require(db.execute('PRAGMA integrity_check').fetchone()[0]=='ok' and not db.execute('PRAGMA foreign_key_check').fetchall(),'Warehouse rusak')
        def q(sql):return [dict(r) for r in db.execute(sql)]
        coverage=q("SELECT huria_id,jenis,sum(expected) expected,sum(reported) reported,sum(CASE WHEN reported=1 AND status='TERLAMBAT_SUDAH_LAPOR' THEN 1 ELSE 0 END) late_import_or_record FROM fact_pelaporan GROUP BY huria_id,jenis ORDER BY huria_id,jenis")
        origins=q("SELECT huria_id,jenis,provenance,count(*) reports FROM fact_pelaporan WHERE reported=1 GROUP BY huria_id,jenis,provenance ORDER BY huria_id,jenis,provenance")
        annual=q("SELECT p.huria_id,b.tahun,sum(p.pusat_dilaporkan_rp) reported_rp,sum(p.pusat_diterima_rp) accepted_rp,sum(CASE WHEN p.status='ACCEPTED' THEN 1 ELSE 0 END) accepted_months,count(*) months_in_snapshot FROM fact_validasi_bulanan p JOIN dim_bulan b USING(bulan) GROUP BY p.huria_id,b.tahun ORDER BY p.huria_id,b.tahun")
        categories=q("SELECT huria_id,jenis,kelompok_snapshot,sum(nominal_rp) amount_rp,count(*) category_week_observations FROM fact_transaksi_mingguan GROUP BY huria_id,jenis,kelompok_snapshot ORDER BY huria_id,jenis,amount_rp DESC,kelompok_snapshot")
        facility=q("SELECT huria_id,sum(nominal_rp) gross_rp,sum(pusat_rp) central_rp,count(*) category_week_observations FROM fact_transaksi_mingguan WHERE fasilitas=1 GROUP BY huria_id ORDER BY huria_id")
        monthly=q("SELECT * FROM vw_ds_penerimaan_bulanan ORDER BY huria_id,bulan")
        balance=q("SELECT huria_id,versi,saldo_awal_rp,saldo_tercatat_rp,cadangan_rp,kas_tersedia_rp,provenance FROM fact_saldo_awal ORDER BY huria_id")
        findings=[]
        for r in coverage:
            pct=100*r['reported']/r['expected'] if r['expected'] else None
            findings.append({'kind':'coverage','owner':r['huria_id'],'reportKind':r['jenis'],'expected':r['expected'],'reported':r['reported'],'percent':pct,'missing':r['expected']-r['reported']})
        findings.append({'kind':'provenance','message':'Synthetic, modeled scenario, edits and manual-unverified remain separate; import timestamps are not historical submission evidence.','rows':origins})
        findings.append({'kind':'recognition','message':'Reported central and active accepted are different. Null is not zero.','annual':annual})
        top={}
        for r in categories:top.setdefault(r['huria_id']+'/'+r['jenis'],r)
        findings.append({'kind':'category_concentration','topByOwnerAndKind':top,'grain':'category-week, not individual gifts'})
        findings.append({'kind':'facility','rows':facility,'message':'No rows means no observed facility activity, not proof of zero receipts.'})
        findings.append({'kind':'source_staging','weekly':db.execute('SELECT count(*) FROM stg_warta_mingguan').fetchone()[0],'monthly':db.execute('SELECT count(*) FROM stg_warta_bulanan').fetchone()[0],'message':'Held source candidates are not operational receipts; never join to active facts for totals.'})
        findings.append({'kind':'target_readiness','completeAcceptedMonths':sum(r['status']=='ACCEPTED' and bool(r['calendar_complete']) for r in monthly),'verifiedRealTrainingRows':0,'message':'No verified-real training claim; demo data cannot support real-world performance estimates.'})
        return {'schema':'HKBP-S4-EDA-1','metadata':meta,'coverage':coverage,'reportProvenance':origins,'annualCentral':annual,'categoryTotals':categories,'facility':facility,'balance':balance,'findings':findings}


def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--out',type=Path,default=PRIVATE/'s4'/'eda.json');a=p.parse_args();report=analyze(OUTPUT);write_private(a.out,report);print('S4 EDA OK:',len(report['findings']),'temuan/catatan berbasis snapshot')
if __name__=='__main__':main()
