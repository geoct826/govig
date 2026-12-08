package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type indexProperty struct {
	Name      string
	Direction string
}

type indexDefinition struct {
	Kind       string
	Ancestor   bool
	Properties []indexProperty
}

type deployedIndex struct {
	Kind       string
	Ancestor   string
	Properties []indexProperty
	State      string
}

func indexProperties(properties []indexProperty) []indexProperty {
	normalized := slices.Clone(properties)
	for i := range normalized {
		if normalized[i].Name == "__name__" {
			normalized[i].Name = "__key__"
		}
		switch strings.ToLower(normalized[i].Direction) {
		case "", "asc", "ascending":
			normalized[i].Direction = "asc"
		case "desc", "descending":
			normalized[i].Direction = "desc"
		}
	}
	if n := len(normalized); n > 0 && normalized[n-1] == (indexProperty{"__key__", "asc"}) {
		normalized = normalized[:n-1]
	}
	return normalized
}

func deployIndexes(root, project string) error {
	data, err := os.ReadFile(filepath.Join(root, "index.yaml"))
	if err != nil {
		return err
	}
	var config struct{ Indexes []indexDefinition }
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("index.yaml: %w", err)
	}
	if err := runGcloud(root, "app", "deploy", "index.yaml", "--quiet", "--project="+project); err != nil {
		return fmt.Errorf("deploy Datastore indexes: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	fmt.Println("waiting for Datastore indexes to become ready")
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		cmd := exec.CommandContext(ctx, "gcloud", "datastore", "indexes", "list", "--project="+project, "--format=json")
		cmd.Dir = root
		cmd.Stderr = os.Stderr
		output, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("list Datastore indexes: %w", err)
		}
		var deployed []deployedIndex
		if err := json.Unmarshal(output, &deployed); err != nil {
			return fmt.Errorf("read Datastore index status: %w", err)
		}
		missing, err := pendingIndexes(config.Indexes, deployed)
		if err != nil {
			return err
		}
		if len(missing) == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("Datastore indexes still pending (%s): %w", strings.Join(missing, ", "), ctx.Err())
		case <-ticker.C:
		}
	}
}

func pendingIndexes(required []indexDefinition, deployed []deployedIndex) ([]string, error) {
	var pending []string
	for _, want := range required {
		properties := indexProperties(want.Properties)
		ready, failed := false, false
		for _, have := range deployed {
			if want.Kind != have.Kind || want.Ancestor != (have.Ancestor == "ALL_ANCESTORS") ||
				!slices.Equal(properties, indexProperties(have.Properties)) {
				continue
			}
			ready = ready || have.State == "READY"
			failed = failed || have.State == "ERROR"
		}
		if ready {
			continue
		}
		label := fmt.Sprintf("%s %v", want.Kind, properties)
		if failed {
			return nil, fmt.Errorf("Datastore index %s failed to build", label)
		}
		pending = append(pending, label)
	}
	return pending, nil
}
