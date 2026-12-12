package keuangan

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type ExportSelection struct {
	From        string              `json:"from"`
	To          string              `json:"to"`
	Kind        string              `json:"kind,omitempty"`
	CategoryIDs []string            `json:"categoryIds,omitempty"`
	Tables      []string            `json:"tables"`
	Columns     map[string][]string `json:"columns,omitempty"`
}

func nullable(n *int64) string {
	if n == nil {
		return ""
	}
	return num(*n)
}

// CustomExport keeps overall cash separate from filtered category tables. A
// selected subset of categories cannot be interpreted as the actual cash balance.
func (f Finance) CustomExport(q ExportSelection, now time.Time) ([]Sheet, error) {
	months, e := MonthRange(f, q.From, q.To, now)
	if e != nil {
		return nil, e
	}
	if q.Kind != "" && !ValidKind(q.Kind) {
		return nil, errors.New("Jenis tidak valid")
	}
	ids := map[string]bool{}
	for _, id := range q.CategoryIDs {
		c, ok := f.Category(id)
		if !ok || (q.Kind != "" && c.Kind != q.Kind) {
			return nil, errors.New("Kategori tidak valid")
		}
		ids[id] = true
	}
	headers := map[string][]string{
		"ringkasan": {"Periode", "Sumber", "Status", "Saldo awal", "Total pemasukan", "Bagian Huria", "Alokasi Pusat", "Pengeluaran", "Uang kas", "Laporan pemasukan", "Laporan pengeluaran", "Minggu"},
		"mingguan":  {"Periode", "Minggu", "Tanggal akhir", "Jenis", "ID kategori", "Kategori", "Kelompok", "Nominal", "Huria 45%", "Pusat 55%", "Status"},
		"anggaran":  {"Periode", "Jenis", "ID kategori", "Kategori", "Kelompok", "Target atau anggaran", "Realisasi", "Persentase", "Selisih"},
		"pelaporan": {"Periode", "Minggu", "Awal", "Akhir", "Tenggat", "Jenis", "Status", "Pertama disimpan"},
	}
	names := map[string]string{"ringkasan": "Ringkasan semua kategori", "mingguan": "Rincian mingguan", "anggaran": "Target dan anggaran", "pelaporan": "Status pelaporan"}
	chosen := map[string]bool{}
	if len(q.Tables) == 0 {
		return nil, errors.New("Pilih tabel ekspor")
	}
	for _, k := range q.Tables {
		if headers[k] == nil || chosen[k] {
			return nil, errors.New("Tabel tidak valid atau ganda")
		}
		chosen[k] = true
	}
	for k := range q.Columns {
		if !chosen[k] {
			return nil, errors.New("Kolom harus sesuai tabel terpilih")
		}
	}
	data := map[string][][]string{}
	for k, h := range headers {
		data[k] = [][]string{h}
	}
	include := func(k, id string) bool { return (q.Kind == "" || q.Kind == k) && (len(ids) == 0 || ids[id]) }
	for _, m := range months {
		a, e := f.MonthSummary(m, now)
		if e != nil {
			return nil, e
		}
		status := "SEMENTARA"
		if a.Closed {
			status = "DITUTUP"
		}
		data["ringkasan"] = append(data["ringkasan"], []string{m, "SIMULASI", status, num(a.Opening), nullable(a.Gross), nullable(a.Local), nullable(a.Central), nullable(a.Expense), num(a.Cash), fmt.Sprint(a.ReportedIncome), fmt.Sprint(a.ReportedExpense), fmt.Sprint(a.Expected)})
		for _, w := range a.Weeks {
			for _, k := range []string{Income, Expense} {
				if q.Kind != "" && q.Kind != k {
					continue
				}
				r, ok := f.Report(w.Week.ID, k)
				st := Status(w.Week, r, ok, now)
				data["pelaporan"] = append(data["pelaporan"], []string{m, fmt.Sprint(w.Week.Number), w.Week.Start, w.Week.ID, w.Week.Deadline, k, st, r.FirstSaved})
				if !ok {
					continue
				}
				for _, row := range r.Rows {
					if !include(k, row.CategoryID) {
						continue
					}
					l, p := "", ""
					if k == Income {
						l, p = num(row.Local), num(row.Central)
					}
					data["mingguan"] = append(data["mingguan"], []string{m, fmt.Sprint(w.Week.Number), w.Week.ID, k, row.CategoryID, row.Name, row.Group, num(row.Amount), l, p, st})
				}
			}
		}
		for _, c := range a.Categories {
			if !include(c.Category.Kind, c.Category.ID) {
				continue
			}
			pct := ""
			if c.Percentage != nil {
				pct = fmt.Sprintf("%.2f", *c.Percentage)
			}
			data["anggaran"] = append(data["anggaran"], []string{m, c.Category.Kind, c.Category.ID, c.Category.Name, c.Category.Group, nullable(c.Target), nullable(c.Actual), pct, nullable(c.Difference)})
		}
	}
	result := []Sheet{{Name: "Informasi", Rows: [][]string{{"Sumber", "SIMULASI"}, {"Periode", q.From + " - " + q.To}, {"Jenis", q.Kind}, {"Kategori", strings.Join(q.CategoryIDs, ", ")}, {"Catatan", "Ringkasan uang kas selalu seluruh kategori. Status berlaku pada jenis laporan; nilai kosong bukan nol. Alokasi Pusat bukan pembayaran."}}}}
	for _, k := range q.Tables {
		h := headers[k]
		cols, custom := q.Columns[k]
		if !custom {
			cols = h
		}
		if len(cols) == 0 {
			return nil, errors.New("Pilih minimal satu kolom")
		}
		ix := []int{}
		seen := map[int]bool{}
		for _, c := range cols {
			found := -1
			for i, v := range h {
				if v == c {
					found = i
					break
				}
			}
			if found < 0 || seen[found] {
				return nil, errors.New("Kolom tidak valid atau ganda: " + c)
			}
			seen[found] = true
			ix = append(ix, found)
		}
		rows := [][]string{}
		for _, row := range data[k] {
			r := []string{}
			for _, i := range ix {
				r = append(r, row[i])
			}
			rows = append(rows, r)
		}
		result = append(result, Sheet{Name: names[k], Rows: rows})
	}
	return result, nil
}
