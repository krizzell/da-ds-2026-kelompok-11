"""Reconcile canonical CSV leaf IDs to each SQL fact at the imported scenario checkpoint."""
import csv
import sqlite3
from contextlib import closing
from pathlib import Path

ROOT=Path(__file__).resolve().parents[1]
files=[ROOT/'data/local/model/balige_model_2023_2026.csv',ROOT/'data/synthetic/simaremarejae_demo_2023_2026.csv']
def reconcile():
    expected={}
    for path in files:
        with path.open(encoding='utf-8-sig',newline='') as src:
            for row in csv.DictReader(src):
                key=(row['huria_id'],row['minggu_akhir'],row['jenis'],row['kategori_id'])
                if row['record_id']!='/'.join(key) or key in expected:
                    raise ValueError('ID ganda atau tidak kanonik')
                expected[key]=tuple(int(row[col]) for col in ('nominal_rp','huria_rp','pusat_rp'))+(int(row['checked']=='true'),)
    db=ROOT/'data/processed/warehouse_keuangan.db'
    with closing(sqlite3.connect(db.resolve().as_uri()+'?mode=ro',uri=True)) as conn:
        observed={tuple(row[:4]):tuple(row[4:]) for row in conn.execute('SELECT huria_id,minggu,jenis,kategori_id,nominal_rp,huria_rp,pusat_rp,checked FROM fact_transaksi_mingguan')}
        if observed!=expected: raise ValueError('Rincian warehouse berbeda dari skenario impor. Periksa revisi operasional pada periode terkait.')
        if conn.execute('PRAGMA integrity_check').fetchone()!=('ok',) or conn.execute('PRAGMA foreign_key_check').fetchall():
            raise ValueError('Integritas SQLite gagal')
    print(f'{len(expected)} ID unik cocok, termasuk nominal, kedua alokasi, dan status centang.')
if __name__=='__main__':reconcile()
