package teemillgo

import "context"

// All methods in this file are prefixed Ecommerce to avoid colliding with
// orders.go's CreateOrder/ConfirmOrder — the Ecommerce API has its own,
// separate /api/v1/orders surface (PodOS's storefront/shop API), distinct
// from the Orders API used by drive.go/productcatalog.go's custom-artwork
// flow.
//
// Ecommerce paths in docs/ecommerce.yaml already include their real
// /api/v1 prefix (unlike Drive, there's no known prefix quirk here) — used
// as-is. None of these methods have been exercised against the live PodOS
// API.
//
// IMPORTANT SECURITY SCHEME MISMATCH: docs/ecommerce.yaml declares
// BearerAuth (Authorization: Bearer <token>), but Client.do() sends the
// same raw Authorization: <apiKey> header as all other API families
// (drive.go, orders.go, productcatalog.go), matching their api-key schemes.
// This is a known mismatch. If/when these methods are first exercised
// against the live API, expect 401 responses if PodOS enforces the Bearer
// prefix. Resolving it would require either a per-family auth override on
// Client/requestSpec, or a caller-supplied token that already includes the
// "Bearer " prefix.

// EcommerceAttribute is a name/value attribute (e.g. Colour, Size) that
// defines a product variant.
type EcommerceAttribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// EcommercePrice is an amount in a given currency.
type EcommercePrice struct {
	Amount       string `json:"amount"`
	CurrencyCode string `json:"currencyCode"`
}

// EcommerceVariant is a specific colour/size combination of a storefront
// product.
type EcommerceVariant struct {
	ID          string               `json:"id"`
	Ref         string               `json:"ref"`
	SKU         string               `json:"sku"`
	Attributes  []EcommerceAttribute `json:"attributes"`
	RetailPrice EcommercePrice       `json:"retailPrice"`
}

// EcommerceProduct is a storefront product available for purchase.
type EcommerceProduct struct {
	ID        string             `json:"id"`
	Title     string             `json:"title"`
	StyleCode string             `json:"styleCode"`
	Variants  []EcommerceVariant `json:"variants"`
}

// ListEcommerceProducts lists all products available for purchase on the
// storefront.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListEcommerceProducts(ctx context.Context) ([]EcommerceProduct, error) {
	var out struct {
		Products []EcommerceProduct `json:"products"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/api/v1/products"}, &out); err != nil {
		return nil, err
	}
	return out.Products, nil
}

// GetEcommerceVariant retrieves a single storefront variant by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetEcommerceVariant(ctx context.Context, variantID string) (EcommerceVariant, error) {
	var out EcommerceVariant
	if err := c.do(ctx, requestSpec{method: "GET", path: "/api/v1/variants/" + variantID}, &out); err != nil {
		return EcommerceVariant{}, err
	}
	return out, nil
}

// EcommerceCollection is a storefront product collection.
type EcommerceCollection struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// ListEcommerceCollections lists storefront collections.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListEcommerceCollections(ctx context.Context) ([]EcommerceCollection, error) {
	var out struct {
		Collections []EcommerceCollection `json:"collections"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/api/v1/collections"}, &out); err != nil {
		return nil, err
	}
	return out.Collections, nil
}

// EcommerceContactInformation is used only for courier tracking/updates on
// an Ecommerce order.
type EcommerceContactInformation struct {
	Email string `json:"email"`
	Phone string `json:"phone,omitempty"`
}

// EcommerceAddress is a shipping or billing address for an Ecommerce
// order.
type EcommerceAddress struct {
	ContactName string `json:"contactName,omitempty"`
	Company     string `json:"company,omitempty"`
	Line1       string `json:"line1,omitempty"`
	Line2       string `json:"line2,omitempty"`
	City        string `json:"city,omitempty"`
	PostalCode  string `json:"postalCode,omitempty"`
	Country     string `json:"country,omitempty"`
	State       string `json:"state,omitempty"`
}

