# Placing an order with custom artwork and getting a rendered mockup

This walks through the full API flow for taking a piece of custom artwork,
applying it to a print-on-demand product, getting back a rendered image of
that product with the artwork on it, and then placing an order for it.

It touches three of the Teemill/PodOS APIs (specs in this folder):

- **GFN Catalog API** (`gfn-catalog.yaml`) — the base products/variants you can print on
- **Product Catalog API** (`product-catalog.yaml`) — where you attach artwork ("design applications") to a variant and get a rendered mockup back
- **Orders API** (`orders.yaml`) — where you actually place the order

The key thing to understand: **artwork isn't attached to an order line item.**
It's attached to a *catalog product variant*. You create (or update) a variant
with a design application pointing at your artwork file, the platform renders
a mockup of that variant, and then you order that variant like any other SKU.

## Auth & base URL

All requests need an `Authorization` header with your API key (contact PodOS
support to get one), and a `project` query parameter identifying your project.

```
Authorization: <your-api-key>
```

Production base URL: `https://api.teemill.com`

## Step 1 — Find a base product and variant to print on

Use the GFN Catalog API to find the blank product you want to customise (e.g.
a t-shirt) and the exact attribute names/values (Colour, Size) for the
variant you want. These strings must match exactly (including casing) when
you create your catalog product.

```bash
curl -G "https://api.teemill.com/v1/gfn/catalog/products" \
  -H "Authorization: $API_KEY" \
  --data-urlencode "project=$PROJECT" \
  --data-urlencode "search=styleCode:RNA1"
```

Grab the product `id` from the response, then list its variants to see
available Colour/Size combinations:

```bash
curl -G "https://api.teemill.com/v1/gfn/catalog/variants" \
  -H "Authorization: $API_KEY" \
  --data-urlencode "project=$PROJECT" \
  --data-urlencode "search=product_id:<gfn-product-id>"
```

## Step 2 — Host your artwork somewhere publicly reachable

The design application just needs a public HTTPS URL for the print file. If
your artwork isn't already hosted, upload it to the Drive API:

```bash
curl -X POST "https://api.teemill.com/files" \
  -H "Authorization: $API_KEY" \
  -G --data-urlencode "project=$PROJECT" \
  -H "Content-Type: image/png" \
  --data-binary @my-artwork.png
```

This returns file `Metadata` including a `file` id. By default the file isn't
public — flip that on so it gets a `publicUrl` you can hand to the Product
Catalog API:

```bash
curl -X PATCH "https://api.teemill.com/metadata/<file-id>" \
  -H "Authorization: $API_KEY" \
  -G --data-urlencode "project=$PROJECT" \
  -H "Content-Type: application/json" \
  -d '{"public": true}'
```

Use the returned `publicUrl` as the `src` in the next step. (If your artwork
is already hosted somewhere public — S3, your own CDN — you can skip this
step entirely and just use that URL.)

## Step 3 — Create the catalog product/variant with your artwork applied

This is the step that generates the rendering. POST to
`/v1/catalog/products` with a `gfnProductRef` pointing at the base product
from Step 1, and one `applications` entry per variant describing the print
technology, placement, and artwork `src`:

```bash
curl -X POST "https://api.teemill.com/v1/catalog/products" \
  -H "Authorization: $API_KEY" \
  -G --data-urlencode "project=$PROJECT" \
  -H "Content-Type: application/json" \
  -d '{
    "gfnProductRef": "https://api.teemill.com/v1/gfn/catalog/products/<gfn-product-id>",
    "title": "My Custom Tee",
    "variants": [
      {
        "attributes": [
          { "name": "Size", "value": "M" },
          { "name": "Colour", "value": "White" }
        ],
        "retailPrice": { "amount": 19, "currencyCode": "GBP" },
        "applications": [
          {
            "technology": "dtg",
            "placement": "front",
            "src": "https://images.teemill.com/<your-artwork-file-id>.png"
          }
        ]
      }
    ]
  }'
```

Notes on the `applications` entry:

- `technology` — print method: `dtg`, `embroidery`, `dtf`, `pretreat`,
  `mini_sublimation`, `manual_print`, `additional_application`,
  `notebook_sublimation`, `duplex_print`, `duplex_insert` (`mug_sublimation`
  is deprecated, use `mini_sublimation`).
