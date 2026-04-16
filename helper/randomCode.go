package helper

import (
	"github.com/mazen160/go-random"
)

func RandomCode(length int) (string, error) {
	charset := "0123456789"
	data, err := random.Random(length, charset, true)
	if err != nil {
		return "", err
	}

	return data, nil
}
