package teemillgo

import (
	"context"
	"fmt"
)

// Application is a design application (artwork placement) on a product
// variant.
type Application struct {
	Technology string `json:"technology"`
	Placement  string `json:"placement"`
	Src        string `json:"src"`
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
	Amount       int    `json:"amount"`
	CurrencyCode string `json:"currencyCode"`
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
				RetailPrice:  price{Amount: req.Price, CurrencyCode: req.CurrencyCode},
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
