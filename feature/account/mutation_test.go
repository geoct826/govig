package account

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/geoct826/govig/feature/account/store"
	"github.com/geoct826/govig/internal/dstest"
	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"
)

const (
	testPass  = "Govig-Test-Passw0rd!"
	testPass2 = "Govig-Other-Passw0rd!"
)

func TestMain(m *testing.M) {
	// account tests do not import feature/, so wiregen's init never runs.
	model.SetKnownScopeModels(Scopes)
	if err := initJWT(); err != nil {
		fmt.Fprintf(os.Stderr, "test jwt: %v\n", err)
		os.Exit(1)
	}
	os.Exit(dstest.Main(m))
}

func mutationCtx(t *testing.T, userId string) context.Context {
	t.Helper()
	ctx := dstest.Context(t)
	if userId != "" {
		ctx = context.WithValue(ctx, service.UserIdKey, userId)
	}
	return context.WithValue(ctx, service.ResponseWriterKey, httptest.NewRecorder())
}

func cookieCtx(t *testing.T, jwt string) context.Context {
	t.Helper()
	ctx := mutationCtx(t, "")
	claims, err := service.VerifyToken(jwt)
	if err != nil || claims == nil || claims.RefreshToken == "" || claims.SessionID == "" {
		t.Fatalf("refresh jwt: %+v %v", claims, err)
	}
	ctx = context.WithValue(ctx, service.RefreshToken, claims.RefreshToken)
	return context.WithValue(ctx, service.SessionIDKey, claims.SessionID)
}

func refreshCookie(t *testing.T, ctx context.Context) string {
	t.Helper()
	rec, ok := service.GetResponseWriter(ctx).(*httptest.ResponseRecorder)
	if !ok {
		t.Fatal("response recorder missing")
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == service.RefreshCookieName && c.Value != "" {
			return c.Value
		}
	}
	t.Fatalf("refresh cookie: %s", rec.Header().Get("Set-Cookie"))
	return ""
}

func initJWT() error {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "govig-jwt")
	if err != nil {
		return err
	}
	privPath := filepath.Join(dir, "private.key")
	pubPath := filepath.Join(dir, "public.key")
	priv := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return err
	}
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})
	if err := os.WriteFile(privPath, priv, 0o600); err != nil {
		return err
	}
	if err := os.WriteFile(pubPath, pub, 0o644); err != nil {
		return err
	}
	os.Setenv("JWT_PRIVATE_KEY_PATH", privPath)
	os.Setenv("JWT_PUBLIC_KEY_PATH", pubPath)
	return service.InitJWTKeys()
}

func TestPersonRegisterCreatesUnverifiedUser(t *testing.T) {
	ctx := mutationCtx(t, "")
	_, err := (&Resolver{}).PersonRegister(ctx, struct{ Input PersonRegisterInput }{
		Input: PersonRegisterInput{Email: "ada@example.com", FirstName: "Ada", LastName: "Lovelace", Password: testPass},
	})
	if err != nil {
		t.Fatal(err)
	}
	person, err := personByEmail(newContext(ctx, "test"), "ada@example.com")
	if err != nil || person == nil || person.Validated || person.FirstName != "Ada" {
		t.Fatalf("person: %+v %v", person, err)
	}
	user, err := model.UserGetByPersonId(ctx, person.Id)
	if err != nil || user == nil {
		t.Fatalf("user: %+v %v", user, err)
	}
}

