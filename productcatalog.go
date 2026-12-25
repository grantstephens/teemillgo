package teemillgo

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Application is a design application (artwork placement) on a product
// variant.
type Application struct {
	Technology string             `json:"technology"`
	Placement  string             `json:"placement"`
	Src        string             `json:"src"`
	Mockup     *ApplicationMockup `json:"mockup,omitempty"`
}

// ApplicationMockup is the rendered mockup for a design application.
type ApplicationMockup struct {
	File    string `json:"file"`
	Preview string `json:"preview"`
}

// CreateProductRequest describes a one-off catalog product to create from
// a GFN base product, e.g. for a single buyer's custom-artwork order.
type CreateProductRequest struct {
	GFNProductRef string
	Title         string
	Size          string
	Colour        string
	Price         int           // in the smallest unit of CurrencyCode, e.g. pence for GBP
	CurrencyCode  string        // e.g. "GBP"
	Applications  []Application // empty if no artwork is being applied
}

type price struct {
	Amount       float64 `json:"amount"`
	CurrencyCode string  `json:"currencyCode"`
}

type productAttribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type createProductVariantBody struct {
	Attributes   []productAttribute `json:"attributes"`
	RetailPrice  price              `json:"retailPrice"`
	Applications []Application      `json:"applications,omitempty"`
}

type createProductBody struct {
	GFNProductRef string                     `json:"gfnProductRef"`
	Title         string                     `json:"title"`
	Variants      []createProductVariantBody `json:"variants"`
}

// CreateProductResult carries the new variant's ref (for CreateOrder) and,
// if artwork was applied, the URL of Teemill's rendered mockup — the
// product photo with the artwork actually printed on it.
type CreateProductResult struct {
	VariantRef       string
	MockupPreviewURL string // empty if no artwork was applied
}

// CreateProduct creates a one-variant catalog product from a GFN base
// product, applying artwork if req.Applications is non-empty. The response
// already includes a rendered mockup of the artwork applied to the
// product — no separate render step needed.
func (c *Client) CreateProduct(ctx context.Context, req CreateProductRequest) (CreateProductResult, error) {
	body := createProductBody{
		GFNProductRef: req.GFNProductRef,
		Title:         req.Title,
		Variants: []createProductVariantBody{
			{
				Attributes: []productAttribute{
					{Name: "Size", Value: req.Size},
					{Name: "Colour", Value: req.Colour},
				},
				RetailPrice:  price{Amount: float64(req.Price) / 100, CurrencyCode: req.CurrencyCode},
				Applications: req.Applications,
			},
		},
	}

	var respBody struct {
		Variants []struct {
			Ref          string `json:"ref"`
			Applications []struct {
				Mockup struct {
					Preview string `json:"preview"`
				} `json:"mockup"`
			} `json:"applications"`
		} `json:"variants"`
	}
	if err := c.do(ctx, requestSpec{
		method:   "POST",
		path:     "/v1/catalog/products",
		jsonBody: body,
	}, &respBody); err != nil {
		return CreateProductResult{}, fmt.Errorf("teemillgo: create product: %w", err)
	}
	if len(respBody.Variants) == 0 {
		return CreateProductResult{}, fmt.Errorf("teemillgo: create product response had no variants")
	}
	variant := respBody.Variants[0]
	result := CreateProductResult{VariantRef: variant.Ref}
	if len(variant.Applications) > 0 {
		result.MockupPreviewURL = variant.Applications[0].Mockup.Preview
	}
	return result, nil
}

// The remaining Product Catalog operations below (everything except
// CreateProduct above) are ported directly from docs/product-catalog.yaml
// and have not been exercised against the live PodOS API. Response types
// are deliberately lean (id/ref plus the handful of fields most callers
// need) rather than exhaustive mirrors of every schema property — extend
// them as real usage demands more fields. List query structs likewise
// expose a practical subset of the spec's (often 15+) optional filters,
// not every one.

// CatalogPrice is a monetary amount with currency, used for retail and sale
// prices on catalog products and variants.
type CatalogPrice struct {
	Amount       float64 `json:"amount"`
	CurrencyCode string  `json:"currencyCode"`
}

// CatalogAttribute is a name/value pair (e.g. Size: XL) used to scope an
// application set record, or as part of a variant update, to specific
// attribute values.
type CatalogAttribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// CatalogMetaField is a key/value pair storing additional information on a
// product or variant.
type CatalogMetaField struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// CatalogLicense identifies the license required to manufacture, sell, or
// distribute a product.
type CatalogLicense struct {
	ID        string `json:"id"`
	ExpiresAt string `json:"expiresAt"` // date, e.g. "2027-01-01"
}

// CatalogSEOMetadataUpdate is the SEO metadata accepted by UpdateProduct and
// BulkUpdateProducts. NoIndex is *bool (rather than bool) so that an
// explicit false can be distinguished from "not set" — a nil pointer is
// omitted from the request, while a non-nil pointer to false is sent as
// false on the wire.
type CatalogSEOMetadataUpdate struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	NoIndex     *bool  `json:"noIndex,omitempty"`
}

