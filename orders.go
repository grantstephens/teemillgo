package teemillgo

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"mime/multipart"
	"net/url"
	"strconv"
)

// CreateOrderRequest describes the order to place for a variant created by
// CreateProduct.
type CreateOrderRequest struct {
	MerchantReference string // e.g. an upstream session/order ID, for reconciliation
	VariantRef        string
	CustomerEmail     string
	CustomerName      string
	Address1          string
	Address2          string
	City              string
	// State is required by Teemill when Country is US, CA, or AU (a
	// state/province/region name, e.g. "California"). Ignored otherwise.
	State        string
	Postcode     string
	Country      string
	Price        int    // in the smallest unit of CurrencyCode, e.g. pence for GBP
	CurrencyCode string // e.g. "GBP"
	// Items orders several variants and/or quantities at once. Leave
	// VariantRef and Price unset when using it; they are shorthand for a
	// single line with a quantity of 1.
	Items []OrderLine
}

// OrderLine is one variant and quantity within an order.
type OrderLine struct {
	VariantRef string
	Quantity   int // at least 1
	Price      int // per unit, in the smallest unit of the order's CurrencyCode
}

// OrderFulfillment is one shipment of an order. Teemill may split an order
// into several, each with its own shipping options.
type OrderFulfillment struct {
	ID              string
	ShippingMethods []ShippingMethod
}

// FulfillmentChoice is the shipping method chosen for one fulfillment.
type FulfillmentChoice struct {
	FulfillmentID    string `json:"fulfillmentId"`
	ShippingMethodID string `json:"shippingMethodId"`
}

// CreateOrderResult carries the IDs needed to confirm the order, and the
// real shipping options quoted for this specific order (destination +
// weight), so the buyer can pick one and see its real cost before paying.
type CreateOrderResult struct {
	OrderID string
	// FulfillmentID and ShippingMethods are those of the first fulfillment.
	FulfillmentID   string
	ShippingMethods []ShippingMethod
	// Fulfillments lists every fulfillment. When there is more than one,
	// confirm the order with ConfirmOrderFulfillments.
	Fulfillments []OrderFulfillment
}

// ShippingMethod is one shipping option quoted for an order, with real
// pricing — Teemill has no separate "quote" endpoint; CreateOrder itself
// is the only way to get real shipping costs for a destination.
type ShippingMethod struct {
	ID          string
	Name        string
	Description string
	CostPence   int
	DeliveryMin string // RFC3339 timestamp, as returned by Teemill
	DeliveryMax string
}

type contactInformation struct {
	Email string `json:"email"`
}

type shippingAddress struct {
	ContactName string `json:"contactName"`
	Line1       string `json:"line1"`
	Line2       string `json:"line2,omitempty"`
	City        string `json:"city"`
	// State is required by Teemill when Country is US, CA, or AU.
	State      string `json:"state,omitempty"`
	PostalCode string `json:"postalCode"`
	Country    string `json:"country"`
}

// recipientCost mirrors price, but the orders API requires amount as a
// string — confirmed live: sending it as a JSON number gets a 400
// ("the items.0.recipientCost.amount field must be a string"), unlike
// the catalog API's retailPrice.amount, which requires a number.
type recipientCost struct {
	Amount       string `json:"amount"`
	CurrencyCode string `json:"currencyCode"`
}

type orderItem struct {
	VariantRef    string        `json:"variantRef"`
	Quantity      int           `json:"quantity"`
	RecipientCost recipientCost `json:"recipientCost"`
}

// merchantReferenceMaxLen keeps merchantReference well under Teemill's
// documented 36-char create-order cap — a downstream fulfilment stage
// enforces something stricter and undocumented: an order created with a
// 66-char reference was accepted by the API (order status "new") but then
// failed fulfilment with "order's ID is too long." This margin is a
// guess, not a documented limit.
const merchantReferenceMaxLen = 20

func truncateMerchantReference(s string) string {
	runes := []rune(s)
	if len(runes) > merchantReferenceMaxLen {
		return string(runes[:merchantReferenceMaxLen])
	}
	return s
}

type createOrderBody struct {
	MerchantReference  string             `json:"merchantReference,omitempty"`
	ContactInformation contactInformation `json:"contactInformation"`
	ShippingAddress    shippingAddress    `json:"shippingAddress"`
	Items              []orderItem        `json:"items"`
}

