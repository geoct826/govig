package model

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"google.golang.org/appengine/v2/datastore"
)

const siteBlockKind = "SiteBlock"

const (
	BlockMarkdown = "markdown"
	BlockList     = "list"
	BlockSteps    = "steps"
	BlockHero     = "hero"
	BlockCTA      = "cta"
)

// SiteBlock is one ordered block on a CMS page.
type SiteBlock struct {
	Id        string `datastore:"ID"`
	PageId    string `datastore:"PageId"`
	Kind      string `datastore:"Kind"`
	SortOrder int32  `datastore:"SortOrder"`
	Published bool   `datastore:"Published"`
	PropsJSON string `datastore:"PropsJSON,noindex"`
}

func ValidSiteBlockKind(kind string) bool {
	switch kind {
	case BlockMarkdown, BlockList, BlockSteps, BlockHero, BlockCTA:
		return true
	default:
		return false
	}
}

func SiteBlockGet(ctx context.Context, id string) (*SiteBlock, error) {
	var row SiteBlock
	if err := getByID(ctx, siteBlockKind, id, &row); err != nil {
		return nil, err
	}
	return &row, nil
}

// PrepareSiteBlock normalizes and validates a block for save. Does not check
// that PageId exists and does not write.
func PrepareSiteBlock(block *SiteBlock) error {
	if block == nil {
		return errors.New("block required")
	}
	block.PageId = strings.TrimSpace(block.PageId)
	block.Kind = strings.TrimSpace(block.Kind)
	if block.PageId == "" || block.Kind == "" {
		return errors.New("pageId and kind are required")
	}
	if !ValidSiteBlockKind(block.Kind) {
		return errors.New("invalid block kind")
	}
	if err := ValidateSiteBlockProps(block.Kind, block.PropsJSON); err != nil {
		return err
	}
	if block.Id == "" {
		id, err := RandomID()
		if err != nil {
			return err
		}
		block.Id = id
	}
	return nil
}

func SiteBlockSave(ctx context.Context, block *SiteBlock) error {
	if err := PrepareSiteBlock(block); err != nil {
		return err
	}
	if _, err := SitePageGet(ctx, block.PageId); err != nil {
		if errors.Is(err, datastore.ErrNoSuchEntity) {
			return errors.New("page not found")
		}
		return err
	}
	return putByID(ctx, siteBlockKind, block.Id, block)
}

func SiteBlockDelete(ctx context.Context, id string) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	err := deleteByID(ctx, siteBlockKind, id)
	if errors.Is(err, datastore.ErrNoSuchEntity) {
		return nil
	}
	return err
}

func SiteBlockCountForPage(ctx context.Context, pageId string) (int, error) {
	q := datastore.NewQuery(siteBlockKind).Filter("PageId =", pageId)
	return q.Count(ctx)
}

// SiteBlocksPage returns blocks for a page ordered by SortOrder.
func SiteBlocksPage(ctx context.Context, pageId string, limit int, cursor string, publishedOnly bool) ([]*SiteBlock, string, error) {
	pageId = strings.TrimSpace(pageId)
	q := datastore.NewQuery(siteBlockKind).Filter("PageId =", pageId)
	if publishedOnly {
		q = q.Filter("Published =", true)
	}
	q = q.Order("SortOrder").Order("__key__")
	q, limit, err := ApplyPage(q, limit, cursor)
	if err != nil {
		return nil, "", err
	}
	return ReadPage[SiteBlock](q.Run(ctx), limit)
}

type MarkdownBlockProps struct {
	Body string `json:"body"`
}

type ListBlockProps struct {
	Title string   `json:"title"`
	Items []string `json:"items"`
}

type StepsBlockProps struct {
	Title string   `json:"title"`
	Steps []string `json:"steps"`
}

type HeroLinkProps struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

type HeroBlockProps struct {
	Headline  string         `json:"headline"`
	Tagline   string         `json:"tagline"`
	ImageURL  string         `json:"imageUrl,omitempty"`
	Primary   *HeroLinkProps `json:"primary,omitempty"`
	Secondary *HeroLinkProps `json:"secondary,omitempty"`
}

type CTABlockProps struct {
	Title string `json:"title"`
	Label string `json:"label"`
	Href  string `json:"href"`
}

func ValidateSiteBlockProps(kind, propsJSON string) error {
	propsJSON = strings.TrimSpace(propsJSON)
	if propsJSON == "" {
		propsJSON = "{}"
	}
	switch kind {
	case BlockMarkdown:
		var p MarkdownBlockProps
		if err := json.Unmarshal([]byte(propsJSON), &p); err != nil {
			return errors.New("invalid markdown props")
		}
		if strings.TrimSpace(p.Body) == "" {
			return errors.New("markdown body is required")
		}
	case BlockList:
		var p ListBlockProps
		if err := json.Unmarshal([]byte(propsJSON), &p); err != nil {
			return errors.New("invalid list props")
		}
		if len(p.Items) == 0 {
			return errors.New("list items are required")
		}
	case BlockSteps:
		var p StepsBlockProps
		if err := json.Unmarshal([]byte(propsJSON), &p); err != nil {
			return errors.New("invalid steps props")
		}
		if len(p.Steps) == 0 {
			return errors.New("steps are required")
		}
	case BlockHero:
		var p HeroBlockProps
		if err := json.Unmarshal([]byte(propsJSON), &p); err != nil {
			return errors.New("invalid hero props")
		}
		if strings.TrimSpace(p.Headline) == "" {
			return errors.New("hero headline is required")
		}
		if err := validateOptionalLink(p.Primary); err != nil {
			return err
		}
		if err := validateOptionalLink(p.Secondary); err != nil {
			return err
		}
	case BlockCTA:
		var p CTABlockProps
		if err := json.Unmarshal([]byte(propsJSON), &p); err != nil {
			return errors.New("invalid cta props")
		}
		if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Label) == "" || strings.TrimSpace(p.Href) == "" {
			return errors.New("cta title, label, and href are required")
		}
	default:
		return errors.New("invalid block kind")
	}
	return nil
}

func validateOptionalLink(link *HeroLinkProps) error {
	if link == nil {
		return nil
	}
	if strings.TrimSpace(link.Label) == "" || strings.TrimSpace(link.Href) == "" {
		return errors.New("hero link needs label and href")
	}
	return nil
}
