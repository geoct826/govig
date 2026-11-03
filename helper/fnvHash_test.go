package helper

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestCryptHashRecordsCost(t *testing.T) {
	hash, err := CryptHash("Abcdef1!Abcdef1!", 12)
	if err != nil {
		t.Fatal(err)
	}
	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil || cost != 12 {
		t.Fatalf("cost %d err %v", cost, err)
	}
}

func TestCryptHashRejectsOverlongPassword(t *testing.T) {
	hash, err := CryptHash(strings.Repeat("a", 73), bcrypt.DefaultCost)
	if err == nil || hash != "" {
		t.Fatalf("hash=%q err=%v", hash, err)
	}
}
