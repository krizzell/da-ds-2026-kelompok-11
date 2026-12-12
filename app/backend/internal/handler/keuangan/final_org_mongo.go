package keuanganhttp

// MongoDB standalone organization lifecycle. The existing seed metadata is
// the single durable claim. A published audit contains no credential material.
// On restart only the already authorized, recorded intent is replayed. No
// collection drops, account/finance deletion or arbitrary data repair.
import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"reflect"
	"sort"
	"time"

	"HKBP/internal/domain/keuangan"
	store "HKBP/internal/repository/keuangan"
	"HKBP/internal/seeder"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

const orgEventsCollection = "riwayat_organisasi"
const finalOrgContract = "PG-003-RUNTIME-ORG-1"

func (s mongoFinalAPI) pendingOrg(ctx context.Context) (*finalOrgPlan, error) {
	var m struct {
		Pending *finalOrgPlan `bson:"orgPending"`
	}
	e := s.col("metadata").FindOne(ctx, bson.M{"_id": seeder.FinalSeedID}, options.FindOne().SetProjection(bson.M{"orgPending": 1})).Decode(&m)
	return m.Pending, e
}
func (s mongoFinalAPI) readyMarker(ctx context.Context) error {
	if e := s.seedMarker(ctx); e != nil {
		return e
	}
	p, e := s.pendingOrg(ctx)
	if e != nil {
		return e
	}
	if p != nil {
		return errors.New("Operasi organisasi belum dipublikasikan")
	}
	return nil
}
func (s mongoFinalAPI) orgCredential(ctx context.Context, hid string) (finalCredential, error) {
	var c finalCredential
	e := s.col("users").FindOne(ctx, bson.M{"role": finalRoleHuria, "huriaId": hid}).Decode(&c)
	if e != nil {
		return c, e
	}
	if c.HuriaID != hid || !finalValidIdentity(c.FinalIdentity) || c.AuthVersion < 0 || c.AuthVersion > keuangan.MaxAnnualMoney {
		return c, errOrgInvalid
	}
	return c, nil
}
func (s mongoFinalAPI) orgAccount(ctx context.Context, hid string) (finalOrgAccount, error) {
	c, e := s.orgCredential(ctx, hid)
	if e != nil {
		return finalOrgAccount{}, e
	}
	if _, e = s.scope(ctx, c.FinalIdentity); e != nil {
		return finalOrgAccount{}, e
	}
	return orgAccountView(c), nil
}
func orgCollection(action, level string) string {
	if action == "enroll" {
		return "huria"
	}
	switch level {
	case "district":
		return "distrik"
	case "resort":
		return "resort"
	}
	return ""
}
func (s mongoFinalAPI) orgAnyNode(ctx context.Context, col, id string) (finalDirectoryNode, error) {
	var n finalDirectoryNode
	if col == "" {
		return n, errOrgInvalid
	}
	e := s.col(col).FindOne(ctx, bson.M{"_id": id}).Decode(&n)
	return n, e
}
func (s mongoFinalAPI) orgEvent(ctx context.Context, id string) (finalOrgEvent, error) {
	var v finalOrgEvent
	e := s.col(orgEventsCollection).FindOne(ctx, bson.M{"_id": id}).Decode(&v)
	return v, e
}
func (s mongoFinalAPI) orgEventResult(ctx context.Context, v finalOrgEvent) (finalOrgResult, error) {
	o := finalOrgResult{RequestID: v.ID, Action: v.Action}
	if v.HuriaID != "" {
		a, e := s.orgAccount(ctx, v.HuriaID)
		if e != nil {
			return o, e
		}
		o.Account = &a
	}
	if v.NodeID != "" {
		n, e := s.orgAnyNode(ctx, orgCollection(v.Action, v.Level), v.NodeID)
		if e != nil || !n.Managed {
			return o, errors.New("Node hasil intent tidak terverifikasi")
		}
		o.Node = &n
	}
	return o, nil
}
func (s mongoFinalAPI) orgEmail(ctx context.Context, n finalDirectoryNode) (string, error) {
	// Demo login addresses only, not a claim about an official mailbox.
	base := orgSlug(n.Name)
	sum := sha256.Sum256([]byte(n.ID))
	suffix := hex.EncodeToString(sum[:])
	for _, email := range []string{base + "@hkbp.test", base + "-" + suffix[:12] + "@hkbp.test", base + "-" + suffix[:24] + "@hkbp.test"} {
		_, e := s.credential(ctx, email)
		if errors.Is(e, errFinalNotFound) {
			return email, nil
		}
		if e != nil {
			return "", e
		}
	}
	return "", errOrgConflict
}
func (s mongoFinalAPI) orgChange(ctx context.Context, c finalOrgRequest, actor string, now time.Time) (finalOrgResult, error) {
	var out finalOrgResult
	if validateOrgRequest(c) != nil || !finalValidEmail(actor) || len(actor) > 200 {
		return out, errOrgInvalid
	}
	if e := s.readyMarker(ctx); e != nil {
		return out, e
	}
	// The account is checked again at the storage boundary; only an active Pusat
	// identity can authorize a fresh intent. Replay uses that durable intent.
	admin, e := s.credential(ctx, actor)
	if e != nil || admin.Role != finalRolePusat || admin.Disabled || admin.MustChange {
		return out, errOrgInvalid
	}
	digest := orgDigest(c)
	event, e := s.orgEvent(ctx, c.RequestID)
	if e == nil {
		if event.Digest != digest || event.Actor != actor {
			return out, errOrgConflict
		}
		return s.orgEventResult(ctx, event)
	}
	if !errors.Is(e, mongo.ErrNoDocuments) {
		return out, e
	}
	p := finalOrgPlan{Request: c, Digest: digest, Actor: actor, At: now.UTC().Format(time.RFC3339Nano)}
	password := ""
	if c.Action == "node" || c.Action == "enroll" {
		d, e := s.directory(ctx, false)
		if e != nil {
			return out, e
		}
		p.Node, p.NewNode, e = orgNodePlan(c, d)
		if e != nil {
			return out, e
		}
		if c.Action == "enroll" {
			if _, e = s.orgCredential(ctx, p.Node.ID); !errors.Is(e, mongo.ErrNoDocuments) {
				if e == nil {
					return out, errOrgConflict
				}
				return out, e
			}
			count, e := s.col(store.Heads).CountDocuments(ctx, bson.M{"_id": p.Node.ID})
			if e != nil {
				return out, e
			}
			if count != 0 {
				return out, errOrgConflict
			}
			p.Email, e = s.orgEmail(ctx, p.Node)
			if e != nil {
				return out, e
			}
			p.Start = keuangan.Sunday(now)
			f, e := keuangan.NewFinalFinance(p.Node.ID, p.Start, *c.Opening)
			if e != nil || store.ValidateFinalFinance(f, now) != nil {
				return out, errOrgInvalid
			}
		}
	} else {
		current, e := s.orgCredential(ctx, c.HuriaID)
		if errors.Is(e, mongo.ErrNoDocuments) {
			return out, errOrgInvalid
		}
		if e != nil {
			return out, e
		}
		if _, e = s.scope(ctx, current.FinalIdentity); e != nil {
			return out, e
		}
		if current.AuthVersion != *c.Version {
			return out, errOrgConflict
		}
		if c.Action == "state" && (!current.Disabled) == *c.Enabled {
			a := orgAccountView(current)
			return finalOrgResult{RequestID: c.RequestID, Action: c.Action, Account: &a}, nil
		}
		p.Email = current.Email
	}
	if c.Action == "enroll" || c.Action == "reset" {
		password, e = finalToken()
		if e != nil {
			return out, e
		}
		hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if e != nil {
			return out, e
		}
		p.PasswordHash = string(hash)
	}
	// Recheck idempotency after planning. Only one operation can claim metadata.
	// Single-server HTTP gate also excludes in-flight local commands. No
	// transactions/replica-set dependency; partial operations fail closed.
	claim, e := s.col("metadata").UpdateOne(ctx, bson.M{"_id": seeder.FinalSeedID, "seedState": seeder.SeedReady, "contract": bson.M{"$in": bson.A{seeder.FinalSeedContract, finalOrgContract}}, "orgPending": bson.M{"$exists": false}}, bson.M{"$set": bson.M{"orgPending": p, "contract": finalOrgContract}})
	if e != nil {
		return out, e
	}
	if claim.MatchedCount != 1 {
		return out, errOrgConflict
	}
	// A completed request may have appeared since preflight. Never replay a
	// newly generated credential over a published operation.
	if prior, pe := s.orgEvent(ctx, c.RequestID); pe == nil {
		if e = s.releaseOrgClaim(ctx, p); e != nil {
			return out, e
		}
		if prior.Digest != digest || prior.Actor != actor {
			return out, errOrgConflict
		}
		return s.orgEventResult(ctx, prior)
	} else if !errors.Is(pe, mongo.ErrNoDocuments) {
		return out, pe
	}
	if e = s.applyOrgPlan(ctx, p); e != nil {
		return out, e
	}
	event, e = s.orgEvent(ctx, c.RequestID)
	if e != nil {
		return out, e
	}
	out, e = s.orgEventResult(ctx, event)
	if e != nil {
		return out, e
	}
	out.Changed = true
	out.TemporaryPassword = password
	return out, nil
}
func (s mongoFinalAPI) resumeOrg(ctx context.Context) error {
	p, e := s.pendingOrg(ctx)
	if e != nil || p == nil {
		return e
	}
	return s.applyOrgPlan(ctx, *p)
}
func validateOrgPlan(p finalOrgPlan) error {
	c := p.Request
	if validateOrgRequest(c) != nil || p.Digest != orgDigest(c) || !finalValidEmail(p.Actor) || len(p.Actor) > 200 {
		return errors.New("Intent organisasi rusak")
	}
	at, e := time.Parse(time.RFC3339Nano, p.At)
	if e != nil || at.After(time.Now()) {
		return errors.New("Waktu intent tidak valid")
	}
	if c.Action == "node" || c.Action == "enroll" {
		if !finalHuriaID(p.Node.ID) || p.Node.Parent != c.ParentID || p.Node.Managed || p.NewNode != (c.NodeID == "") {
			return errOrgInvalid
		}
		if p.NewNode {
			prefix := "H-N-"
			if c.Action == "node" {
				if c.Level == "district" {
					prefix = "D-N-"
				} else {
					prefix = "R-N-"
				}
			}
			if p.Node.ID != prefix+c.RequestID || p.Node.Name != c.Name {
				return errOrgInvalid
			}
		} else if p.Node.ID != c.NodeID {
			return errOrgInvalid
		}
	}
	if c.Action == "enroll" || c.Action == "reset" {
		if !finalValidEmail(p.Email) {
			return errOrgInvalid
		}
		if _, e = bcrypt.Cost([]byte(p.PasswordHash)); e != nil {
			return errOrgInvalid
		}
	} else if p.PasswordHash != "" {
		return errOrgInvalid
	}
	if c.Action == "enroll" && p.Start != keuangan.Sunday(at) {
		return errOrgInvalid
	}
	return nil
}
func (s mongoFinalAPI) ensureOrgNode(ctx context.Context, p finalOrgPlan) error {
	c := p.Request
	col := orgCollection(c.Action, c.Level)
	if col == "" {
		return errOrgInvalid
	}
	parentCol := "pusat"
	if col == "resort" {
		parentCol = "distrik"
	}
	if col == "huria" {
		parentCol = "resort"
	}
	if _, e := s.node(ctx, parentCol, p.Node.Parent); e != nil {
		return e
	}
	existing, e := s.orgAnyNode(ctx, col, p.Node.ID)
	if errors.Is(e, mongo.ErrNoDocuments) && p.NewNode {
		_, e = s.col(col).InsertOne(ctx, bson.M{"_id": p.Node.ID, "name": p.Node.Name, "parent": p.Node.Parent, "managed": false, "note": "Identitas internal ditambahkan melalui onboarding; bukan kode resmi HKBP", "orgRequestId": c.RequestID})
		if e != nil {
			return e
		}
		existing, e = s.orgAnyNode(ctx, col, p.Node.ID)
	}
	if e != nil {
		return e
	}
	if existing.Name != p.Node.Name || existing.Parent != p.Node.Parent || existing.ID != p.Node.ID {
		return errOrgConflict
	}
	if p.NewNode {
		var v struct {
			RequestID string `bson:"orgRequestId"`
		}
		if e = s.col(col).FindOne(ctx, bson.M{"_id": p.Node.ID}).Decode(&v); e != nil || v.RequestID != c.RequestID {
			return errOrgConflict
		}
	}
	return nil
}
func (s mongoFinalAPI) publishOrgNode(ctx context.Context, p finalOrgPlan) error {
	col := orgCollection(p.Request.Action, p.Request.Level)
	r, e := s.col(col).UpdateOne(ctx, bson.M{"_id": p.Node.ID, "name": p.Node.Name, "parent": p.Node.Parent}, bson.M{"$set": bson.M{"managed": true}})
	if e != nil {
		return e
	}
	if r.MatchedCount != 1 {
		return errOrgConflict
	}
	_, e = s.node(ctx, col, p.Node.ID)
	return e
}
func sameInitialOrgFinance(a, b keuangan.Finance) bool {
	if a.ID != b.ID || a.Version != 1 || a.Ruleset != b.Ruleset || a.Start != b.Start || a.Opening != b.Opening || len(a.Reports)+len(a.Plans)+len(a.Closed)+len(a.Approvals)+len(a.Targets)+len(a.FacilityPeriods)+len(a.Audit) != 0 {
		return false
	}
	x := append([]keuangan.Category(nil), a.Categories...)
	y := append([]keuangan.Category(nil), b.Categories...)
	for i := range x {
		if len(x[i].PastPeriods) == 0 {
			x[i].PastPeriods = nil
		}
	}
	for i := range y {
		if len(y[i].PastPeriods) == 0 {
			y[i].PastPeriods = nil
		}
	}
	sort.Slice(x, func(i, j int) bool { return x[i].ID < x[j].ID })
	sort.Slice(y, func(i, j int) bool { return y[i].ID < y[j].ID })
	return reflect.DeepEqual(x, y)
}
func (s mongoFinalAPI) ensureEnrollment(ctx context.Context, p finalOrgPlan) error {
	c := p.Request
	if e := s.ensureOrgNode(ctx, p); e != nil {
		return e
	}
	f, e := keuangan.NewFinalFinance(p.Node.ID, p.Start, *c.Opening)
	if e != nil {
		return e
	}
	repo := store.FinalStore{DB: s.db}
	count, e := s.col(store.Heads).CountDocuments(ctx, bson.M{"_id": p.Node.ID})
	if e != nil {
		return e
	}
	if count == 0 {
		if e = repo.Create(ctx, f); e != nil {
			return e
		}
	}
	got, e := repo.Read(ctx, p.Node.ID)
	if e != nil || !sameInitialOrgFinance(got, f) {
		return errors.New("Head onboarding tidak sesuai intent")
	}
	// The disabled-by-scope user becomes usable only after the managed flag
	// and audit are published and the durable lock is released.
	current, e := s.orgCredential(ctx, p.Node.ID)
	if errors.Is(e, mongo.ErrNoDocuments) {
		user := finalCredential{FinalIdentity: FinalIdentity{Email: p.Email, Name: p.Node.Name, Role: finalRoleHuria, HuriaID: p.Node.ID}, PasswordHash: p.PasswordHash, AuthVersion: 1, MustChange: true, LastOrgRequest: c.RequestID}
		if _, e = s.col("users").InsertOne(ctx, user); e != nil {
			return e
		}
		current, e = s.orgCredential(ctx, p.Node.ID)
	}
	if e != nil {
		return e
	}
	if current.Email != p.Email || current.Name != p.Node.Name || current.PasswordHash != p.PasswordHash || current.AuthVersion != 1 || current.Disabled || !current.MustChange || current.LastOrgRequest != c.RequestID {
		return errOrgConflict
	}
	if e = s.publishOrgNode(ctx, p); e != nil {
		return e
	}
	_, e = s.scope(ctx, current.FinalIdentity)
	return e
}
func orgEpochFilter(email string, version int64) bson.M {
	q := bson.M{"_id": email}
	if version == 0 {
		q["$or"] = bson.A{bson.M{"authVersion": 0}, bson.M{"authVersion": bson.M{"$exists": false}}}
	} else {
		q["authVersion"] = version
	}
	return q
}
func (s mongoFinalAPI) applyOrgAccount(ctx context.Context, p finalOrgPlan) error {
	c := p.Request
	v, e := s.orgCredential(ctx, c.HuriaID)
	if e != nil {
		return e
	}
	if v.Email != p.Email {
		return errOrgConflict
	}
	if _, e = s.scope(ctx, v.FinalIdentity); e != nil {
		return e
	}
	expected := *c.Version + 1
	if v.LastOrgRequest != c.RequestID {
		if v.AuthVersion != *c.Version {
			return errOrgConflict
		}
		fields := bson.M{"authVersion": expected, "lastOrgRequest": c.RequestID}
		if c.Action == "reset" {
			fields["passwordHash"] = p.PasswordHash
			fields["mustChangePassword"] = true
			fields["passwordChangedAt"] = p.At
		} else {
			fields["disabled"] = !*c.Enabled
		}
		filter := orgEpochFilter(v.Email, *c.Version)
		filter["role"] = finalRoleHuria
		filter["huriaId"] = c.HuriaID
		r, e := s.col("users").UpdateOne(ctx, filter, bson.M{"$set": fields})
		if e != nil {
			return e
		}
		if r.MatchedCount != 1 {
			return errOrgConflict
		}
		v, e = s.orgCredential(ctx, c.HuriaID)
		if e != nil {
			return e
		}
	}
	if v.LastOrgRequest != c.RequestID || v.AuthVersion != expected {
		return errOrgConflict
	}
	if c.Action == "reset" && (!v.MustChange || v.PasswordHash != p.PasswordHash) || c.Action == "state" && v.Disabled == *c.Enabled {
		return errOrgConflict
	}
	// Epoch already rejects pre-change tokens even if cleanup is interrupted.
	_, e = s.col("sessions").DeleteMany(ctx, bson.M{"email": v.Email})
	return e
}
func (s mongoFinalAPI) applyOrgPlan(ctx context.Context, p finalOrgPlan) error {
	if e := validateOrgPlan(p); e != nil {
		return e
	}
	c := p.Request
	var e error
	switch c.Action {
	case "node":
		if e = s.ensureOrgNode(ctx, p); e == nil {
			e = s.publishOrgNode(ctx, p)
		}
	case "enroll":
		e = s.ensureEnrollment(ctx, p)
	case "reset", "state":
		e = s.applyOrgAccount(ctx, p)
	default:
		e = errOrgInvalid
	}
	if e != nil {
		return e
	}
	v := finalOrgEvent{ID: c.RequestID, Digest: p.Digest, Action: c.Action, Actor: p.Actor, At: p.At, Level: c.Level, Email: p.Email, Reason: c.Reason}
	switch c.Action {
	case "node":
		v.NodeID = p.Node.ID
	case "enroll":
		v.NodeID = p.Node.ID
		v.HuriaID = p.Node.ID
	case "reset", "state":
		v.HuriaID = c.HuriaID
	}
	prior, e := s.orgEvent(ctx, v.ID)
	if errors.Is(e, mongo.ErrNoDocuments) {
		if _, e = s.col(orgEventsCollection).InsertOne(ctx, v); e != nil {
			return e
		}
		prior, e = s.orgEvent(ctx, v.ID)
	}
	if e != nil || !reflect.DeepEqual(prior, v) {
		return errors.New("Audit organisasi tidak sesuai intent")
	}
	return s.releaseOrgClaim(ctx, p)
}
func (s mongoFinalAPI) releaseOrgClaim(ctx context.Context, p finalOrgPlan) error {
	c := p.Request
	// Remove only the exact claim after all readbacks. No hash in event records.
	r, e := s.col("metadata").UpdateOne(ctx, bson.M{"_id": seeder.FinalSeedID, "orgPending.request.requestId": c.RequestID, "orgPending.digest": p.Digest}, bson.M{"$unset": bson.M{"orgPending": ""}})
	if e != nil {
		return e
	}
	if r.MatchedCount != 1 {
		return errOrgConflict
	}
	return nil
}
func (s mongoFinalAPI) changePassword(ctx context.Context, email, old, new string) error {
	if !finalValidPassword(old) || !finalValidPassword(new) || old == new {
		return errOrgInvalid
	}
	c, e := s.credential(ctx, email)
	if e != nil {
		return e
	}
	if c.Disabled || c.AuthVersion < 0 || c.AuthVersion >= keuangan.MaxAnnualMoney || !s.passwordOK(c.PasswordHash, old) {
		return errOrgInvalid
	}
	if _, e = s.scope(ctx, c.FinalIdentity); e != nil {
		return e
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(new), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	// Fence old runtime versions before changing credential semantics. The
	// original initializer and old API deliberately refuse this contract.
	fence, e := s.col("metadata").UpdateOne(ctx, bson.M{"_id": seeder.FinalSeedID, "seedState": seeder.SeedReady, "contract": bson.M{"$in": bson.A{seeder.FinalSeedContract, finalOrgContract}}, "orgPending": bson.M{"$exists": false}}, bson.M{"$set": bson.M{"contract": finalOrgContract}})
	if e != nil {
		return e
	}
	if fence.MatchedCount != 1 {
		return errOrgConflict
	}
	filter := orgEpochFilter(email, c.AuthVersion)
	filter["passwordHash"] = c.PasswordHash
	filter["disabled"] = bson.M{"$ne": true}
	r, e := s.col("users").UpdateOne(ctx, filter, bson.M{"$set": bson.M{"passwordHash": string(hash), "authVersion": c.AuthVersion + 1, "mustChangePassword": false, "passwordChangedAt": time.Now().UTC().Format(time.RFC3339Nano)}})
	if e != nil {
		return e
	}
	if r.MatchedCount != 1 {
		return errOrgConflict
	}
	_, e = s.col("sessions").DeleteMany(ctx, bson.M{"email": email})
	return e
}
