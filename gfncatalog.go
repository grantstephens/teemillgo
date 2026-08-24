package teemillgo

import (
	"context"
	"net/url"
)

// GFN Catalog paths (docs/gfn-catalog.yaml) already use their documented
// /v1/gfn prefix as-is — no known prefix quirk here (unlike Drive). None of
// these methods have been exercised against the live PodOS API.

// GFNStatement is a GFN billing statement summarising fulfillment costs
// over a period.
type GFNStatement struct {
	ID               string  `json:"id"`
	Ref              string  `json:"ref"`
	Total            float64 `json:"total"`
	StartDate        string  `json:"startDate"`
	EndDate          string  `json:"endDate"`
	CreatedAt        string  `json:"createdAt"`
	FulfillmentCount int     `json:"fulfillmentCount"`
	IssuedAt         string  `json:"issuedAt,omitempty"`
}

// ListGFNStatements lists GFN billing statements available to the project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListGFNStatements(ctx context.Context) ([]GFNStatement, error) {
	var out struct {
		Statements []GFNStatement `json:"statements"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/statements"}, &out); err != nil {
		return nil, err
	}
	return out.Statements, nil
}

// GetGFNStatement retrieves a single GFN statement by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetGFNStatement(ctx context.Context, statementID string) (GFNStatement, error) {
	var out GFNStatement
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/statements/" + statementID}, &out); err != nil {
		return GFNStatement{}, err
	}
	return out, nil
}

// GFNTransaction is a charge or deduction on a GFN fulfillment statement
// line: a base product cost ("blank"), pick-and-pack fee ("fulfillment"),
// design application cost ("application"), shipping cost ("shipping"), or
// lead-time SLA deduction ("lead_time_fee").
type GFNTransaction struct {
	ID            string  `json:"id"`
	Ref           string  `json:"ref"`
	Statement     string  `json:"statement"`
	Cost          float64 `json:"cost"`
	Quantity      int     `json:"quantity"`
	Type          string  `json:"type"`
	Taxable       bool    `json:"taxable"`
	CreatedAt     string  `json:"createdAt"`
	FulfillmentID int64   `json:"fulfillmentId"`
	OrderID       int64   `json:"orderId"`
	Description   string  `json:"description"`
}

// ListGFNTransactionsRequest filters the GFN transaction list. Both fields
// are optional.
type ListGFNTransactionsRequest struct {
	StatementID   string
	FulfillmentID string
}

// ListGFNTransactions lists GFN transactions available to the project,
// optionally filtered by statement or fulfillment.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListGFNTransactions(ctx context.Context, req ListGFNTransactionsRequest) ([]GFNTransaction, error) {
	query := url.Values{}
	if req.StatementID != "" {
		query.Set("statementId", req.StatementID)
	}
	if req.FulfillmentID != "" {
		query.Set("fulfillmentId", req.FulfillmentID)
	}
	var out struct {
		Transactions []GFNTransaction `json:"transactions"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/transactions", query: query}, &out); err != nil {
		return nil, err
	}
	return out.Transactions, nil
}

// GetGFNTransaction retrieves a single GFN transaction by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetGFNTransaction(ctx context.Context, transactionID string) (GFNTransaction, error) {
	var out GFNTransaction
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/transactions/" + transactionID}, &out); err != nil {
		return GFNTransaction{}, err
	}
	return out, nil
}

// GFNFulfillment is a summary of the total GFN transaction cost for one
// order fulfillment.
type GFNFulfillment struct {
	ID          int64   `json:"id"`
	MerchantRef string  `json:"merchantRef"`
	Total       float64 `json:"total"`
	CreatedAt   string  `json:"createdAt"`
}

// ListGFNTransactionFulfillmentsRequest filters the GFN fulfillment list.
// StatementID is optional.
type ListGFNTransactionFulfillmentsRequest struct {
	StatementID string
}

