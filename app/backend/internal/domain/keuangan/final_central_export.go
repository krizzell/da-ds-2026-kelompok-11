package keuangan

import (
	"bytes"
	"encoding/csv"
	"fmt"
)

func centralExportTable(d CentralDataset) finalExportSheet {
	owners := map[string]CentralOwner{}
	cats := map[string]CentralCategory{}
	for _, o := range d.Owners {
		owners[o.ID] = o
	}
	for _, c := range d.Categories {
		cats[c.Key] = c
	}
	return finalExportSheet{name: "Data Tabel", headers: []string{"distrik_id", "distrik", "ressort_id", "ressort", "huria_id", "huria", "versi", "periode", "status_data", "kategori_key", "kategori", "nominal_pusat_rp", "sel_diharapkan", "sel_tercatat", "lengkap", "minggu_diharapkan", "minggu_dilaporkan", "minggu_diterima"}, widths: []int{18, 30, 18, 30, 18, 34, 12, 16, 16, 32, 36, 24, 18, 18, 12, 20, 20, 20}, count: len(d.Rows), rows: func(emit func([]finalExportCell) error) error {
		for _, r := range d.Rows {
			o, ok := owners[r.HuriaID]
			c, ck := cats[r.CategoryKey]
			if !ok || !ck {
				return fmt.Errorf("Metadata ekspor Pusat tidak cocok")
			}
			if e := emit([]finalExportCell{exportText(o.DistrictID), exportText(o.DistrictName), exportText(o.ResortID), exportText(o.ResortName), exportText(o.ID), exportText(o.Name), exportNumber(o.Version), exportText(r.Period), exportText(d.Request.Status), exportText(c.Key), exportText(c.Name), exportMoney(r.Value), exportCount(r.ExpectedCells), exportCount(r.ObservedCells), exportBool(r.Complete), exportCount(r.Coverage.Expected), exportCount(r.Coverage.Reported), exportCount(r.Coverage.Accepted)}); e != nil {
				return e
			}
		}
		return nil
	}}
}
func CentralDatasetCSV(d CentralDataset) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("\xef\xbb\xbf")
	w := csv.NewWriter(&b)
	w.UseCRLF = true
	sh := centralExportTable(d)
	if e := w.Write(sh.headers); e != nil {
		return nil, e
	}
	if e := sh.rows(func(row []finalExportCell) error {
		v := make([]string, len(row))
		for i, c := range row {
			if c.number {
				v[i] = c.text
			} else {
				v[i] = finalCSVText(c.text)
			}
		}
		return w.Write(v)
	}); e != nil {
		return nil, e
	}
	w.Flush()
	return b.Bytes(), w.Error()
}
func CentralDatasetXLSX(d CentralDataset) ([]byte, error) {
	sum := [][]finalExportCell{exportTextRow("Status data", d.Request.Status), exportTextRow("Dari", d.Request.From), exportTextRow("Sampai", d.Request.To), exportTextRow("Mode", d.Request.Mode), exportTextRow("Token snapshot", d.SnapshotToken), {exportText("Huria terpilih"), exportCount(len(d.Owners))}, {exportText("Total bagian Pusat"), exportMoney(d.Total.Value)}, {exportText("Sel diharapkan"), exportCount(d.Total.ExpectedCells)}, {exportText("Sel tercatat"), exportCount(d.Total.ObservedCells)}, exportTextRow("Catatan", "Penerimaan administratif, bukan bukti pembayaran; worksheet berbeda grain tidak dijumlahkan kembali.")}
	summary := finalExportSheet{name: "Ringkasan", headers: []string{"keterangan", "nilai"}, widths: []int{30, 90}, count: len(sum), rows: func(emit func([]finalExportCell) error) error {
		for _, r := range sum {
			if e := emit(r); e != nil {
				return e
			}
		}
		return nil
	}}
	period := finalExportSheet{name: "Periode", headers: []string{"periode", "nominal_pusat_rp", "minggu_diharapkan", "minggu_dilaporkan", "minggu_diterima", "sel_diharapkan", "sel_tercatat"}, widths: []int{16, 22, 22, 22, 22, 22, 22}, count: len(d.Periods), rows: func(emit func([]finalExportCell) error) error {
		for _, p := range d.Periods {
			if e := emit([]finalExportCell{exportText(p.Period), exportMoney(p.Value), exportCount(p.Coverage.Expected), exportCount(p.Coverage.Reported), exportCount(p.Coverage.Accepted), exportCount(p.ExpectedCells), exportCount(p.ObservedCells)}); e != nil {
				return e
			}
		}
		return nil
	}}
	obs := finalExportSheet{name: "Observasi", headers: []string{"huria_id", "minggu", "periode", "kategori_key", "kategori_id", "nama_historis", "induk_id", "nama_induk_historis", "kelompok_historis", "nominal_pusat_rp"}, widths: []int{18, 16, 16, 32, 24, 34, 24, 34, 34, 24}, count: len(d.Observations), rows: func(emit func([]finalExportCell) error) error {
		for _, o := range d.Observations {
			if e := emit([]finalExportCell{exportText(o.HuriaID), exportText(o.Week), exportText(o.Period), exportText(o.CategoryKey), exportText(o.CategoryID), exportText(o.Name), exportText(o.ParentID), exportText(o.ParentName), exportText(o.Group), exportNumber(o.Value)}); e != nil {
				return e
			}
		}
		return nil
	}}
	return writeFinalWorkbook([]finalExportSheet{summary, period, centralExportTable(d), obs})
}
