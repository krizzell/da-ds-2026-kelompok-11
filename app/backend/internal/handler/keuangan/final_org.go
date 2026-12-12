package keuanganhttp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"HKBP/internal/domain/keuangan"
)

const finalOrgBase = finalPusatBase + "/org"

var errOrgConflict = errors.New("Organisasi atau akun berubah; muat ulang")
var errOrgInvalid = errors.New("Permintaan organisasi tidak valid")

// A request ID is generated once by the client (128 random bits). Retrying the
// same request never creates a second node/account or returns a password again.
type finalOrgRequest struct {
	Action    string `json:"-" bson:"action"`
	RequestID string `json:"requestId" bson:"requestId"`
	Level     string `json:"level,omitempty" bson:"level,omitempty"`
	ParentID  string `json:"parentId,omitempty" bson:"parentId,omitempty"`
	NodeID    string `json:"nodeId,omitempty" bson:"nodeId,omitempty"`
	Name      string `json:"name,omitempty" bson:"name,omitempty"`
	Opening   *int64 `json:"opening,omitempty" bson:"opening,omitempty"`
	HuriaID   string `json:"huriaId,omitempty" bson:"huriaId,omitempty"`
	Version   *int64 `json:"version,omitempty" bson:"version,omitempty"`
	Enabled   *bool  `json:"enabled,omitempty" bson:"enabled,omitempty"`
	Reason    string `json:"reason,omitempty" bson:"reason,omitempty"`
}
type finalOrgAccount struct {
	HuriaID            string `json:"huriaId"`
	Email              string `json:"email"`
	Name               string `json:"name"`
	Enabled            bool   `json:"enabled"`
	Version            int64  `json:"version"`
	MustChangePassword bool   `json:"mustChangePassword"`
}
type finalOrgResult struct {
	RequestID         string              `json:"requestId"`
	Action            string              `json:"action"`
	Changed           bool                `json:"changed"`
	Node              *finalDirectoryNode `json:"node,omitempty"`
	Account           *finalOrgAccount    `json:"account,omitempty"`
	TemporaryPassword string              `json:"temporaryPassword,omitempty"`
}

// Durable intent; passwordHash is never serialized in JSON or copied into the
// published audit. A lost response requires a separate reset, not a secret read.
type finalOrgPlan struct {
	Request      finalOrgRequest    `json:"-" bson:"request"`
	Digest       string             `json:"-" bson:"digest"`
	Actor        string             `json:"-" bson:"actor"`
	At           string             `json:"-" bson:"at"`
	Node         finalDirectoryNode `json:"-" bson:"node"`
	NewNode      bool               `json:"-" bson:"newNode"`
	Email        string             `json:"-" bson:"email"`
	Start        string             `json:"-" bson:"start"`
	PasswordHash string             `json:"-" bson:"passwordHash,omitempty"`
}
type finalOrgEvent struct {
	ID      string `bson:"_id"`
	Digest  string `bson:"digest"`
	Action  string `bson:"action"`
	Level   string `bson:"level,omitempty"`
	Actor   string `bson:"actor"`
	At      string `bson:"at"`
	NodeID  string `bson:"nodeId,omitempty"`
	HuriaID string `bson:"huriaId,omitempty"`
	Email   string `bson:"email,omitempty"`
	Reason  string `bson:"reason,omitempty"`
}
type finalOrgStore interface {
	orgAccount(context.Context, string) (finalOrgAccount, error)
	orgChange(context.Context, finalOrgRequest, string, time.Time) (finalOrgResult, error)
}
type finalPasswordStore interface {
	changePassword(context.Context, string, string, string) error
}

