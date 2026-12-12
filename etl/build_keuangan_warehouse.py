"""ETL read-only MongoDB ke SQLite. Tidak mengubah sumber atau warehouse lama."""
from __future__ import annotations

import argparse
import json
import os
import sqlite3
import tempfile
from datetime import date, datetime, timedelta, timezone
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
WIB = timezone(timedelta(hours=7))
KINDS = ("PEMASUKAN", "PENGELUARAN")
SCHEMA = ROOT / "warehouse" / "schema_keuangan.sql"
OUTPUT = ROOT / "data" / "processed" / "warehouse_keuangan.db"


def local_day(timestamp):
    return datetime.fromisoformat(timestamp.replace("Z", "+00:00")).astimezone(WIB).date()


def key(doc):
    return doc.get("_id", doc.get("id"))


def unique_map(rows, label):
    result = {}
    for row in rows:
        ident = key(row)
        if not ident or ident in result:
            raise ValueError(f"ID kosong/ganda: {label}")
        result[ident] = row
    return result


def integer(n, label):
    if not isinstance(n, int) or isinstance(n, bool) or n < 0:
        raise ValueError(f"Nominal tidak valid: {label}")
    return n


def status(day, report, today):
    deadline = day + timedelta(days=3)
    if report:
        first = local_day(report["firstSaved"])
        return "TEPAT_WAKTU" if first <= deadline else "TERLAMBAT_SUDAH_LAPOR"
    if today <= day:
        return "SEDANG_BERJALAN"
    if today > deadline:
        return "TERLAMBAT_BELUM_LAPOR"
    if today == deadline:
        return "JATUH_TEMPO"
    return "MENUNGGU_LAPORAN"


def read_finance(db, head):
    """Resolve a stable committed head; referenced revisions never change."""
    hid = head["_id"]
    opening = db.saldo_awal.find_one({"_id": head["openingRef"], "huriaId": hid})
    if opening is None:
        raise ValueError("Saldo awal tidak ditemukan")
    result = {"_id": hid, "version": head["version"], "start": head["start"], "opening": opening["value"]}
    for collection, output in (("kategori_keuangan", "categories"), ("laporan_mingguan", "reports"),
                               ("rencana_bulanan", "plans"), ("penutupan_bulanan", "closed")):
        refs = head["refs"].get(collection, {})
        docs = list(db[collection].find({"_id": {"$in": list(refs.values())}, "huriaId": hid}))
        if len(docs) != len(refs) or any(refs.get(d["key"]) != d["_id"] for d in docs):
            raise ValueError(f"Referensi aktif tidak lengkap: {collection}")
        result[output] = [d["value"] for d in sorted(docs, key=lambda d: d["key"])]
    return result


def load_mongo():
    from dotenv import dotenv_values
    from pymongo import MongoClient

    cfg = {**dotenv_values(ROOT / "app" / "backend" / ".env.keuangan"), **os.environ}
    db_name = cfg.get("HKBP_KEUANGAN_DB", "hkbp_keuangan_huria_dev")
    if db_name not in {"hkbp_keuangan_huria_dev", "hkbp_keuangan_huria_test"}:
        raise ValueError("ETL hanya untuk database keuangan development/test")
    with MongoClient(cfg.get("HKBP_KEUANGAN_MONGO_URI", "mongodb://127.0.0.1:27017"),
                     serverSelectionTimeoutMS=5000) as client:
        db = client[db_name]
        meta = db.metadata.find_one({"_id": "hkbp-keuangan", "finance": "SIMULASI", "schema": "huria-revisi-terpisah"})
        if not meta:
            raise ValueError("Database simulasi keuangan belum diinisialisasi")
        return {"source": meta.get("source", ""), "finance_source": "SIMULASI",
                "districts": list(db.distrik.find()), "resorts": list(db.resort.find()),
                "huria": list(db.huria.find()), "finances": [read_finance(db, h) for h in db.keuangan_huria.find()]}