// orderItems converts the request's lines to the API's item list.
func (req CreateOrderRequest) orderItems() ([]orderItem, error) {
	lines := req.Items
	if len(lines) == 0 {
		lines = []OrderLine{{VariantRef: req.VariantRef, Quantity: 1, Price: req.Price}}
	} else if req.VariantRef != "" || req.Price != 0 {
		return nil, fmt.Errorf("set either Items or VariantRef/Price, not both")
	}
	items := make([]orderItem, len(lines))
	for i, line := range lines {
		if line.Quantity < 1 {
			return nil, fmt.Errorf("item %d: quantity must be at least 1", i)
		}
		items[i] = orderItem{VariantRef: line.VariantRef, Quantity: line.Quantity, RecipientCost: recipientCost{
			Amount:       minorUnitsToDecimalString(line.Price),
			CurrencyCode: req.CurrencyCode,
		}}
	}
	return items, nil
}

// CreateOrder places a draft order for the given variant or Items. The order is NOT
// yet in production — call ConfirmOrder with the returned IDs to move it
// into the fulfilment pipeline.
func (c *Client) CreateOrder(ctx context.Context, req CreateOrderRequest) (CreateOrderResult, error) {
	items, err := req.orderItems()
	if err != nil {
		return CreateOrderResult{}, fmt.Errorf("teemillgo: create order: %w", err)
	}
	body := createOrderBody{
		MerchantReference:  truncateMerchantReference(req.MerchantReference),
		ContactInformation: contactInformation{Email: req.CustomerEmail},
		ShippingAddress: shippingAddress{
			ContactName: req.CustomerName,
			Line1:       req.Address1,
			Line2:       req.Address2,
			City:        req.City,
			State:       req.State,
			PostalCode:  req.Postcode,
			Country:     req.Country,
		},
		Items: items,
	}

	var respBody struct {
		ID           string `json:"id"`
		Fulfillments []struct {
			ID                       string `json:"id"`
			AvailableShippingMethods []struct {
				ID                string `json:"id"`
				Name              string `json:"name"`
				Description       string `json:"description"`
				DeliveryEstimates struct {
					Min string `json:"min"`
					Max string `json:"max"`
				} `json:"deliveryEstimates"`
				TotalPrice struct {
					Amount string `json:"amount"`
				} `json:"totalPrice"`
			} `json:"availableShippingMethods"`
		} `json:"fulfillments"`
	}
	if err := c.do(ctx, requestSpec{
		method:   "POST",
		path:     "/v1/orders",
		jsonBody: body,
	}, &respBody); err != nil {
		return CreateOrderResult{}, fmt.Errorf("teemillgo: create order: %w", err)
	}
	if len(respBody.Fulfillments) == 0 {
		return CreateOrderResult{}, fmt.Errorf("teemillgo: create order response had no fulfillment/shipping method")
	}
	fulfillments := make([]OrderFulfillment, len(respBody.Fulfillments))
	for i, f := range respBody.Fulfillments {
		if len(f.AvailableShippingMethods) == 0 {
			return CreateOrderResult{}, fmt.Errorf("teemillgo: create order response had no fulfillment/shipping method")
		}
		methods := make([]ShippingMethod, len(f.AvailableShippingMethods))
		for j, m := range f.AvailableShippingMethods {
			pence, err := decimalStringToMinorUnits(m.TotalPrice.Amount)
			if err != nil {
				return CreateOrderResult{}, fmt.Errorf("teemillgo: parse shipping method %q cost %q: %w", m.ID, m.TotalPrice.Amount, err)
			}
			methods[j] = ShippingMethod{
				ID:          m.ID,
				Name:        m.Name,
				Description: m.Description,
				CostPence:   pence,
				DeliveryMin: m.DeliveryEstimates.Min,
				DeliveryMax: m.DeliveryEstimates.Max,
			}
		}
		fulfillments[i] = OrderFulfillment{ID: f.ID, ShippingMethods: methods}
	}
	return CreateOrderResult{
		OrderID:         respBody.ID,
		FulfillmentID:   fulfillments[0].ID,
		ShippingMethods: fulfillments[0].ShippingMethods,
		Fulfillments:    fulfillments,
	}, nil
}

