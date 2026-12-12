package keuanganstore

import (
	"HKBP/internal/domain/keuangan"
	"errors"
)

const Heads = "keuangan_huria"
const Categories = "kategori_keuangan"
const Reports = "laporan_mingguan"
const Plans = "rencana_bulanan"
const Closures = "penutupan_bulanan"
const Opening = "saldo_awal"
const Audit = "riwayat_perubahan"
const Schema = "huria-revisi-terpisah"

var ErrConflict = errors.New("Data sudah berubah; muat ulang sebelum menyimpan")

type Head struct {
	SchemaVersion string                       `bson:"schemaVersion,omitempty"`
	Ruleset       string                       `bson:"ruleset,omitempty"`
	ID            string                       `bson:"_id"`
	Version       int64                        `bson:"version"`
	Start         string                       `bson:"start"`
	OpeningRef    string                       `bson:"openingRef"`
	Refs          map[string]map[string]string `bson:"refs"`
	LastAudit     string                       `bson:"lastAudit,omitempty"`
}
type Revision[T any] struct {
	ID      string `bson:"_id"`
	HuriaID string `bson:"huriaId"`
	Key     string `bson:"key"`
	Value   T      `bson:"value"`
}
type AuditRecord struct {
	ID       string         `bson:"_id"`
	HuriaID  string         `bson:"huriaId"`
	Previous string         `bson:"previous,omitempty"`
	Version  int64          `bson:"version"`
	Change   keuangan.Audit `bson:"change"`
	Before   Head           `bson:"before"`
}
