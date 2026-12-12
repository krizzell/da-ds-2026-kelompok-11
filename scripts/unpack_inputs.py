"""Materialize the bundled private inputs once; keep locally refreshed warehouses."""
from pathlib import Path
import hashlib
import shutil
import tempfile
import zipfile

ROOT=Path(__file__).resolve().parents[1]
PACK=ROOT/'data/PG003_DATA_PRIVAT.zip'
def unpack():
    with zipfile.ZipFile(PACK) as archive:
        if archive.testzip() is not None: raise ValueError('Arsip data privat rusak')
        for item in archive.infolist():
            dest=(ROOT/item.filename).resolve()
            if not(dest.is_relative_to((ROOT/'data/local').resolve()) or dest==ROOT/'data/processed/warehouse_keuangan.db'):
                raise ValueError('Path data tidak valid')
            if dest.exists():
                if dest==ROOT/'data/processed/warehouse_keuangan.db':continue
                if hashlib.sha256(dest.read_bytes()).digest()!=hashlib.sha256(archive.read(item)).digest():raise ValueError('File lokal berbeda: '+item.filename)
                continue
            dest.parent.mkdir(parents=True,exist_ok=True)
            with tempfile.NamedTemporaryFile(dir=dest.parent,delete=False) as tmp:
                path=Path(tmp.name)
                try:
                    with archive.open(item) as stream:shutil.copyfileobj(stream,tmp)
                except BaseException:
                    tmp.close();path.unlink(missing_ok=True);raise
            path.replace(dest)
    print('Data privat tersedia untuk pemakaian lokal.')
if __name__=='__main__':unpack()
