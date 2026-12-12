package seeder

// PG-003 initial organization contract. No network, credentials, or fabricated
// transactions enter this plan. Directory IDs come from the existing local master.
import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"

	"HKBP/internal/domain/keuangan"
)

const FinalStart = "2023-01-01"
const FinalSeedID = "hkbp-keuangan-final"
const FinalSeedContract = "PG-003-INITIAL-1"
const FinalVerifiedMasterSHA = "edaf7c123c8d774aaa541ef77dd361e19192279a50261e2261a633a1729c4f13"
const SeedInitializing = "INITIALIZING"
const SeedReady = "READY"
const BaligeID = "H-1657"
const SimaremareID = "H-520"

// Master nodes retain legacy field names. Managed is membership in the active
// application, not a claim about official church registration.
type FinalNode struct {
	ID        string `json:"id" bson:"_id"`
	Name      string `json:"name" bson:"name"`
	Parent    string `json:"parent,omitempty" bson:"parent,omitempty"`
	SourceNo  string `json:"sourceNo,omitempty" bson:"sourceNo,omitempty"`
	SourceRow string `json:"sourceRow,omitempty" bson:"sourceRow,omitempty"`
	Note      string `json:"note,omitempty" bson:"note,omitempty"`
	Duplicate bool   `json:"duplicate,omitempty" bson:"duplicate,omitempty"`
	Managed   bool   `json:"managed,omitempty" bson:"managed"`
}
type finalMaster struct {
	Source    string      `json:"source"`
	Districts []FinalNode `json:"districts"`
	Resorts   []FinalNode `json:"resorts"`
	Huria     []FinalNode `json:"huria"`
}
type FinalAccount struct {
	Email        string `json:"email" bson:"_id"`
	Name         string `json:"nama" bson:"name"`
	Role         string `json:"role" bson:"role"`
	HuriaID      string `json:"idHuria" bson:"huriaId"`
	HuriaName    string `json:"namaHuria" bson:"huriaName"`
	ResortName   string `json:"namaResort" bson:"resortName"`
	DistrictName string `json:"namaDistrik" bson:"districtName"`
}
type FinalOpenings struct {
	Balige     int64 `bson:"balige" json:"balige"`
	Simaremare int64 `bson:"simaremare" json:"simaremare"`
}
type FinalSeedPlan struct {
	Source, MasterSHA         string
	Openings                  FinalOpenings
	Center                    FinalNode
	Districts, Resorts, Huria []FinalNode
	Accounts                  []FinalAccount
	Finances                  []keuangan.Finance
}