- `placement` — `front`, `back`, `left`, `right`, or `neck`. Which ones are
  valid depends on the chosen product and technology.
- `src` — your artwork's public URL. For non-rasterizable print files (e.g.
  embroidery `.ofm` files), also set `displaySrc` to a rasterized preview
  image so a rendering can be generated.
- Leave `mockup` unset — if you don't provide `mockup.file`, the platform
  generates one automatically from your artwork and the base product.

## Step 4 — Get the rendered mockup

The `201` response to the create call already includes the rendering, at
`variants[].applications[].mockup.preview`:

```json
{
  "variants": [
    {
      "id": "a9b2f050-d17d-478f-9dd5-3944cdd93545",
      "ref": "https://api.teemill.com/v1/catalog/variants/a9b2f050-d17d-478f-9dd5-3944cdd93545",
      "applications": [
        {
          "technology": "dtg",
          "placement": "front",
          "src": "https://images.teemill.com/1308761e-d019-4386-9dcf-9c31b59f8b80.jpeg",
          "mockup": {
            "file": "https://api.teemill.com/v1/drive/files/4151234e-66b9-4fbe-8b59-80d3ad7ec4e7.jpeg",
            "preview": "https://images.teemill.com/4151234e-66b9-4fbe-8b59-80d3ad7ec4e7.jpeg?project=example-project-123"
          }
        }
      ]
    }
  ]
}
```

`mockup.preview` is the publicly viewable rendered image — the product with
your artwork on it. Save the variant's `ref`/`id` too, you need it for the
order.

If you ever need to re-fetch it later:

```bash
curl -G "https://api.teemill.com/v1/catalog/variants/<variant-id>" \
  -H "Authorization: $API_KEY" \
  --data-urlencode "project=$PROJECT"
```

## Step 5 — Place the order for that variant

Now order the catalog variant you just created, same as any other SKU —
reference it by `variantRef`:

```bash
curl -X POST "https://api.teemill.com/v1/orders" \
  -H "Authorization: $API_KEY" \
  -G --data-urlencode "project=$PROJECT" \
  -H "Content-Type: application/json" \
  -d '{
    "merchantReference": "STORE-ORD-12345",
    "contactInformation": { "email": "john-smith@example.com" },
    "shippingAddress": {
      "contactName": "John Smith",
      "line1": "35 South St",
      "city": "Newport",
      "postalCode": "PO30 1JE",
      "country": "GB",
      "state": "Isle of Wight"
    },
    "items": [
      {
        "variantRef": "https://api.teemill.com/v1/catalog/variants/a9b2f050-d17d-478f-9dd5-3944cdd93545",
        "quantity": 1
      }
    ]
  }'
```

This returns an `Order` with `status: new`. The order's line item also
carries `images` — the same rendered artwork, now attached to the order
itself.

## Step 6 — Confirm the order

Orders start as `new` (a draft) and need confirming before payment is taken
and production begins:

```bash
curl -X POST "https://api.teemill.com/v1/orders/<order-id>/confirm" \
  -H "Authorization: $API_KEY" \
  -G --data-urlencode "project=$PROJECT" \
  -H "Content-Type: application/json" \
  -d '{ "fulfillmentId": "<fulfillment-id>", "shippingMethodId": "<shipping-method-id>" }'
```

`fulfillmentId` and `availableShippingMethods` come back on the order object
from Step 5 — pick one of the offered shipping methods. Order status then
moves `new` → `paid` → `processing` → `complete`.

## Summary

```
GFN Catalog: find base product + variant attributes
        │
        ▼
Drive API: upload artwork, make it public          (skip if already public)
        │
        ▼
Product Catalog: POST /v1/catalog/products
  variants[].applications[] = { technology, placement, src: <artwork URL> }
        │
        ▼
  → response includes variants[].applications[].mockup.preview
    (the rendered product with your artwork on it)
        │
        ▼
Orders: POST /v1/orders  { items: [{ variantRef: <variant from above> }] }
        │
        ▼
Orders: POST /v1/orders/{id}/confirm
```
