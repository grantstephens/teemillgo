package teemillgo

// Pickfaces paths (docs/pickfaces.yaml) already use their documented
// /v1/pickfaces prefix as-is — no known prefix quirk here (unlike Drive).
// None of these methods have been exercised against the live PodOS API.

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// PickfaceZone is the warehouse zone a pickface belongs to.
type PickfaceZone struct {
	ID   string `json:"id"`
	Ref  string `json:"ref"`
	Name string `json:"name"`
}

// PickfaceContainerTypeRef references the container type of a pickface.
// Use ListPickfaceContainerTypes for the full container type detail.
type PickfaceContainerTypeRef struct {
	ID  string `json:"id"`
	Ref string `json:"ref"`
}

// PickfaceIssueRef references the open issue on a pickface, if any.
type PickfaceIssueRef struct {
	ID  string `json:"id"`
	Ref string `json:"ref"`
}

// PickfaceLog is a log entry recording an action performed on a pickface
// (e.g. pick, restock, adjustment).
type PickfaceLog struct {
	ID        string `json:"id"`
	UserRef   string `json:"userRef"`
	Action    string `json:"action"`
	Reason    string `json:"reason"`
	CreatedAt string `json:"createdAt"`
}

// PickfaceVariantAttribute is one attribute value (e.g. Colour: Red)
// describing a variant's stock held in a pickface.
type PickfaceVariantAttribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// PickfaceContentMetadata is descriptive metadata for one variant's stock
// held in a pickface.
type PickfaceContentMetadata struct {
	Title      string                     `json:"title"`
	SKU        string                     `json:"sku"`
	VariantSKU string                     `json:"variantSku,omitempty"`
	FrontImage string                     `json:"frontImage,omitempty"`
	BackImage  string                     `json:"backImage,omitempty"`
	Attributes []PickfaceVariantAttribute `json:"attributes,omitempty"`
}

// PickfaceContentQuantity is the stock quantity breakdown for one variant
// held in a pickface.
type PickfaceContentQuantity struct {
	Total     int `json:"total"`
	Available int `json:"available"`
	Reserved  int `json:"reserved"`
	ZWip      int `json:"ZWip"`
}

// PickfaceContent is one variant's stock held in a pickface.
type PickfaceContent struct {
	VariantRef     string                   `json:"variantRef"`
	OwnerProjectID string                   `json:"ownerProjectId"`
	Quantity       PickfaceContentQuantity  `json:"quantity"`
	Metadata       *PickfaceContentMetadata `json:"metadata"`
}

// Pickface is a warehouse storage location for stock, with information
// about its contents, fullness, and container type.
type Pickface struct {
	ID                       string                   `json:"id"`
	Ref                      string                   `json:"ref"`
	Barcode                  string                   `json:"barcode"`
	Zone                     *PickfaceZone            `json:"zone"`
	Code                     string                   `json:"code"`
	Enabled                  bool                     `json:"enabled"`
	MixedContents            bool                     `json:"mixedContents"`
	Bulk                     bool                     `json:"bulk"`
	ContainerType            PickfaceContainerTypeRef `json:"containerType"`
	Fullness                 float64                  `json:"fullness"`
	LastPicked               *PickfaceLog             `json:"lastPicked"`
	LastRestocked            *PickfaceLog             `json:"lastRestocked"`
	Issue                    *PickfaceIssueRef        `json:"issue"`
	Contents                 []PickfaceContent        `json:"contents"`
	DistanceFromLabelPrinter float64                  `json:"distanceFromLabelPrinter"`
}

// CreatePickfaceRequest describes a new warehouse pickface (storage
// location). Location and ContainerTypeID are required.
type CreatePickfaceRequest struct {
	Location                 string  `json:"location"`
	Name                     string  `json:"name,omitempty"`
	ContainerTypeID          string  `json:"containerTypeId"`
	Bulk                     bool    `json:"bulk,omitempty"`
	MixedContents            bool    `json:"mixedContents,omitempty"`
	ZoneID                   string  `json:"zoneId,omitempty"`
	DistanceFromLabelPrinter float64 `json:"distanceFromLabelPrinter,omitempty"`
}

// CreatePickface creates a new warehouse pickface.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) CreatePickface(ctx context.Context, req CreatePickfaceRequest) (Pickface, error) {
	var out Pickface
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/pickfaces", jsonBody: req}, &out); err != nil {
		return Pickface{}, fmt.Errorf("teemillgo: create pickface: %w", err)
	}
	return out, nil
}