// EcommerceOrderItemRequest is one line item in a CreateEcommerceOrder
// request.
type EcommerceOrderItemRequest struct {
	VariantRef string `json:"variantRef"`
	Quantity   int    `json:"quantity"`
}

// CreateEcommerceOrderRequest describes a new order for one or more
// storefront variants.
type CreateEcommerceOrderRequest struct {
	ContactInformation EcommerceContactInformation `json:"contactInformation"`
	ShippingAddress    EcommerceAddress            `json:"shippingAddress"`
	Items              []EcommerceOrderItemRequest `json:"items"`
}

// EcommerceOrderLineItem is one line item on an Ecommerce order, as
// returned by the API (i.e. priced and titled).
type EcommerceOrderLineItem struct {
	Title      string `json:"title"`
	Quantity   int    `json:"quantity"`
	UnitPrice  string `json:"unitPrice"`
	TotalPrice string `json:"totalPrice"`
}

// EcommerceOrder is a storefront order, including contact details,
// addresses, line items, and pricing.
type EcommerceOrder struct {
	ID                 string                      `json:"id"`
	Status             string                      `json:"status"`
	ContactInformation EcommerceContactInformation `json:"contactInformation"`
	ShippingAddress    EcommerceAddress            `json:"shippingAddress"`
	BillingAddress     EcommerceAddress            `json:"billingAddress"`
	CurrencyCode       string                      `json:"currencyCode"`
	TotalPrice         string                      `json:"totalPrice"`
	Items              []EcommerceOrderLineItem    `json:"items"`
}

