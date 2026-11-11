package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"

	"cloud.google.com/go/datastore"

	"github.com/geoct826/govig/feature/pages"
	"github.com/geoct826/govig/model"
)

const seedPagesLocalPath = "/_local/seed-pages"

type seedPagesResult struct {
	Inserted int `json:"inserted"`
	Skipped  int `json:"skipped"`
}

type cloudSitePage struct {
	ID        string `datastore:"ID"`
	Slug      string `datastore:"Slug"`
	Title     string `datastore:"Title,noindex"`
	Lead      string `datastore:"Lead,noindex"`
	SortOrder int32  `datastore:"SortOrder"`
	Published bool   `datastore:"Published"`
	Nav       bool   `datastore:"Nav"`
}

type cloudSiteBlock struct {
	ID        string `datastore:"ID"`
	PageId    string `datastore:"PageId"`
	Kind      string `datastore:"Kind"`
	SortOrder int32  `datastore:"SortOrder"`
	Published bool   `datastore:"Published"`
	PropsJSON string `datastore:"PropsJSON,noindex"`
}

func runSeedPages(root string, args []string) error {
	fs := flag.NewFlagSet("seed-pages", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	projectFlag := fs.String("project", "", "GCP project id (ADC against that project; omit for local govigdev)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	project := strings.TrimSpace(*projectFlag)
	if project == "" {
		return seedPagesLocal(root)
	}
	if host := strings.TrimSpace(os.Getenv("DATASTORE_EMULATOR_HOST")); host != "" {
		fmt.Fprintln(os.Stderr, "seed-pages: warning: DATASTORE_EMULATOR_HOST is set; writes go to the emulator, not production Datastore")
	} else {
		fmt.Fprintf(os.Stderr, "seed-pages: using ADC for project %s\n", project)
	}
	ctx := context.Background()
	client, err := datastore.NewClient(ctx, project)
	if err != nil {
		return fmt.Errorf("seed-pages: datastore client: %w", err)
	}
	defer client.Close()
	result, err := seedPagesCloud(ctx, client)
	if err != nil {
		return err
	}
	fmt.Printf("seed-pages: inserted %d, skipped %d\n", result.Inserted, result.Skipped)
	return nil
}

func seedPagesLocal(root string) error {
	status, body, err := postLocalBootstrap(root, seedPagesLocalPath, []byte("{}"))
	if err != nil {
		return fmt.Errorf("seed-pages: %w", err)
	}
	if status != http.StatusOK {
		return fmt.Errorf("seed-pages: local HTTP %d: %s", status, strings.TrimSpace(string(body)))
	}
	var result seedPagesResult
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("seed-pages: decode: %w", err)
	}
	fmt.Printf("seed-pages: inserted %d, skipped %d\n", result.Inserted, result.Skipped)
	return nil
}

// seedCloudStore is the Datastore surface cloud seed needs (tests fake it).
type seedCloudStore interface {
	slugExists(ctx context.Context, slug string) (bool, error)
	putPage(ctx context.Context, page cloudSitePage) error
	putBlock(ctx context.Context, block cloudSiteBlock) error
}

type datastoreSeedStore struct {
	client *datastore.Client
}

func (s datastoreSeedStore) slugExists(ctx context.Context, slug string) (bool, error) {
	q := datastore.NewQuery("SitePage").FilterField("Slug", "=", slug).Limit(1)
	var existing []cloudSitePage
	if _, err := s.client.GetAll(ctx, q, &existing); err != nil {
		return false, err
	}
	return len(existing) > 0, nil
}

func (s datastoreSeedStore) putPage(ctx context.Context, page cloudSitePage) error {
	_, err := s.client.Put(ctx, datastore.NameKey("SitePage", page.ID, nil), &page)
	return err
}

func (s datastoreSeedStore) putBlock(ctx context.Context, block cloudSiteBlock) error {
	_, err := s.client.Put(ctx, datastore.NameKey("SiteBlock", block.ID, nil), &block)
	return err
}

func seedPagesCloud(ctx context.Context, client *datastore.Client) (*seedPagesResult, error) {
	return seedPagesInto(ctx, datastoreSeedStore{client: client})
}

func seedPagesInto(ctx context.Context, store seedCloudStore) (*seedPagesResult, error) {
	// Cloud client cannot call App Engine model Put; validate with Prepare*, then Put.
	result := &seedPagesResult{}
	for _, page := range pages.SeedPageFixtures() {
		row := page.Page
		if err := model.PrepareSitePage(&row); err != nil {
			return nil, fmt.Errorf("seed-pages: page %q: %w", page.Page.Slug, err)
		}
		// Same rule as local SeedPages: skip when this slug already exists.
		exists, err := store.slugExists(ctx, row.Slug)
		if err != nil {
			return nil, err
		}
		if exists {
			result.Skipped++
			continue
		}
		cloudPage := cloudSitePage{
			ID: row.Id, Slug: row.Slug, Title: row.Title, Lead: row.Lead,
			SortOrder: row.SortOrder, Published: row.Published, Nav: row.Nav,
		}
		if err := store.putPage(ctx, cloudPage); err != nil {
			return nil, err
		}
		result.Inserted++
		for _, block := range page.Blocks {
			b := block
			b.PageId = row.Id
			b.Id = ""
			if err := model.PrepareSiteBlock(&b); err != nil {
				return nil, fmt.Errorf("seed-pages: block on %q: %w", row.Slug, err)
			}
			cloudBlock := cloudSiteBlock{
				ID: b.Id, PageId: b.PageId, Kind: b.Kind, SortOrder: b.SortOrder,
				Published: b.Published, PropsJSON: b.PropsJSON,
			}
			if err := store.putBlock(ctx, cloudBlock); err != nil {
				return nil, err
			}
			result.Inserted++
		}
	}
	return result, nil
}