// ListPickfacesRequest filters and paginates ListPickfaces. All fields are
// optional; zero values are omitted from the request.
type ListPickfacesRequest struct {
	Search string // filters by pickface code
	// SortBy is a list of fields to sort by, each prefixed with '+'
	// (ascending) or '-' (descending), e.g. "-available", "+code".
	SortBy       []string
	PageToken    int    // 1-based page number; default 1
	PageSize     int    // default 100, max 1000
	UpdatedStart string // ISO 8601; start of the updatedAt filter range
	UpdatedEnd   string // ISO 8601; end of the updatedAt filter range
}

// ListPickfacesResult is one page of ListPickfaces (or SuggestPickfaces)
// results.
type ListPickfacesResult struct {
	Pickfaces     []Pickface
	NextPageToken *int // nil when there is no further page
	Total         int  // total pickfaces matching the given filters
}

// pickfaceListResponse is the shared JSON response envelope decoded by
// ListPickfaces, BulkUpdatePickfaces, and SuggestPickfaces.
type pickfaceListResponse struct {
	Pickfaces     []Pickface `json:"pickfaces"`
	NextPageToken *int       `json:"nextPageToken"`
	Total         int        `json:"total"`
}

// ListPickfaces lists pickfaces paginated into chunks. Pickfaces contain
// useful information such as the items they contain and their level of
// fullness.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListPickfaces(ctx context.Context, req ListPickfacesRequest) (ListPickfacesResult, error) {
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
	if req.UpdatedStart != "" {
		query.Set("updatedStart", req.UpdatedStart)
	}
	if req.UpdatedEnd != "" {
		query.Set("updatedEnd", req.UpdatedEnd)
	}

	var out pickfaceListResponse
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/pickfaces", query: query}, &out); err != nil {
		return ListPickfacesResult{}, fmt.Errorf("teemillgo: list pickfaces: %w", err)
	}
	return ListPickfacesResult{Pickfaces: out.Pickfaces, NextPageToken: out.NextPageToken, Total: out.Total}, nil
}

// BulkPickfaceUpdate is one pickface's update within a BulkUpdatePickfaces
// request. ID is required; all other fields are applied only if set.
// Enabled, MixedContents, and Bulk are *bool (rather than bool) so that an
// explicit false can be distinguished from "not set" — a nil pointer is
// omitted from the request, while a non-nil pointer to false is sent as
// false on the wire.
type BulkPickfaceUpdate struct {
	ID                       string  `json:"id"`
	Name                     string  `json:"name,omitempty"`
	Enabled                  *bool   `json:"enabled,omitempty"`
	MixedContents            *bool   `json:"mixedContents,omitempty"`
	Bulk                     *bool   `json:"bulk,omitempty"`
	ContainerTypeID          string  `json:"containerTypeId,omitempty"`
	ZoneID                   string  `json:"zoneId,omitempty"`
	DistanceFromLabelPrinter float64 `json:"distanceFromLabelPrinter,omitempty"`
}

// BulkUpdatePickfacesRequest updates a batch of pickfaces in one request.
type BulkUpdatePickfacesRequest struct {
	Pickfaces []BulkPickfaceUpdate `json:"pickfaces"`
}

// BulkUpdatePickfaces updates pickfaces in bulk.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) BulkUpdatePickfaces(ctx context.Context, req BulkUpdatePickfacesRequest) (ListPickfacesResult, error) {
	var out pickfaceListResponse
	if err := c.do(ctx, requestSpec{method: "PATCH", path: "/v1/pickfaces", jsonBody: req}, &out); err != nil {
		return ListPickfacesResult{}, fmt.Errorf("teemillgo: bulk update pickfaces: %w", err)
	}
	return ListPickfacesResult{Pickfaces: out.Pickfaces, NextPageToken: out.NextPageToken, Total: out.Total}, nil
}

// GetPickface fetches a single pickface by ID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetPickface(ctx context.Context, pickfaceID string) (Pickface, error) {
	var out Pickface
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/pickfaces/" + pickfaceID}, &out); err != nil {
		return Pickface{}, err
	}
	return out, nil
}

// PickfaceQuantityOperation applies a relative or absolute change to a
// stock quantity: Operation is "add", "subtract", or "set", and Value is
// the amount to apply.
type PickfaceQuantityOperation struct {
	Operation string `json:"operation"`
	Value     int    `json:"value"`
}

