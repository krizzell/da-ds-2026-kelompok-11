"""Build a private PG-003 SQLite snapshot from the Go validated export.
No Mongo writes. No joins to staging/source candidates. Atomic refresh.
"""
from __future__ import annotations
import argparse
from collections import Counter, defaultdict
from contextlib import closing
from datetime import date, datetime, timedelta, timezone
import hashlib
import json
import os
import re
from pathlib import Path
import sqlite3
import tempfile

ROOT=Path(__file__).resolve().parents[1]
SCHEMA=ROOT/'warehouse'/'schema_keuangan_final.sql'
OUTPUT=ROOT/'data'/'processed'/'warehouse_keuangan.db'
WIB=timezone(timedelta(hours=7))
KINDS=('PEMASUKAN','PENGELUARAN')
PROVENANCE={'DEMO_SYNTHETIC','DEMO_EDITED','MODEL_SCENARIO','MODEL_EDITED','MANUAL_UNVERIFIED','UNKNOWN_ORIGIN'}
MAX=9_007_199_254_740_991


def require(condition, msg):
    if not condition:raise ValueError(msg)


def number(v, name, maximum=MAX):
    require(type(v) is int and 0<=v<=maximum,'Nominal/angka tidak valid: '+name)
    return v


def day(s):
    d=date.fromisoformat(s);require(d.isoformat()==s,'Tanggal tidak canonical');return d


def timestamp(s):
    t=datetime.fromisoformat(s.replace('Z','+00:00'));require(t.tzinfo is not None,'Timestamp tanpa zona');return t.astimezone(WIB)


def keyed(rows,key):
    result={}
    for r in rows:
        k=key(r);require(k and k not in result,'Kunci kosong/ganda');result[k]=r
    return result


def next_month(s):
    d=date.fromisoformat(s+'-01');return (d.replace(day=28)+timedelta(days=4)).replace(day=1).isoformat()[:7]


def scheduled_sundays(m,start):
    d=date.fromisoformat(m+'-01');n=0
    while d.isoformat()[:7]==m:
        n+=int(d.weekday()==6 and d>=start);d+=timedelta(days=1)
    return n


