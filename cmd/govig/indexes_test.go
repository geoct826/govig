package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeployIndexesChecksTargetBeforeContinuing(t *testing.T) {
	root := t.TempDir()
	sdk := `#!/bin/sh
set -eu
case "$*" in
  "app deploy index.yaml --quiet --project=test-project") touch created ;;
  "datastore indexes list --project=test-project --format=json")
    test -f created
    echo '[{"kind":"SitePage","ancestor":"NONE","properties":[{"name":"Published","direction":"ASCENDING"},{"name":"SortOrder","direction":"DESCENDING"},{"name":"__key__","direction":"ASCENDING"}],"state":"READY"}]'
    ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(root, "gcloud"), []byte(sdk), 0o700); err != nil {
		t.Fatal(err)
	}
	index := "indexes:\n- kind: SitePage\n  properties:\n  - name: Published\n  - name: SortOrder\n    direction: desc\n"
	if err := os.WriteFile(filepath.Join(root, "index.yaml"), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := deployIndexes(root, "test-project"); err != nil {
		t.Fatal(err)
	}
}

func TestPendingIndexesChecksOnlyMatchingDefinitions(t *testing.T) {
	properties := []indexProperty{{Name: "Published"}, {Name: "SortOrder"}}
	want := []indexDefinition{{Kind: "SitePage", Properties: properties}}
	unrelated := deployedIndex{Kind: "SitePage", Properties: []indexProperty{{Name: "Other"}}, State: "ERROR"}
	matching := deployedIndex{Kind: "SitePage", Properties: properties, State: "CREATING"}
	if pending, err := pendingIndexes(want, []deployedIndex{unrelated, matching}); err != nil || len(pending) != 1 {
		t.Fatalf("creating: pending %v, err %v", pending, err)
	}
	matching.State = "ERROR"
	if _, err := pendingIndexes(want, []deployedIndex{matching}); err == nil || !strings.Contains(err.Error(), "failed to build") {
		t.Fatalf("failed index: %v", err)
	}
}
