"""Run with python -m unittest discover -s app/analytics -p test_forecast_r2.py."""
import unittest
import pandas as pd
from forecast import panel, scores, infer, DB, MODELS

class Pipeline(unittest.TestCase):
    def test_no_target_leakage(self):
        a=pd.DataFrame({"huria_id":["A"]*4,"bulan":["2026-01","2026-02","2026-03","2026-04"],"amount":[1,2,3,999]})
        row=panel(a).iloc[-1]
        self.assertEqual([row.lag1,row.lag2,row.lag3,row.mean3],[3,2,1,2])
    def test_zero(self):
        score=scores([0,100],[5,90])
        self.assertEqual(score["MAPE_n"],1)
        self.assertEqual(score["MAPE_percent"],10)
    @unittest.skipUnless(DB.exists() and (MODELS/"forecast.joblib").exists(),"Perlu snapshot dan model lokal")
    def test_unknown_huria(self):
        with self.assertRaises(ValueError): infer("UNKNOWN")