def rows_checked(rows,cats,kind,facility=None):
    require(isinstance(rows,list) and rows,'Laporan/anggaran tanpa rincian')
    ids=set(); ordinary=[]
    for r in rows:
        cid=r['categoryId'];c=cats.get(cid);fac=bool(r.get('facility',False));amount=number(r['amount'],'row amount',10**12);local=number(r['local'],'row local',10**12);central=number(r['central'],'row central',10**12)
        require(cid not in ids and c is not None and c['kind']==kind and c.get('parentId','')==r.get('parentId','') and bool(c.get('facility',False))==fac,'Kategori rincian tidak cocok/ganda');ids.add(cid)
        require(type(r['checked']) is bool and (r['checked'] or amount==0),'Unchecked bukan nol')
        if kind=='PEMASUKAN':
            require(amount==local+central,'Alokasi tidak rekonsiliasi')
            if fac:require(facility is True and central==0,'Fasilitas tidak aktif/central bukan nol')
            else:ordinary.append(r)
        else:require(not fac and central==0 and local==0,'Kolom pembagian pengeluaran wajib nol')
    require(not any(r.get('parentId') in ids for r in rows),'Subtotal induk dan anak dalam grain yang sama')
    if kind=='PEMASUKAN':
        total=sum(r['amount'] for r in ordinary);floor=sum(r['amount']*55//100 for r in ordinary);extra=(total*55+50)//100-floor
        order=sorted(ordinary,key=lambda r:(-(r['amount']*55%100),r['categoryId']))
        for i,r in enumerate(order):require(r['central']==r['amount']*55//100+int(i<extra),'Largest remainder tidak cocok')


def insert_staging(db, staging, staging_sha):
    if staging is None:
        db.execute("INSERT INTO metadata VALUES ('staging_status','NOT_LOADED')")
        return {'weekly':0,'monthly':0}
    from prepare_final_sources import WEEKLY_SHA, DETAIL_SHA
    require(staging.get('schema')=='HKBP-S4-SOURCE-STAGING-1' and staging['sourceHashes'].get('weekly')==WEEKLY_SHA and staging['sourceHashes'].get('detail')==DETAIL_SHA,'Staging berbeda dari audit')
    weekly=keyed(staging['weeklyRows'],lambda r:r['record_id']);monthly=keyed(staging['monthlyRows'],lambda r:r['record_id'])
    require(len(weekly)==1955 and len(monthly)==1489 and staging['stats']['publishableWeeks']==0,'Cakupan staging tidak cocok')
    for rid,r in weekly.items():
        require(r['huria_id']=='H-1657' and r['disposition']=='HOLD_WEEK_REVIEW' and r['jenis']=='PEMASUKAN' and type(r['ordinary_exact']) is bool,'Staging mingguan invalid')
        for k in ('bruto_rp','huria_rp','pusat_rp','transitori_rp'):
            if r[k] is not None:number(r[k],k,10**12)
        db.execute('INSERT INTO stg_warta_mingguan VALUES ('+','.join('?' for _ in range(23))+')',(rid,r['huria_id'],r['sumber_id'],r['laporan_id'],r['sheet'],r['row'],r['minggu_akhir_kandidat'],r['tanggal_ibadah_sumber'],r['tanggal_warta'],r['jenis'],r['kategori_usulan'],r['kelompok_usulan'],r['subkategori_sumber'],r['bruto_rp'],r['huria_rp'],r['pusat_rp'],r['transitori_rp'],r['aturan_alokasi_teramati'],r['status_sumber'],int(r['ordinary_exact']),r['disposition'],json.dumps(r['flags'],ensure_ascii=False),json.dumps(r,ensure_ascii=False)))
    for rid,r in monthly.items():
        require(r['huria_id']=='H-1657' and r['disposition']=='HOLD_MONTHLY_NO_WEEKLY_ATTRIBUTION' and r['jenis'] in KINDS,'Staging bulanan invalid')
        for k in ('bruto_rp','huria_masuk_rp','huria_keluar_rp','pusat_masuk_rp','pusat_keluar_rp'):
            if r[k] is not None:number(r[k],k,10**12)
        db.execute('INSERT INTO stg_warta_bulanan VALUES ('+','.join('?' for _ in range(19))+')',(rid,r['huria_id'],r['sumber_id'],r['laporan_id'],r['sheet'],r['row'],r['periode'],r['tanggal_warta'],r['jenis'],r['kategori_usulan'],r['kelompok_usulan'],r['bruto_rp'],r['huria_masuk_rp'],r['huria_keluar_rp'],r['pusat_masuk_rp'],r['pusat_keluar_rp'],r['status_sumber'],r['disposition'],json.dumps(r,ensure_ascii=False)))
    db.executemany('INSERT INTO metadata VALUES (?,?)',[('staging_status','HOLD_NOT_OPERATIONAL'),('staging_sha256',str(staging_sha)),('staging_weekly_sha256',WEEKLY_SHA),('staging_detail_sha256',DETAIL_SHA)])
    return {'weekly':len(weekly),'monthly':len(monthly)}


def build(source,target,source_sha,replace=False,staging=None,staging_sha=None):
    require(source.get('schema')=='HKBP-S4-SNAPSHOT-1' and re.fullmatch(r'hkbp_pg003_[a-z0-9_]{1,44}', source.get('database','')) and source.get('contract') in ('PG-003-INITIAL-1','PG-003-RUNTIME-ORG-1'),'Snapshot bukan kontrak final')
    require(source.get('masterSHA256')=='edaf7c123c8d774aaa541ef77dd361e19192279a50261e2261a633a1729c4f13','Master berbeda')
    today=day(source['asOf']);require(timestamp(source['generatedUTC']).date()==today,'Tanggal snapshot tidak konsisten')
    districts=keyed(source['districts'],lambda x:x['id']);resorts=keyed(source['resorts'],lambda x:x['id']);hurias=keyed(source['huria'],lambda x:x['id']);finances=keyed(source['finances'],lambda x:x['id'])
    require(set(finances)=={h for h,x in hurias.items() if x.get('managed',False)} and finances,'Cakupan owner tidak cocok')
    for d in districts.values():require(d['parent']=='P-HKBP','Distrik tanpa pusat')
    for r in resorts.values():require(r['parent'] in districts and (not r.get('managed') or districts[r['parent']].get('managed')),'Ressort tanpa distrik')
    target=Path(target).resolve();require(target.name=='warehouse_keuangan.db','Jangan timpa warehouse legacy')
    target.parent.mkdir(parents=True,exist_ok=True)
    if target.exists():
        require(replace,'Warehouse sudah ada; gunakan --replace setelah backup')
        with closing(sqlite3.connect(target.as_uri()+'?mode=ro',uri=True)) as existing:
            row=existing.execute("SELECT value FROM metadata WHERE key='schema'").fetchone();require(row==('HKBP-S4-DW-1',),'Warehouse existing bukan S4; backup dan pindahkan dahulu')
    fd,tmp=tempfile.mkstemp(prefix='.warehouse-keuangan-',suffix='.tmp',dir=target.parent);os.close(fd)
    stats={'owners':len(finances),'reportRows':0,'reports':0,'provenance':Counter(),'recognizedCentral':0}
    try:
        with closing(sqlite3.connect(tmp)) as db, db:
            db.executescript(SCHEMA.read_text(encoding='utf-8'))
            db.executemany('INSERT INTO metadata VALUES (?,?)',[(k,str(v)) for k,v in {'schema':'HKBP-S4-DW-1','source_schema':source['schema'],'source_db':source['database'],'contract':source['contract'],'master_sha256':source['masterSHA256'],'snapshot_sha256':source_sha,'as_of':source['asOf'],'snapshot_utc':source['generatedUTC'],'built_utc':datetime.now(timezone.utc).isoformat(),'source_quality':'DEVELOPMENT_MIXED_PROVENANCE_NOT_VERIFIED_HISTORY','grain':'huria/week/kind/leaf'}.items()])
            for hid,h in hurias.items():
                r=resorts[h['parent']];d=districts[r['parent']];require(not h.get('managed') or r.get('managed'),'Huria managed tanpa ressort managed')
                db.execute('INSERT INTO dim_huria VALUES (?,?,?,?,?,?,?,?,?)',(hid,h['name'],r['id'],r['name'],d['id'],d['name'],int(bool(h.get('managed'))),h.get('sourceRow'),int(bool(h.get('duplicate')))))
            def month(m):
                d=date.fromisoformat(m+'-01');require(d.isoformat()[:7]==m,'Bulan tidak canonical');db.execute('INSERT OR IGNORE INTO dim_bulan VALUES (?,?,?,?)',(m,d.year,d.month,d.year+(d.month==12)))
            def week(d):
                w=d.isoformat();month(w[:7]);db.execute('INSERT OR IGNORE INTO dim_minggu VALUES (?,?,?,?,?,?)',(w,w[:7],(d-timedelta(days=6)).isoformat(),w,(d.day-1)//7+1,(d+timedelta(days=3)).isoformat()))
            for hid,f in sorted(finances.items()):
                start=day(f['start']);require(start.weekday()==6 and start.year>=2023 and start<=today+timedelta(days=6) and today.year-start.year<=50,'Awal owner tidak valid');version=number(f['version'],'version');require(version>0,'Versi invalid');opening=number(f['opening'],'opening',10**12)
                cats=keyed(f['categories'],lambda c:c['id']);require(len(cats)<=300,'Kategori berlebih')
                for cid,c in cats.items():
                    parent=c.get('parentId') or None;require(c['kind'] in KINDS and (not parent or parent in cats and not cats[parent].get('parentId') and cats[parent]['kind']==c['kind'] and bool(cats[parent].get('facility'))==bool(c.get('facility'))),'Hierarki kategori rusak')
                    db.execute('INSERT INTO dim_kategori VALUES (?,?,?,?,?,?,?,?,?,?)',(hid,cid,c['name'],c['kind'],c['group'],parent,int(bool(c.get('facility'))),c['from'],c.get('until'),json.dumps(c.get('pastPeriods',[]),ensure_ascii=False)))
                reports=keyed(f['reports'],lambda r:(r['week'],r['kind']));provenance=f['provenance'];require(set(provenance)=={w+'/'+k for w,k in reports} and all(x in PROVENANCE for x in provenance.values()),'Provenance tidak lengkap')
                expenses=defaultdict(int);monthly=defaultdict(list);cash=opening;reserved=0
                last=today+timedelta(days=(6-today.weekday())%7);d=start;seen=set();reported_month=Counter()
                while d<=last:
                    w=d.isoformat();week(d);expected=int(d<today)
                    for kind in KINDS:
                        r=reports.get((w,kind));first=updated=None;prov='MISSING' if expected else 'NOT_DUE'
                        if r is not None:
                            require(expected==1,'Laporan future');first=r['firstSaved'];updated=r['updated'];require(d<timestamp(first).date()<=today and timestamp(first)<=timestamp(updated) and timestamp(updated).date()<=today,'Timestamp laporan tidak cocok');prov=provenance[w+'/'+kind]
                            status='TERLAMBAT_SUDAH_LAPOR' if timestamp(first).date()>d+timedelta(days=3) else 'TEPAT_WAKTU';seen.add((w,kind));stats['reports']+=1;stats['provenance'][prov]+=1
                            if kind=='PEMASUKAN':reported_month[w[:7]]+=1
                        elif not expected:status='SEDANG_BERJALAN'
                        elif today>d+timedelta(days=3):status='TERLAMBAT_BELUM_LAPOR'
                        elif today==d+timedelta(days=3):status='JATUH_TEMPO'
                        else:status='MENUNGGU_LAPORAN'
                        db.execute('INSERT INTO fact_pelaporan VALUES (?,?,?,?,?,?,?,?,?)',(hid,w,kind,expected,int(r is not None),status,first,updated,prov))
                        if r is None:continue
                        fac=any(p['from']<=w and (not p.get('until') or w<p['until']) for p in f['facilityPeriods'])
                        rows_checked(r['rows'],cats,kind,fac)
                        for row in r['rows']:
                            db.execute('INSERT INTO fact_transaksi_mingguan VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)',(hid,w,kind,row['categoryId'],row['name'],row.get('parentId') or None,row.get('parentName') or None,row['group'],int(bool(row.get('facility'))),int(row['checked']),row['amount'],row['local'],row['central'],prov));stats['reportRows']+=1
                            if kind=='PEMASUKAN':cash+=row['local'];monthly[w[:7]].append(row['central'])
                            else:cash-=row['amount'];expenses[w[:7],row['categoryId']]+=row['amount']
                    require(cash>=0,'Saldo historis negatif');d+=timedelta(days=7)
                require(seen==set(reports),'Laporan di luar jendela')
                closed=set(f['closed']);require(len(closed)==len(f['closed']),'Penutupan ganda')
                for m in closed:
                    require(m<today.isoformat()[:7] and m>=f['start'][:7],'Bulan penutupan invalid')
                    require(sum(w[:7]==m and k=='PEMASUKAN' for w,k in seen)==scheduled_sundays(m,start) and sum(w[:7]==m and k=='PENGELUARAN' for w,k in seen)==scheduled_sundays(m,start),'Penutupan tidak lengkap')
                plans=keyed(f['plans'],lambda p:p['month'])
                for m,p in plans.items():
                    require(p['kind']=='PENGELUARAN' and f['start'][:7]<=m<=today.isoformat()[:7],'Anggaran periode invalid');month(m);rows_checked(p['rows'],cats,p['kind'])
                    for r in p['rows']:
                        actual=expenses[m,r['categoryId']];reserve=0 if m in closed else max(0,r['amount']-actual);reserved+=reserve
                        db.execute('INSERT INTO fact_anggaran_bulanan VALUES (?,?,?,?,?,?,?,?,?)',(hid,m,r['categoryId'],r['name'],r['amount'],actual,reserve,int(m in closed),p['updated']))
                require(f['balance']=={'cash':cash,'reserved':reserved,'available':cash-reserved} and cash-reserved>=0,'Saldo/cadangan tidak rekonsiliasi')
                db.execute('INSERT INTO fact_saldo_awal VALUES (?,?,?,?,?,?,?,?)',(hid,f['start'],opening,version,cash,reserved,cash-reserved,'DEMO_OPENING_UNVERIFIED' if hid in ('H-1657','H-520') else 'OPENING_UNVERIFIED'))
                reviews=keyed(f['reviews'],lambda r:r['month']);m=f['start'][:7];expected_reviews=set();recognized=0
                while m<=today.isoformat()[:7]:
                    expected_reviews.add(m);month(m);r=reviews[m];reported=sum(monthly[m]) if monthly[m] else None;accepted=r['acceptedCentral'];status=r['status']
                    require(r['calendarComplete']==(r['reported']==r['expected']==scheduled_sundays(m,date.min) and m<today.isoformat()[:7]),'CalendarComplete tidak cocok')
                    require(status in ('NOT_APPLICABLE','NOT_REPORTED','PENDING','READY','ACCEPTED','REOPENED') and r['reportedCentral']==reported and r['reported']==reported_month[m] and r['expected']==scheduled_sundays(m,start),'Review bulanan tidak rekonsiliasi')
                    if status=='ACCEPTED':require(accepted is not None and accepted==reported and r['reported']==r['expected'] and r['expected']>0 and m<today.isoformat()[:7],'Penerimaan tidak lengkap');recognized+=accepted
                    else:require(accepted is None,'Nominal diterima tanpa status')
                    db.execute('INSERT INTO fact_validasi_bulanan VALUES (?,?,?,?,?,?,?,?,?,?)',(hid,m,status,r['expected'],r['reported'],int(r['calendarComplete']),reported,accepted,r['sequence'],r['acceptedAt'] or None));m=next_month(m)
                require(set(reviews)==expected_reviews and recognized==f['recognizedCentral'],'Total Pusat tidak rekonsiliasi');stats['recognizedCentral']+=recognized
                targets=keyed(f['targets'],lambda t:t['endYear'])
                for year,t in targets.items():
                    require(type(year) is int and 1903<=year<=9999 and t['method']=='PERTUMBUHAN_HISTORIS_V1_BUKAN_ML','Target invalid');vals=[]
                    m=f'{year-1:04d}-12'
                    for _ in range(12):
                        if m in reviews and reviews[m]['acceptedCentral'] is not None:vals.append(reviews[m]['acceptedCentral'])
                        m=next_month(m)
                    require(t['actual']==(sum(vals) if vals else None) and t['acceptedMonths']==len(vals) and (not t['complete'] or len(vals)==12),'Actual siklus tidak rekonsiliasi')
                    db.execute('INSERT INTO fact_target_tahunan VALUES (?,?,?,?,?,?,?,?,?,?,?,?)',(hid,year,t['sequence'],number(t['amount'],'target'),t['actual'],t['basisA'],t['basisB'],t['suggested'],t['acceptedMonths'],int(t['complete']),t['method'],t['setAt']))
            stats['staging']=insert_staging(db,staging,staging_sha)
            # Independently reconcile SQL grains and referential integrity.
            require(db.execute('PRAGMA foreign_key_check').fetchall()==[],'Foreign key violation')
            require(db.execute('PRAGMA integrity_check').fetchone()==('ok',),'SQLite integrity error')
            require(db.execute('SELECT count(*) FROM fact_transaksi_mingguan').fetchone()[0]==stats['reportRows'],'Row count mismatch')
            require(db.execute('SELECT coalesce(sum(pusat_diterima_rp),0) FROM fact_validasi_bulanan').fetchone()[0]==stats['recognizedCentral'],'Accepted SQL mismatch')
            require(db.execute('SELECT count(*) FROM fact_transaksi_mingguan t JOIN fact_pelaporan p USING(huria_id,minggu,jenis) WHERE p.reported=0 OR p.provenance<>t.provenance').fetchone()[0]==0,'Provenance/report mismatch')
            db.commit()
        # A failed build never replaces the previous valid snapshot.
        os.replace(tmp,target)
        return stats
    finally:Path(tmp).unlink(missing_ok=True)


def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--check-existing',action='store_true');p.add_argument('--snapshot',type=Path);p.add_argument('--replace',action='store_true');p.add_argument('--staging',type=Path);a=p.parse_args()
    if a.check_existing:
        require(a.snapshot is None and a.staging is None and not a.replace,'Mode check-existing terpisah')
        with closing(sqlite3.connect(OUTPUT.resolve().as_uri()+'?mode=ro',uri=True)) as c:
            require(c.execute("SELECT value FROM metadata WHERE key='schema'").fetchone()==('HKBP-S4-DW-1',),'Warehouse existing bukan S4')
            require(c.execute('PRAGMA integrity_check').fetchone()==('ok',) and not c.execute('PRAGMA foreign_key_check').fetchall(),'Warehouse existing tidak valid')
        print('S4 EXISTING WAREHOUSE OK');return
    require(a.snapshot is not None,'--snapshot wajib')
    path=a.snapshot.resolve();require(path.is_relative_to((ROOT/'data'/'local').resolve()),'Snapshot harus privat di data/local');raw=path.read_bytes();source=json.loads(raw)
    staging=staging_sha=None
    if a.staging:
        stage_path=a.staging.resolve();require(stage_path.is_relative_to((ROOT/'data'/'local').resolve()),'Staging harus privat di data/local');stage_raw=stage_path.read_bytes();staging=json.loads(stage_raw);staging_sha=hashlib.sha256(stage_raw).hexdigest()
    stats=build(source,OUTPUT,hashlib.sha256(raw).hexdigest(),a.replace,staging,staging_sha);print(json.dumps(stats,indent=2));print('S4 WAREHOUSE OK: '+str(OUTPUT))

if __name__=='__main__':main()