func TestPersonRegisterRestartDeletesUnverified(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, userId := seedPerson(t, ctx, "ada@example.com", false)
	token, _, err := store.MintPending(ctx, personId, store.PurposeRegister, "", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = (&Resolver{}).PersonRegisterRestart(ctx, struct{ Input RegisterRestartInput }{
		Input: RegisterRestartInput{Token: token},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := model.PersonGet(ctx, personId); err == nil {
		t.Fatal("person still stored")
	}
	user, err := model.UserGetByPersonId(ctx, personId)
	if err != nil || user != nil {
		t.Fatalf("user: %+v %v", user, err)
	}
	exists, err := store.ShibbolethExists(ctx, userId)
	if err != nil || exists {
		t.Fatalf("hash: %v %v", exists, err)
	}
	id, err := model.PersonEmailCheck(ctx, "ada@example.com")
	if err != nil || id != "" {
		t.Fatalf("claim: %s %v", id, err)
	}
}

func TestPersonRegisterRestartRejectsVerified(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, userId := seedPerson(t, ctx, "ada@example.com", true)
	token, _, err := store.MintPending(ctx, personId, store.PurposeRegister, "", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = (&Resolver{}).PersonRegisterRestart(ctx, struct{ Input RegisterRestartInput }{
		Input: RegisterRestartInput{Token: token},
	})
	api, ok := err.(*service.APIError)
	if !ok || api.Message != "invalid token" {
		t.Fatalf("restart: %#v", err)
	}
	person, err := model.PersonGet(ctx, personId)
	if err != nil || !person.Validated {
		t.Fatalf("person: %+v %v", person, err)
	}
	user, err := model.UserGetByPersonId(ctx, personId)
	if err != nil || user == nil || user.UserId != userId {
		t.Fatalf("user: %+v %v", user, err)
	}
}

func TestSessionLoginOpensSession(t *testing.T) {
	ctx := mutationCtx(t, "")
	_, userId := seedPerson(t, ctx, "ada@example.com", true)
	got, err := (&Resolver{}).SessionLogin(ctx, struct{ Input SessionInput }{
		Input: SessionInput{Email: "ada@example.com", Password: testPass},
	})
	if err != nil || got == nil || got.UserId() != userId || got.AccessToken() == "" {
		t.Fatalf("login: %+v %v", got, err)
	}
}

func TestSessionLoginWrongPassword(t *testing.T) {
	ctx := mutationCtx(t, "")
	seedPerson(t, ctx, "ada@example.com", true)
	_, err := (&Resolver{}).SessionLogin(ctx, struct{ Input SessionInput }{
		Input: SessionInput{Email: "ada@example.com", Password: testPass2},
	})
	api, ok := err.(*service.APIError)
	if !ok || api.Message != "email/password not found" {
		t.Fatalf("wrong password: %#v", err)
	}
}

func TestSessionLoginUnverified(t *testing.T) {
	ctx := mutationCtx(t, "")
	_, userId := seedPerson(t, ctx, "ada@example.com", false)
	_, err := (&Resolver{}).SessionLogin(ctx, struct{ Input SessionInput }{
		Input: SessionInput{Email: "ada@example.com", Password: testPass},
	})
	api, ok := err.(*service.APIError)
	if !ok || api.Message != "email/password not found" {
		t.Fatalf("unverified: %#v", err)
	}
	n, err := model.SessionCountByUserId(ctx, userId)
	if err != nil || n != 0 {
		t.Fatalf("session: %d %v", n, err)
	}
}

func TestSessionRefreshRotatesSecret(t *testing.T) {
	ctx := mutationCtx(t, "")
	_, userId := seedPerson(t, ctx, "ada@example.com", true)
	got, err := (&Resolver{}).SessionLogin(ctx, struct{ Input SessionInput }{
		Input: SessionInput{Email: "ada@example.com", Password: testPass},
	})
	if err != nil || got == nil {
		t.Fatalf("login: %+v %v", got, err)
	}
	jwt := refreshCookie(t, ctx)
	old, err := service.VerifyToken(jwt)
	if err != nil {
		t.Fatal(err)
	}
	ctx = cookieCtx(t, jwt)
	got, err = (&Resolver{}).SessionRefresh(ctx)
	if err != nil || got == nil || got.UserId() != userId || got.AccessToken() == "" {
		t.Fatalf("refresh: %+v %v", got, err)
	}
	rotated, err := service.VerifyToken(refreshCookie(t, ctx))
	if err != nil {
		t.Fatal(err)
	}
	state, err := model.SessionCheck(ctx, old.SessionID, rotated.RefreshToken)
	if err != nil || state != model.SessionCurrent {
		t.Fatalf("new secret: %v %v", state, err)
	}
	state, err = model.SessionCheck(ctx, old.SessionID, old.RefreshToken)
	if err != nil || state != model.SessionStale {
		t.Fatalf("old secret: %v %v", state, err)
	}
}

func TestSessionDeleteRemovesSession(t *testing.T) {
	ctx := mutationCtx(t, "")
	_, userId := seedPerson(t, ctx, "ada@example.com", true)
	if _, err := (&Resolver{}).SessionLogin(ctx, struct{ Input SessionInput }{
		Input: SessionInput{Email: "ada@example.com", Password: testPass},
	}); err != nil {
		t.Fatal(err)
	}
	jwt := refreshCookie(t, ctx)
	claims, err := service.VerifyToken(jwt)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := (&Resolver{}).SessionDelete(cookieCtx(t, jwt))
	if err != nil || !ok {
		t.Fatalf("delete: %v %v", ok, err)
	}
	state, err := model.SessionCheck(dstest.Context(t), claims.SessionID, claims.RefreshToken)
	if err != nil || state != model.SessionDrop {
		t.Fatalf("stored: %v %v", state, err)
	}
	n, err := model.SessionCountByUserId(dstest.Context(t), userId)
	if err != nil || n != 0 {
		t.Fatalf("count: %d %v", n, err)
	}
}

func TestSessionsDeleteRemovesAll(t *testing.T) {
	ctx := mutationCtx(t, "")
	_, userId := seedPerson(t, ctx, "ada@example.com", true)
	if _, _, _, err := model.SessionSave(ctx, userId); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second) // SessionSave keys on RFC3339 seconds
	if _, _, _, err := model.SessionSave(ctx, userId); err != nil {
		t.Fatal(err)
	}
	n, err := model.SessionCountByUserId(ctx, userId)
	if err != nil || n != 2 {
		t.Fatalf("before: %d %v", n, err)
	}
	ok, err := (&Resolver{}).SessionsDelete(mutationCtx(t, userId), struct{ UserId *string }{})
	if err != nil || !ok {
		t.Fatalf("delete: %v %v", ok, err)
	}
	n, err = model.SessionCountByUserId(dstest.Context(t), userId)
	if err != nil || n != 0 {
		t.Fatalf("after: %d %v", n, err)
	}
}

func TestEmailVerifyValidatesPerson(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, userId := seedPerson(t, ctx, "ada@example.com", false)
	token, _, err := store.MintPending(ctx, personId, store.PurposeRegister, "", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := (&Resolver{}).EmailVerify(ctx, struct{ Input EmailVerifyInput }{
		Input: EmailVerifyInput{Token: token, Password: testPass},
	})
	if err != nil || got == nil || got.UserId() != userId {
		t.Fatalf("verify: %+v %v", got, err)
	}
	person, err := model.PersonGet(ctx, personId)
	if err != nil || !person.Validated {
		t.Fatalf("validated: %+v %v", person, err)
	}
}

func TestEmailVerificationUsable(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, _ := seedPerson(t, ctx, "ada@example.com", false)
	token, _, err := store.MintPending(ctx, personId, store.PurposeRegister, "", "")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := (&Resolver{}).EmailVerification(ctx, struct{ Token string }{Token: token})
	if err != nil || !ok {
		t.Fatalf("usable: %v %v", ok, err)
	}
	ok, err = (&Resolver{}).EmailVerification(ctx, struct{ Token string }{Token: "nope"})
	if err != nil || ok {
		t.Fatalf("dead: %v %v", ok, err)
	}
	still, err := store.EmailVerificationUsable(ctx, token, store.PurposeRegister)
	if err != nil || !still {
		t.Fatalf("kept: %v %v", still, err)
	}
}

func TestEmailVerificationResendAccepted(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, _ := seedPerson(t, ctx, "ada@example.com", false)
	token, _, err := store.MintPending(ctx, personId, store.PurposeRegister, "", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = (&Resolver{}).EmailVerificationResend(ctx, struct{ Input EmailInput }{
		Input: EmailInput{Email: "ada@example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	person, err := model.PersonGet(ctx, personId)
	if err != nil || person.Validated {
		t.Fatalf("person: %+v %v", person, err)
	}
	id, err := store.EmailVerificationOpen(ctx, token, store.PurposeRegister)
	if err != nil || id != personId {
		t.Fatalf("old link: %s %v", id, err)
	}
}

func TestPersonUpdateRenames(t *testing.T) {
	ctx := dstest.Context(t)
	_, userId := seedPerson(t, ctx, "ada@example.com", true)
	ctx = mutationCtx(t, userId)
	got, err := (&Resolver{}).PersonUpdate(ctx, struct{ Input PersonUpdateInput }{
		Input: PersonUpdateInput{FirstName: "Grace", LastName: "Hopper"},
	})
	if err != nil || got == nil || got.FirstName() != "Grace" || got.LastName() != "Hopper" {
		t.Fatalf("update: %+v %v", got, err)
	}
}

func TestScopeCreateGrants(t *testing.T) {
	ctx := dstest.Context(t)
	_, adminId := seedPerson(t, ctx, "admin@example.com", true)
	if err := model.ScopeSave(ctx, adminId, "scope", model.PermAdmin); err != nil {
		t.Fatal(err)
	}
	_, targetId := seedPerson(t, ctx, "ada@example.com", true)
	ctx = mutationCtx(t, adminId)
	got, err := (&Resolver{}).ScopeCreate(ctx, struct{ Input ScopeInput }{
		Input: ScopeInput{UserId: targetId, Model: "person", Permission: model.PermRead},
	})
	if err != nil || got == nil || got.Permission() != model.PermRead {
		t.Fatalf("create: %+v %v", got, err)
	}
	have, err := model.ScopeGetFromUserId(ctx, "person", targetId)
	if err != nil || have != model.PermRead {
		t.Fatalf("stored: %d %v", have, err)
	}
}

func TestPasswordChangeStoresHash(t *testing.T) {
	ctx := dstest.Context(t)
	_, userId := seedPerson(t, ctx, "ada@example.com", true)
	ctx = mutationCtx(t, userId)
	_, err := (&Resolver{}).PasswordChange(ctx, struct{ Input PasswordChangeInput }{
		Input: PasswordChangeInput{Current: testPass, Password: testPass2},
	})
	if err != nil {
		t.Fatal(err)
	}
	ok, err := store.ShibbolethCheck(ctx, userId, testPass2)
	if err != nil || !ok {
		t.Fatalf("new hash: %v %v", ok, err)
	}
}

func TestInviteAcceptOpensSession(t *testing.T) {
	ctx := mutationCtx(t, "")
	person := &model.Person{Id: mustID(t), Email: "invited@example.com", CreatedTime: time.Now().Format(time.RFC3339)}
	if err := model.PersonSave(ctx, person); err != nil {
		t.Fatal(err)
	}
	token, _, err := store.MintPending(ctx, person.Id, store.PurposeInvite, "", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := (&Resolver{}).InviteAccept(ctx, struct{ Input InviteAcceptInput }{
		Input: InviteAcceptInput{Token: token, FirstName: "Ada", LastName: "Lovelace", Password: testPass},
	})
	if err != nil || got == nil || got.AccessToken() == "" {
		t.Fatalf("accept: %+v %v", got, err)
	}
	stored, err := model.PersonGet(ctx, person.Id)
	if err != nil || !stored.Validated || stored.FirstName != "Ada" {
		t.Fatalf("person: %+v %v", stored, err)
	}
}

func TestPasswordResetReplacesHash(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, userId := seedPerson(t, ctx, "ada@example.com", true)
	token, _, err := store.MintPending(ctx, personId, store.PurposeReset, "", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := (&Resolver{}).PasswordReset(ctx, struct{ Input PasswordResetInput }{
		Input: PasswordResetInput{Token: token, Password: testPass2},
	})
	if err != nil || got == nil || got.UserId() != userId {
		t.Fatalf("reset: %+v %v", got, err)
	}
	ok, err := store.ShibbolethCheck(ctx, userId, testPass2)
	if err != nil || !ok {
		t.Fatalf("new hash: %v %v", ok, err)
	}
}

func TestPasswordForgetAccepted(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, _ := seedPerson(t, ctx, "ada@example.com", true)
	email := "ada@example.com"
	_, err := (&Resolver{}).PasswordForget(ctx, struct{ Input PasswordForgetInput }{
		Input: PasswordForgetInput{Email: &email},
	})
	if err != nil {
		t.Fatal(err)
	}
	has, err := store.EmailVerificationHas(ctx, personId, store.PurposeReset)
	if err != nil || has {
		t.Fatalf("reset row: %v %v", has, err)
	}
}

func TestEmailChangeVerifyMovesAddress(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, userId := seedPerson(t, ctx, "ada@example.com", true)
	token, _, err := store.MintPending(ctx, personId, store.PurposeChange, "", "ada.new@example.com")
	if err != nil {
		t.Fatal(err)
	}
	got, err := (&Resolver{}).EmailChangeVerify(ctx, struct{ Input EmailChangeVerifyInput }{
		Input: EmailChangeVerifyInput{Token: token, Password: testPass},
	})
	if err != nil || got == nil || got.UserId() != userId {
		t.Fatalf("verify: %+v %v", got, err)
	}
	person, err := model.PersonGet(ctx, personId)
	if err != nil || person.Email != "ada.new@example.com" {
		t.Fatalf("email: %+v %v", person, err)
	}
}

func TestEmailChangeKeepsAddress(t *testing.T) {
	ctx := dstest.Context(t)
	personId, userId := seedPerson(t, ctx, "ada@example.com", true)
	ctx = mutationCtx(t, userId)
	_, err := (&Resolver{}).EmailChange(ctx, struct{ Input EmailChangeInput }{
		Input: EmailChangeInput{Email: "ada.new@example.com", Password: testPass},
	})
	if err != nil {
		t.Fatal(err)
	}
	person, err := model.PersonGet(ctx, personId)
	if err != nil || person.Email != "ada@example.com" {
		t.Fatalf("email: %+v %v", person, err)
	}
	has, err := store.EmailVerificationHas(ctx, personId, store.PurposeChange)
	if err != nil || has {
		t.Fatalf("change row: %v %v", has, err)
	}
}

func TestEmailChangeLinkUsable(t *testing.T) {
	ctx := mutationCtx(t, "")
	personId, _ := seedPerson(t, ctx, "ada@example.com", true)
	token, _, err := store.MintPending(ctx, personId, store.PurposeChange, "", "ada.new@example.com")
	if err != nil {
		t.Fatal(err)
	}
	ok, err := (&Resolver{}).EmailChangeLink(ctx, struct{ Token string }{Token: token})
	if err != nil || !ok {
		t.Fatalf("usable: %v %v", ok, err)
	}
	ok, err = (&Resolver{}).EmailChangeLink(ctx, struct{ Token string }{Token: "nope"})
	if err != nil || ok {
		t.Fatalf("dead: %v %v", ok, err)
	}
	still, err := store.EmailVerificationUsable(ctx, token, store.PurposeChange)
	if err != nil || !still {
		t.Fatalf("kept: %v %v", still, err)
	}
}

func TestPersonInviteSavesPerson(t *testing.T) {
	ctx := dstest.Context(t)
	_, adminId := seedPerson(t, ctx, "admin@example.com", true)
	if err := model.ScopeSave(ctx, adminId, "person", model.PermWrite); err != nil {
		t.Fatal(err)
	}
	ctx = mutationCtx(t, adminId)
	_, err := (&Resolver{}).PersonInvite(ctx, struct{ Input PersonInviteInput }{
		Input: PersonInviteInput{Email: "new@example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}
	person, err := personByEmail(newContext(ctx, "test"), "new@example.com")
	if err != nil || person == nil || person.Validated {
		t.Fatalf("invited: %+v %v", person, err)
	}
}

func seedPerson(t *testing.T, ctx context.Context, email string, validated bool) (personId, userId string) {
	t.Helper()
	p := &model.Person{
		Id:          mustID(t),
		Email:       email,
		FirstName:   "Ada",
		LastName:    "Lovelace",
		Validated:   validated,
		CreatedTime: time.Now().Format(time.RFC3339),
	}
	if err := model.PersonSave(ctx, p); err != nil {
		t.Fatal(err)
	}
	userId, err := model.UserSave(ctx, p.Id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.ShibbolethSave(ctx, userId, testPass); err != nil {
		t.Fatal(err)
	}
	return p.Id, userId
}

func mustID(t *testing.T) string {
	t.Helper()
	id, err := model.RandomID()
	if err != nil {
		t.Fatal(err)
	}
	return id
}