// CatalogProduct is a catalog product listing returned by the Product
// Catalog list/get/update endpoints.
type CatalogProduct struct {
	ID          string         `json:"id"`
	Ref         string         `json:"ref"`
	Title       string         `json:"title"`
	Description string         `json:"description,omitempty"`
	StyleCode   string         `json:"styleCode,omitempty"`
	Enabled     bool           `json:"enabled"`
	Images      []CatalogImage `json:"images,omitempty"`
	CreatedAt   string         `json:"createdAt,omitempty"`
	UpdatedAt   string         `json:"updatedAt,omitempty"`
}

// CatalogImage is a product photo (as opposed to an Application's rendered
// artwork mockup) attached to a catalog product or variant. VariantIDs is
// empty for a product-level image and populated for a variant-level one.
type CatalogImage struct {
	ID         string   `json:"id"`
	Src        string   `json:"src"`
	Alt        string   `json:"alt,omitempty"`
	SortOrder  int      `json:"sortOrder"`
	VariantIDs []string `json:"variantIds,omitempty"`
}

// ListProductsRequest filters and paginates ListProducts. All fields are
// optional; zero values are omitted from the request.
type ListProductsRequest struct {
	Search string
	// SortBy is a list of fields to sort by, each prefixed with '+'
	// (ascending) or '-' (descending), e.g. "-createdAt".
	SortBy         []string
	PageToken      int    // 1-based page number; default 1
	PageSize       int    // default 10, max 100
	Start          string // ISO 8601; start of the date range filter
	End            string // ISO 8601; end of the date range filter
	DateFilterType string // "createdAt" or "updatedAt"; default "createdAt"
	MinRetailPrice float64
	MaxRetailPrice float64
	CreatedBefore  string // ISO 8601
	CreatedAfter   string // ISO 8601
	UpdatedBefore  string // ISO 8601
	UpdatedAfter   string // ISO 8601
}

func (req ListProductsRequest) query() url.Values {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	for _, s := range req.SortBy {
		query.Add("sortBy", s)
	}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}
	if req.Start != "" {
		query.Set("start", req.Start)
	}
	if req.End != "" {
		query.Set("end", req.End)
	}
	if req.DateFilterType != "" {
		query.Set("dateFilterType", req.DateFilterType)
	}
	if req.MinRetailPrice != 0 {
		query.Set("minRetailPrice", strconv.FormatFloat(req.MinRetailPrice, 'f', -1, 64))
	}
	if req.MaxRetailPrice != 0 {
		query.Set("maxRetailPrice", strconv.FormatFloat(req.MaxRetailPrice, 'f', -1, 64))
	}
	if req.CreatedBefore != "" {
		query.Set("createdBefore", req.CreatedBefore)
	}
	if req.CreatedAfter != "" {
		query.Set("createdAfter", req.CreatedAfter)
	}
	if req.UpdatedBefore != "" {
		query.Set("updatedBefore", req.UpdatedBefore)
	}
	if req.UpdatedAfter != "" {
		query.Set("updatedAfter", req.UpdatedAfter)
	}
	return query
}

// ListProductsResult is one page of ListProducts (or BulkUpdateProducts)
// results.
type ListProductsResult struct {
	Products      []CatalogProduct
	NextPageToken *int // nil when there is no further page
}

