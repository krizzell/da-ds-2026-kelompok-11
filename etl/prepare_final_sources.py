"""S4: audit the exact supplied workbooks; stage, never publish candidate rows.
Private JSON, not part of the operational ledger and not a new verified warta.
"""
from __future__ import annotations
import argparse
from collections import Counter, defaultdict
from datetime import date, datetime, timedelta
from hashlib import sha256
import json
import os
from pathlib import Path
import tempfile

ROOT = Path(__file__).resolve().parents[1]
PRIVATE = ROOT / 'data' / 'local'
WEEKLY_SHA = 'efd772f2697bfdf6019dc6061bed24e479dadea51b6fb97162bfa393124b80fb'
DETAIL_SHA = 'acc0b8a1c8929d33247a9ee080876ee8501300fd7566e2f9da89e9220c217e2c'
NATIONAL_SHA = 'd3a5678380621f626d11f2bdb5ec78e20ae4462e1beccc080f47585d15975d86'
WEEK_FIELDS = 'record_id huria_id huria jenis periode_kandidat minggu_awal_kandidat minggu_akhir_kandidat minggu_ke_kandidat tanggal_ibadah_sumber tanggal_warta kategori_usulan kelompok_usulan subkategori_sumber bruto_rp huria_rp pusat_rp aturan_alokasi_teramati laporan_id sumber_id'.split()
MONTH_FIELDS = 'record_id huria_id huria periode tanggal_warta jenis kategori_usulan kelompok_usulan bruto_rp huria_masuk_rp huria_keluar_rp pusat_masuk_rp pusat_keluar_rp alokasi_teramati status_sumber status_import laporan_id sumber_id'.split()


def digest(path):
    return sha256(Path(path).read_bytes()).hexdigest()


def read_book(path, expected):
    from openpyxl import load_workbook
    if digest(path) != expected:
        raise ValueError('Workbook berbeda dari checkpoint S4; review sumber baru dahulu')
    return load_workbook(path, read_only=True, data_only=True)


def clean(value):
    return value.isoformat()[:10] if isinstance(value, (date, datetime)) else value


def records(book, sheet, fields):
    ws = book[sheet]
    ws.reset_dimensions()
    iterator = ws.values
    header = next(iterator)
    if len(set(fields)) != len(fields) or any(header.count(f) != 1 for f in fields):
        raise ValueError(f'Kolom tidak cocok: {sheet}')
    idx = [header.index(f) for f in fields]
    for n, row in enumerate(iterator, 2):
        if not any(v is not None for v in row):
            continue
        if len(row) <= max(idx):
            raise ValueError(f'Baris tidak lengkap: {sheet}:{n}')
        yield {'sheet': sheet, 'row': n, **{f: clean(row[i]) for f, i in zip(fields, idx)}}


def intmoney(x):
    return type(x) is int and 0 <= x <= 10**12


