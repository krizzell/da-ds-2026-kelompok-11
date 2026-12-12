"""Portable independent fixture tests. No private source or running Mongo required."""
from copy import deepcopy
from hashlib import sha256
from pathlib import Path
import sqlite3
import tempfile
import unittest
from contextlib import closing
from build_final_warehouse import build
from analyze_final_warehouse import analyze


def fixture():
    hid='H-520';cat=[{'id':'I','kind':'PEMASUKAN','name':'Pelean','group':'Persembahan','from':'2026-01-04'},{'id':'E','kind':'PENGELUARAN','name':'Biaya','group':'Rutin','from':'2026-01-04'}]
    reports=[];provenance={}
    def row(cid,amount,local,central):return {'categoryId':cid,'name':'Pelean' if cid=='I' else 'Biaya','group':'Persembahan' if cid=='I' else 'Rutin','amount':amount,'local':local,'central':central,'checked':True}
    at='2026-02-02T00:00:00Z'
    for i,w in enumerate(['2026-01-04','2026-01-11','2026-01-18','2026-01-25']):
        n=0 if i==0 else 1000
        for kind,r in [('PEMASUKAN',row('I',n,n*45//100,n*55//100)),('PENGELUARAN',row('E',100,0,0))]:
            reports.append({'week':w,'kind':kind,'rows':[r],'firstSaved':at,'updated':at});provenance[w+'/'+kind]='DEMO_SYNTHETIC'
    owner={'id':hid,'start':'2026-01-04','version':3,'opening':300000,'categories':cat,'reports':reports,'plans':[{'month':'2026-01','kind':'PENGELUARAN','rows':[row('E',1000,0,0)],'updated':at}],'closed':[],'facilityPeriods':[],'balance':{'cash':300950,'reserved':600,'available':300350},'recognizedCentral':1650,'provenance':provenance,'reviews':[{'month':'2026-01','status':'ACCEPTED','expected':4,'reported':4,'calendarComplete':True,'reportedCentral':1650,'acceptedCentral':1650,'sequence':1,'acceptedAt':at},{'month':'2026-02','status':'NOT_REPORTED','expected':4,'reported':0,'calendarComplete':False,'reportedCentral':None,'acceptedCentral':None,'sequence':0,'acceptedAt':''}],'targets':[{'endYear':2026,'sequence':1,'amount':10000,'actual':1650,'basisA':None,'basisB':None,'suggested':None,'acceptedMonths':1,'complete':False,'method':'PERTUMBUHAN_HISTORIS_V1_BUKAN_ML','setAt':at}]}
    return {'schema':'HKBP-S4-SNAPSHOT-1','database':'hkbp_pg003_final_dev','contract':'PG-003-INITIAL-1','masterSHA256':'edaf7c123c8d774aaa541ef77dd361e19192279a50261e2261a633a1729c4f13','asOf':'2026-02-10','generatedUTC':'2026-02-10T00:00:00Z','districts':[{'id':'D','name':'Fixture','parent':'P-HKBP','managed':True}],'resorts':[{'id':'R','name':'Fixture','parent':'D','managed':True}],'huria':[{'id':hid,'name':'Fixture','parent':'R','managed':True}],'finances':[owner]}


class WarehouseTests(unittest.TestCase):
    def setUp(self):self.tmp=tempfile.TemporaryDirectory();self.path=Path(self.tmp.name)/'warehouse_keuangan.db'
    def tearDown(self):self.tmp.cleanup()
    def make(self,s=None,replace=False):return build(fixture() if s is None else s,self.path,'fixture-sha',replace)
    def query(self,q):
        with closing(sqlite3.connect(self.path)) as db:return db.execute(q).fetchall()
    def test_reconcile(self):
        stats=self.make();self.assertEqual((stats['reports'],stats['reportRows'],stats['recognizedCentral']),(8,8,1650));self.assertEqual(self.query('SELECT saldo_tercatat_rp,cadangan_rp,kas_tersedia_rp FROM fact_saldo_awal'),[(300950,600,300350)]);self.assertEqual(self.query('SELECT bruto_rp,pusat_rp,pengeluaran_rp,pusat_diterima_rp FROM vw_keuangan_bulanan ORDER BY bulan'),[(3000,1650,400,1650),(None,None,None,None)]);self.assertEqual(self.query('PRAGMA foreign_key_check'),[])
        self.assertEqual(self.query('SELECT count(*) FROM fact_transaksi_mingguan WHERE nominal_rp=0'),[(1,)])
        self.assertEqual(self.query("SELECT demo_weeks,manual_unverified_weeks FROM vw_ds_penerimaan_bulanan WHERE bulan='2026-01'"),[(4,0)])
    def test_missing_is_not_zero(self):
        self.make();self.assertEqual(self.query("SELECT count(*) FROM fact_pelaporan WHERE reported=0 AND first_saved IS NULL"),[(6,)]);self.assertEqual(self.query("SELECT pusat_dilaporkan_rp,pusat_diterima_rp FROM vw_pusat_bulanan WHERE bulan='2026-02'"),[(None,None)])
    def test_refresh_and_atomic_failure(self):
        self.make();before=sha256(self.path.read_bytes()).hexdigest();bad=fixture();bad['finances'][0]['balance']['cash']+=1
        with self.assertRaises(ValueError):self.make(bad,True)
        self.assertEqual(sha256(self.path.read_bytes()).hexdigest(),before)
        with self.assertRaises(ValueError):self.make()
        self.make(replace=True);self.assertEqual(self.query('PRAGMA integrity_check'),[('ok',)])
    def test_allocation_guard(self):
        s=fixture();r=s['finances'][0]['reports'][2]['rows'][0];r['central']-=1;r['local']+=1
        with self.assertRaises(ValueError):self.make(s)
        self.assertFalse(self.path.exists())
    def test_provenance_guard(self):
        s=fixture();s['finances'][0]['provenance'].popitem()
        with self.assertRaises(ValueError):self.make(s)
    def test_reopened_not_accepted(self):
        s=fixture();o=s['finances'][0];o['reviews'][0].update(status='REOPENED',acceptedCentral=None);o['recognizedCentral']=0;o['targets'][0].update(actual=None,acceptedMonths=0)
        self.make(s);self.assertEqual(self.query("SELECT pusat_diterima_rp FROM vw_pusat_bulanan WHERE bulan='2026-01'"),[(None,)])
    def test_target_guard(self):
        s=fixture();s['finances'][0]['targets'][0]['actual']+=1
        with self.assertRaises(ValueError):self.make(s)
    def test_eda(self):
        self.make();a=analyze(self.path);self.assertGreaterEqual(len(a['findings']),5);self.assertEqual(a['reportProvenance'][0]['provenance'],'DEMO_SYNTHETIC');self.assertEqual(a['findings'][-1]['verifiedRealTrainingRows'],0)
    def test_legacy_refusal(self):
        with closing(sqlite3.connect(self.path)) as db:db.execute('CREATE TABLE metadata(key TEXT,value TEXT)');db.execute("INSERT INTO metadata VALUES('schema','old')");db.commit()
        with self.assertRaises(ValueError):self.make(replace=True)
        self.assertEqual(self.query('SELECT value FROM metadata'),[('old',)])

if __name__=='__main__':unittest.main()