// ListProducts lists all store listing products attached to the project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListProducts(ctx context.Context, req ListProductsRequest) (ListProductsResult, error) {
	var out struct {
		Products      []CatalogProduct `json:"products"`
		NextPageToken *int             `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/products", query: req.query()}, &out); err != nil {
		return ListProductsResult{}, fmt.Errorf("teemillgo: list products: %w", err)
	}
	return ListProductsResult{Products: out.Products, NextPageToken: out.NextPageToken}, nil
}

// BulkUpdateProductVariant updates or adds one variant as part of a
// BulkProductUpdate.
type BulkUpdateProductVariant struct {
	Attributes  []CatalogAttribute `json:"attributes"`
	RetailPrice CatalogPrice       `json:"retailPrice"`
	SalePrice   *CatalogPrice      `json:"salePrice,omitempty"`
	Barcode     string             `json:"barcode,omitempty"`
	ShopifyID   *int               `json:"shopifyId,omitempty"`
}

// BulkProductUpdate is one product's update within a BulkUpdateProducts
// request. ID is required; all other fields are applied only if set.
// Enabled, IncludeInDataFeeds, ShowSaleBadge, and SEOMetadata.NoIndex are
// *bool (rather than bool) so that an explicit false can be distinguished
// from "not set" — a nil pointer is omitted from the request, while a
// non-nil pointer to false is sent as false on the wire.
type BulkProductUpdate struct {
	ID                         string                     `json:"id"`
	Title                      string                     `json:"title,omitempty"`
	Description                string                     `json:"description,omitempty"`
	Enabled                    *bool                      `json:"enabled,omitempty"`
	Brand                      string                     `json:"brand,omitempty"`
	SEOMetadata                *CatalogSEOMetadataUpdate  `json:"seoMetadata,omitempty"`
	TargetSearchPhrase         string                     `json:"targetSearchPhrase,omitempty"`
	TargetSearchPhraseSynonyms []string                   `json:"targetSearchPhraseSynonyms,omitempty"`
	Tags                       []string                   `json:"tags,omitempty"`
	Variants                   []BulkUpdateProductVariant `json:"variants,omitempty"`
	IncludeInDataFeeds         *bool                      `json:"includeInDataFeeds,omitempty"`
	ShopifyID                  *int                       `json:"shopifyId,omitempty"`
	ShowSaleBadge              *bool                      `json:"showSaleBadge,omitempty"`
	License                    *CatalogLicense            `json:"license,omitempty"`
}

// BulkUpdateProductsRequest updates a batch of products in one request.
type BulkUpdateProductsRequest struct {
	Products []BulkProductUpdate `json:"products"`
}

// BulkUpdateProducts updates catalog products for the given project in
// bulk.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) BulkUpdateProducts(ctx context.Context, req BulkUpdateProductsRequest) (ListProductsResult, error) {
	var out struct {
		Products      []CatalogProduct `json:"products"`
		NextPageToken *int             `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "PATCH", path: "/v1/catalog/products", jsonBody: req}, &out); err != nil {
		return ListProductsResult{}, fmt.Errorf("teemillgo: bulk update products: %w", err)
	}
	return ListProductsResult{Products: out.Products, NextPageToken: out.NextPageToken}, nil
}

// BulkDeleteProducts deletes catalog products for the given project in
// bulk, by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) BulkDeleteProducts(ctx context.Context, productIDs []string) error {
	body := struct {
		Products []string `json:"products"`
	}{Products: productIDs}
	if err := c.do(ctx, requestSpec{method: "DELETE", path: "/v1/catalog/products", jsonBody: body}, nil); err != nil {
		return fmt.Errorf("teemillgo: bulk delete products: %w", err)
	}
	return nil
}

// GetProduct fetches a single catalog product by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetProduct(ctx context.Context, productID string) (CatalogProduct, error) {
	var out CatalogProduct
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/products/" + productID}, &out); err != nil {
		return CatalogProduct{}, err
	}
	return out, nil
}

// DeleteProduct deletes a single catalog product by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DeleteProduct(ctx context.Context, productID string) error {
	if err := c.do(ctx, requestSpec{method: "DELETE", path: "/v1/catalog/products/" + productID}, nil); err != nil {
		return fmt.Errorf("teemillgo: delete product: %w", err)
	}
	return nil
}

// CatalogProductVariantUpdate describes one variant to create or update on a
// product via UpdateProduct's Variants field, matching the spec's
// CreateProductVariant shape.
type CatalogProductVariantUpdate struct {
	Attributes   []CatalogAttribute `json:"attributes"`
	RetailPrice  CatalogPrice       `json:"retailPrice"`
	SalePrice    *CatalogPrice      `json:"salePrice,omitempty"`
	SKU          string             `json:"sku,omitempty"`
	Applications []Application      `json:"applications,omitempty"`
	Barcode      string             `json:"barcode,omitempty"`
	ShopifyID    *int               `json:"shopifyId,omitempty"`
	Metafields   []CatalogMetaField `json:"metafields,omitempty"`
}

// UpdateProductRequest describes an update to apply to a single product.
// Only the fields provided will be modified. Enabled, IncludeInDataFeeds,
// ShowSaleBadge, and SEOMetadata.NoIndex are *bool (rather than bool) so
// that an explicit false can be distinguished from "not set" — a nil
// pointer is omitted from the request, while a non-nil pointer to false is
// sent as false on the wire.
type UpdateProductRequest struct {
	GFNProductRef              string                        `json:"gfnProductRef,omitempty"`
	Title                      string                        `json:"title,omitempty"`
	Description                string                        `json:"description,omitempty"`
	Enabled                    *bool                         `json:"enabled,omitempty"`
	Slug                       string                        `json:"slug,omitempty"`
	Brand                      string                        `json:"brand,omitempty"`
	SEOMetadata                *CatalogSEOMetadataUpdate     `json:"seoMetadata,omitempty"`
	TargetSearchPhrase         string                        `json:"targetSearchPhrase,omitempty"`
	TargetSearchPhraseSynonyms []string                      `json:"targetSearchPhraseSynonyms,omitempty"`
	Tags                       []string                      `json:"tags,omitempty"`
	InternalTags               []string                      `json:"internalTags,omitempty"`
	Variants                   []CatalogProductVariantUpdate `json:"variants,omitempty"`
	IncludeInDataFeeds         *bool                         `json:"includeInDataFeeds,omitempty"`
	ShopifyID                  *int                          `json:"shopifyId,omitempty"`
	ShowSaleBadge              *bool                         `json:"showSaleBadge,omitempty"`
	License                    *CatalogLicense               `json:"license,omitempty"`
}