func cleanText(s string, max int) bool {
	if strings.TrimSpace(s) == "" || strings.TrimSpace(s) != s || len([]rune(s)) > max {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func BuildFinalSeedPlan(raw []byte, openings FinalOpenings) (FinalSeedPlan, error) {
	var p FinalSeedPlan
	if len(raw) == 0 || len(raw) > 16*1024*1024 {
		return p, errors.New("Ukuran master tidak valid")
	}
	var m finalMaster
	d := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf})))
	d.DisallowUnknownFields()
	if e := d.Decode(&m); e != nil {
		return p, fmt.Errorf("Format master: %w", e)
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return p, errors.New("Master mengandung data tambahan")
	}
	if !cleanText(m.Source, 500) || len(m.Districts) != 34 || len(m.Resorts) != 858 || len(m.Huria) != 3869 {
		return p, errors.New("Master harus berisi sumber dan 34/858/3869 record yang diverifikasi")
	}
	index := map[string]FinalNode{}
	kind := map[string]string{"P-HKBP": "pusat"}
	nos, rows := map[string]bool{}, map[string]bool{}
	for _, group := range []struct {
		k, parent string
		nodes     []FinalNode
	}{{"distrik", "pusat", m.Districts}, {"resort", "distrik", m.Resorts}, {"huria", "resort", m.Huria}} {
		for _, n := range group.nodes {
			if !cleanText(n.ID, 64) || !cleanText(strings.TrimSpace(n.Name), 250) || kind[n.ID] != "" || kind[n.Parent] != group.parent || n.Managed {
				return p, fmt.Errorf("ID, parent, nama atau status master tidak valid: %s", n.ID)
			}
			if group.k == "huria" {
				if !cleanText(n.SourceNo, 32) || !cleanText(n.SourceRow, 32) || nos[n.SourceNo] || rows[n.SourceRow] {
					return p, fmt.Errorf("Identitas baris sumber tidak unik: %s", n.ID)
				}
				nos[n.SourceNo], rows[n.SourceRow] = true, true
			}
			kind[n.ID] = group.k
			index[n.ID] = n
		}
	}
	for _, x := range []struct {
		id, name, resort, resortName, district, districtName string
		opening                                              int64
		email                                                string
	}{
		{BaligeID, "Huria HKBP Balige", "D-11-R001", "Resort HKBP Balige", "D-11", "Distrik XI Toba Hasundutan", openings.Balige, "balige@hkbp.test"},
		{SimaremareID, "Huria HKBP Simaremare Jae", "D-04-R003", "Resort HKBP Laguboti", "D-04", "Distrik IV Toba", openings.Simaremare, "simaremarejae@hkbp.test"},
	} {
		h, r, di := index[x.id], index[x.resort], index[x.district]
		if h.Name != x.name || h.Parent != x.resort || h.Duplicate || r.Name != x.resortName || r.Parent != x.district || di.Name != x.districtName {
			return p, fmt.Errorf("Jalur akun awal tidak cocok: %s", x.id)
		}
		f, e := keuangan.NewFinalFinance(x.id, FinalStart, x.opening)
		if e != nil {
			return p, e
		}
		p.Finances = append(p.Finances, f)
		p.Accounts = append(p.Accounts, FinalAccount{Email: x.email, Name: "Bendahara " + strings.TrimPrefix(h.Name, "Huria "), Role: "HURIA", HuriaID: h.ID, HuriaName: h.Name, ResortName: r.Name, DistrictName: di.Name})
	}
	p.Accounts = append(p.Accounts, FinalAccount{Email: "pusat@hkbp.test", Name: "Pusat HKBP", Role: "PUSAT_HKBP"})
	// Canonicalize before hashing so JSON whitespace/order/BOM doesn't change the source fingerprint.
	for _, ls := range [][]FinalNode{m.Districts, m.Resorts, m.Huria} {
		sort.Slice(ls, func(i, j int) bool { return ls[i].ID < ls[j].ID })
	}
	canonical, e := json.Marshal(m)
	if e != nil {
		return p, e
	}
	sum := sha256.Sum256(canonical)
	p.MasterSHA = hex.EncodeToString(sum[:])
	p.Source = m.Source
	p.Openings = openings
	p.Center = FinalNode{ID: "P-HKBP", Name: "Pusat HKBP", Managed: true}
	managed := map[string]bool{BaligeID: true, SimaremareID: true, "D-11-R001": true, "D-04-R003": true, "D-11": true, "D-04": true}
	for _, ls := range [][]FinalNode{m.Districts, m.Resorts, m.Huria} {
		for i := range ls {
			ls[i].Managed = managed[ls[i].ID]
		}
	}
	p.Districts, p.Resorts, p.Huria = m.Districts, m.Resorts, m.Huria
	return p, nil
}

func ValidateFinalPassword(s string) error {
	// bcrypt's limit is 72 bytes. Demo accounts may use a chosen local password;
	// no defaults or credentials are embedded in source code.
	if len(s) < 10 || len(s) > 72 {
		return errors.New("Kata sandi harus 10-72 byte ASCII tanpa spasi")
	}
	for i := range s {
		if s[i] < 33 || s[i] > 126 {
			return errors.New("Kata sandi harus ASCII tanpa spasi")
		}
	}
	return nil
}
