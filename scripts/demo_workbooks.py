"""Generate/check yearly XLSX snapshots against the canonical Go demo CSVs.
All values are the exported domain data, not a separate spreadsheet model.
Default: check only, no database access. --create requires both XLSX absent.
"""
import argparse
import csv
from pathlib import Path
from collections import defaultdict
from openpyxl import Workbook, load_workbook
from openpyxl.styles import Font, PatternFill, Alignment
from openpyxl.utils import get_column_letter
from openpyxl.comments import Comment

ROOT = Path(__file__).resolve().parent.parent
STEMS = ('simaremarejae_demo_2023_2026', 'balige_demo_2026')
FIELDS = 'record_id huria_id huria tahun bulan minggu_awal minggu_akhir jenis kategori_id induk_id kategori kelompok checked fasilitas nominal_rp huria_rp pusat_rp sumber_data aturan_alokasi versi_import'.split()
INTS = {'tahun', 'nominal_rp', 'huria_rp', 'pusat_rp', 'versi_import'}
WIDTHS = [59, 13, 29, 9, 12, 15, 15, 19, 23, 19, 26, 31, 12, 12, 18, 18, 18, 22, 22, 16]


def read_rows(csv_path):
    years = defaultdict(list)
    keys = set()
    with csv_path.open(encoding='utf-8-sig', newline='') as f:
        reader = csv.DictReader(f)
        if reader.fieldnames != FIELDS:
            raise ValueError('Header CSV tidak sesuai kontrak')
        for r in reader:
            if None in r or any(v is None for v in r.values()):
                raise ValueError('Jumlah kolom berbeda')
            if r['record_id'] in keys or r['sumber_data'] not in ({'MODEL_SOURCE_PG003','MODEL_SYNTHETIC'} if csv_path.stem=='balige_model_2023_2026' else {'DEMO_SYNTHETIC'}):
                raise ValueError('ID ganda atau sumber tidak sesuai')
            keys.add(r['record_id'])
            row = tuple(int(r[k]) if k in INTS else (r[k] or None) for k in FIELDS)
            years[r['tahun']].append(row)
    return dict(sorted(years.items()))


def create(csv_path, book_path):
    years = read_rows(csv_path)
    w = Workbook()
    w.remove(w.active)
    w.properties.title = csv_path.stem
    w.properties.description = 'Snapshot skenario PG-003 dari domain Go; bukan laporan historis terverifikasi.'
    for year, rows in years.items():
        s = w.create_sheet(year)
        s.append(FIELDS)
        for row in rows:
            s.append(row)
        s.freeze_panes = 'D2'
        s.auto_filter.ref = s.dimensions
        s.sheet_view.showGridLines = False
        s.row_dimensions[1].height = 25
        for i, width in enumerate(WIDTHS, 1):
            s.column_dimensions[get_column_letter(i)].width = width
        for c in s[1]:
            c.font = Font(name='Calibri', size=11, bold=True, color='000000')
            c.fill = PatternFill('solid', fgColor='E7E7E7')
            c.alignment = Alignment(vertical='center', wrap_text=True)
            c.comment = Comment('Sumber: '+csv_path.name+'; domain Go PG-003. Nilai snapshot skenario, bukan laporan historis terverifikasi.', 'HKBP')
        for row in s.iter_rows(min_row=2):
            for c in row:
                c.font = Font(name='Calibri', size=11, color='000000')
                c.alignment = Alignment(vertical='center')
                if FIELDS[c.column-1] in {'nominal_rp','huria_rp','pusat_rp'}:
                    c.number_format = '#,##0'
    # Exclusive creation prevents silently replacing an existing data artifact.
    try:
        with book_path.open('xb') as f:
            w.save(f)
    except FileExistsError:
        raise
    except Exception:
        book_path.unlink(missing_ok=True)
        raise
    finally:
        w.close()


def check(csv_path, book_path):
    years = read_rows(csv_path)
    w = load_workbook(book_path, read_only=True, data_only=False)
    try:
        if w.sheetnames != list(years):
            raise ValueError('Sheet tahunan berbeda')
        for s in w:
            s.reset_dimensions()
            rows = list(s.iter_rows())
            if any(c.data_type in ('f','e') for row in rows for c in row):
                raise ValueError('Formula/error tidak diizinkan pada snapshot')
            values = [tuple(c.value for c in row) for row in rows]
            if not values or values[0] != tuple(FIELDS) or values[1:] != years[s.title]:
                raise ValueError(f'Workbook berbeda dari CSV: {book_path.name}/{s.title}')
        return sum(map(len, years.values()))
    finally:
        w.close()


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--create', action='store_true')
    p.add_argument('--dir', type=Path, default=ROOT/'data/synthetic')
    args = p.parse_args()
    paths = [(args.dir/(s+'.csv'),args.dir/(s+'.xlsx')) for s in STEMS]
    if args.create:
        if any(b.exists() for _,b in paths):
            raise FileExistsError('Gunakan folder baru, workbook existing tidak ditimpa')
        for c,b in paths:
            create(c,b)
    for c,b in paths:
        print(f'{b.name}: {check(c,b)} baris, seluruh sel cocok dengan CSV')
    print('DEMO WORKBOOK CHECK OK')


if __name__ == '__main__':
    main()
