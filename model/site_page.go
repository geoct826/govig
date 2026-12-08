package model

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"google.golang.org/appengine/v2/datastore"
)

const sitePageKind = "SitePage"

// Single-segment slug: lowercase letters, digits, hyphens.
var sitePageSlugRE = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// SitePage is one CMS page (Home docs and later custom pages).
type SitePage struct {
	Id        string `datastore:"ID"`
	Slug      string `datastore:"Slug"`
	Title     string `datastore:"Title,noindex"`
	Lead      string `datastore:"Lead,noindex"`
	SortOrder int32  `datastore:"SortOrder"`
	Published bool   `datastore:"Published"`
	Nav       bool   `datastore:"Nav"`
}

func NormalizeSitePageSlug(slug string) string {
	return strings.TrimSpace(strings.ToLower(slug))
}

func ValidSitePageSlug(slug string) bool {
	return sitePageSlugRE.MatchString(slug)
}

// Roots that CMS slugs must not use (exact or root-…).
// Shell: govig, with legacy routes under admin and account. Backend/static: graphql, tasks, assets.
// (_local cannot be a slug: ValidSitePageSlug disallows underscores.)
var reservedSitePageRoots = []string{"govig", "admin", "account", "graphql", "tasks", "assets"}

// ReservedSitePageSlug is true for roots listed in reservedSitePageRoots.
func ReservedSitePageSlug(slug string) bool {
	slug = NormalizeSitePageSlug(slug)
	switch slug {
	case "app", "index", "404":
		return true
	}
	for _, root := range reservedSitePageRoots {
		if slug == root || strings.HasPrefix(slug, root+"-") {
			return true
		}
	}
	return false
}

// SitePageSlugFromPath maps a URL path to a CMS slug ("/" → "home").
func SitePageSlugFromPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path == "/" {
		return "home"
	}
	path = strings.TrimPrefix(path, "/")
	if strings.Contains(path, "/") {
		return ""
	}
	return NormalizeSitePageSlug(path)
}

// PrepareSitePage normalizes and validates a page for save. Does not write.
func PrepareSitePage(page *SitePage) error {
	if page == nil {
		return errors.New("page required")
	}
	page.Slug = NormalizeSitePageSlug(page.Slug)
	page.Title = strings.TrimSpace(page.Title)
	page.Lead = strings.TrimSpace(page.Lead)
	if page.Slug == "" || page.Title == "" {
		return errors.New("slug and title are required")
	}
	if !ValidSitePageSlug(page.Slug) {
		return errors.New("slug must be a single lowercase segment")
	}
	if ReservedSitePageSlug(page.Slug) {
		return errors.New("slug is reserved")
	}
	if page.Id == "" {
		page.Id = page.Slug
	}
	return nil
}

func SitePageGet(ctx context.Context, id string) (*SitePage, error) {
	var row SitePage
	if err := getByID(ctx, sitePageKind, id, &row); err != nil {
		return nil, err
	}
	return &row, nil
}

func SitePageGetBySlug(ctx context.Context, slug string) (*SitePage, error) {
	slug = NormalizeSitePageSlug(slug)
	if slug == "" {
		return nil, datastore.ErrNoSuchEntity
	}
	q := datastore.NewQuery(sitePageKind).Filter("Slug =", slug).Limit(1)
	var rows []SitePage
	keys, err := q.GetAll(ctx, &rows)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, datastore.ErrNoSuchEntity
	}
	rows[0].Id = keys[0].StringID()
	return &rows[0], nil
}

func SitePageSave(ctx context.Context, page *SitePage) error {
	if err := PrepareSitePage(page); err != nil {
		return err
	}
	existing, err := SitePageGetBySlug(ctx, page.Slug)
	if err == nil && existing.Id != page.Id {
		return errors.New("slug already in use")
	}
	if err != nil && !errors.Is(err, datastore.ErrNoSuchEntity) {
		return err
	}
	return putByID(ctx, sitePageKind, page.Id, page)
}

func SitePageDelete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	n, err := SiteBlockCountForPage(ctx, id)
	if err != nil {
		return err
	}
	if n > 0 {
		return errors.New("page still has blocks")
	}
	err = deleteByID(ctx, sitePageKind, id)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil
	}
	return err
}

// SitePagesPage returns pages ordered by SortOrder then key.
func SitePagesPage(ctx context.Context, limit int, cursor string) ([]*SitePage, string, error) {
	q := datastore.NewQuery(sitePageKind).Order("SortOrder").Order("__key__")
	q, limit, err := ApplyPage(q, limit, cursor)
	if err != nil {
		return nil, "", err
	}
	return ReadPage[SitePage](q.Run(ctx), limit)
}

// PublishedSitePageSlugs lists public CMS routes for the web export.
func PublishedSitePageSlugs(ctx context.Context) ([]string, error) {
	var rows []SitePage
	_, err := datastore.NewQuery(sitePageKind).Filter("Published =", true).GetAll(ctx, &rows)
	if err != nil {
		return nil, err
	}
	slugs := make([]string, 0, len(rows))
	for _, row := range rows {
		slugs = append(slugs, row.Slug)
	}
	return slugs, nil
}

// SitePagesNav returns published pages with Nav set, ordered for the public rail.
func SitePagesNav(ctx context.Context) ([]*SitePage, error) {
	q := datastore.NewQuery(sitePageKind).
		Filter("Published =", true).
		Filter("Nav =", true).
		Order("SortOrder").
		Order("__key__")
	var rows []SitePage
	keys, err := q.GetAll(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := make([]*SitePage, len(rows))
	for i := range rows {
		rows[i].Id = keys[i].StringID()
		out[i] = &rows[i]
	}
	return out, nil
}
