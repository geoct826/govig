package graphql

import (
	"testing"

	gographql "github.com/graph-gophers/graphql-go"
)

func TestSchemaParses(t *testing.T) {
	gographql.MustParseSchema(Schema, &Resolver{})
}
