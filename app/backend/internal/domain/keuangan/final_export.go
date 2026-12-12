package keuangan

// Final exports reuse DatasetFinal. No legacy target/45% labels, synthetic
// rows, financial recalculation, or additional subtotal rows in the data table.
import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

type finalExportCell struct {
	text   string
	number bool
}

func exportText(s string) finalExportCell { return finalExportCell{text: s} }
func exportNumber(n int64) finalExportCell {
	return finalExportCell{text: strconv.FormatInt(n, 10), number: true}
}
func exportCount(n int) finalExportCell { return exportNumber(int64(n)) }
func exportMoney(n *int64) finalExportCell {
	if n == nil {
		return finalExportCell{}
	}
	return exportNumber(*n)
}
func exportBool(b bool) finalExportCell {
	if b {
		return exportText("YA")
	}
	return exportText("TIDAK")
}
func exportTextRow(ss ...string) []finalExportCell {
	row := make([]finalExportCell, len(ss))
	for i, s := range ss {
		row[i] = exportText(s)
	}
	return row
}

type finalExportSheet struct {
	name    string
	headers []string
	widths  []int
	rows    func(func([]finalExportCell) error) error
	count   int
}

// All rows in Data Tabel/CSV are disjoint category-period points, including
// null points (empty nominal). Observations and Periode are separate grains.
func finalTableSheet(id string, version int64, d FinalDataset) finalExportSheet {
	headers := []string{"huria_id", "versi", "tanggal_awal", "tanggal_akhir", "mode", "jenis", "dasar_nominal", "periode", "id_kategori", "nama_kategori", "kelompok", "id_induk", "fasilitas", "nominal_rp", "sel_diharapkan", "sel_tercatat", "lengkap", "minggu_dijadwalkan", "minggu_selesai", "minggu_dilaporkan"}
	return finalExportSheet{name: "Data Tabel", headers: headers, widths: []int{16, 12, 16, 16, 12, 18, 16, 16, 20, 34, 27, 20, 12, 22, 18, 18, 12, 22, 20, 22}, count: len(d.Series) * len(d.Periods), rows: func(emit func([]finalExportCell) error) error {
		coverage := map[string]FinalCoverage{}
		for _, p := range d.Periods {
			coverage[p.Period] = p.Coverage
		}
		for _, s := range d.Series {
			for _, p := range s.Points {
				cv, ok := coverage[p.Period]
				if !ok {
					return fmt.Errorf("Periode ekspor tidak konsisten")
				}
				r := []finalExportCell{exportText(id), exportNumber(version), exportText(d.Request.From), exportText(d.Request.To), exportText(d.Request.Mode), exportText(d.Request.Kind), exportText(d.Request.Basis), exportText(p.Period), exportText(s.Category.ID), exportText(s.Category.Name), exportText(s.Category.Group), exportText(s.Category.ParentID), exportBool(s.Category.Facility), exportMoney(p.Value), exportCount(p.ExpectedCells), exportCount(p.ObservedCells), exportBool(p.Complete), exportCount(cv.Scheduled), exportCount(cv.Expected), exportCount(cv.Reported)}
				if e := emit(r); e != nil {
					return e
				}
			}
		}
		return nil
	}}
}
func finalExportSheets(id string, version int64, today string, d FinalDataset) []finalExportSheet {
	selection := "Kategori dipilih"
	if d.Request.CategoryIDs == nil {
		selection = "Semua induk relevan"
	} else if len(d.Request.CategoryIDs) == 0 {
		selection = "Tidak ada kategori dipilih"
	}
	summary := [][]finalExportCell{
		{exportText("Huria ID"), exportText(id)},
		{exportText("Versi aggregate"), exportNumber(version)},
		{exportText("Tanggal baca WIB"), exportText(today)},
		{exportText("Tanggal awal (inklusif)"), exportText(d.Request.From)},
		{exportText("Tanggal akhir (inklusif)"), exportText(d.Request.To)},
		{exportText("Mode"), exportText(d.Request.Mode)},
		{exportText("Jenis"), exportText(d.Request.Kind)},
		{exportText("Dasar nominal"), exportText(d.Request.Basis)},
		{exportText("Pilihan kategori"), exportText(selection)},
		{exportText("Jumlah kelompok terpilih"), exportCount(len(d.SelectedIDs))},
		{exportText("Total nominal (Rp)"), exportMoney(d.Total.Value)},
		{exportText("Sel kategori-minggu diharapkan"), exportCount(d.Total.ExpectedCells)},
		{exportText("Sel kategori-minggu tercatat"), exportCount(d.Total.ObservedCells)},
		{exportText("Cakupan sel lengkap"), exportBool(d.Total.Complete)},
		{exportText("Makna kosong"), exportText("Belum ada observasi atau tidak ada pilihan; berbeda dari angka 0.")},
		{exportText("Grain"), exportText("Data Tabel = kelompok-periode; Periode = total periode; Observasi = baris kategori-minggu.")},
		{exportText("Rekonsiliasi"), exportText("Jumlahkan hanya satu grain; jangan menjumlahkan nominal antar-sheet.")},
		{exportText("Presisi"), exportText("Integer lebih dari 15 digit disimpan sebagai teks agar angka tidak dibulatkan Excel.")},
		{exportText("Konteks"), exportText("Pencatatan keuangan, bukan bukti transfer; kelengkapan mengikuti data aktif.")},
	}
	sum := finalExportSheet{name: "Ringkasan", headers: []string{"Keterangan", "Nilai"}, widths: []int{36, 95}, count: len(summary), rows: func(emit func([]finalExportCell) error) error {
		for _, r := range summary {
			if e := emit(r); e != nil {
				return e
			}
		}
		return nil
	}}
	periods := finalExportSheet{name: "Periode", headers: []string{"periode", "nominal_rp", "sel_diharapkan", "sel_tercatat", "lengkap", "minggu_dijadwalkan", "minggu_selesai", "minggu_dilaporkan"}, widths: []int{16, 22, 18, 18, 12, 22, 20, 22}, count: len(d.Periods), rows: func(emit func([]finalExportCell) error) error {
		for _, p := range d.Periods {
			if e := emit([]finalExportCell{exportText(p.Period), exportMoney(p.Selected.Value), exportCount(p.Selected.ExpectedCells), exportCount(p.Selected.ObservedCells), exportBool(p.Selected.Complete), exportCount(p.Coverage.Scheduled), exportCount(p.Coverage.Expected), exportCount(p.Coverage.Reported)}); e != nil {
				return e
			}
		}
		return nil
	}}
	observations := finalExportSheet{name: "Observasi", headers: []string{"minggu", "periode", "id_kelompok_terpilih", "id_kategori", "nama_historis", "id_induk", "nama_induk_historis", "kelompok_historis", "fasilitas", "diisi", "nominal_rp"}, widths: []int{16, 16, 25, 22, 35, 22, 35, 30, 12, 12, 22}, count: len(d.Observations), rows: func(emit func([]finalExportCell) error) error {
		for _, r := range d.Observations {
			if e := emit([]finalExportCell{exportText(r.Week), exportText(r.Period), exportText(r.SeriesID), exportText(r.CategoryID), exportText(r.Name), exportText(r.ParentID), exportText(r.ParentName), exportText(r.Group), exportBool(r.Facility), exportBool(r.Checked), exportNumber(r.Value)}); e != nil {
				return e
			}
		}
		return nil
	}}
	return []finalExportSheet{sum, periods, finalTableSheet(id, version, d), observations}
}

