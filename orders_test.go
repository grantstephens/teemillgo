package teemillgo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateOrder_ParsesFulfillmentAndShippingMethods(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/orders" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["merchantReference"] != "sess-123" {
			t.Errorf("merchantReference = %v, want sess-123", body["merchantReference"])
		}
		items := body["items"].([]interface{})
		item := items[0].(map[string]interface{})
		if item["variantRef"] != "https://api.podos.io/v1/catalog/variants/v1" {
			t.Errorf("variantRef = %v, want the variant ref", item["variantRef"])
		}
		cost := item["recipientCost"].(map[string]interface{})
		if _, ok := cost["amount"].(string); !ok {
			t.Errorf("recipientCost.amount = %v (%T), want a string", cost["amount"], cost["amount"])
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{
			"id": "order-1",
			"fulfillments": [
				{"id": "fulfil-1", "availableShippingMethods": [
					{
						"id": "ship-1",
						"name": "Royal Mail Next Day Guaranteed by 1pm",
						"description": "Royal Mail Next Day Guaranteed by 1pm",
						"deliveryEstimates": {"isPriority": true, "min": "2026-08-19T15:28:16Z", "max": "2026-08-20T15:28:16Z"},
						"totalPrice": {"amount": "11.50", "currencyCode": "GBP"}
					},
					{
						"id": "ship-2",
						"name": "Royal Mail Tracked 48 No Signature",
						"description": "Royal Mail Tracked 48 No Signature",
						"deliveryEstimates": {"isPriority": false, "min": "2026-08-20T15:28:16Z", "max": "2026-08-21T15:28:16Z"},
						"totalPrice": {"amount": "3.59", "currencyCode": "GBP"}
					}
				]}
			]
		}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.CreateOrder(context.Background(), CreateOrderRequest{
		MerchantReference: "sess-123",
		VariantRef:        "https://api.podos.io/v1/catalog/variants/v1",
		CustomerEmail:     "jane@example.com",
		CustomerName:      "Jane Doe",
		Address1:          "1 Trail Rd",
		City:              "Bristol",
		Postcode:          "BS1 1AA",
		Country:           "GB",
		Price:             32,
		CurrencyCode:      "GBP",
	})
	if err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}
	if result.OrderID != "order-1" {
		t.Errorf("OrderID = %q, want order-1", result.OrderID)
	}
	if result.FulfillmentID != "fulfil-1" {
		t.Errorf("FulfillmentID = %q, want fulfil-1", result.FulfillmentID)
	}
	if len(result.ShippingMethods) != 2 {
		t.Fatalf("len(ShippingMethods) = %d, want 2", len(result.ShippingMethods))
	}
	first := result.ShippingMethods[0]
	if first.ID != "ship-1" {
		t.Errorf("ShippingMethods[0].ID = %q, want ship-1", first.ID)
	}
	if first.CostPence != 1150 {
		t.Errorf("ShippingMethods[0].CostPence = %d, want 1150 (from \"11.50\")", first.CostPence)
	}
	second := result.ShippingMethods[1]
	if second.CostPence != 359 {
		t.Errorf("ShippingMethods[1].CostPence = %d, want 359 (from \"3.59\")", second.CostPence)
	}
}

// TestCreateOrder_TruncatesLongMerchantReference guards against a real
// bug: session/order IDs from an upstream payment provider routinely run
// to 60+ characters. Teemill's create-order API itself only enforces a
// 36-char cap, but a downstream fulfilment stage enforces something
// stricter — confirmed live: an order created with a 66-char ID was
// accepted by the API (order status "new") but then failed fulfilment
// with "order's ID is too long." Truncating well under the documented
// 36-char API limit as a safety margin against the undocumented stricter
// limit downstream.
func TestCreateOrder_TruncatesLongMerchantReference(t *testing.T) {
	longReference := "cs_test_a1ifFGf5JNx69d8iaEMyMNSYeIWl1qjfZsrZOngQi8ZyqnaDJBI0OvkQwV"
	if len(longReference) <= 20 {
		t.Fatalf("test fixture reference is only %d chars, need >20 to test truncation", len(longReference))
	}

	var sawReference string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		ref, _ := body["merchantReference"].(string)
		sawReference = ref
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"order-1","fulfillments":[{"id":"fulfil-1","availableShippingMethods":[{"id":"ship-1","totalPrice":{"amount":"3.59","currencyCode":"GBP"}}]}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateOrder(context.Background(), CreateOrderRequest{
		MerchantReference: longReference,
		VariantRef:        "https://api.podos.io/v1/catalog/variants/v1",
		CustomerEmail:     "jane@example.com",
		Country:           "GB",
		Price:             32,
		CurrencyCode:      "GBP",
	})
	if err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}
	if len(sawReference) > 20 {
		t.Errorf("merchantReference sent = %q (%d chars), want <= 20", sawReference, len(sawReference))
	}
	if sawReference != longReference[:20] {
		t.Errorf("merchantReference sent = %q, want the first 20 chars", sawReference)
	}
}

func TestCreateOrder_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateOrder(context.Background(), CreateOrderRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestConfirmOrder_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/orders/order-1/confirm" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["fulfillmentId"] != "fulfil-1" || body["shippingMethodId"] != "ship-1" {
			t.Errorf("body = %v, want fulfillmentId=fulfil-1 shippingMethodId=ship-1", body)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.ConfirmOrder(context.Background(), "order-1", "fulfil-1", "ship-1"); err != nil {
		t.Fatalf("ConfirmOrder() error = %v", err)
	}
}

func TestConfirmOrder_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.ConfirmOrder(context.Background(), "order-1", "fulfil-1", "ship-1")
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}
