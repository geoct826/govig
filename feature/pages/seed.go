package pages

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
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
	Skipped  int `json:"skipped"`
}

// SeedPages inserts the seven docs when their slugs are missing.
func SeedPages(ctx context.Context) (*SeedResult, error) {
	result := &SeedResult{}
	for _, page := range seedPages() {
		if err := seedOnePage(ctx, page, result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func seedOnePage(ctx context.Context, page SeedPage, result *SeedResult) error {
	_, err := model.SitePageGetBySlug(ctx, page.Page.Slug)
	if err == nil {
		result.Skipped++
		return nil
	}
	if !errors.Is(err, datastore.ErrNoSuchEntity) {
		return err
	}
	row := page.Page
	if err := model.SitePageSave(ctx, &row); err != nil {
		return err
	}
	result.Inserted++
	for _, block := range page.Blocks {
		b := block
		b.PageId = row.Id
		b.Id = ""
		if err := model.SiteBlockSave(ctx, &b); err != nil {
			return err
		}
		result.Inserted++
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
	result, err := SeedPages(service.GetGAEContext(r.Context()))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
