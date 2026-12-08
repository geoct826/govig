package pages

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/geoct826/govig/model"
	"github.com/geoct826/govig/service"

	"google.golang.org/appengine/v2/datastore"
)

const (
	seedPath              = "/_local/seed-pages"
	bootstrapSecretHeader = service.BootstrapSecretHeader
)

// SeedResult is the outcome of SeedPages.
type SeedResult struct {
	Inserted int `json:"inserted"`
	Updated  int `json:"updated"`
	Skipped  int `json:"skipped"`
}

// SeedPages inserts the seven docs when their slugs are missing.
func SeedPages(ctx context.Context) (*SeedResult, error) {
	return applySeed(ctx, false)
}

// SeedPagesOverwrite inserts missing starter pages and replaces starter pages
// that already exist, including their blocks. Other slugs are left as they are.
func SeedPagesOverwrite(ctx context.Context) (*SeedResult, error) {
	return applySeed(ctx, true)
}

func applySeed(ctx context.Context, overwrite bool) (*SeedResult, error) {
	result := &SeedResult{}
	for _, page := range seedPages() {
		if err := seedOnePage(ctx, page, result, overwrite); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func seedOnePage(ctx context.Context, page SeedPage, result *SeedResult, overwrite bool) error {
	existing, err := model.SitePageGetBySlug(ctx, page.Page.Slug)
	if err == nil && !overwrite {
		result.Skipped++
		return nil
	}
	if err != nil && !errors.Is(err, datastore.ErrNoSuchEntity) {
		return err
	}
	row := page.Page
	if err := model.PrepareSitePage(&row); err != nil {
		return err
	}
	if existing != nil {
		row.Id = existing.Id
	}
	key := datastore.NewKey(ctx, "SitePage", row.Id, 0, nil)
	blocks := append([]model.SiteBlock(nil), page.Blocks...)
	keys := make([]*datastore.Key, len(blocks))
	for i := range blocks {
		blocks[i].PageId = row.Id
		blocks[i].Id = ""
		if err := model.PrepareSiteBlock(&blocks[i]); err != nil {
			return err
		}
		keys[i] = datastore.NewKey(ctx, "SiteBlock", blocks[i].Id, 0, nil)
	}
	var oldKeys []*datastore.Key
	if existing != nil {
		oldKeys, err = datastore.NewQuery("SiteBlock").Filter("PageId =", row.Id).KeysOnly().GetAll(ctx, nil)
		if err != nil {
			return err
		}
	}
	var replaced bool
	err = datastore.RunInTransaction(ctx, func(tx context.Context) error {
		var current model.SitePage
		err := datastore.Get(tx, key, &current)
		replaced = err == nil
		if err != nil && !errors.Is(err, datastore.ErrNoSuchEntity) {
			return err
		}
		if replaced && !overwrite {
			return nil
		}
		if _, err := datastore.Put(tx, key, &row); err != nil {
			return err
		}
		if len(oldKeys) > 0 {
			if err := datastore.DeleteMulti(tx, oldKeys); err != nil {
				return err
			}
		}
		_, err = datastore.PutMulti(tx, keys, blocks)
		return err
	}, &datastore.TransactionOptions{XG: true})
	if err != nil {
		return err
	}
	switch {
	case replaced && !overwrite:
		result.Skipped++
	case replaced:
		result.Updated += 1 + len(blocks)
	default:
		result.Inserted += 1 + len(blocks)
	}
	return nil
}

func seedPagesHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	want := service.LocalBootstrapSecret()
	if want == "" {
		http.NotFound(w, r)
		return
	}
	got := r.Header.Get(bootstrapSecretHeader)
	if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var body struct {
		Overwrite bool `json:"overwrite"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	ctx := service.GetGAEContext(r.Context())
	var result *SeedResult
	var err error
	if body.Overwrite {
		result, err = SeedPagesOverwrite(ctx)
	} else {
		result, err = SeedPages(ctx)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
