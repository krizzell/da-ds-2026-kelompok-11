package keuangan

import (
	"time"
)

const Income = "PEMASUKAN"
const Expense = "PENGELUARAN"
const MaxMoney int64 = 1_000_000_000_000

var WIB = time.FixedZone("WIB", 7*3600)

type Category struct {
	ID    string `json:"id" bson:"id"`
	Name  string `json:"name" bson:"name"`
	Kind  string `json:"kind" bson:"kind"`
	Group string `json:"group" bson:"group"`
	From  string `json:"from" bson:"from"`
	Until string `json:"until,omitempty" bson:"until,omitempty"`
}
type Row struct {
	CategoryID string `json:"categoryId" bson:"categoryId"`
	Name       string `json:"name" bson:"name"`
	Group      string `json:"group" bson:"group"`
	Amount     int64  `json:"amount" bson:"amount"`
	Checked    bool   `json:"checked" bson:"checked"`
	Local      int64  `json:"local" bson:"local"`
	Central    int64  `json:"central" bson:"central"`
}
type Report struct {
	Week       string `json:"week" bson:"week"`
	Kind       string `json:"kind" bson:"kind"`
	Rows       []Row  `json:"rows" bson:"rows"`
	FirstSaved string `json:"firstSaved" bson:"firstSaved"`
	Updated    string `json:"updated" bson:"updated"`
}
type Plan struct {
	Month   string `json:"month" bson:"month"`
	Kind    string `json:"kind" bson:"kind"`
	Rows    []Row  `json:"rows" bson:"rows"`
	Updated string `json:"updated" bson:"updated"`
}
type Audit struct {
	At     string `json:"at" bson:"at"`
	Actor  string `json:"actor" bson:"actor"`
	Action string `json:"action" bson:"action"`
	Before string `json:"before" bson:"before"`
	Reason string `json:"reason,omitempty" bson:"reason,omitempty"`
}
type Finance struct {
	ID         string     `json:"id" bson:"_id"`
	Version    int64      `json:"version" bson:"version"`
	Opening    int64      `json:"opening" bson:"opening"`
	Start      string     `json:"start" bson:"start"`
	Categories []Category `json:"categories" bson:"categories"`
	Reports    []Report   `json:"reports" bson:"reports"`
	Plans      []Plan     `json:"plans" bson:"plans"`
	Closed     []string   `json:"closed" bson:"closed"`
	Audit      []Audit    `json:"-" bson:"audit"`
}
type Week struct {
	ID       string `json:"id"`
	Start    string `json:"start"`
	Month    string `json:"month"`
	Number   int    `json:"number"`
	Deadline string `json:"deadline"`
}
type Balance struct {
	Cash      int64 `json:"cash"`
	Reserved  int64 `json:"reserved"`
	Available int64 `json:"available"`
}
type Input struct {
	ID      string `json:"id"`
	Amount  int64  `json:"amount"`
	Checked bool   `json:"checked"`
}
