package pages

import "github.com/geoct826/govig/model"

type sitePageDetailResolver struct {
	id        string
	slug      string
	title     string
	lead      string
	sortOrder int32
	published bool
	nav       bool
}

func newPageDetail(p *model.SitePage) *sitePageDetailResolver {
	return &sitePageDetailResolver{
		id: p.Id, slug: p.Slug, title: p.Title, lead: p.Lead,
		sortOrder: p.SortOrder, published: p.Published, nav: p.Nav,
	}
}

func (r *sitePageDetailResolver) Id() string      { return r.id }
func (r *sitePageDetailResolver) Slug() string    { return r.slug }
func (r *sitePageDetailResolver) Title() string   { return r.title }
func (r *sitePageDetailResolver) Lead() string    { return r.lead }
func (r *sitePageDetailResolver) SortOrder() int32 { return r.sortOrder }
func (r *sitePageDetailResolver) Published() bool { return r.published }
func (r *sitePageDetailResolver) Nav() bool       { return r.nav }

type siteBlockDetailResolver struct {
	id        string
	pageId    string
	kind      string
	sortOrder int32
	published bool
	propsJson string
}

func newBlockDetail(b *model.SiteBlock) *siteBlockDetailResolver {
	return &siteBlockDetailResolver{
		id: b.Id, pageId: b.PageId, kind: kindToGraphQL(b.Kind),
		sortOrder: b.SortOrder, published: b.Published, propsJson: b.PropsJSON,
	}
}

func (r *siteBlockDetailResolver) Id() string        { return r.id }
func (r *siteBlockDetailResolver) PageId() string    { return r.pageId }
func (r *siteBlockDetailResolver) Kind() string      { return r.kind }
func (r *siteBlockDetailResolver) SortOrder() int32  { return r.sortOrder }
func (r *siteBlockDetailResolver) Published() bool   { return r.published }
func (r *siteBlockDetailResolver) PropsJson() string { return r.propsJson }

type sitePageViewResolver struct {
	page   *sitePageDetailResolver
	blocks []*siteBlockDetailResolver
}

func (r *sitePageViewResolver) Page() *sitePageDetailResolver { return r.page }
func (r *sitePageViewResolver) Blocks() []*siteBlockDetailResolver {
	return r.blocks
}

type sitePageNavResolver struct {
	slug      string
	title     string
	path      string
	sortOrder int32
}

func (r *sitePageNavResolver) Slug() string      { return r.slug }
func (r *sitePageNavResolver) Title() string     { return r.title }
func (r *sitePageNavResolver) Path() string      { return r.path }
func (r *sitePageNavResolver) SortOrder() int32  { return r.sortOrder }

type sitePageListResolver struct {
	items      []*sitePageDetailResolver
	nextCursor string
}

func (r *sitePageListResolver) Items() []*sitePageDetailResolver { return r.items }
func (r *sitePageListResolver) NextCursor() string               { return r.nextCursor }

type siteBlockPageResolver struct {
	items      []*siteBlockDetailResolver
	nextCursor string
}

func (r *siteBlockPageResolver) Items() []*siteBlockDetailResolver { return r.items }
func (r *siteBlockPageResolver) NextCursor() string                { return r.nextCursor }
