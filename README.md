# teemillgo

A Go client for Teemill's PodOS platform: Drive, GFN Catalog, Product
Catalog, Orders, Pickfaces, and Ecommerce APIs.

## Install

```bash
go get github.com/grantstephens/teemillgo
```

## Usage

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/grantstephens/teemillgo"
)

func main() {
	ctx := context.Background()
	client := teemillgo.NewClient("your-api-key", "your-project-slug")

	// 1. Upload artwork (optional — skip if you have no custom artwork).
	pngBytes, err := os.ReadFile("artwork.png")
	if err != nil {
		log.Fatal(err)
	}
	artworkURL, err := client.UploadArtwork(ctx, pngBytes, "unique-filename.png")
	if err != nil {
		log.Fatal(err)
	}

	// 2. Create a one-off catalog product from a GFN base product.
	product, err := client.CreateProduct(ctx, teemillgo.CreateProductRequest{
		GFNProductRef: "https://api.teemill.com/v1/gfn/catalog/products/...",
		Title:         "My Product",
		Size:          "M",
		Colour:        "Black",
		Price:         3200,
		CurrencyCode:  "GBP",
		Applications: []teemillgo.Application{
			{Technology: "dtg", Placement: "back", Src: artworkURL},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// 3. Create a draft order for the new variant — returns real shipping
	//    quotes for the given address.
	order, err := client.CreateOrder(ctx, teemillgo.CreateOrderRequest{
		MerchantReference: "order-123",
		VariantRef:        product.VariantRef,
		CustomerEmail:     "jane@example.com",
		CustomerName:      "Jane Doe",
		Address1:          "1 Trail Rd",
		City:              "Bristol",
		Postcode:          "BS1 1AA",
		Country:           "GB",
		Price:             3200,
		CurrencyCode:      "GBP",
	})
	if err != nil {
		log.Fatal(err)
	}

	// 4. Confirm the order with the buyer's chosen shipping method to send
	//    it into production.
	chosen := order.ShippingMethods[0]
	if err := client.ConfirmOrder(ctx, order.OrderID, order.FulfillmentID, chosen.ID); err != nil {
		log.Fatal(err)
	}
}
```

To order several variants or quantities, set `Items` instead of
`VariantRef`/`Price`. Teemill may split such an order into several
`Fulfillments`; choose a shipping method for each and confirm with
`ConfirmOrderFulfillments`.

```go
order, err := client.CreateOrder(ctx, teemillgo.CreateOrderRequest{
	// ...customer and address fields as above...
	CurrencyCode: "GBP",
	Items: []teemillgo.OrderLine{
		{VariantRef: first, Quantity: 2, Price: 3200},
		{VariantRef: second, Quantity: 1, Price: 1800},
	},
})
```

See `docs/custom-artwork-order-guide.md` for the full API walkthrough this
flow implements, and `docs/*.yaml` for the vendored OpenAPI specs covering
the rest of the client's surface (GFN Catalog, wider Product Catalog,
Orders admin, Pickfaces, Ecommerce).

## A note on API coverage

Every method's doc comment says whether it was proven against the live
PodOS API or ported from the OpenAPI spec only. The 4 methods above
(`UploadArtwork`, `CreateProduct`, `CreateOrder`, `ConfirmOrder`) are
proven — they carry quirks (undocumented headers, string-vs-number type
mismatches, an undocumented length limit) found only by testing live.
Everything else was implemented directly from the vendored specs and has
not yet been exercised against the real API.