// CSV has no cell types. Protect user-controlled text against spreadsheet
// formula interpretation, including whitespace/control/BOM-prefixed input.
// Actual integer amounts are emitted unchanged, not passed through this rule.
func finalCSVText(s string) string {
	if s == "" {
		return s
	}
	trim := strings.TrimLeftFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || r == '\ufeff' || unicode.In(r, unicode.Cf)
	})
	firstRisk := false
	for _, r := range trim {
		firstRisk = strings.ContainsRune("=+-@\uff1d\uff0b\uff0d\uff20", r)
		break
	}
	if trim != s || firstRisk {
		// Prefix any leading control/space as well, rather than guessing how
		// a particular spreadsheet import strips invisible characters.
		return "'" + s
	}
	return s
}

func FinalDatasetCSV(id string, version int64, d FinalDataset) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&b)
	w.UseCRLF = true
	sh := finalTableSheet(id, version, d)
	if e := w.Write(sh.headers); e != nil {
		return nil, e
	}
	if e := sh.rows(func(row []finalExportCell) error {
		values := make([]string, len(row))
		for i, c := range row {
			if c.number {
				values[i] = c.text
			} else {
				values[i] = finalCSVText(c.text)
			}
		}
		return w.Write(values)
	}); e != nil {
		return nil, e
	}
	w.Flush()
	if e := w.Error(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}

// Excel preserves only 15 significant decimal digits in numeric cells. Keep
// larger exact integers as explicit text. Text never becomes a formula, even
// if a category name starts with =, +, -, or @. No macros or external links.
func finalXLSXText(s string) string {
	// OOXML interprets _xHHHH_ escape sequences. Escape the literal underscore
	// in such sequences so labels containing those strings remain unchanged.
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '_' && i+6 < len(s) && s[i+1] == 'x' && s[i+6] == '_' {
			if _, e := strconv.ParseUint(s[i+2:i+6], 16, 16); e == nil {
				out.WriteString("_x005F_")
				continue
			}
		}
		out.WriteByte(s[i])
	}
	return out.String()
}
func finalXMLText(w io.Writer, s string) error { return xml.EscapeText(w, []byte(finalXLSXText(s))) }
func finalExcelColumn(i int) string {
	s := ""
	for i > 0 {
		i--
		s = string(rune('A'+i%26)) + s
		i /= 26
	}
	return s
}