// UpdateProduct updates a product by ID. Only the fields set on req are
// modified.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) UpdateProduct(ctx context.Context, productID string, req UpdateProductRequest) (CatalogProduct, error) {
	var out CatalogProduct
	if err := c.do(ctx, requestSpec{method: "PATCH", path: "/v1/catalog/products/" + productID, jsonBody: req}, &out); err != nil {
		return CatalogProduct{}, fmt.Errorf("teemillgo: update product: %w", err)
	}
	return out, nil
}

// ExportProductsRequest filters and scopes a CSV products export.
type ExportProductsRequest struct {
	Search          string
	Start           string // ISO 8601
	End             string // ISO 8601
	DateFilterType  string // "createdAt" or "updatedAt"
	MinRetailPrice  float64
	MaxRetailPrice  float64
	MarketplaceCode string // export in the listing format for this marketplace code
}

// ExportProducts exports the project's products and variants as a CSV file.
// Per the spec, two outcomes share the 2xx range: a 200 returns the CSV
// body directly (returned as-is); a 202 means the dataset was too large and
// the export was queued for delivery by notification instead, and the
// response body is a small JSON status object rather than CSV. Callers
// cannot distinguish the two from the returned bytes alone — check whether
// the body looks like CSV or a JSON {"message":...} object.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ExportProducts(ctx context.Context, req ExportProductsRequest) ([]byte, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	if req.Start != "" {
		query.Set("start", req.Start)
	}
	if req.End != "" {
		query.Set("end", req.End)
	}
	if req.DateFilterType != "" {
		query.Set("dateFilterType", req.DateFilterType)
	}
	if req.MinRetailPrice != 0 {
		query.Set("minRetailPrice", strconv.FormatFloat(req.MinRetailPrice, 'f', -1, 64))
	}
	if req.MaxRetailPrice != 0 {
		query.Set("maxRetailPrice", strconv.FormatFloat(req.MaxRetailPrice, 'f', -1, 64))
	}
	if req.MarketplaceCode != "" {
		query.Set("marketplaceCode", req.MarketplaceCode)
	}
	body, err := c.doRequest(ctx, requestSpec{method: "GET", path: "/v1/catalog/products/export", query: query})
	if err != nil {
		return nil, fmt.Errorf("teemillgo: export products: %w", err)
	}
	return body, nil
}

// ImportProducts initiates a product import from a CSV file, given as a
// base64 data URL (e.g. "data:text/csv;base64,..."). The result is
// delivered asynchronously as a notification within the dashboard; this
// call only returns the import ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ImportProducts(ctx context.Context, csvDataURL string) (string, error) {
	var out struct {
		ImportID string `json:"importId"`
	}
	if err := c.do(ctx, requestSpec{
		method:      "POST",
		path:        "/v1/catalog/products/import",
		rawBody:     []byte(csvDataURL),
		contentType: "text/plain; charset=utf-8",
	}, &out); err != nil {
		return "", fmt.Errorf("teemillgo: import products: %w", err)
	}
	return out.ImportID, nil
}

// SEOOptimiseProductsRequest identifies products to AI SEO optimise, and
// optionally restricts the update to specific fields.
type SEOOptimiseProductsRequest struct {
	IDs    []string `json:"ids,omitempty"`
	Fields []string `json:"fields,omitempty"`
}

// AISEOOptimiseProducts queues the given products for AI SEO optimisation
// and returns a status message. The optimisation itself runs
// asynchronously.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) AISEOOptimiseProducts(ctx context.Context, req SEOOptimiseProductsRequest) (string, error) {
	var out struct {
		Message string `json:"message"`
	}
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/catalog/products/ai-seo-optimise", jsonBody: req}, &out); err != nil {
		return "", fmt.Errorf("teemillgo: AI SEO optimise products: %w", err)
	}
	return out.Message, nil
}

// AutoMerchProductsRequest identifies products to AI auto merchandise
// (SEO optimisation plus mockups, colours, and other merchandising
// properties). IDs is required.
type AutoMerchProductsRequest struct {
	IDs    []string `json:"ids"`
	Fields []string `json:"fields,omitempty"`
}

// AutoMerchProducts queues the given products for AI auto merchandising and
// returns a status message. Auto merchandising runs asynchronously.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) AutoMerchProducts(ctx context.Context, req AutoMerchProductsRequest) (string, error) {
	var out struct {
		Message string `json:"message"`
	}
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/catalog/products/auto-merch", jsonBody: req}, &out); err != nil {
		return "", fmt.Errorf("teemillgo: auto merch products: %w", err)
	}
	return out.Message, nil
}

// DuplicateProductsRequest identifies products to duplicate and the
// projects to duplicate them to. IDs and Projects are required.
// SkipExisting is *bool (rather than bool) so that an explicit false can be
// distinguished from "not set" — a nil pointer is omitted from the
// request, while a non-nil pointer to false is sent as false on the wire.
type DuplicateProductsRequest struct {
	IDs          []string `json:"ids"`
	Projects     []string `json:"projects"`
	SkipExisting *bool    `json:"skipExisting,omitempty"`
}

