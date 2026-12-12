import copy
import sqlite3
import tempfile
import unittest
from datetime import date
from pathlib import Path

from build_keuangan_warehouse import build


def fixture():
    row = dict(categoryId="I01", name="Pelean", group="Persembahan", amount=100,
               checked=True, local=45, central=55)
    return dict(finance_source="SIMULASI", source="fixture",
                districts=[dict(id="D",name="Distrik")],
                resorts=[dict(id="R",name="Resort",parent="D")],
                huria=[dict(id="H",name="Huria",parent="R")],
                finances=[dict(id="H",version=1,opening=100,start="2026-12-06",
                               categories=[{"id":"I01","name":"Pelean","group":"Persembahan",
                                            "kind":"PEMASUKAN","from":"2026-12-06"}],
                               reports=[dict(week="2026-12-06",kind="PEMASUKAN",rows=[row],
                                             firstSaved="2026-12-08T03:00:00Z",updated="2026-12-08T03:00:00Z")],
                               plans=[],closed=[])])


class WarehouseTest(unittest.TestCase):
    def test_missing_is_not_zero(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)/"warehouse_keuangan.db"
            counts = build(fixture(), out, date(2026,12,10))
            self.assertEqual(counts["fact_keuangan_mingguan"], 1)
            self.assertEqual(counts["laporan_tersimpan"], 1)
            with sqlite3.connect(out) as db:
                self.assertEqual(db.execute("SELECT status FROM fact_pelaporan WHERE minggu_id='2026-12-06' AND jenis='PENGELUARAN'").fetchone()[0],
                                 "TERLAMBAT_BELUM_LAPOR")
                self.assertEqual(db.execute("SELECT nominal,bagian_huria,bagian_pusat FROM fact_keuangan_mingguan").fetchone(), (100,45,55))

    def test_invalid_allocation_does_not_replace_valid_file(self):
        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp)/"warehouse_keuangan.db"
            build(fixture(),out,date(2026,12,10))
            before = out.read_bytes()
            invalid = copy.deepcopy(fixture())
            invalid["finances"][0]["reports"][0]["rows"][0].update(local=40,central=60)
            with self.assertRaises(ValueError):
                build(invalid,out,date(2026,12,10))
            self.assertEqual(before,out.read_bytes())


if __name__ == "__main__":
    unittest.main()
