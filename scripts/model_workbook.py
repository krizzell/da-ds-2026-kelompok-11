"""Create/verify the private Balige model workbook from canonical Go CSV."""
import argparse
from pathlib import Path
from demo_workbooks import create,check
p=argparse.ArgumentParser(description=__doc__);p.add_argument('--dir',type=Path,required=True);p.add_argument('--create',action='store_true');a=p.parse_args()
csv=a.dir/'balige_model_2023_2026.csv';book=csv.with_suffix('.xlsx')
if a.create and not book.exists(): create(csv,book)
check(csv,book)
print('MODEL WORKBOOK CHECK OK')