// DuplicateProduct queues the given products for duplication into the given
// target projects and returns a status message. Duplication runs
// asynchronously.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DuplicateProduct(ctx context.Context, req DuplicateProductsRequest) (string, error) {
	var out struct {
		Message string `json:"message"`
	}
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/catalog/products/duplicate", jsonBody: req}, &out); err != nil {
		return "", fmt.Errorf("teemillgo: duplicate product: %w", err)
	}
	return out.Message, nil
}

// ListVariantsRequest filters and paginates ListVariants. All fields are
// optional; zero values are omitted from the request.
type ListVariantsRequest struct {
	Search    string
	PageToken int // 1-based page number; default 1
	PageSize  int // default 100, max 1000
}

// ListVariantsResult is one page of ListVariants results.
type ListVariantsResult struct {
	Variants      []CatalogVariant
	NextPageToken *int // nil when there is no further page
}

// ListVariants lists all variants that belong to enabled products attached
// to the project.
func (c *Client) ListVariants(ctx context.Context, req ListVariantsRequest) (ListVariantsResult, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}

	var out struct {
		Variants      []CatalogVariant `json:"variants"`
		NextPageToken *int             `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/variants", query: query}, &out); err != nil {
		return ListVariantsResult{}, fmt.Errorf("teemillgo: list variants: %w", err)
	}
	return ListVariantsResult{Variants: out.Variants, NextPageToken: out.NextPageToken}, nil
}

// CatalogVariant is a variant of a catalog product. Unlike CatalogProduct,
// variants have no "enabled" concept in the PodOS API — a product is either
// enabled or not, and its variants are always available once the product is.
type CatalogVariant struct {
	ID           string                   `json:"id"`
	Ref          string                   `json:"ref"`
	SKU          string                   `json:"sku,omitempty"`
	Product      CatalogVariantProductRef `json:"product,omitempty"`
	Attributes   []CatalogAttribute       `json:"attributes,omitempty"`
	RetailPrice  CatalogPrice             `json:"retailPrice,omitempty"`
	SalePrice    *CatalogPrice            `json:"salePrice,omitempty"`
	Applications []Application            `json:"applications,omitempty"`
	Images       []CatalogImage           `json:"images,omitempty"`
	CreatedAt    string                   `json:"createdAt,omitempty"`
	UpdatedAt    string                   `json:"updatedAt,omitempty"`
}

// CatalogVariantProductRef is the parent product reference embedded on a
// variant. ListVariants' search=product_id:<id> filter is not reliable
// (confirmed live: identical results regardless of the requested
// product_id), so callers that need variants scoped to one product must
// filter client-side using this field rather than trusting the query.
type CatalogVariantProductRef struct {
	ID  string `json:"id"`
	Ref string `json:"ref"`
}

// GetVariant fetches a single catalog variant by ID.
func (c *Client) GetVariant(ctx context.Context, variantID string) (CatalogVariant, error) {
	var out CatalogVariant
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/variants/" + variantID}, &out); err != nil {
		return CatalogVariant{}, err
	}
	return out, nil
}

// CatalogApplicationTechnology is a print or application technology
// available for use on catalog products.
type CatalogApplicationTechnology struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

// ListApplicationTechnologiesRequest paginates
// ListApplicationTechnologies. All fields are optional; zero values are
// omitted from the request.
type ListApplicationTechnologiesRequest struct {
	PageToken int // 1-based page number; default 1
	PageSize  int // default 100, max 1000
}

// ListApplicationTechnologies lists all design application technologies
// available to the project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListApplicationTechnologies(ctx context.Context, req ListApplicationTechnologiesRequest) ([]CatalogApplicationTechnology, error) {
	query := url.Values{}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}

	var out struct {
		ApplicationTechnologies []CatalogApplicationTechnology `json:"applicationTechnologies"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/applications/technologies", query: query}, &out); err != nil {
		return nil, fmt.Errorf("teemillgo: list application technologies: %w", err)
	}
	return out.ApplicationTechnologies, nil
}

// CatalogApplicationSetRecord links a set of attribute values (e.g.
// Size: XL) to the design applications that should be used for variants
// matching those values. An empty Attributes list applies to all variants.
type CatalogApplicationSetRecord struct {
	Attributes   []CatalogAttribute `json:"attributes"`
	Applications []Application      `json:"applications"`
}

// CatalogApplicationSet is a set of application records that defines which
// design applications are applied to which variants.
type CatalogApplicationSet struct {
	ID          string                        `json:"id"`
	Ref         string                        `json:"ref"`
	Name        string                        `json:"name"`
	Description string                        `json:"description,omitempty"`
	Width       float64                       `json:"width"`
	Height      float64                       `json:"height"`
	DPI         float64                       `json:"dpi"`
	Records     []CatalogApplicationSetRecord `json:"records"`
	CreatedAt   string                        `json:"createdAt,omitempty"`
	UpdatedAt   string                        `json:"updatedAt,omitempty"`
}