// PickfaceContentQuantityUpdate updates one variant's stock quantities on
// a pickface as part of UpdatePickfaceRequest.Contents. Available accepts
// either a plain int (an absolute value — handy for setting the same
// value across multiple variants in one request) or a
// PickfaceQuantityOperation (add/subtract/set relative to the current
// value), matching the spec's oneOf[integer, object] shape for this
// field; ZWip always takes a PickfaceQuantityOperation.
type PickfaceContentQuantityUpdate struct {
	Available any                        `json:"available,omitempty"`
	ZWip      *PickfaceQuantityOperation `json:"ZWip,omitempty"`
}

// PickfaceContentUpdate updates the stock held for one variant on a
// pickface, as part of UpdatePickfaceRequest.Contents.
type PickfaceContentUpdate struct {
	VariantRef string                        `json:"variantRef"`
	Quantity   PickfaceContentQuantityUpdate `json:"quantity"`
}

// UpdatePickfaceRequest describes an update to apply to a pickface.
// Enabled is always required by the API; all other fields are applied
// only if set. MixedContents and Bulk are *bool (rather than bool) so that
// an explicit false can be distinguished from "not set" — a nil pointer is
// omitted from the request, while a non-nil pointer to false is sent as
// false on the wire.
type UpdatePickfaceRequest struct {
	// Enabled is always sent, and its Go zero value is false. If you leave
	// it unset — e.g. when building an UpdatePickfaceRequest only to touch
	// Contents for a stock-only update — this call will also silently
	// disable the pickface as a side effect. You MUST set Enabled
	// explicitly (typically to true) on every call.
	Enabled                  bool                    `json:"enabled"`
	ContainerTypeID          string                  `json:"containerTypeId,omitempty"`
	ZoneID                   string                  `json:"zoneId,omitempty"`
	MixedContents            *bool                   `json:"mixedContents,omitempty"`
	Bulk                     *bool                   `json:"bulk,omitempty"`
	Name                     string                  `json:"name,omitempty"`
	DistanceFromLabelPrinter float64                 `json:"distanceFromLabelPrinter,omitempty"`
	Contents                 []PickfaceContentUpdate `json:"contents,omitempty"`
	// PurchaseOrderID is the purchase order related to the stock being
	// added to or subtracted from the pickface via Contents.
	PurchaseOrderID string `json:"purchaseOrderId,omitempty"`
}

// UpdatePickface updates a single pickface: its config, container/zone
// assignment, and/or contents (stock quantities).
//
// req.Enabled is always sent and defaults to its Go zero value (false) if
// left unset — see UpdatePickfaceRequest.Enabled. Set it explicitly on
// every call, or a stock-only or metadata-only update will also disable
// the pickface.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) UpdatePickface(ctx context.Context, pickfaceID string, req UpdatePickfaceRequest) (Pickface, error) {
	var out Pickface
	if err := c.do(ctx, requestSpec{method: "PATCH", path: "/v1/pickfaces/" + pickfaceID, jsonBody: req}, &out); err != nil {
		return Pickface{}, fmt.Errorf("teemillgo: update pickface: %w", err)
	}
	return out, nil
}

// DeletePickface deletes a pickface.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DeletePickface(ctx context.Context, pickfaceID string) error {
	if err := c.do(ctx, requestSpec{method: "DELETE", path: "/v1/pickfaces/" + pickfaceID}, nil); err != nil {
		return fmt.Errorf("teemillgo: delete pickface: %w", err)
	}
	return nil
}

// ListPickfaceLogsRequest paginates ListPickfaceLogs. All fields are
// optional; zero values are omitted from the request.
type ListPickfaceLogsRequest struct {
	PageToken int // 1-based page number; default 1
	PageSize  int // default 100, max 1000
}

// ListPickfaceLogsResult is one page of ListPickfaceLogs results.
type ListPickfaceLogsResult struct {
	Logs          []PickfaceLog
	NextPageToken *int // nil when there is no further page
}

