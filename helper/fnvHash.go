package helper

import (
	"encoding/base64"
	"hash/fnv"
	"strconv"

	"golang.org/x/crypto/bcrypt"
)

func FNVHash(s string) string {
	h := fnv.New64a()
	h.Write([]byte(s))
	return strconv.FormatUint(h.Sum64(), 10)
}

func CryptHash(s string) string {
	h, _ := bcrypt.GenerateFromPassword([]byte(s), bcrypt.DefaultCost)
	return string(h)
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