// minorUnitsToDecimalString is the inverse of decimalStringToMinorUnits:
// the API takes amounts in major units (e.g. "11.50").
func minorUnitsToDecimalString(amount int) string {
	return fmt.Sprintf("%d.%02d", amount/100, amount%100)
}

// decimalStringToMinorUnits converts a decimal amount string (as Teemill
// sends for shipping method prices, e.g. "11.50") to whole minor units
// (e.g. pence for GBP).
func decimalStringToMinorUnits(s string) (int, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return int(math.Round(f * 100)), nil
}

// ConfirmOrder confirms a draft order for production, using whichever
// shippingMethodID the buyer chose from CreateOrderResult.ShippingMethods.
// Without this call the order stays a draft and is never fulfilled.
func (c *Client) ConfirmOrder(ctx context.Context, orderID, fulfillmentID, shippingMethodID string) error {
	err := c.do(ctx, requestSpec{
		method: "POST",
		path:   "/v1/orders/" + orderID + "/confirm",
		jsonBody: map[string]string{
			"fulfillmentId":    fulfillmentID,
			"shippingMethodId": shippingMethodID,
		},
	}, nil)
	if err != nil {
		return fmt.Errorf("teemillgo: confirm order: %w", err)
	}
	return nil
}

// ConfirmOrderFulfillments confirms a draft order that was split into
// several fulfillments, with one shipping method chosen for each.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ConfirmOrderFulfillments(ctx context.Context, orderID string, choices []FulfillmentChoice) error {
	err := c.do(ctx, requestSpec{
		method:   "POST",
		path:     "/v1/orders/" + orderID + "/confirm",
		jsonBody: map[string][]FulfillmentChoice{"fulfillments": choices},
	}, nil)
	if err != nil {
		return fmt.Errorf("teemillgo: confirm order: %w", err)
	}
	return nil
}

// The methods below cover the remaining /v1/orders paths documented in
// docs/orders.yaml that CreateOrder/ConfirmOrder above do not: listing,
// export, bulk CSV import and its status/results, single-order lookup and
// cancellation, payment retry, and invoice download. None of these have
// been exercised against the live PodOS API.

// OrderSummary is a Teemill order as returned by GetOrder, ListOrders, and
// RetryOrderPlatformPayment.
type OrderSummary struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// ListOrdersRequest filters and paginates ListOrders. All fields are
// optional; zero values are omitted from the request.
type ListOrdersRequest struct {
	PageToken int    // 1-based page number; default 1
	PageSize  int    // default 100, max 1000
	Search    string // free text plus "key:value" filter tags, e.g. "status:paid smith@example.com"
	IDs       []string
	Statuses  []string
	Fields    string // comma-separated field list to return
	Start     string // RFC3339; which date field it filters is controlled by DateFilterType
	End       string // RFC3339
	// DateFilterType selects which date field Start/End filter on:
	// createdAt (default), updatedAt, paidAt, statusChangedAt, completedAt,
	// refundedAt, or quoteAt.
	DateFilterType string
}

// ListOrdersResult is one page of ListOrders results.
type ListOrdersResult struct {
	Orders        []OrderSummary
	NextPageToken *int // nil when there is no further page
}

