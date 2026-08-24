package teemillgo

import (
	"context"
	"fmt"
	"math"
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
	Postcode          string
	Country           string
	Price             int    // in the smallest unit of CurrencyCode, e.g. pence for GBP
	CurrencyCode      string // e.g. "GBP"
}

// CreateOrderResult carries the IDs needed to confirm the order, and the
// real shipping options quoted for this specific order (destination +
// weight), so the buyer can pick one and see its real cost before paying.
type CreateOrderResult struct {
	OrderID         string
	FulfillmentID   string
	ShippingMethods []ShippingMethod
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
	PostalCode  string `json:"postalCode"`
	Country     string `json:"country"`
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
	if len(s) > merchantReferenceMaxLen {
		return s[:merchantReferenceMaxLen]
	}
	return s
}

type createOrderBody struct {
	MerchantReference  string             `json:"merchantReference,omitempty"`
	ContactInformation contactInformation `json:"contactInformation"`
	ShippingAddress    shippingAddress    `json:"shippingAddress"`
	Items              []orderItem        `json:"items"`
}

// CreateOrder places a draft order for the given variant. The order is NOT
// yet in production — call ConfirmOrder with the returned IDs to move it
// into the fulfilment pipeline.
func (c *Client) CreateOrder(ctx context.Context, req CreateOrderRequest) (CreateOrderResult, error) {
	body := createOrderBody{
		MerchantReference:  truncateMerchantReference(req.MerchantReference),
		ContactInformation: contactInformation{Email: req.CustomerEmail},
		ShippingAddress: shippingAddress{
			ContactName: req.CustomerName,
			Line1:       req.Address1,
			Line2:       req.Address2,
			City:        req.City,
			PostalCode:  req.Postcode,
			Country:     req.Country,
		},
		Items: []orderItem{
			{VariantRef: req.VariantRef, Quantity: 1, RecipientCost: recipientCost{
				Amount:       strconv.Itoa(req.Price),
				CurrencyCode: req.CurrencyCode,
			}},
		},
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
	if len(respBody.Fulfillments) == 0 || len(respBody.Fulfillments[0].AvailableShippingMethods) == 0 {
		return CreateOrderResult{}, fmt.Errorf("teemillgo: create order response had no fulfillment/shipping method")
	}
	fulfillment := respBody.Fulfillments[0]
	methods := make([]ShippingMethod, len(fulfillment.AvailableShippingMethods))
	for i, m := range fulfillment.AvailableShippingMethods {
		pence, err := decimalStringToMinorUnits(m.TotalPrice.Amount)
		if err != nil {
			return CreateOrderResult{}, fmt.Errorf("teemillgo: parse shipping method %q cost %q: %w", m.ID, m.TotalPrice.Amount, err)
		}
		methods[i] = ShippingMethod{
			ID:          m.ID,
			Name:        m.Name,
			Description: m.Description,
			CostPence:   pence,
			DeliveryMin: m.DeliveryEstimates.Min,
			DeliveryMax: m.DeliveryEstimates.Max,
		}
	}
	return CreateOrderResult{
		OrderID:         respBody.ID,
		FulfillmentID:   fulfillment.ID,
		ShippingMethods: methods,
	}, nil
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
