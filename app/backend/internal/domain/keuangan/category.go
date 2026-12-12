package keuangan

import (
	"errors"
	"strings"
	"unicode"
)

func ValidKind(k string) bool { return k == Income || k == Expense }

// Rules are ordered by specificity. They are a proposed standardization, not
// an official HKBP accounting taxonomy. Seed copies the same rule version for audit.
type ClassificationRule struct {
	Kind     string   `json:"kind" bson:"kind"`
	Group    string   `json:"group" bson:"group"`
	Keywords []string `json:"keywords" bson:"keywords"`
}

func ClassificationRules() []ClassificationRule {
	return []ClassificationRule{
		{Income, "Hamuliateon", []string{"hamuliateon", "hamauliateon"}},
		{Income, "Persembahan tahunan", []string{"pelean taon", "iuran tahunan", "persembahan tahunan"}},
		{Income, "Persembahan kegiatan", []string{"phd", "partangiangan", "partangian", "natal", "paskah", "kasual"}},
		{Income, "Sumbangan dan kegiatan dana", []string{"sumbangan", "gotilon", "lelang"}},
		{Income, "Persembahan ibadah", []string{"pelean 1a", "pelean 1b", "pelean i a", "pelean i b", "pelean ii", "pelean 2", "pelean sm", "sekolah minggu", "kolekte minggu", "persembahan minggu"}},
		{Expense, "F. Dewan Diakonia", []string{"diakonia", "sosial", "pendidikan"}},
		{Expense, "E. Dewan Marturia", []string{"marturia"}},
		{Expense, "D. Dewan Koinonia", []string{"koinonia", "kegiatan ina", "kegiatan ama", "kegiatan rena", "kegiatan re-na", "kegiatan lansia"}},
		{Expense, "B. Biaya kegiatan Huria", []string{"natal", "paskah", "partangiangan", "partangian", "bona taon"}},
		{Expense, "C. Biaya tambahan", []string{"inventaris", "pemeliharaan", "administrasi"}},
		{Expense, "A. Biaya rutin", []string{"listrik", "pln", "pdam", "atk", "fotocopy", "fotokopi", "minum parhalado", "kebersihan"}},
	}
}
func Classify(name, kind string) string {
	n := strings.ToLower(strings.Join(strings.Fields(name), " "))
	for _, rule := range ClassificationRules() {
		if rule.Kind != kind {
			continue
		}
		for _, keyword := range rule.Keywords {
			if strings.Contains(n, keyword) {
				return rule.Group
			}
		}
	}
	return "Belum terkelompok"
}
func (f *Finance) IsClosed(m string) bool {
	for _, x := range f.Closed {
		if x == m {
			return true
		}
	}
	return false
}
func (c Category) Active(w string) bool {
	if c.From <= w && (c.Until == "" || w < c.Until) {
		return true
	}
	for _, p := range c.PastPeriods {
		if p.Contains(w) {
			return true
		}
	}
	return false
}
func (f *Finance) Category(id string) (Category, bool) {
	for _, c := range f.Categories {
		if c.ID == id {
			return c, true
		}
	}
	return Category{}, false
}
func (f *Finance) AddCategory(id, name, kind, from string) error {
	if f.IsFinal() {
		return f.AddHierarchicalCategory(id, name, kind, "", from)
	}
	name = strings.TrimSpace(name)
	if !ValidKind(kind) || id == "" || !ValidCategoryName(name) {
		return errors.New("Nama/jenis kategori tidak valid")
	}
	if _, e := WeekOf(from); e != nil || from < f.Start || f.IsClosed(from[:7]) {
		return errors.New("Periode kategori tidak valid atau sudah ditutup")
	}
	if kind == Income && NonOperational(name) {
		return errors.New("Kategori penerimaan non-operasional perlu kebijakan sentralisasi terpisah; belum didukung MVP")
	}
	for _, c := range f.Categories {
		if c.ID == id {
			return errors.New("ID kategori sudah digunakan")
		}
		if c.Kind == kind && strings.EqualFold(strings.Join(strings.Fields(c.Name), " "), strings.Join(strings.Fields(name), " ")) {
			return errors.New("Kategori sudah terdaftar")
		}
	}
	if len(f.Categories) >= 300 {
		return errors.New("Batas 300 kategori per Huria untuk MVP")
	}
	f.Categories = append(f.Categories, Category{ID: id, Name: name, Kind: kind, Group: Classify(name, kind), From: from})
	return nil
}
func NonOperational(name string) bool {
	n := strings.ToLower(name)
	for _, x := range []string{"transitori", "transfer antar", "pengembalian biaya", "dana titipan"} {
		if strings.Contains(n, x) {
			return true
		}
	}
	return false
}

func ValidCategoryName(name string) bool {
	if strings.TrimSpace(name) == "" || len([]rune(name)) > 100 {
		return false
	}
	for _, r := range name {
		if unicode.IsControl(r) || r == 0xfffe || r == 0xffff {
			return false
		}
	}
	return true
}
