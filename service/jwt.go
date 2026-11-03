package service

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/geoct826/govig/cache"
	"github.com/geoct826/govig/variables"

	"github.com/golang-jwt/jwt/v5"
)

var (
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
)

func accessTokenTTL() time.Duration {
	return variables.AccessTokenLifetime
}

// JWTClaims represents the claims structure for JWT tokens
type JWTClaims struct {
	UserId       string `json:"user_id,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	SessionID    string `json:"session_id,omitempty"`
	jwt.RegisteredClaims
}

func InitJWTKeys() error {
	privateKeyPath := os.Getenv("JWT_PRIVATE_KEY_PATH")
	publicKeyPath := os.Getenv("JWT_PUBLIC_KEY_PATH")

	if privateKeyPath == "" || publicKeyPath == "" {
		return errors.New("missing public/private key path")
	}

	priv, err := loadPrivateKey(privateKeyPath)
	if err != nil {
		return err
	}
	privateKey = priv

	pub, err := loadPublicKey(publicKeyPath)
	if err != nil {
		return err
	}
	publicKey = pub
	return nil
}

func loadPrivateKey(path string) (*rsa.PrivateKey, error) {
	privateKeyData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}
	block, _ := pem.Decode(privateKeyData)
	if block == nil {
		return nil, errors.New("failed to decode private key PEM")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	rsaKey, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not RSA")
	}
	return rsaKey, nil
}

func loadPublicKey(path string) (*rsa.PublicKey, error) {
	publicKeyData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key file: %w", err)
	}
	block, _ := pem.Decode(publicKeyData)
	if block == nil {
		return nil, errors.New("failed to decode public key PEM")
	}
	pubKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}
	rsaKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("public key is not RSA")
	}
	return rsaKey, nil
}

func ensureKeys() error {
	if privateKey != nil && publicKey != nil {
		return nil
	}
	if err := InitJWTKeys(); err != nil {
		return fmt.Errorf("failed to initialize JWT keys: %w", err)
	}
	return nil
}

func tokenIssuer() string {
	if base := PublicBaseURL(); base != "" {
		return base
	}
	return "backend"
}

func sign(claims jwt.Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}
	return tokenString, nil
}

func AccessJWT(ctx context.Context, userId, sessionId string) (string, error) {
	if err := ensureKeys(); err != nil {
		return "", err
	}
	if sessionId == "" {
		return "", errors.New("session id required")
	}
	now := time.Now()
	ttl := accessTokenTTL()
	claims := &JWTClaims{
		UserId:    userId,
		SessionID: sessionId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Local().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    tokenIssuer(),
		},
	}
	token, err := sign(claims)
	if err != nil {
		return "", err
	}
	if err := cache.PutAccessSession(ctx, sessionId, userId, ttl); err != nil {
		return "", err
	}
	return token, nil
}

func RefreshJWT(userId, sessionId, refreshToken string, expiresAt time.Time) (string, error) {
	if err := ensureKeys(); err != nil {
		return "", err
	}
	now := time.Now()
	claims := &JWTClaims{
		UserId:       userId,
		RefreshToken: refreshToken,
		SessionID:    sessionId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    tokenIssuer(),
		},
	}
	return sign(claims)
}

func VerifyToken(tokenString string) (*JWTClaims, error) {
	if err := ensureKeys(); err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	return claims, nil
}