// ListGFNTransactionFulfillments lists the fulfillments in the project
// that have GFN transactions, optionally filtered by statement.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListGFNTransactionFulfillments(ctx context.Context, req ListGFNTransactionFulfillmentsRequest) ([]GFNFulfillment, error) {
	query := url.Values{}
	if req.StatementID != "" {
		query.Set("statementId", req.StatementID)
	}
	var out struct {
		Fulfillments []GFNFulfillment `json:"fulfillments"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/transactions/fulfillments", query: query}, &out); err != nil {
		return nil, err
	}
	return out.Fulfillments, nil
}

// ExportGFNTransactionsRequest optionally scopes the export to a single
// statement's transactions. Leave Statement empty to export everything.
type ExportGFNTransactionsRequest struct {
	Statement string `json:"statement,omitempty"`
}

// ExportGFNTransactions exports GFN transactions as CSV. Per the spec,
// three outcomes share the 2xx range: a 200 returns the CSV body directly
// (returned as-is); a 202 means the dataset was too large and the export
// was queued for delivery by notification instead (empty body); a 204
// means the export contained no data (also empty body). Callers cannot
// distinguish 202 from 204 from the returned bytes alone — both come back
// as an empty, nil-error slice.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ExportGFNTransactions(ctx context.Context, req ExportGFNTransactionsRequest) ([]byte, error) {
	return c.doRequest(ctx, requestSpec{method: "POST", path: "/v1/gfn/transactions/export", jsonBody: req})
}

// GFNCatalogProductAttributeValue is one selectable value (e.g. "Black")
// for a GFN catalog product attribute.
type GFNCatalogProductAttributeValue struct {
	SortOrder int    `json:"sortOrder"`
	Value     string `json:"value"`
}

// GFNCatalogProductAttribute is one attribute (e.g. Colour, Size) available
// on a GFN catalog product, and the values it can take.
type GFNCatalogProductAttribute struct {
	Name      string                            `json:"name"`
	SortOrder int                               `json:"sortOrder"`
	Values    []GFNCatalogProductAttributeValue `json:"values"`
}

// GFNCatalogProductVariantRef references a variant belonging to a GFN
// catalog product. Use GetGFNCatalogVariant/ListGFNCatalogVariants for the
// full variant detail.
type GFNCatalogProductVariantRef struct {
	ID  string `json:"id"`
	Ref string `json:"ref"`
}

// GFNCatalogProduct is a base product available to print on, from the GFN
// (blank goods) catalog.
type GFNCatalogProduct struct {
	ID         string                        `json:"id"`
	Ref        string                        `json:"ref"`
	Title      string                        `json:"title"`
	StyleCode  string                        `json:"styleCode"`
	Attributes []GFNCatalogProductAttribute  `json:"attributes"`
	Variants   []GFNCatalogProductVariantRef `json:"variants"`
}

// ListGFNCatalogProductsRequest filters the GFN catalog product search.
// Search uses the documented "field:value" syntax, e.g. "styleCode:RNA1".
type ListGFNCatalogProductsRequest struct {
	Search string
}

// ListGFNCatalogProducts searches the GFN (blank goods) catalog for base
// products to print on.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListGFNCatalogProducts(ctx context.Context, req ListGFNCatalogProductsRequest) ([]GFNCatalogProduct, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	var out struct {
		Products []GFNCatalogProduct `json:"products"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/catalog/products", query: query}, &out); err != nil {
		return nil, err
	}
	return out.Products, nil
}

// GetGFNCatalogProduct retrieves a single GFN catalog product by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetGFNCatalogProduct(ctx context.Context, productID string) (GFNCatalogProduct, error) {
	var out GFNCatalogProduct
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/catalog/products/" + productID}, &out); err != nil {
		return GFNCatalogProduct{}, err
	}
	return out, nil
}

// GFNCatalogVariantProductRef references the product a GFN catalog variant
// belongs to.
type GFNCatalogVariantProductRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Ref  string `json:"ref"`
}

// GFNCatalogVariantAttribute is one attribute value (e.g. Colour: Red)
// that defines a GFN catalog variant.
type GFNCatalogVariantAttribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// GFNStockLocation is stock available at a single warehouse location.
type GFNStockLocation struct {
	Country string `json:"country"`
	Level   int    `json:"level"`
}

// GFNStock is stock availability for a GFN variant, including a per-
// location breakdown.
type GFNStock struct {
	Level     int                `json:"level"`
	Locations []GFNStockLocation `json:"locations,omitempty"`
}

// GFNCatalogVariant is a specific colour/size combination of a GFN catalog
// product.
type GFNCatalogVariant struct {
	ID         string                       `json:"id"`
	Ref        string                       `json:"ref"`
	SKU        string                       `json:"sku"`
	Product    GFNCatalogVariantProductRef  `json:"product"`
	Attributes []GFNCatalogVariantAttribute `json:"attributes"`
	Stock      GFNStock                     `json:"stock"`
}

// ListGFNCatalogVariantsRequest filters the GFN catalog variant search.
// Search uses the documented "field:value" syntax, e.g.
// "product_id:722413a4-2bc6-48d6-8564-0ea09ddd670e" or "sku:RNA1-White-XS".
type ListGFNCatalogVariantsRequest struct {
	Search string
}

// ListGFNCatalogVariants searches the GFN (blank goods) catalog for
// variants, e.g. all colour/size options for a given base product.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListGFNCatalogVariants(ctx context.Context, req ListGFNCatalogVariantsRequest) ([]GFNCatalogVariant, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	var out struct {
		Variants []GFNCatalogVariant `json:"variants"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/catalog/variants", query: query}, &out); err != nil {
		return nil, err
	}
	return out.Variants, nil
}

// GetGFNCatalogVariant retrieves a single GFN catalog variant by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetGFNCatalogVariant(ctx context.Context, variantID string) (GFNCatalogVariant, error) {
	var out GFNCatalogVariant
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/catalog/variants/" + variantID}, &out); err != nil {
		return GFNCatalogVariant{}, err
	}
	return out, nil
}

// GFNCatalogVariantStock is the stock level for a single GFN catalog
// variant, as returned by the catalog stock endpoints.
type GFNCatalogVariantStock struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	SKU        string   `json:"sku"`
	Ref        string   `json:"ref"`
	ProductRef string   `json:"productRef"`
	Stock      GFNStock `json:"stock"`
}

// ListGFNCatalogStock lists stock levels for all GFN catalog variants
// available to the project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListGFNCatalogStock(ctx context.Context) ([]GFNCatalogVariantStock, error) {
	var out struct {
		Variants []GFNCatalogVariantStock `json:"variants"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/catalog/stock"}, &out); err != nil {
		return nil, err
	}
	return out.Variants, nil
}

// GetGFNCatalogStock retrieves the stock level for a single GFN catalog
// variant by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetGFNCatalogStock(ctx context.Context, variantID string) (GFNCatalogVariantStock, error) {
	var out GFNCatalogVariantStock
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/gfn/catalog/stock/" + variantID}, &out); err != nil {
		return GFNCatalogVariantStock{}, err
	}
	return out, nil
}