// ListOrders lists orders placed on this project, paginated into
// configurable chunks.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListOrders(ctx context.Context, req ListOrdersRequest) (ListOrdersResult, error) {
	query := url.Values{}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	for _, id := range req.IDs {
		query.Add("ids", id)
	}
	for _, status := range req.Statuses {
		query.Add("statuses", status)
	}
	if req.Fields != "" {
		query.Set("fields", req.Fields)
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

	var out struct {
		Orders        []OrderSummary `json:"orders"`
		NextPageToken *int           `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/orders", query: query}, &out); err != nil {
		return ListOrdersResult{}, fmt.Errorf("teemillgo: list orders: %w", err)
	}
	return ListOrdersResult{Orders: out.Orders, NextPageToken: out.NextPageToken}, nil
}

// ExportOrdersRequest filters and scopes a CSV orders export. Start is
// required by the API; End, Search, and DateFilterType are optional
// refinements (see ListOrdersRequest for their meaning).
type ExportOrdersRequest struct {
	Start          string // RFC3339, required
	End            string // RFC3339
	Search         string
	DateFilterType string
}

// ExportOrders exports orders placed within the given range as a CSV file.
// Per the spec, two outcomes share the 2xx range: a 200 returns the CSV
// body directly (returned as-is); a 202 means the export was too large to
// return inline and was queued for delivery via a notification in the
// PodOS Dashboard instead, with a JSON {"message": ...} body in place of
// CSV. Callers cannot distinguish these two cases from the returned bytes
// alone — a 202 body will parse as JSON, not CSV.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ExportOrders(ctx context.Context, req ExportOrdersRequest) ([]byte, error) {
	query := url.Values{}
	query.Set("start", req.Start)
	if req.End != "" {
		query.Set("end", req.End)
	}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	if req.DateFilterType != "" {
		query.Set("dateFilterType", req.DateFilterType)
	}
	body, err := c.doRequest(ctx, requestSpec{method: "GET", path: "/v1/orders/export", query: query})
	if err != nil {
		return nil, fmt.Errorf("teemillgo: export orders: %w", err)
	}
	return body, nil
}

// CreateOrderImport uploads a CSV file to start an asynchronous bulk order
// import. Rows are grouped into orders by merchant reference; use the
// returned import ID with GetOrderImport/ListOrderImportGroups to track
// progress and outcomes.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) CreateOrderImport(ctx context.Context, filename string, csv []byte) (importID string, err error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return "", fmt.Errorf("teemillgo: create order import: build multipart body: %w", err)
	}
	if _, err := fw.Write(csv); err != nil {
		return "", fmt.Errorf("teemillgo: create order import: write multipart body: %w", err)
	}
	if err := mw.Close(); err != nil {
		return "", fmt.Errorf("teemillgo: create order import: close multipart body: %w", err)
	}

	var out struct {
		ImportID string `json:"importId"`
	}
	if err := c.do(ctx, requestSpec{
		method:      "POST",
		path:        "/v1/orders/imports",
		rawBody:     buf.Bytes(),
		contentType: mw.FormDataContentType(),
	}, &out); err != nil {
		return "", fmt.Errorf("teemillgo: create order import: %w", err)
	}
	return out.ImportID, nil
}

// OrderImportCounts summarizes an order import's groups by processing
// state.
type OrderImportCounts struct {
	Total      int `json:"total"`
	Pending    int `json:"pending"`
	Processing int `json:"processing"`
	Success    int `json:"success"`
	Failed     int `json:"failed"`
	Cancelled  int `json:"cancelled"`
	Completed  int `json:"completed"`
}

// OrderImport is the latest status and summary for a single bulk order
// import job. Status is one of: queued, processing, completedSuccess,
// completedPartial, completedFailed, cancelled.
type OrderImport struct {
	ImportID    string            `json:"importId"`
	Status      string            `json:"status"`
	Counts      OrderImportCounts `json:"counts"`
	CreatedAt   string            `json:"createdAt"`
	CancelledAt string            `json:"cancelledAt,omitempty"`
	StartedAt   string            `json:"startedAt,omitempty"`
	FinishedAt  string            `json:"finishedAt,omitempty"`
}

// ListOrderImportsRequest paginates ListOrderImports. Zero values are
// omitted from the request (PageSize defaults to 25 server-side, max 100).
type ListOrderImportsRequest struct {
	PageToken int
	PageSize  int
}

// ListOrderImportsResult is one page of ListOrderImports results.
type ListOrderImportsResult struct {
	Imports       []OrderImport
	NextPageToken *int
}

// ListOrderImports lists recent order imports for this project, most
// recent first.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListOrderImports(ctx context.Context, req ListOrderImportsRequest) (ListOrderImportsResult, error) {
	query := url.Values{}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}
	var out struct {
		Imports       []OrderImport `json:"imports"`
		NextPageToken *int          `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/orders/imports", query: query}, &out); err != nil {
		return ListOrderImportsResult{}, fmt.Errorf("teemillgo: list order imports: %w", err)
	}
	return ListOrderImportsResult{Imports: out.Imports, NextPageToken: out.NextPageToken}, nil
}