def audit(weekly_path, detail_path, national_path=None):
    w = read_book(weekly_path, WEEKLY_SHA)
    detail = read_book(detail_path, DETAIL_SHA)
    try:
        raw = []
        monthly = []
        for year in ('2023', '2024', '2025'):
            short = list(records(w, year, WEEK_FIELDS))
            long = list(records(detail, year, WEEK_FIELDS + ['status_sumber', 'transitori_rp', 'pembangunan_legacy_rp']))
            if len(short) != len(long) or any(any(a[k] != b[k] for k in WEEK_FIELDS) for a, b in zip(short, long)):
                raise ValueError('Ringkas tidak cocok dengan detail')
            raw.extend(long)
            monthly.extend(records(detail, year + '_Bulanan', MONTH_FIELDS))
        opening_candidates = [r for r in records(detail,'Rekap_Bulanan',['laporan_id','sumber_id','periode','status_sumber','saldo_awal_huria_rp','saldo_awal_pusat_rp','saldo_akhir_huria_sumber_rp']) if r['periode']=='2023-01']
    finally:
        w.close()
        detail.close()
    if len(raw) != 1955 or len(monthly) != 1489:
        raise ValueError('Jumlah baris sumber berbeda')
    for rows in (raw, monthly):
        if any(r['huria_id'] != 'H-1657' or not r['record_id'] or not r['sumber_id'] or not r['laporan_id'] for r in rows) or len({r['record_id'] for r in rows}) != len(rows):
            raise ValueError('Identitas sumber tidak lengkap/ganda')
    by_week = defaultdict(list)
    for r in raw:
        day = date.fromisoformat(r['minggu_akhir_kandidat'])
        flags = []
        if day.weekday() != 6 or r['minggu_awal_kandidat'] != (day-timedelta(days=6)).isoformat() or r['periode_kandidat'] != day.isoformat()[:7]:
            flags.append('CALENDAR_CONFLICT')
        if r['tanggal_ibadah_sumber'] != r['minggu_akhir_kandidat']:
            flags.append('SOURCE_DATE_MISMATCH')
        if r['status_sumber'] != 'UTAMA':
            flags.append('SOURCE_REVIEW')
        nums = [r[k] for k in ('bruto_rp','huria_rp','pusat_rp')]
        exact = r['aturan_alokasi_teramati'] == '45/55' and all(intmoney(x) for x in nums) and nums[0] == nums[1]+nums[2] and nums[2]*100 == nums[0]*55
        if not exact:
            flags.append('NOT_EXACT_ORDINARY_45_55')
        r['ordinary_exact'] = exact
        r['flags'] = flags
        r['disposition'] = 'HOLD_WEEK_REVIEW'
        by_week[r['minggu_akhir_kandidat']].append(r)
    weeks = []
    for week, rows in sorted(by_week.items()):
        ids = sorted({r['laporan_id'] for r in rows})
        reasons = sorted({f for r in rows for f in r['flags']})
        if len(ids) != 1:
            reasons.append('MULTIPLE_REPORT_IDS')
        # Even a fully ordinary candidate requires primary-source completeness
        # certification; the workbook is a staging extraction, not approval.
        reasons.append('PRIMARY_COMPLETENESS_NOT_CERTIFIED')
        weeks.append({'week':week,'rows':len(rows),'reportIds':ids,'reasons':reasons,'disposition':'HOLD'})
    for r in monthly:
        r['disposition'] = 'HOLD_MONTHLY_NO_WEEKLY_ATTRIBUTION'
    allocation = Counter(r['aturan_alokasi_teramati'] for r in raw)
    coverage = {}
    for year in (2023, 2024, 2025):
        d = date(year,1,1)
        expected = []
        while d.year == year:
            if d.weekday() == 6: expected.append(d.isoformat())
            d += timedelta(days=1)
        seen = sorted(x for x in by_week if x.startswith(str(year)))
        coverage[str(year)] = {'candidateWeeks':len(seen),'calendarSundays':len(expected),'through':seen[-1], 'missingCalendarWeeks':len(set(expected)-set(seen))}
    stats = {'weeklyRows':len(raw),'candidateWeeks':len(weeks),'exactOrdinaryRows':sum(r['ordinary_exact'] for r in raw),'allOrdinaryWeeks':sum(all(r['ordinary_exact'] for r in rows) for rows in by_week.values()),'multiReportWeeks':sum(len(w['reportIds'])>1 for w in weeks),'sourceDateMismatchRows':sum('SOURCE_DATE_MISMATCH' in r['flags'] for r in raw),'allocationLabels':dict(allocation),'weeklySourceStatus':dict(Counter(r['status_sumber'] for r in raw)),'coverage':coverage,'monthlyRows':len(monthly),'monthlyExpenseRows':sum(r['jenis']=='PENGELUARAN' for r in monthly),'monthlyDistinctPeriods':len({r['periode'] for r in monthly}),'monthlyReportIds':len({r['laporan_id'] for r in monthly}),'publishableWeeks':0}
    result={'schema':'HKBP-S4-SOURCE-STAGING-1','sourceHashes':{'weekly':WEEKLY_SHA,'detail':DETAIL_SHA},'stats':stats,'weeks':weeks,'weeklyRows':raw,'monthlyRows':monthly,'openingReview':{'demoOpeningRp':300000,'candidates':opening_candidates,'disposition':'HOLD_RECONCILIATION_NO_OPENING_OVERRIDE'}}
    if national_path:
        n=read_book(national_path,NATIONAL_SHA)
        try:
            s=n['Laporan Pelean Per Distrik'];s.reset_dimensions();rows=s.values;h=next(rows);sub=next(rows)
            if len(h)!=146 or len(sub)!=146 or h[:5]!=('No','Distrik','Resort','Huria','Keterangan'):
                raise ValueError('Header national tidak cocok')
            names=Counter(); count=0; nonnull=0; numeric=0
            for row in rows:
                if not any(x is not None for x in row):continue
                if len(row)!=146 or row[0] is None or not row[3]:raise ValueError('Baris national tidak lengkap')
                count+=1;names[(str(row[1]).strip(),str(row[2]).strip(),str(row[3]).strip())]+=1
                nonnull+=sum(x is not None for x in row[5:]);numeric+=sum(type(x) in (int,float) for x in row[5:])
            if count!=3869:raise ValueError('Jumlah master national berbeda')
            result['sourceHashes']['national']=NATIONAL_SHA
            result['nationalAudit']={'rows':count,'monthColumns':47,'potentialHuriaMonth':count*47,'nominalCells':count*141,'nonemptyNominalCells':nonnull,'numericNominalCells':numeric,'duplicateHierarchyNameRows':sum(v for v in names.values() if v>1),'disposition':'HOLD_FIELD_DEFINITIONS_NOT_CONFIRMED'}
        finally:n.close()
    return result


def write_private(path, data):
    path=Path(path).resolve()
    if not path.is_relative_to(PRIVATE.resolve()) or path.suffix!='.json':raise ValueError('Output staging wajib JSON di data/local')
    path.parent.mkdir(parents=True,exist_ok=True)
    fd,tmp=tempfile.mkstemp(prefix='.s4-stage-',suffix='.tmp',dir=path.parent)
    try:
        with os.fdopen(fd,'w',encoding='utf-8') as f:
            json.dump(data,f,ensure_ascii=False,indent=2);f.write('\n');f.flush();os.fsync(f.fileno())
        os.replace(tmp,path)
    finally:
        Path(tmp).unlink(missing_ok=True)


def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--weekly',required=True,type=Path);p.add_argument('--detail',required=True,type=Path);p.add_argument('--national',type=Path);p.add_argument('--out',type=Path,default=PRIVATE/'s4'/'source_audit.json');a=p.parse_args()
    result=audit(a.weekly,a.detail,a.national);write_private(a.out,result)
    print(json.dumps(result['stats'],ensure_ascii=False,indent=2));print('S4 STAGING OK: tidak ada publikasi laporan MongoDB')

if __name__=='__main__':main()
