package helper

import (
	"encoding/base64"
	"errors"
	"hash/fnv"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

func FNVHash(s string) string {
	h := fnv.New64a()
	h.Write([]byte(s))
	return strconv.FormatUint(h.Sum64(), 10)
}

func CryptHash(s string, cost int) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(s), cost)
	if err != nil {
		return "", err
	}
	if len(h) == 0 {
		return "", errors.New("empty password hash")
	}
	return string(h), nil
}

func Base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func Base64Decode(s string) string {
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return ""
	}
	return string(decoded)
}