def build(source, target: Path, today: date):
    if source.get("finance_source") != "SIMULASI":
        raise ValueError("ETL ini khusus data development yang bertanda SIMULASI")
    districts = unique_map(source["districts"], "distrik")
    resorts = unique_map(source["resorts"], "resort")
    hurias = unique_map(source["huria"], "huria")
    finances = unique_map(source["finances"], "keuangan")
    if not finances or not set(finances).issubset(hurias):
        raise ValueError("Dokumen keuangan tidak memiliki master Huria")
    for res in resorts.values():
        if res["parent"] not in districts:
            raise ValueError("Resort tanpa distrik")
    target = Path(target).resolve()
    target.parent.mkdir(parents=True, exist_ok=True)
    if target.name != "warehouse_keuangan.db":
        raise ValueError("Nama output wajib warehouse_keuangan.db; jangan timpa warehouse lama")
    fd, temp = tempfile.mkstemp(prefix=".warehouse-keuangan-", suffix=".tmp", dir=target.parent)
    os.close(fd)
    try:
        with sqlite3.connect(temp) as db:
            db.executescript(SCHEMA.read_text(encoding="utf-8"))
            db.executemany("INSERT INTO metadata VALUES (?,?)", [
                ("sumber", source.get("source", "")), ("jenis_data", "SIMULASI"),
                ("as_of", today.isoformat()), ("dihasilkan_utc", datetime.now(timezone.utc).isoformat()),
                ("grain", "huria/minggu/jenis/kategori"),
            ])
            for hid, huria in hurias.items():
                res = resorts[huria["parent"]]
                district = districts[res["parent"]]
                db.execute("INSERT INTO dim_huria VALUES (?,?,?,?,?,?,?,?,?,?)",
                           (hid, huria["name"], key(res), res["name"], key(district), district["name"],
                            huria.get("sourceNo"), huria.get("sourceRow"), huria.get("note"),
                            int(bool(huria.get("duplicate")))))

            def month_insert(month):
                d = date.fromisoformat(month + "-01")
                db.execute("INSERT OR IGNORE INTO dim_bulan VALUES (?,?,?)", (month, d.year, d.month))

            def week_insert(day):
                if day.weekday() != 6:
                    raise ValueError("Minggu bukan hari Minggu")
                week = day.isoformat()
                month = week[:7]
                month_insert(month)
                db.execute("INSERT OR IGNORE INTO dim_minggu VALUES (?,?,?,?,?,?)",
                           (week, month, (day-timedelta(days=6)).isoformat(), week,
                            (day.day-1)//7+1, (day+timedelta(days=3)).isoformat()))

            for hid, f in finances.items():
                start = date.fromisoformat(f["start"])
                if start.weekday() != 6 or start > today + timedelta(days=6):
                    raise ValueError("Tanggal mulai tidak valid")
                db.execute("INSERT INTO fact_saldo_awal VALUES (?,?,?,?)",
                           (hid, f["start"], integer(f["opening"], "saldo awal"), f["version"]))
                cats = unique_map(f["categories"], "kategori")
                for cid, c in cats.items():
                    db.execute("INSERT INTO dim_kategori VALUES (?,?,?,?,?,?,?)",
                               (hid, cid, c["name"], c["kind"], c["group"], c["from"], c.get("until")))
                reports = {}
                for report in f["reports"]:
                    w, kind = report["week"], report["kind"]
                    day = date.fromisoformat(w)
                    if kind not in KINDS or (w, kind) in reports or day < start or day >= today or day.weekday() != 6:
                        raise ValueError("Laporan ganda/periode laporan tidak valid")
                    if local_day(report["firstSaved"]) <= day:
                        raise ValueError("Laporan final sebelum akhir periode")
                    reports[w, kind] = report
                day = start
                last_sunday = today + timedelta(days=(6-today.weekday()) % 7)
                while day <= last_sunday:
                    week_insert(day)
                    w = day.isoformat()
                    for kind in KINDS:
                        rep = reports.get((w, kind))
                        db.execute("INSERT INTO fact_pelaporan VALUES (?,?,?,?,?,?)",
                                   (hid, w, kind, status(day, rep, today), rep["firstSaved"] if rep else None,
                                    rep["updated"] if rep else None))
                        if not rep:
                            continue
                        if not rep["rows"]:
                            raise ValueError("Laporan tanpa rincian")
                        gross = central = 0
                        for row in rep["rows"]:
                            cid = row["categoryId"]
                            if cats[cid]["kind"] != kind:
                                raise ValueError("Jenis kategori tidak sesuai laporan")
                            amount = integer(row["amount"], "laporan")
                            local = integer(row["local"], "bagian Huria")
                            cp = integer(row["central"], "bagian Pusat")
                            if kind == "PEMASUKAN" and amount != local + cp:
                                raise ValueError("Alokasi kategori tidak seimbang")
                            if kind == "PENGELUARAN" and (local != 0 or cp != 0):
                                raise ValueError("Pengeluaran tidak boleh dialokasikan")
                            if not row["checked"] and amount != 0:
                                raise ValueError("Kategori tidak dicentang bernilai bukan nol")
                            gross += amount
                            central += cp
                            db.execute("INSERT INTO fact_keuangan_mingguan VALUES (?,?,?,?,?,?,?,?,?,?)",
                                       (hid, w, kind, cid, row["name"], row["group"], amount,
                                        int(row["checked"]), local, cp))
                        if kind == "PEMASUKAN" and central != (gross*55+50)//100:
                            raise ValueError("Alokasi 55% mingguan tidak cocok")
                    day += timedelta(days=7)
                closed = set(f["closed"])
                plan_keys = set()
                for plan in f["plans"]:
                    month, kind = plan["month"], plan["kind"]
                    if (month,kind) in plan_keys or kind not in KINDS:
                        raise ValueError("Rencana bulanan ganda atau jenis salah")
                    plan_keys.add((month,kind))
                    month_insert(month)
                    for row in plan["rows"]:
                        cid = row["categoryId"]
                        if cats[cid]["kind"] != kind:
                            raise ValueError("Jenis kategori tidak sesuai rencana")
                        db.execute("INSERT INTO fact_rencana_bulanan VALUES (?,?,?,?,?,?,?,?,?,?)",
                                   (hid, month, kind, cid, row["name"], row["group"],
                                    integer(row["amount"], "rencana"), int(row["checked"]),
                                    plan["updated"], int(month in closed)))
            if db.execute("PRAGMA foreign_key_check").fetchall():
                raise ValueError("Foreign key check gagal")
            if db.execute("PRAGMA integrity_check").fetchone()[0] != "ok":
                raise ValueError("Integrity check gagal")
            counts = {table: db.execute(f"SELECT COUNT(*) FROM {table}").fetchone()[0]
                      for table in ("dim_huria","dim_kategori","dim_bulan","dim_minggu","fact_saldo_awal",
                                    "fact_pelaporan","fact_keuangan_mingguan","fact_rencana_bulanan")}
            counts["laporan_tersimpan"] = db.execute("SELECT COUNT(*) FROM fact_pelaporan WHERE pertama_simpan IS NOT NULL").fetchone()[0]
            counts["laporan_belum_ada"] = db.execute("SELECT COUNT(*) FROM fact_pelaporan WHERE pertama_simpan IS NULL").fetchone()[0]
            db.commit()
        os.replace(temp, target)
        return counts
    finally:
        Path(temp).unlink(missing_ok=True)


def main():
    p = argparse.ArgumentParser()
    p.add_argument("--source-json", type=Path, help="Fixture simulasi untuk tes tanpa MongoDB")
    p.add_argument("--output", type=Path, default=OUTPUT)
    p.add_argument("--as-of", type=date.fromisoformat, default=datetime.now(WIB).date())
    args = p.parse_args()
    source = json.loads(args.source_json.read_text(encoding="utf-8")) if args.source_json else load_mongo()
    counts = build(source, args.output, args.as_of)
    print(json.dumps({"output": str(args.output), "status": "ok", "counts": counts}, indent=2))


if __name__ == "__main__":
    main()
