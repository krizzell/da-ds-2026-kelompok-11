package keuangan

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Sheet struct {
	Name string
	Rows [][]string
}

func num(n int64) string                           { return strconv.FormatInt(n, 10) }
func ExportSheets(f Finance, month string) []Sheet { return exportSheetsAt(f, month, time.Now()) }
func exportSheetsAt(f Finance, month string, now time.Time) []Sheet {
	ws := Weeks(month)
	if len(ws) == 0 {
		return nil
	}
	detail := Sheet{"Laporan Mingguan", [][]string{{"Minggu", "Jenis", "Kategori", "Kelompok", "Nominal", "Huria 45%", "Pusat 55%", "Diisi", "Pertama disimpan", "Status"}}}
	status := Sheet{"Status", [][]string{{"Minggu", "Awal", "Tenggat", "Jenis", "Status"}}}
	summary := Sheet{"Anggaran Target", [][]string{{"Jenis", "Kategori", "Anggaran Target", "Realisasi", "Persentase", "Sisa"}}}
	mutasi := Sheet{"Mutasi Kas", [][]string{{"Minggu", "Jenis", "Mutasi", "Saldo"}}}
	var gross, local, central, expense, opening int64
	opening = f.Opening
	for _, r := range f.Reports {
		for _, row := range r.Rows {
			if r.Week[:7] < month {
				if r.Kind == Income {
					opening += row.Local
				} else {
					opening -= row.Amount
				}
			}
		}
	}
	running := opening
	for _, w := range ws {
		if w.ID < f.Start {
			continue
		}
		for _, k := range []string{Income, Expense} {
			r, ok := f.Report(w.ID, k)
			st := Status(w, r, ok, now)
			status.Rows = append(status.Rows, []string{w.ID, w.Start, w.Deadline, k, st})
			if !ok {
				continue
			}
			var movement int64
			for _, row := range r.Rows {
				detail.Rows = append(detail.Rows, []string{w.ID, k, row.Name, row.Group, num(row.Amount), num(row.Local), num(row.Central), strconv.FormatBool(row.Checked), r.FirstSaved, st})
				if k == Income {
					gross += row.Amount
					local += row.Local
					central += row.Central
					movement += row.Local
				} else {
					expense += row.Amount
					movement -= row.Amount
				}
			}
			running += movement
			mutasi.Rows = append(mutasi.Rows, []string{w.ID, k, num(movement), num(running)})
		}
	}
	for _, c := range f.Categories {
		p, ok := f.Plan(month, c.Kind)
		recorded := false
		for _, r := range p.Rows {
			if r.CategoryID == c.ID {
				recorded = true
			}
		}
		for _, rep := range f.Reports {
			if rep.Kind == c.Kind && strings.HasPrefix(rep.Week, month) {
				for _, r := range rep.Rows {
					if r.CategoryID == c.ID {
						recorded = true
					}
				}
			}
		}
		if !recorded && (c.From > ws[len(ws)-1].ID || (c.Until != "" && c.Until <= ws[0].ID)) {
			continue
		}
		var target int64
		found := false
		for _, r := range p.Rows {
			if r.CategoryID == c.ID {
				target = r.Amount
				found = true
				break
			}
		}
		actual := f.Actual(month, c.Kind, c.ID)
		has := false
		for _, rep := range f.Reports {
			if rep.Kind == c.Kind && strings.HasPrefix(rep.Week, month) {
				for _, row := range rep.Rows {
					if row.CategoryID == c.ID {
						has = true
					}
				}
			}
		}
		actualText := "BELUM DILAPORKAN"
		if has {
			actualText = num(actual)
		}
		v, pct, remain := "BELUM DITETAPKAN", "—", "—"
		if ok && found {
			v = num(target)
			if has {
				remain = num(target - actual)
			}
			if target > 0 && has {
				pct = fmt.Sprintf("%.2f", float64(actual)*100/float64(target))
			}
		}
		summary.Rows = append(summary.Rows, []string{c.Kind, c.Name, v, actualText, pct, remain})
	}
	cash := Sheet{"Ringkasan", [][]string{{"Uraian", "Nominal"}, {"Sumber", "SIMULASI"}, {"Periode", month}, {"Status", map[bool]string{true: "DITUTUP", false: "SEMENTARA"}[f.IsClosed(month)]}, {"Saldo awal", num(opening)}, {"Pemasukan bruto", num(gross)}, {"Bagian Huria", num(local)}, {"Alokasi Pusat (bukan pembayaran)", num(central)}, {"Pengeluaran", num(expense)}, {"Saldo akhir", num(opening + local - expense)}}}
	return []Sheet{cash, detail, summary, status, mutasi}
}

