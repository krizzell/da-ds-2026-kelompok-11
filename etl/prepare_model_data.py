"""PG-003 scenario: preserve source gross for unambiguous candidate weeks.
The resulting plan is NOT certified historical accounting. No MongoDB writes.
All dates, source IDs, and exclusions are auditable; no personal names in labels.
"""
import argparse, collections, datetime, hashlib, json
from pathlib import Path
from prepare_final_sources import WEEKLY_SHA, DETAIL_SHA, audit
# Mapping from candidate group to local leaf. All nonfacility leaves use PG-003.
MAP={
 'Pelean 1A':'I-1A','Pelean 1B':'I-1B','Pelean II':'I-II','Pelean Sekolah Minggu':'I-SM-GEREJA','Pelean Taon / iuran':'I-TAHUN','Hamauliateon':'I-HAMULIATEON',
 'Sewa gedung / aset':'F-SEWA-PROPERTI','Pelean Kasual':'I-KASUAL','Zending / Diakonia / sosial':'I-ZENDING','Pelean Partumpolon / Pamasumasuon':'I-PARTUMPOLON','Pelean Sermon / PHD':'I-SERMON','Pelean Partangiangan':'I-PARTANGIANGAN','Perpuluhan':'I-PERPULUHAN','Pelean Bulanan':'I-BULANAN','Sumbangan / dana khusus':'I-SUMBANGAN','Pelean hari besar':'I-HARI-BESAR','Penjualan':'I-PENJUALAN','Dana pembangunan':'I-PEMBANGUNAN','Pelean Ulaon Nabadia':'I-ULAON','Penerimaan kegiatan':'I-KEGIATAN','Pelean Ibadah Umum':'I-LAIN-IBADAH','Pers. Ibadah Kebaktian':'I-LAIN-IBADAH'}

def plan_from_audit(data):
 if data['schema']!='HKBP-S4-SOURCE-STAGING-1' or any(data['sourceHashes'].get(k)!=v for k,v in [('weekly',WEEKLY_SHA),('detail',DETAIL_SHA)]): raise ValueError('Sumber bukan checkpoint yang disepakati')
 rows=data['weeklyRows'];by=collections.defaultdict(list);seen=set()
 for r in rows:
  if r['record_id'] in seen or r['huria_id']!='H-1657' or r['jenis']!='PEMASUKAN':raise ValueError('Identitas sumber tidak valid')
  seen.add(r['record_id']);by[r['minggu_akhir_kandidat']].append(r)
 weeks=[];excluded=[]
 for week,rs in sorted(by.items()):
  if datetime.date.fromisoformat(week).weekday()!=6:raise ValueError('Kandidat bukan Minggu')
  if len({r['laporan_id'] for r in rs})!=1 or any(r['status_sumber']!='UTAMA' or r['tanggal_ibadah_sumber']!=week for r in rs):
   excluded.append({'week':week,'rows':len(rs),'reason':'CONFLICT_OR_DATE_REVIEW'});continue
  amounts=collections.defaultdict(int);refs=[]
  for r in rs:
   val=r['bruto_rp']
   if type(val)!=int or val<=0 or val%20:raise ValueError('Nominal sumber tidak valid')
   key=MAP.get(r['kategori_usulan'],'I-LAINNYA');amounts[key]+=val
   refs.append({'recordId':r['record_id'],'categoryId':key,'gross':val})
  weeks.append({'week':week,'amounts':dict(sorted(amounts.items())),'sourceRows':sorted(refs,key=lambda r:r['recordId'])})
 if len(rows)!=1955 or len(weeks)!=126 or sum(len(w['sourceRows']) for w in weeks)!=1847 or sum(w['rows'] for w in excluded)!=108:raise ValueError('Cakupan sumber berbeda; jangan import')
 return {'schema':'HKBP-PG003-MODEL-1','sourceHashes':{'weekly':WEEKLY_SHA,'detail':DETAIL_SHA},'weeks':weeks,'excluded':excluded}

def main():
 p=argparse.ArgumentParser(description=__doc__);p.add_argument('--weekly',type=Path,required=True);p.add_argument('--detail',type=Path,required=True);p.add_argument('--out',type=Path,required=True);a=p.parse_args()
 result=plan_from_audit(audit(a.weekly,a.detail));raw=(json.dumps(result,ensure_ascii=False,sort_keys=True,separators=(',',':'))+'\n').encode();a.out.parent.mkdir(parents=True,exist_ok=True)
 if a.out.exists():
  if a.out.read_bytes()!=raw:raise ValueError('Plan berbeda; tidak boleh overwrite')
 else:
  with a.out.open('xb') as f:f.write(raw)
 print('MODEL PLAN OK:',len(result['weeks']),'minggu sumber; SHA256',hashlib.sha256(raw).hexdigest())
if __name__=='__main__':main()