// ListApplicationSetsRequest filters and paginates ListApplicationSets. All
// fields are optional; zero values are omitted from the request.
type ListApplicationSetsRequest struct {
	Search    string
	PageToken int // 1-based page number; default 1
	PageSize  int // default 10, max 100
}

// ListApplicationSetsResult is one page of ListApplicationSets results.
type ListApplicationSetsResult struct {
	ApplicationSets []CatalogApplicationSet
	NextPageToken   *int // nil when there is no further page
}

// ListApplicationSets lists all application sets that belong to the
// project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListApplicationSets(ctx context.Context, req ListApplicationSetsRequest) (ListApplicationSetsResult, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}

	var out struct {
		ApplicationSets []CatalogApplicationSet `json:"applicationSets"`
		NextPageToken   *int                    `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/applications/sets", query: query}, &out); err != nil {
		return ListApplicationSetsResult{}, fmt.Errorf("teemillgo: list application sets: %w", err)
	}
	return ListApplicationSetsResult{ApplicationSets: out.ApplicationSets, NextPageToken: out.NextPageToken}, nil
}

// CreateApplicationSetRequest describes a new application set. Name,
// Width, Height, DPI, and Records are required; Records must have at least
// one entry.
type CreateApplicationSetRequest struct {
	Name        string                        `json:"name"`
	Description string                        `json:"description,omitempty"`
	Width       float64                       `json:"width"`
	Height      float64                       `json:"height"`
	DPI         float64                       `json:"dpi"`
	Records     []CatalogApplicationSetRecord `json:"records"`
}

// CreateApplicationSet creates a new application set.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) CreateApplicationSet(ctx context.Context, req CreateApplicationSetRequest) (CatalogApplicationSet, error) {
	var out CatalogApplicationSet
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/catalog/applications/sets", jsonBody: req}, &out); err != nil {
		return CatalogApplicationSet{}, fmt.Errorf("teemillgo: create application set: %w", err)
	}
	return out, nil
}

// GetApplicationSet fetches a single application set by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetApplicationSet(ctx context.Context, applicationSetID string) (CatalogApplicationSet, error) {
	var out CatalogApplicationSet
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/applications/sets/" + applicationSetID}, &out); err != nil {
		return CatalogApplicationSet{}, err
	}
	return out, nil
}

// UpdateApplicationSetRequest describes an update to apply to an
// application set. Only the fields provided will be modified.
type UpdateApplicationSetRequest struct {
	Name        string                        `json:"name,omitempty"`
	Description string                        `json:"description,omitempty"`
	Width       float64                       `json:"width,omitempty"`
	Height      float64                       `json:"height,omitempty"`
	DPI         float64                       `json:"dpi,omitempty"`
	Records     []CatalogApplicationSetRecord `json:"records,omitempty"`
}

// UpdateApplicationSet updates an existing application set.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) UpdateApplicationSet(ctx context.Context, applicationSetID string, req UpdateApplicationSetRequest) (CatalogApplicationSet, error) {
	var out CatalogApplicationSet
	if err := c.do(ctx, requestSpec{method: "PATCH", path: "/v1/catalog/applications/sets/" + applicationSetID, jsonBody: req}, &out); err != nil {
		return CatalogApplicationSet{}, fmt.Errorf("teemillgo: update application set: %w", err)
	}
	return out, nil
}

// DeleteApplicationSet deletes an existing application set.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DeleteApplicationSet(ctx context.Context, applicationSetID string) error {
	if err := c.do(ctx, requestSpec{method: "DELETE", path: "/v1/catalog/applications/sets/" + applicationSetID}, nil); err != nil {
		return fmt.Errorf("teemillgo: delete application set: %w", err)
	}
	return nil
}

// CatalogApplicationGroup is a named group of design applications that can
// be reused across multiple products — particularly useful for DTF
// transfers where the same transfer can be used across multiple products
// or variants.
type CatalogApplicationGroup struct {
	ID        string `json:"id"`
	Ref       string `json:"ref"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// ListApplicationGroupsRequest filters and paginates ListApplicationGroups.
// All fields are optional; zero values are omitted from the request.
type ListApplicationGroupsRequest struct {
	// Search supports field-specific filters like 'uuid:<id>',
	// 'name:"application group name"'.
	Search    string
	PageToken int // 1-based page number; default 1
	PageSize  int // default 100, max 1000
}

// ListApplicationGroupsResult is one page of ListApplicationGroups results.
type ListApplicationGroupsResult struct {
	ApplicationGroups []CatalogApplicationGroup
	NextPageToken     *int // nil when there is no further page
}

// ListApplicationGroups lists all application groups that belong to the
// project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListApplicationGroups(ctx context.Context, req ListApplicationGroupsRequest) (ListApplicationGroupsResult, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}

	var out struct {
		ApplicationGroups []CatalogApplicationGroup `json:"applicationGroups"`
		NextPageToken     *int                      `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/applications/groups", query: query}, &out); err != nil {
		return ListApplicationGroupsResult{}, fmt.Errorf("teemillgo: list application groups: %w", err)
	}
	return ListApplicationGroupsResult{ApplicationGroups: out.ApplicationGroups, NextPageToken: out.NextPageToken}, nil
}

// CreateApplicationGroup creates a new application group with the given
// name.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) CreateApplicationGroup(ctx context.Context, name string) (CatalogApplicationGroup, error) {
	body := struct {
		Name string `json:"name"`
	}{Name: name}
	var out CatalogApplicationGroup
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/catalog/applications/groups", jsonBody: body}, &out); err != nil {
		return CatalogApplicationGroup{}, fmt.Errorf("teemillgo: create application group: %w", err)
	}
	return out, nil
}

// GetApplicationGroup fetches a single application group by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetApplicationGroup(ctx context.Context, applicationGroupID string) (CatalogApplicationGroup, error) {
	var out CatalogApplicationGroup
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/applications/groups/" + applicationGroupID}, &out); err != nil {
		return CatalogApplicationGroup{}, err
	}
	return out, nil
}

// UpdateApplicationGroup renames an existing application group.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) UpdateApplicationGroup(ctx context.Context, applicationGroupID string, name string) (CatalogApplicationGroup, error) {
	body := struct {
		Name string `json:"name,omitempty"`
	}{Name: name}
	var out CatalogApplicationGroup
	if err := c.do(ctx, requestSpec{method: "PATCH", path: "/v1/catalog/applications/groups/" + applicationGroupID, jsonBody: body}, &out); err != nil {
		return CatalogApplicationGroup{}, fmt.Errorf("teemillgo: update application group: %w", err)
	}
	return out, nil
}

// DeleteApplicationGroup deletes an existing application group.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DeleteApplicationGroup(ctx context.Context, applicationGroupID string) error {
	if err := c.do(ctx, requestSpec{method: "DELETE", path: "/v1/catalog/applications/groups/" + applicationGroupID}, nil); err != nil {
		return fmt.Errorf("teemillgo: delete application group: %w", err)
	}
	return nil
}

// CatalogAnalyticsItem is analytics data for a product including revenue,
// sales, traffic, and conversion metrics.
type CatalogAnalyticsItem struct {
	ID             string  `json:"id"`
	Sales          float64 `json:"sales"`
	Traffic        float64 `json:"traffic"`
	ConversionRate float64 `json:"conversionRate"`
	BasketRate     float64 `json:"basketRate"`
	Revenue        float64 `json:"revenue"`
}

// ListCatalogAnalyticsRequest filters and paginates ListCatalogAnalytics.
// All fields are optional; zero values are omitted from the request. This
// exposes a practical subset of the spec's many optional filters (which
// also include min/max revenue, sales, basket %, and traffic, plus
// created/updated before/after) — extend as needed.
type ListCatalogAnalyticsRequest struct {
	// Search supports field-specific filters like 'createdBy:<id>',
	// 'productType:<id>', 'tags:<tag>', 'internalTags:<tag>',
	// 'inDataFeeds:true', 'aiGenerated:false'.
	Search string
	// SortBy is a list of fields to sort by, each prefixed with '+'
	// (ascending) or '-' (descending).
	SortBy             []string
	PageToken          int    // 1-based page number; default 1
	PageSize           int    // default 100, max 1000
	DateRangeStartDate string // ISO 8601
	DateRangeEndDate   string // ISO 8601
}

// ListCatalogAnalytics lists all product analytics items for the project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListCatalogAnalytics(ctx context.Context, req ListCatalogAnalyticsRequest) ([]CatalogAnalyticsItem, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	for _, s := range req.SortBy {
		query.Add("sortBy", s)
	}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}
	if req.DateRangeStartDate != "" {
		query.Set("dateRangeStartDate", req.DateRangeStartDate)
	}
	if req.DateRangeEndDate != "" {
		query.Set("dateRangeEndDate", req.DateRangeEndDate)
	}

	var out struct {
		Analytics []CatalogAnalyticsItem `json:"analytics"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/analytics", query: query}, &out); err != nil {
		return nil, fmt.Errorf("teemillgo: list catalog analytics: %w", err)
	}
	return out.Analytics, nil
}

