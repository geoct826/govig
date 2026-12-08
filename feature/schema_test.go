package feature

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	gographql "github.com/graph-gophers/graphql-go"

	"github.com/geoct826/govig/model"
)

func TestSchemaParses(t *testing.T) {
	gographql.MustParseSchema(Schema(), Root())
}

func TestSplitExtendsKeepsDeclarationsFirst(t *testing.T) {
	src := "type Note { id: String }\n\nextend type Query {\n  note: Note\n}\n"
	defs, exts := splitExtends(src)
	if strings.Contains(defs, "extend type") || !strings.Contains(defs, "type Note") {
		t.Fatalf("defs %q", defs)
	}
	if !strings.Contains(exts, "extend type Query") || strings.Contains(exts, "type Note") {
		t.Fatalf("exts %q", exts)
	}
	composed := defs + "\n" + exts
	if strings.Index(composed, "type Note") > strings.Index(composed, "extend type Query") {
		t.Fatalf("extend sorted before its types")
	}
}

func TestRetiredAccountMutationsAreGone(t *testing.T) {
	schema := Schema()
	for _, gone := range []string{"personCreate", "sessionCreate", "codeId", "PasswordForgetDetail", "userName"} {
		if strings.Contains(schema, gone) {
			t.Fatalf("schema still contains %s", gone)
		}
	}
	if !strings.Contains(schema, "sessionRefresh(refreshToken: String)") {
		t.Fatalf("sessionRefresh missing optional refreshToken")
	}
}

func TestScopeModelsFromAccount(t *testing.T) {
	got := map[string]bool{}
	for _, name := range ScopeModels() {
		got[name] = true
	}
	for _, name := range []string{"person", "session", "scope"} {
		if !got[name] {
			t.Fatalf("ScopeModels missing %s", name)
		}
	}
	if !model.KnownScopeModel("person") || model.KnownScopeModel("event") {
		t.Fatal("wire init should register account scopes only")
	}
}

func TestWireMatchesFolders(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, err := os.Stat(filepath.Join(entry.Name(), "schema.graphql"))
		if err != nil || info.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	src, err := os.ReadFile("wire_gen.go")
	if err != nil {
		t.Fatalf("wire_gen.go missing; run go generate ./feature: %v", err)
	}
	text := string(src)
	if len(schemaSlices()) != len(names) {
		t.Fatalf("wire has %d slices, found %d feature folders; run go generate ./feature", len(schemaSlices()), len(names))
	}
	for _, name := range names {
		if !strings.Contains(text, "github.com/geoct826/govig/feature/"+name) {
			t.Fatalf("wire_gen.go missing %s; run go generate ./feature", name)
		}
		if !strings.Contains(text, name+".Scopes") {
			t.Fatalf("wire_gen.go missing %s.Scopes; run go generate ./feature", name)
		}
	}
}