// ListPickfaceLogs gets a list of log entries for a pickface.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListPickfaceLogs(ctx context.Context, pickfaceID string, req ListPickfaceLogsRequest) (ListPickfaceLogsResult, error) {
	query := url.Values{}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}

	var out struct {
		Logs          []PickfaceLog `json:"logs"`
		NextPageToken *int          `json:"nextPageToken"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/pickfaces/" + pickfaceID + "/logs", query: query}, &out); err != nil {
		return ListPickfaceLogsResult{}, fmt.Errorf("teemillgo: list pickface logs: %w", err)
	}
	return ListPickfaceLogsResult{Logs: out.Logs, NextPageToken: out.NextPageToken}, nil
}

// MovePickfaceStockRequest moves stock from one pickface to another.
type MovePickfaceStockRequest struct {
	VariantRef    string `json:"variantRef"`
	Quantity      int    `json:"quantity"`
	ToPickfaceRef string `json:"toPickfaceRef"`
}

// MovePickfaceStock moves stock from the given pickface to another in a
// single transaction, and returns the (source) pickface's new state.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) MovePickfaceStock(ctx context.Context, pickfaceID string, req MovePickfaceStockRequest) (Pickface, error) {
	var out Pickface
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/pickfaces/" + pickfaceID + "/stock/move", jsonBody: req}, &out); err != nil {
		return Pickface{}, fmt.Errorf("teemillgo: move pickface stock: %w", err)
	}
	return out, nil
}

// CheckPickfaceStock marks stock as checked in a pickface. This adds a log
// entry to the pickface recording that the stock was checked by the
// requester.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) CheckPickfaceStock(ctx context.Context, pickfaceID string) error {
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/pickfaces/" + pickfaceID + "/stock/checked"}, nil); err != nil {
		return fmt.Errorf("teemillgo: check pickface stock: %w", err)
	}
	return nil
}

// ExportPickfacesRequest filters and scopes a CSV pickfaces export.
type ExportPickfacesRequest struct {
	Search string // filters by pickface code
	// CostMode controls how cost data is displayed: "split" shows one row
	// per pickface cost entry (split by cost); "average" (the default)
	// shows one row per pickface SKU with averaged unit cost.
	CostMode string
}

// ExportPickfaces exports pickfaces as a CSV file. Per the spec, two
// outcomes share the 2xx range: a 200 returns the CSV body directly
// (returned as-is); a 202 means the dataset was too large and the export
// was queued for delivery by notification instead, and the response body
// is a small JSON status object rather than CSV. Callers cannot
// distinguish the two from the returned bytes alone — check whether the
// body looks like CSV or a JSON {"message":...} object.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ExportPickfaces(ctx context.Context, req ExportPickfacesRequest) ([]byte, error) {
	query := url.Values{}
	if req.Search != "" {
		query.Set("search", req.Search)
	}
	if req.CostMode != "" {
		query.Set("costMode", req.CostMode)
	}
	body, err := c.doRequest(ctx, requestSpec{method: "GET", path: "/v1/pickfaces/export", query: query})
	if err != nil {
		return nil, fmt.Errorf("teemillgo: export pickfaces: %w", err)
	}
	return body, nil
}

// PrintPickfaceLabelRequest identifies which warehouse device (printer) to
// print a pickface label to.
type PrintPickfaceLabelRequest struct {
	DeviceRef string // required
}

// PrintPickfaceLabel prints a single pickface's label. The spec's response
// for this operation is 204 No Content ("Label printed"): the label is
// printed server-side to the physical device identified by DeviceRef, not
// returned as file bytes — so this method returns only an error, like
// DeletePickface, rather than reusing doRequest.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) PrintPickfaceLabel(ctx context.Context, pickfaceID string, req PrintPickfaceLabelRequest) error {
	query := url.Values{}
	query.Set("deviceRef", req.DeviceRef)
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/pickfaces/" + pickfaceID + "/print", query: query}, nil); err != nil {
		return fmt.Errorf("teemillgo: print pickface label: %w", err)
	}
	return nil
}

// SuggestPickfacesRequest asks for pickfaces to put away stock into.
// VariantRef and Quantity are required.
type SuggestPickfacesRequest struct {
	VariantRef string // required: the warehouse variant to put away
	Quantity   int    // required, minimum 1: number of units to put away
	// SellThroughRate is the sell-through rate of the variant to use when
	// suggesting pickfaces, 0-100. Optional.
	SellThroughRate float64
	PageToken       int  // 1-based page number; default 1
	PageSize        int  // default 100, max 1000
	Bulk            bool // whether to suggest bulk pickfaces; default false
}

// SuggestPickfaces suggests pickfaces for putting away stock of a variant.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) SuggestPickfaces(ctx context.Context, req SuggestPickfacesRequest) (ListPickfacesResult, error) {
	query := url.Values{}
	query.Set("variantRef", req.VariantRef)
	query.Set("quantity", strconv.Itoa(req.Quantity))
	if req.SellThroughRate != 0 {
		query.Set("sellThroughRate", strconv.FormatFloat(req.SellThroughRate, 'f', -1, 64))
	}
	if req.PageToken != 0 {
		query.Set("pageToken", strconv.Itoa(req.PageToken))
	}
	if req.PageSize != 0 {
		query.Set("pageSize", strconv.Itoa(req.PageSize))
	}
	if req.Bulk {
		query.Set("bulk", "true")
	}

	var out pickfaceListResponse
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/pickfaces/suggest", query: query}, &out); err != nil {
		return ListPickfacesResult{}, fmt.Errorf("teemillgo: suggest pickfaces: %w", err)
	}
	return ListPickfacesResult{Pickfaces: out.Pickfaces, NextPageToken: out.NextPageToken, Total: out.Total}, nil
}

// ReportPickfaceEmptyRequest optionally links a report of an empty
// pickface to an existing issue reference.
type ReportPickfaceEmptyRequest struct {
	IssueRef string `json:"issueRef,omitempty"`
}

// ReportPickfaceEmpty reports that a pickface was found empty, raising (or
// linking to) an issue on it.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ReportPickfaceEmpty(ctx context.Context, pickfaceID string, req ReportPickfaceEmptyRequest) (Pickface, error) {
	var out Pickface
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/pickfaces/" + pickfaceID + "/issue/empty", jsonBody: req}, &out); err != nil {
		return Pickface{}, fmt.Errorf("teemillgo: report pickface empty: %w", err)
	}
	return out, nil
}

// ReportPickfaceWrongContentsRequest optionally links a report of wrong
// contents to an existing issue reference, and identifies the variant
// found instead of what was expected.
type ReportPickfaceWrongContentsRequest struct {
	IssueRef   string `json:"issueRef,omitempty"`
	VariantRef string `json:"variantRef,omitempty"`
}

// ReportPickfaceWrongContents reports that a pickface was found with the
// wrong contents, raising (or linking to) an issue on it.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ReportPickfaceWrongContents(ctx context.Context, pickfaceID string, req ReportPickfaceWrongContentsRequest) (Pickface, error) {
	var out Pickface
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/pickfaces/" + pickfaceID + "/issue/wrong-contents", jsonBody: req}, &out); err != nil {
		return Pickface{}, fmt.Errorf("teemillgo: report pickface wrong contents: %w", err)
	}
	return out, nil
}

// ResolvePickfaceIssue resolves the open issue on a pickface.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ResolvePickfaceIssue(ctx context.Context, pickfaceID string) (Pickface, error) {
	var out Pickface
	if err := c.do(ctx, requestSpec{method: "POST", path: "/v1/pickfaces/" + pickfaceID + "/issue/resolve"}, &out); err != nil {
		return Pickface{}, fmt.Errorf("teemillgo: resolve pickface issue: %w", err)
	}
	return out, nil
}

// PickfaceContainerType is a factory container that a pickface can be
// housed within.
type PickfaceContainerType struct {
	ID     string  `json:"id"`
	Ref    string  `json:"ref"`
	Name   string  `json:"name"`
	Width  float64 `json:"width"`  // millimetres
	Depth  float64 `json:"depth"`  // millimetres
	Height float64 `json:"height"` // millimetres
}

// ListPickfaceContainerTypes lists available pickface container types, for
// use as CreatePickfaceRequest.ContainerTypeID / UpdatePickfaceRequest /
// BulkPickfaceUpdate's ContainerTypeID.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListPickfaceContainerTypes(ctx context.Context) ([]PickfaceContainerType, error) {
	var out struct {
		ContainerTypes []PickfaceContainerType `json:"containerTypes"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/pickfaces/container-types"}, &out); err != nil {
		return nil, fmt.Errorf("teemillgo: list pickface container types: %w", err)
	}
	return out.ContainerTypes, nil
}

// PrintPickfacesRequest identifies which warehouse device (printer) to
// print labels to, and optionally which pickfaces to print labels for.
type PrintPickfacesRequest struct {
	DeviceRef string   // required
	IDs       []string // optional; omit to print labels for all pickfaces
}

// PrintPickfaces prints labels for multiple pickfaces. Like
// PrintPickfaceLabel, the spec's response is 204 No Content ("Labels
// printed") — printed server-side to the device identified by DeviceRef,
// not returned as file bytes — so this method returns only an error.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) PrintPickfaces(ctx context.Context, req PrintPickfacesRequest) error {
	query := url.Values{}
	query.Set("deviceRef", req.DeviceRef)
	for _, id := range req.IDs {
		query.Add("ids", id)
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/pickfaces/print", query: query}, nil); err != nil {
		return fmt.Errorf("teemillgo: print pickfaces: %w", err)
	}
	return nil
}