// ListEcommerceOrders lists orders placed through the storefront.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListEcommerceOrders(ctx context.Context) ([]EcommerceOrder, error) {
	var out struct {
		Orders []EcommerceOrder `json:"orders"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/api/v1/orders"}, &out); err != nil {
		return nil, err
	}
	return out.Orders, nil
}

// CreateEcommerceOrder places a new draft order for the given variants.
// Call ConfirmEcommerceOrder to move it into production.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) CreateEcommerceOrder(ctx context.Context, req CreateEcommerceOrderRequest) (EcommerceOrder, error) {
	var out EcommerceOrder
	if err := c.do(ctx, requestSpec{method: "POST", path: "/api/v1/orders", jsonBody: req}, &out); err != nil {
		return EcommerceOrder{}, err
	}
	return out, nil
}

// GetEcommerceOrder retrieves a single Ecommerce order by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetEcommerceOrder(ctx context.Context, orderID string) (EcommerceOrder, error) {
	var out EcommerceOrder
	if err := c.do(ctx, requestSpec{method: "GET", path: "/api/v1/orders/" + orderID}, &out); err != nil {
		return EcommerceOrder{}, err
	}
	return out, nil
}

// ConfirmEcommerceOrderRequest carries the billing address (and, if
// applicable, a payment confirmation token) needed to confirm a draft
// Ecommerce order.
type ConfirmEcommerceOrderRequest struct {
	BillingAddress      EcommerceAddress `json:"billingAddress"`
	ConfirmationTokenID string           `json:"confirmationTokenId,omitempty"`
}

// ConfirmEcommerceOrder confirms a draft Ecommerce order for production.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ConfirmEcommerceOrder(ctx context.Context, orderID string, req ConfirmEcommerceOrderRequest) (EcommerceOrder, error) {
	var out EcommerceOrder
	err := c.do(ctx, requestSpec{
		method:   "POST",
		path:     "/api/v1/orders/" + orderID + "/confirm",
		jsonBody: req,
	}, &out)
	if err != nil {
		return EcommerceOrder{}, err
	}
	return out, nil
}

// GetEcommerceOrderInvoice downloads the PDF invoice for an Ecommerce
// order.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetEcommerceOrderInvoice(ctx context.Context, orderID string) ([]byte, error) {
	return c.doRequest(ctx, requestSpec{method: "GET", path: "/api/v1/orders/" + orderID + "/invoice"})
}

// EcommerceCustomProductApplication is a design application (print
// technology, placement, and design file) to apply to a custom product.
type EcommerceCustomProductApplication struct {
	Technology string `json:"technology,omitempty"`
	Placement  string `json:"placement"`
	Src        string `json:"src"`
}

// CreateCustomProductRequest describes a new custom product to create from
// a base product in the custom product catalog.
type CreateCustomProductRequest struct {
	BaseProductRef string                              `json:"baseProductRef"`
	Title          string                              `json:"title"`
	Description    string                              `json:"description,omitempty"`
	Slug           string                              `json:"slug,omitempty"`
	Colours        []string                            `json:"colours,omitempty"`
	Applications   []EcommerceCustomProductApplication `json:"applications,omitempty"`
	RetailPrice    float64                             `json:"retailPrice"`
	Customisable   bool                                `json:"customisable,omitempty"`
}

// EcommerceCustomProductVariant is a variant of a created custom product.
type EcommerceCustomProductVariant struct {
	ID          string               `json:"id"`
	Attributes  []EcommerceAttribute `json:"attributes"`
	RetailPrice float64              `json:"retailPrice"`
}

// EcommerceCustomProduct is a custom product created from a base product
// with specific design applications and variant options.
type EcommerceCustomProduct struct {
	ID           string                          `json:"id"`
	Title        string                          `json:"title"`
	Slug         string                          `json:"slug"`
	Customisable bool                            `json:"customisable"`
	Variants     []EcommerceCustomProductVariant `json:"variants"`
}

// CreateCustomProduct creates a new custom product based on a given base
// product, with the variants and design applications provided. Use
// ListCustomProductCatalog/GetCustomProductCatalogEntry to find a base
// product to reference.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) CreateCustomProduct(ctx context.Context, req CreateCustomProductRequest) (EcommerceCustomProduct, error) {
	var out EcommerceCustomProduct
	err := c.do(ctx, requestSpec{
		method:   "POST",
		path:     "/api/v1/custom-products",
		jsonBody: req,
	}, &out)
	if err != nil {
		return EcommerceCustomProduct{}, err
	}
	return out, nil
}

// EcommerceCustomProductCatalogEntry is a summary of a product available
// in the custom product catalog, as returned by ListCustomProductCatalog.
type EcommerceCustomProductCatalogEntry struct {
	ID        string `json:"id"`
	Ref       string `json:"ref"`
	Title     string `json:"title"`
	StyleCode string `json:"styleCode"`
}

// ListCustomProductCatalog lists products available to use as a base for
// customisation.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListCustomProductCatalog(ctx context.Context) ([]EcommerceCustomProductCatalogEntry, error) {
	var out struct {
		Products []EcommerceCustomProductCatalogEntry `json:"products"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/api/v1/custom-products/catalog"}, &out); err != nil {
		return nil, err
	}
	return out.Products, nil
}

// EcommerceCustomProductCatalogVariant is a variant of a custom product
// catalog entry, showing its available design application options.
type EcommerceCustomProductCatalogVariant struct {
	ID         string               `json:"id"`
	Attributes []EcommerceAttribute `json:"attributes"`
}

// EcommerceCustomProductCatalogProduct is the full detail of a custom
// product catalog entry, including its available variants — used to pick
// a baseProductRef, colours, and applications for CreateCustomProduct.
type EcommerceCustomProductCatalogProduct struct {
	ID        string                                 `json:"id"`
	Ref       string                                 `json:"ref"`
	Title     string                                 `json:"title"`
	StyleCode string                                 `json:"styleCode"`
	Variants  []EcommerceCustomProductCatalogVariant `json:"variants"`
}

// GetCustomProductCatalogEntry retrieves the full detail of a single
// product from the custom product catalog.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetCustomProductCatalogEntry(ctx context.Context, productID string) (EcommerceCustomProductCatalogProduct, error) {
	var out EcommerceCustomProductCatalogProduct
	err := c.do(ctx, requestSpec{
		method: "GET",
		path:   "/api/v1/custom-products/catalog/" + productID,
	}, &out)
	if err != nil {
		return EcommerceCustomProductCatalogProduct{}, err
	}
	return out, nil
}