// GetOrderImport fetches the latest status and summary for a single order
// import.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetOrderImport(ctx context.Context, importID string) (OrderImport, error) {
	var out OrderImport
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/orders/imports/" + importID}, &out); err != nil {
		return OrderImport{}, fmt.Errorf("teemillgo: get order import: %w", err)
	}
	return out, nil
}

// OrderImportError describes one error encountered while processing an
// order import group.
type OrderImportError struct {
	Code          string `json:"code"`
	Message       string `json:"message"`
	FieldPath     string `json:"fieldPath,omitempty"`
	SKU           string `json:"sku,omitempty"`
	SuggestedFix  string `json:"suggestedFix,omitempty"`
	ReferenceCode string `json:"referenceCode,omitempty"`
}

// OrderImportGroup is one merchant-reference group (i.e. one prospective
// order) within a bulk order import, and its processing outcome. Status is
// one of: pending, processing, success, failed, cancelled.
type OrderImportGroup struct {
	ID                string `json:"id"`
	Status            string `json:"status"`
	MerchantReference string `json:"merchantReference,omitempty"`
	// ResultReference is a URI reference to the order this group created.
	// Only present when Status is "success".
	ResultReference string             `json:"resultReference,omitempty"`
	Message         string             `json:"message,omitempty"`
	RowsCount       int                `json:"rowsCount"`
	SKUs            []string           `json:"skus"`
	Errors          []OrderImportError `json:"errors"`
	CreatedAt       string             `json:"createdAt,omitempty"`
	StartedAt       string             `json:"startedAt,omitempty"`
	FinishedAt      string             `json:"finishedAt,omitempty"`
}

// ListOrderImportGroupsRequest paginates ListOrderImportGroups. Zero
// values are omitted from the request (PageSize defaults to 25
// server-side, max 100).
type ListOrderImportGroupsRequest struct {
	PageToken int
	PageSize  int
}

// ListOrderImportGroupsResult is one page of ListOrderImportGroups
// results.
type ListOrderImportGroupsResult struct {
	Groups        []OrderImportGroup
	NextPageToken *int
}

// ListOrderImportGroups lists group-level outcomes for a specific order
// import. Each group represents one order from the CSV, grouped by
// merchant reference.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListOrderImportGroups(ctx context.Context, importID string, req ListOrderImportGroupsRequest) (ListOrderImportGroupsResult, error) {
	query := url.Values{}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}
	var out struct {
		Groups        []OrderImportGroup `json:"groups"`
		NextPageToken *int               `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/orders/imports/" + importID + "/groups", query: query}, &out); err != nil {
		return ListOrderImportGroupsResult{}, fmt.Errorf("teemillgo: list order import groups: %w", err)
	}
	return ListOrderImportGroupsResult{Groups: out.Groups, NextPageToken: out.NextPageToken}, nil
}

// GetOrder fetches a single order by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetOrder(ctx context.Context, orderID string) (OrderSummary, error) {
	var out OrderSummary
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/orders/" + orderID}, &out); err != nil {
		return OrderSummary{}, err
	}
	return out, nil
}

// DeleteOrder cancels an order, if it has not yet started processing.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DeleteOrder(ctx context.Context, orderID string) error {
	if err := c.do(ctx, requestSpec{method: "DELETE", path: "/v1/orders/" + orderID}, nil); err != nil {
		return fmt.Errorf("teemillgo: delete order: %w", err)
	}
	return nil
}

// RetryOrderPlatformPayment retries a failed platform payment for an
// order, so fulfillment can proceed.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) RetryOrderPlatformPayment(ctx context.Context, orderID string) (OrderSummary, error) {
	var out OrderSummary
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/orders/" + orderID + "/retryPlatformPayment"}, &out); err != nil {
		return OrderSummary{}, fmt.Errorf("teemillgo: retry order platform payment: %w", err)
	}
	return out, nil
}

// GetOrderInvoice downloads the PDF invoice for an order.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetOrderInvoice(ctx context.Context, orderID string) ([]byte, error) {
	body, err := c.doRequest(ctx, requestSpec{method: "GET", path: "/v1/orders/" + orderID + "/invoice"})
	if err != nil {
		return nil, fmt.Errorf("teemillgo: get order invoice: %w", err)
	}
	return body, nil
}
