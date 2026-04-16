package helper

import (
	"github.com/nrednav/cuid2"
)

func GenerateTranID() string {
	id := cuid2.Generate()
	return id
}

func GenerateID() string {
	generate, _ := cuid2.Init(
		cuid2.WithLength(16),
	)

	return generate()
}