const finalXMLHead = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`

func writeFinalXLSXSheet(w io.Writer, sh finalExportSheet) error {
	if _, e := io.WriteString(w, finalXMLHead+`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols>`); e != nil {
		return e
	}
	for i, width := range sh.widths {
		if _, e := fmt.Fprintf(w, `<col min="%d" max="%d" width="%d" customWidth="1"/>`, i+1, i+1, width); e != nil {
			return e
		}
	}
	if _, e := io.WriteString(w, `</cols><sheetData>`); e != nil {
		return e
	}
	rowNo := 0
	emit := func(row []finalExportCell) error {
		rowNo++
		if len(row) != len(sh.headers) {
			return fmt.Errorf("Kolom ekspor tidak konsisten")
		}
		if _, e := fmt.Fprintf(w, `<row r="%d">`, rowNo); e != nil {
			return e
		}
		for i, c := range row {
			ref := finalExcelColumn(i+1) + strconv.Itoa(rowNo)
			if c.text == "" {
				if _, e := fmt.Fprintf(w, `<c r="%s"/>`, ref); e != nil {
					return e
				}
				continue
			}
			if c.number && len(strings.TrimPrefix(c.text, "-")) <= 15 {
				if _, e := fmt.Fprintf(w, `<c r="%s" t="n"><v>%s</v></c>`, ref, c.text); e != nil {
					return e
				}
				continue
			}
			style := ""
			if rowNo == 1 {
				style = ` s="1"`
			}
			if _, e := fmt.Fprintf(w, `<c r="%s"%s t="inlineStr"><is><t xml:space="preserve">`, ref, style); e != nil {
				return e
			}
			if e := finalXMLText(w, c.text); e != nil {
				return e
			}
			if _, e := io.WriteString(w, `</t></is></c>`); e != nil {
				return e
			}
		}
		_, e := io.WriteString(w, `</row>`)
		return e
	}
	if e := emit(exportTextRow(sh.headers...)); e != nil {
		return e
	}
	if e := sh.rows(emit); e != nil {
		return e
	}
	if rowNo != sh.count+1 {
		return fmt.Errorf("Jumlah baris ekspor tidak konsisten")
	}
	if _, e := io.WriteString(w, `</sheetData>`); e != nil {
		return e
	}
	if sh.name != "Ringkasan" && rowNo > 1 {
		if _, e := fmt.Fprintf(w, `<autoFilter ref="A1:%s%d"/>`, finalExcelColumn(len(sh.headers)), rowNo); e != nil {
			return e
		}
	}
	_, e := io.WriteString(w, `</worksheet>`)
	return e
}

const finalExcelStyles = `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/><color rgb="FF000000"/></font><font><b/><sz val="11"/><name val="Calibri"/><color rgb="FF000000"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`

func FinalDatasetXLSX(id string, version int64, today string, d FinalDataset) ([]byte, error) {
	return writeFinalWorkbook(finalExportSheets(id, version, today, d))
}

func writeFinalWorkbook(sheets []finalExportSheet) ([]byte, error) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	put := func(path, s string) error {
		w, e := z.Create(path)
		if e != nil {
			return e
		}
		_, e = io.WriteString(w, s)
		return e
	}
	ct := finalXMLHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`
	wb := finalXMLHead + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><bookViews><workbookView/></bookViews><sheets>`
	rel := finalXMLHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	for i, sh := range sheets {
		n := i + 1
		ct += fmt.Sprintf(`<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, n)
		wb += fmt.Sprintf(`<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, sh.name, n, n)
		rel += fmt.Sprintf(`<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, n, n)
		w, e := z.Create(fmt.Sprintf("xl/worksheets/sheet%d.xml", n))
		if e != nil {
			return nil, e
		}
		if e = writeFinalXLSXSheet(w, sh); e != nil {
			return nil, e
		}
	}
	rel += `<Relationship Id="rIdStyles" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`
	for _, part := range []struct{ path, s string }{
		{"[Content_Types].xml", ct + `</Types>`},
		{"_rels/.rels", finalXMLHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", wb + `</sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", rel + `</Relationships>`},
		{"xl/styles.xml", finalXMLHead + finalExcelStyles},
	} {
		if e := put(part.path, part.s); e != nil {
			return nil, e
		}
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