// ExportCatalogAnalyticsRequest filters and scopes a CSV product analytics
// export. This exposes a practical subset of the spec's many optional
// filters — extend as needed.
type ExportCatalogAnalyticsRequest struct {
	Search             string
	SortBy             []string
	DateRangeStartDate string // ISO 8601
	DateRangeEndDate   string // ISO 8601
}

// ExportCatalogAnalytics exports all products with analytics data as a CSV
// file. Per the spec, two outcomes share the 2xx range: a 200 returns the
// CSV body directly (returned as-is); a 202 means the dataset was too large
// and the export was queued for delivery by notification instead, and the
// response body is a small JSON status object rather than CSV. Callers
// cannot distinguish the two from the returned bytes alone — check whether
// the body looks like CSV or a JSON {"message":...} object.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ExportCatalogAnalytics(ctx context.Context, req ExportCatalogAnalyticsRequest) ([]byte, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	for _, s := range req.SortBy {
		query.Add("sortBy", s)
	}
	if req.DateRangeStartDate != "" {
		query.Set("dateRangeStartDate", req.DateRangeStartDate)
	}
	if req.DateRangeEndDate != "" {
		query.Set("dateRangeEndDate", req.DateRangeEndDate)
	}
	body, err := c.doRequest(ctx, requestSpec{method: "GET", path: "/v1/catalog/analytics/export", query: query})
	if err != nil {
		return nil, fmt.Errorf("teemillgo: export catalog analytics: %w", err)
	}
	return body, nil
}

