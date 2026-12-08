package main

import (
	"context"
	"encoding/json"
	"errors"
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
	Updated  int `json:"updated"`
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
	overwriteFlag := fs.Bool("overwrite", false, "replace starter pages that already exist, including their blocks")
	if err := fs.Parse(args); err != nil {
		return err
	}
	project := strings.TrimSpace(*projectFlag)
	if project == "" {
		return seedPagesLocal(root, *overwriteFlag)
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
	result, err := seedPagesCloud(ctx, client, *overwriteFlag)
	if err != nil {
		return err
	}
	printSeedResult(result)
	return nil
}

func seedPagesLocal(root string, overwrite bool) error {
	payload, err := json.Marshal(map[string]bool{"overwrite": overwrite})
	if err != nil {
		return err
	}
	status, body, err := postLocalBootstrap(root, seedPagesLocalPath, payload)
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
	printSeedResult(&result)
	return nil
}

func printSeedResult(result *seedPagesResult) {
	fmt.Printf("seed-pages: inserted %d, updated %d, skipped %d\n", result.Inserted, result.Updated, result.Skipped)
}

// seedCloudStore is the Datastore surface cloud seed needs (tests fake it).
type seedCloudStore interface {
	slugExists(ctx context.Context, slug string) (bool, error)
	putPageWithBlocks(ctx context.Context, page cloudSitePage, blocks []cloudSiteBlock, overwrite bool) (bool, error)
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

func (s datastoreSeedStore) putPageWithBlocks(ctx context.Context, page cloudSitePage, blocks []cloudSiteBlock, overwrite bool) (bool, error) {
	key := datastore.NameKey("SitePage", page.ID, nil)
	keys := make([]*datastore.Key, len(blocks))
	for i, block := range blocks {
		keys[i] = datastore.NameKey("SiteBlock", block.ID, nil)
	}
	old, err := s.client.GetAll(ctx, datastore.NewQuery("SiteBlock").FilterField("PageId", "=", page.ID).KeysOnly(), nil)
	if err != nil {
		return false, err
	}
	var inserted bool
	_, err = s.client.RunInTransaction(ctx, func(tx *datastore.Transaction) error {
		var existing cloudSitePage
		err := tx.Get(key, &existing)
		inserted = errors.Is(err, datastore.ErrNoSuchEntity)
		if err != nil && !inserted {
			return err
		}
		if !inserted && !overwrite {
			return nil
		}
		if _, err := tx.Put(key, &page); err != nil {
			return err
		}
		if overwrite && len(old) > 0 {
			if err := tx.DeleteMulti(old); err != nil {
				return err
			}
		}
		_, err = tx.PutMulti(keys, blocks)
		return err
	})
	return inserted && err == nil, err
}

func seedPagesCloud(ctx context.Context, client *datastore.Client, overwrite bool) (*seedPagesResult, error) {
	return seedPagesInto(ctx, datastoreSeedStore{client: client}, overwrite)
}

func seedPagesInto(ctx context.Context, store seedCloudStore, overwrite bool) (*seedPagesResult, error) {
	// Cloud client cannot call App Engine model Put; validate with Prepare*, then Put.
	result := &seedPagesResult{}
	for _, page := range pages.SeedPageFixtures() {
		row := page.Page
		if err := model.PrepareSitePage(&row); err != nil {
			return nil, fmt.Errorf("seed-pages: page %q: %w", page.Page.Slug, err)
		}
		exists, err := store.slugExists(ctx, row.Slug)
		if err != nil {
			return nil, err
		}
		if exists && !overwrite {
			result.Skipped++
			continue
		}
		cloudPage := cloudSitePage{
			ID: row.Id, Slug: row.Slug, Title: row.Title, Lead: row.Lead,
			SortOrder: row.SortOrder, Published: row.Published, Nav: row.Nav,
		}
		blocks := make([]cloudSiteBlock, 0, len(page.Blocks))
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
			blocks = append(blocks, cloudBlock)
		}
		inserted, err := store.putPageWithBlocks(ctx, cloudPage, blocks, overwrite)
		if err != nil {
			return nil, err
		}
		switch {
		case inserted:
			result.Inserted += 1 + len(blocks)
		case overwrite:
			result.Updated += 1 + len(blocks)
		default:
			result.Skipped++
		}
	}
	return result, nil
}