func finalOrgRequestID(s string) bool {
	if len(s) != 32 || strings.ToLower(s) != s {
		return false
	}
	_, e := hex.DecodeString(s)
	return e == nil
}
func validOrgName(s string) bool {
	if len(s) < 2 || len(s) > 250 || strings.TrimSpace(s) != s || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return false
		}
	}
	return true
}
func validateOrgRequest(c finalOrgRequest) error {
	if !finalOrgRequestID(c.RequestID) {
		return errOrgInvalid
	}
	switch c.Action {
	case "node", "enroll":
		if !finalHuriaID(c.ParentID) || ((c.NodeID == "") == (c.Name == "")) || c.NodeID != "" && !finalHuriaID(c.NodeID) || c.Name != "" && !validOrgName(c.Name) {
			return errOrgInvalid
		}
		if c.Action == "node" {
			if c.Level != "district" && c.Level != "resort" || c.Level == "district" && c.ParentID != "P-HKBP" {
				return errOrgInvalid
			}
		} else if c.Opening == nil || *c.Opening < 0 || *c.Opening > keuangan.MaxMoney {
			return errOrgInvalid
		}
	case "state", "reset":
		if !finalHuriaID(c.HuriaID) || c.Version == nil || *c.Version < 0 || *c.Version >= keuangan.MaxAnnualMoney || strings.TrimSpace(c.Reason) == "" || len(c.Reason) > 500 || c.Action == "state" && c.Enabled == nil {
			return errOrgInvalid
		}
	default:
		return errOrgInvalid
	}
	return nil
}
func orgDigest(c finalOrgRequest) string {
	raw, _ := json.Marshal(c)
	sum := sha256.Sum256(append([]byte(c.Action+"\n"), raw...))
	return hex.EncodeToString(sum[:])
}
func orgAccountView(c finalCredential) finalOrgAccount {
	return finalOrgAccount{HuriaID: c.HuriaID, Email: c.Email, Name: c.Name, Enabled: !c.Disabled, Version: c.AuthVersion, MustChangePassword: c.MustChange}
}
func orgSlug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 && b.Len() < 39 {
				b.WriteByte('-')
			}
			dash = false
			if b.Len() < 40 {
				b.WriteRune(r)
			}
		} else {
			dash = true
		}
	}
	v := strings.Trim(b.String(), "-")
	if v == "" {
		v = "huria"
	}
	return v
}
func orgNodePlan(c finalOrgRequest, d finalDirectory) (finalDirectoryNode, bool, error) {
	if e := validateOrgRequest(c); e != nil {
		return finalDirectoryNode{}, false, e
	}
	if e := finalValidateDirectory(d, false); e != nil {
		return finalDirectoryNode{}, false, e
	}
	var pool, parents []finalDirectoryNode
	prefix := "H-N-"
	switch {
	case c.Action == "enroll":
		pool = d.Huria
		parents = d.Resorts
	case c.Level == "district":
		pool = d.Districts
		parents = []finalDirectoryNode{{ID: "P-HKBP", Managed: true}}
		prefix = "D-N-"
	default:
		pool = d.Resorts
		parents = d.Districts
		prefix = "R-N-"
	}
	valid := false
	for _, p := range parents {
		if p.ID == c.ParentID && p.Managed {
			valid = true
			break
		}
	}
	if !valid {
		return finalDirectoryNode{}, false, errOrgInvalid
	}
	if c.NodeID != "" {
		for _, n := range pool {
			if n.ID == c.NodeID && n.Parent == c.ParentID {
				if n.Managed {
					return finalDirectoryNode{}, false, errOrgConflict
				}
				return n, false, nil
			}
		}
		return finalDirectoryNode{}, false, errOrgInvalid
	}
	normalized := strings.ToLower(strings.Join(strings.Fields(c.Name), " "))
	for _, n := range pool {
		if n.Parent == c.ParentID && strings.ToLower(strings.Join(strings.Fields(n.Name), " ")) == normalized {
			return finalDirectoryNode{}, false, errOrgConflict
		}
	}
	id := prefix + c.RequestID
	for _, nodes := range [][]finalDirectoryNode{d.Districts, d.Resorts, d.Huria} {
		for _, n := range nodes {
			if n.ID == id {
				return finalDirectoryNode{}, false, errOrgConflict
			}
		}
	}
	return finalDirectoryNode{ID: id, Name: c.Name, Parent: c.ParentID}, true, nil
}
func (s FinalServer) registerPusatOrg(m *http.ServeMux) {
	m.HandleFunc("GET "+finalOrgBase+"/account", s.auth(finalRolePusat, s.getOrgAccount))
	for _, act := range []string{"node", "enroll", "state", "reset"} {
		m.HandleFunc("POST "+finalOrgBase+"/"+act, s.auth(finalRolePusat, s.orgCommand(act)))
	}
	m.HandleFunc("POST /api/auth/password", s.auth("", s.changeOwnPassword))
}
func (s FinalServer) getOrgAccount(w http.ResponseWriter, r *http.Request, _ FinalIdentity, _ string) {
	q, ok := reportingQuery(r, []string{"huriaId"}, nil)
	if !ok || !finalHuriaID(q.Get("huriaId")) {
		finalError(w, 400, "Huria tidak valid")
		return
	}
	nodes, ok := s.reportingDirectory(w, r)
	if !ok {
		return
	}
	found := false
	for _, n := range nodes {
		if n.ID == q.Get("huriaId") {
			found = true
			break
		}
	}
	if !found {
		finalError(w, 404, "Huria tidak terkelola")
		return
	}
	o, ok := s.data.(finalOrgStore)
	if !ok {
		finalError(w, 503, "Pengelolaan akun tidak tersedia")
		return
	}
	v, e := o.orgAccount(r.Context(), q.Get("huriaId"))
	if e != nil {
		finalError(w, 503, "Akun belum dapat diverifikasi")
		return
	}
	finalJSON(w, 200, v)
}
func (s FinalServer) orgCommand(act string) func(http.ResponseWriter, *http.Request, FinalIdentity, string) {
	return func(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
		c := finalOrgRequest{Action: act}
		required := []string{"requestId"}
		var optional []string
		switch act {
		case "node":
			required = append(required, "level", "parentId")
			optional = []string{"nodeId", "name"}
		case "enroll":
			required = append(required, "parentId", "opening")
			optional = []string{"nodeId", "name"}
		case "state":
			required = append(required, "huriaId", "version", "enabled", "reason")
		case "reset":
			required = append(required, "huriaId", "version", "reason")
		}
		if finalExactBody(w, r, &c, required, optional, 16<<10) != nil {
			finalError(w, 400, "Permintaan organisasi tidak valid")
			return
		}
		c.Action = act
		c.Reason = strings.TrimSpace(c.Reason)
		if validateOrgRequest(c) != nil || len(u.Email) > 200 {
			finalError(w, 400, "Permintaan organisasi tidak valid")
			return
		}
		o, ok := s.data.(finalOrgStore)
		if !ok {
			finalError(w, 503, "Pengelolaan organisasi tidak tersedia")
			return
		}
		v, e := o.orgChange(r.Context(), c, u.Email, s.now())
		switch {
		case errors.Is(e, errOrgInvalid):
			finalError(w, 400, "Parent, identitas atau permintaan tidak valid")
		case errors.Is(e, errOrgConflict):
			finalError(w, 409, "Entitas sudah ada atau versi berubah; periksa ulang")
		case e != nil:
			finalError(w, 503, "Operasi belum terkonfirmasi; periksa status atau restart runtime untuk melanjutkan intent yang tersimpan")
		default:
			finalJSON(w, 200, v)
		}
	}
}
func (s FinalServer) changeOwnPassword(w http.ResponseWriter, r *http.Request, u FinalIdentity, _ string) {
	var c struct {
		Old string `json:"oldPassword"`
		New string `json:"newPassword"`
	}
	if finalExactBody(w, r, &c, []string{"oldPassword", "newPassword"}, nil, 16<<10) != nil || !finalValidPassword(c.Old) || !finalValidPassword(c.New) || c.Old == c.New {
		finalError(w, 400, "Sandi baru harus berbeda dan 10-72 ASCII tanpa spasi")
		return
	}
	p, ok := s.data.(finalPasswordStore)
	if !ok {
		finalError(w, 503, "Penggantian sandi tidak tersedia")
		return
	}
	e := p.changePassword(r.Context(), u.Email, c.Old, c.New)
	if errors.Is(e, errOrgInvalid) {
		finalError(w, 400, "Kata sandi lama salah")
		return
	}
	if errors.Is(e, errOrgConflict) {
		finalError(w, 409, "Akun berubah; login ulang")
		return
	}
	if e != nil {
		finalError(w, 503, "Perubahan belum terkonfirmasi; login ulang")
		return
	}
	finalJSON(w, 200, map[string]bool{"changed": true, "loginRequired": true})
}
