package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTestJWTKeys(t *testing.T) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	privPath := filepath.Join(dir, "private.key")
	pubPath := filepath.Join(dir, "public.key")
	priv := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pub := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})
	if err := os.WriteFile(privPath, priv, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pubPath, pub, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_PRIVATE_KEY_PATH", privPath)
	t.Setenv("JWT_PUBLIC_KEY_PATH", pubPath)
	if err := InitJWTKeys(); err != nil {
		t.Fatal(err)
	}
}

func TestInitJWTKeysMissingPaths(t *testing.T) {
	t.Setenv("JWT_PRIVATE_KEY_PATH", "")
	t.Setenv("JWT_PUBLIC_KEY_PATH", "")
	if err := InitJWTKeys(); err == nil {
		t.Fatal("expected missing path error")
	}
}

func TestInitJWTKeysBadPEM(t *testing.T) {
	dir := t.TempDir()
	privPath := filepath.Join(dir, "private.key")
	pubPath := filepath.Join(dir, "public.key")
	if err := os.WriteFile(privPath, []byte("not-a-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pubPath, []byte("not-a-key"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_PRIVATE_KEY_PATH", privPath)
	t.Setenv("JWT_PUBLIC_KEY_PATH", pubPath)
	if err := InitJWTKeys(); err == nil {
		t.Fatal("expected PEM decode error")
	}
}

func TestRefreshJWTRoundTrip(t *testing.T) {
	writeTestJWTKeys(t)
	token, err := RefreshJWT("user-1", "session-1", "refresh-secret", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := VerifyToken(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserId != "user-1" || claims.SessionID != "session-1" || claims.RefreshToken != "refresh-secret" {
		t.Fatalf("claims: %+v", claims)
	}
}

func TestAccessJWTRequiresSessionId(t *testing.T) {
	writeTestJWTKeys(t)
	if _, err := AccessJWT(context.Background(), "user-1", ""); err == nil {
		t.Fatal("expected session id required")
	}
}

func TestVerifyTokenRejectsGarbage(t *testing.T) {
	writeTestJWTKeys(t)
	if _, err := VerifyToken("not.a.jwt"); err == nil {
		t.Fatal("expected verify failure")
	}
}