// ExportPeriod accepts a calendar month or a year. Future and pre-start periods are excluded.
func ExportPeriod(f Finance, period string, now time.Time) ([]Sheet, error) {
	if len(Weeks(period)) > 0 {
		if period < f.Start[:7] || period > Day(now)[:7] {
			return nil, fmt.Errorf("Periode di luar cakupan")
		}
		return exportSheetsAt(f, period, now), nil
	}
	if len(period) != 4 {
		return nil, fmt.Errorf("Periode harus YYYY atau YYYY-MM")
	}
	if _, e := time.Parse("2006", period); e != nil {
		return nil, fmt.Errorf("Tahun tidak valid")
	}
	var result []Sheet
	for m := 1; m <= 12; m++ {
		month := fmt.Sprintf("%s-%02d", period, m)
		if month < f.Start[:7] || month > Day(now)[:7] {
			continue
		}
		for _, sh := range exportSheetsAt(f, month, now) {
			sh.Name = month + " " + sh.Name
			result = append(result, sh)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("Tahun di luar cakupan")
	}
	return result, nil
}
func csvSafe(s string) string {
	if strings.TrimSpace(s) == "" {
		return s
	}
	if _, e := strconv.ParseInt(s, 10, 64); e == nil {
		return s
	}
	if strings.ContainsAny(string(strings.TrimSpace(s)[0]), "=+-@") {
		return "'" + s
	}
	return s
}
func CSVFile(sheets []Sheet) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&b)
	header := []string{"bagian", "periode", "jenis", "kategori", "kelompok", "uraian", "nominal", "huria", "pusat", "target_anggaran", "realisasi", "persentase", "sisa", "diisi", "pertama_disimpan", "status", "tenggat"}
	if e := w.Write(header); e != nil {
		return nil, e
	}
	for _, s := range sheets {
		for _, r := range s.Rows[1:] {
			out := make([]string, len(header))
			name := s.Name
			if len(name) > 8 && name[7] == ' ' && len(Weeks(name[:7])) > 0 {
				out[1] = name[:7]
				name = name[8:]
			}
			out[0] = name
			switch name {
			case "Ringkasan":
				out[5] = r[0]
				out[6] = r[1]
			case "Laporan Mingguan":
				out[1] = r[0]
				out[2] = r[1]
				out[3] = r[2]
				out[4] = r[3]
				out[6] = r[4]
				out[7] = r[5]
				out[8] = r[6]
				out[13] = r[7]
				out[14] = r[8]
				out[15] = r[9]
			case "Anggaran Target":
				out[2] = r[0]
				out[3] = r[1]
				out[9] = r[2]
				out[10] = r[3]
				out[11] = r[4]
				out[12] = r[5]
			case "Mutasi Kas":
				out[1] = r[0]
				out[2] = r[1]
				out[6] = r[2]
				out[5] = "Saldo: " + r[3]
			case "Status":
				out[1] = r[0]
				out[2] = r[3]
				out[5] = "Awal minggu " + r[1]
				out[15] = r[4]
				out[16] = r[2]
			}
			for i, v := range out {
				out[i] = csvSafe(v)
			}
			if e := w.Write(out); e != nil {
				return nil, e
			}
		}
	}
	w.Flush()
	return b.Bytes(), w.Error()
}
func xmlEsc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}
func XLSXFile(sheets []Sheet) ([]byte, error) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	put := func(path, s string) error {
		w, e := z.Create(path)
		if e != nil {
			return e
		}
		_, e = w.Write([]byte(s))
		return e
	}
	head := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	ct := head + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`
	wb := head + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`
	rel := head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	for i, s := range sheets {
		n := i + 1
		ct += fmt.Sprintf(`<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, n)
		wb += fmt.Sprintf(`<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlEsc(s.Name), n, n)
		rel += fmt.Sprintf(`<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, n, n)
		var x strings.Builder
		x.WriteString(head + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
		for j, r := range s.Rows {
			x.WriteString(fmt.Sprintf(`<row r="%d">`, j+1))
			for _, v := range r {
				if _, e := strconv.ParseFloat(v, 64); e == nil && !strings.ContainsAny(v, "eE+NnIi") {
					x.WriteString(`<c><v>` + v + `</v></c>`)
				} else {
					x.WriteString(`<c t="inlineStr"><is><t xml:space="preserve">` + xmlEsc(v) + `</t></is></c>`)
				}
			}
			x.WriteString(`</row>`)
		}
		x.WriteString(`</sheetData></worksheet>`)
		if e := put(fmt.Sprintf("xl/worksheets/sheet%d.xml", n), x.String()); e != nil {
			return nil, e
		}
	}
	for path, content := range map[string]string{"[Content_Types].xml": ct + `</Types>`, "_rels/.rels": head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`, "xl/workbook.xml": wb + `</sheets></workbook>`, "xl/_rels/workbook.xml.rels": rel + `</Relationships>`} {
		if e := put(path, content); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