// CatalogRecommendationAction is a specific action that can be taken to
// implement a CatalogRecommendation.
type CatalogRecommendationAction struct {
	ID        string  `json:"id"`
	Ref       string  `json:"ref"`
	Title     string  `json:"title"`
	Impact    string  `json:"impact"` // "high", "medium", or "low"
	TaskRef   *string `json:"taskRef"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// CatalogRecommendation is an AI-generated recommendation for improving
// product performance.
type CatalogRecommendation struct {
	ID             string                        `json:"id"`
	Ref            string                        `json:"ref"`
	Reason         string                        `json:"reason"`
	Recommendation string                        `json:"recommendation"`
	Priority       string                        `json:"priority"` // "high", "medium", or "low"
	Actions        []CatalogRecommendationAction `json:"actions"`
	CreatedAt      string                        `json:"createdAt"`
	UpdatedAt      string                        `json:"updatedAt"`
}

// CatalogAnalyticsSummary is an AI-generated summary of product analytics
// with actionable recommendations.
type CatalogAnalyticsSummary struct {
	Summary         string                  `json:"summary"`
	Recommendations []CatalogRecommendation `json:"recommendations"`
	CreatedAt       string                  `json:"createdAt"`
	UpdatedAt       string                  `json:"updatedAt"`
}

// GetCatalogAnalyticsSummary gets the AI-generated summary of product
// analytics for the project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetCatalogAnalyticsSummary(ctx context.Context) (CatalogAnalyticsSummary, error) {
	var out CatalogAnalyticsSummary
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/analytics/summary"}, &out); err != nil {
		return CatalogAnalyticsSummary{}, fmt.Errorf("teemillgo: get catalog analytics summary: %w", err)
	}
	return out, nil
}

// CatalogProductType is a type of product available in the catalog (e.g.
// Printed T-Shirt, Embroidered Hoodie).
type CatalogProductType struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ListProductTypesRequest paginates ListProductTypes. All fields are
// optional; zero values are omitted from the request.
type ListProductTypesRequest struct {
	PageToken int // 1-based page number; default 1
	PageSize  int // default 100, max 1000
}

// ListProductTypesResult is one page of ListProductTypes results.
type ListProductTypesResult struct {
	ProductTypes  []CatalogProductType
	NextPageToken *int // nil when there is no further page
}

// ListProductTypes lists the product types used by the project's catalog.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListProductTypes(ctx context.Context, req ListProductTypesRequest) (ListProductTypesResult, error) {
	query := url.Values{}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}

	var out struct {
		ProductTypes  []CatalogProductType `json:"productTypes"`
		NextPageToken *int                 `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/product-types", query: query}, &out); err != nil {
		return ListProductTypesResult{}, fmt.Errorf("teemillgo: list product types: %w", err)
	}
	return ListProductTypesResult{ProductTypes: out.ProductTypes, NextPageToken: out.NextPageToken}, nil
}

// CatalogCreatorAvatar holds a product creator's avatar image URLs. Either
// field may be null (empty string) if no avatar is set.
type CatalogCreatorAvatar struct {
	Thumbnail string `json:"thumbnail"`
	Original  string `json:"original"`
}

// CatalogCreator is a user who has created one or more products for the
// project.
type CatalogCreator struct {
	ID       string               `json:"id"`
	Username string               `json:"username"`
	Avatar   CatalogCreatorAvatar `json:"avatar"`
}

// ListCreatorsRequest paginates ListCreators. All fields are optional;
// zero values are omitted from the request.
type ListCreatorsRequest struct {
	PageToken int // 1-based page number; default 1
	PageSize  int // default 100, max 1000
}

// ListCreators lists all the unique users that have created products for
// the project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListCreators(ctx context.Context, req ListCreatorsRequest) ([]CatalogCreator, error) {
	query := url.Values{}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}

	var out struct {
		Creators []CatalogCreator `json:"creators"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/catalog/creators", query: query}, &out); err != nil {
		return nil, fmt.Errorf("teemillgo: list creators: %w", err)
	}
	return out.Creators, nil
}
