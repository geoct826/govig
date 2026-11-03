package feature

import (
	"testing"

	gographql "github.com/graph-gophers/graphql-go"
	"github.com/graph-gophers/graphql-go/introspection"

	"github.com/geoct826/govig/service"
)

func TestRootAuthCoversSchema(t *testing.T) {
	schema := gographql.MustParseSchema(Schema(), Root())
	insp := schema.Inspect()

	known := map[string]bool{}
	var missing []string
	collect := func(label string, typ *introspection.Type) {
		if typ == nil {
			t.Fatalf("%s type missing", label)
		}
		fields := typ.Fields(&struct{ IncludeDeprecated bool }{IncludeDeprecated: true})
		if fields == nil {
			t.Fatalf("%s fields missing", label)
		}
		for _, f := range *fields {
			name := f.Name()
			known[name] = true
			if _, ok := rootAuth[name]; !ok {
				missing = append(missing, label+"."+name)
			}
		}
	}
	collect("Query", insp.QueryType())
	collect("Mutation", insp.MutationType())
	if len(missing) > 0 {
		t.Fatalf("classify these root fields in root_auth.go: %v", missing)
	}

	var extra []string
	for name, access := range rootAuth {
		if name == "__schema" || name == "__type" {
			if access != service.RootPublic {
				t.Fatalf("%s must be public", name)
			}
			continue
		}
		if !known[name] {
			extra = append(extra, name)
		}
	}
	if len(extra) > 0 {
		t.Fatalf("root_auth entries not in schema: %v", extra)
	}
}

func TestClassifyRootDefaultsUnknownToMissing(t *testing.T) {
	_, ok := ClassifyRoot("notARealField")
	if ok {
		t.Fatal("unknown field should be unclassified")
	}
}
