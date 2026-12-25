package teemillgo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"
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

// TestTruncateMerchantReference_MultiByteRunes guards against a rune-split
// bug: naively slicing by bytes (s[:merchantReferenceMaxLen]) can cut a
// multi-byte UTF-8 character in half and produce invalid UTF-8. Truncation
// must count runes, not bytes.
func TestTruncateMerchantReference_MultiByteRunes(t *testing.T) {
	// 25 "é" (2 bytes each in UTF-8) = 50 bytes, but only 25 runes.
	longReference := strings.Repeat("é", 25)

	got := truncateMerchantReference(longReference)

	if n := utf8.RuneCountInString(got); n != merchantReferenceMaxLen {
		t.Errorf("truncateMerchantReference(%q) = %q, got %d runes, want %d", longReference, got, n, merchantReferenceMaxLen)
	}
	if !utf8.ValidString(got) {
		t.Errorf("truncateMerchantReference(%q) = %q, not valid UTF-8", longReference, got)
	}
	want := strings.Repeat("é", merchantReferenceMaxLen)
	if got != want {
		t.Errorf("truncateMerchantReference(%q) = %q, want %q", longReference, got, want)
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

// --- GetOrder ---

func TestGetOrder_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/orders/order-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"order-1","status":"new"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	order, err := c.GetOrder(context.Background(), "order-1")
	if err != nil {
		t.Fatalf("GetOrder() error = %v", err)
	}
	if order.ID != "order-1" || order.Status != "new" {
		t.Errorf("order = %+v, want id=order-1 status=new", order)
	}
}

func TestGetOrder_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetOrder(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ListOrders ---

func TestListOrders_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/orders" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("search") != "status:paid" {
			t.Errorf("search = %q, want status:paid", q.Get("search"))
		}
		if got := q["statuses"]; len(got) != 2 || got[0] != "paid" || got[1] != "new" {
			t.Errorf("statuses = %v, want [paid new]", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"orders":[{"id":"order-1","status":"paid"},{"id":"order-2","status":"new"}],"meta":{"filters":{}},"nextPageToken":2}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListOrders(context.Background(), ListOrdersRequest{
		Search:   "status:paid",
		Statuses: []string{"paid", "new"},
	})
	if err != nil {
		t.Fatalf("ListOrders() error = %v", err)
	}
	if len(result.Orders) != 2 {
		t.Fatalf("len(Orders) = %d, want 2", len(result.Orders))
	}
	if result.Orders[0].ID != "order-1" || result.Orders[1].ID != "order-2" {
		t.Errorf("Orders = %+v, want order-1 then order-2", result.Orders)
	}
	if result.NextPageToken == nil || *result.NextPageToken != 2 {
		t.Errorf("NextPageToken = %v, want 2", result.NextPageToken)
	}
}

func TestListOrders_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListOrders(context.Background(), ListOrdersRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- ExportOrders ---

func TestExportOrders_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/orders/export" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("start"); got != "2025-01-01T00:00:00Z" {
			t.Errorf("start = %q, want 2025-01-01T00:00:00Z", got)
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("id,status\norder-1,paid\n"))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	csv, err := c.ExportOrders(context.Background(), ExportOrdersRequest{Start: "2025-01-01T00:00:00Z"})
	if err != nil {
		t.Fatalf("ExportOrders() error = %v", err)
	}
	if string(csv) != "id,status\norder-1,paid\n" {
		t.Errorf("csv = %q, want the CSV body", csv)
	}
}

func TestExportOrders_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ExportOrders(context.Background(), ExportOrdersRequest{Start: "2025-01-01T00:00:00Z"})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- CreateOrderImport ---

func TestCreateOrderImport_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/orders/imports" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("ParseMultipartForm() error = %v", err)
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Fatalf("FormFile() error = %v", err)
		}
		defer file.Close()
		if header.Filename != "orders.csv" {
			t.Errorf("filename = %q, want orders.csv", header.Filename)
		}
		content, err := io.ReadAll(file)
		if err != nil {
			t.Fatalf("read file = %v", err)
		}
		if string(content) != "merchantReference,sku\nSTORE-1,BLK-TEE-M\n" {
			t.Errorf("file content = %q, want the CSV fixture", content)
		}
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"importId":"import-1"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	importID, err := c.CreateOrderImport(context.Background(), "orders.csv", []byte("merchantReference,sku\nSTORE-1,BLK-TEE-M\n"))
	if err != nil {
		t.Fatalf("CreateOrderImport() error = %v", err)
	}
	if importID != "import-1" {
		t.Errorf("importID = %q, want import-1", importID)
	}
}

func TestCreateOrderImport_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateOrderImport(context.Background(), "orders.csv", []byte("a,b\n"))
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- ListOrderImports ---

func TestListOrderImports_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/orders/imports" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"imports": [
				{
					"importId": "import-1",
					"status": "completedPartial",
					"counts": {"total":5,"pending":0,"processing":0,"success":3,"failed":2,"cancelled":0,"completed":5},
					"createdAt": "2025-06-01T10:00:00Z"
				}
			],
			"nextPageToken": null
		}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListOrderImports(context.Background(), ListOrderImportsRequest{})
	if err != nil {
		t.Fatalf("ListOrderImports() error = %v", err)
	}
	if len(result.Imports) != 1 {
		t.Fatalf("len(Imports) = %d, want 1", len(result.Imports))
	}
	imp := result.Imports[0]
	if imp.ImportID != "import-1" || imp.Status != "completedPartial" {
		t.Errorf("import = %+v, want importId=import-1 status=completedPartial", imp)
	}
	if imp.Counts.Success != 3 || imp.Counts.Failed != 2 {
		t.Errorf("counts = %+v, want success=3 failed=2", imp.Counts)
	}
	if result.NextPageToken != nil {
		t.Errorf("NextPageToken = %v, want nil", result.NextPageToken)
	}
}

func TestListOrderImports_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListOrderImports(context.Background(), ListOrderImportsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- GetOrderImport ---

func TestGetOrderImport_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/orders/imports/import-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"importId": "import-1",
			"status": "processing",
			"counts": {"total":10,"pending":3,"processing":2,"success":4,"failed":1,"cancelled":0,"completed":5},
			"createdAt": "2025-06-01T10:00:00Z",
			"startedAt": "2025-06-01T10:00:05Z"
		}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	imp, err := c.GetOrderImport(context.Background(), "import-1")
	if err != nil {
		t.Fatalf("GetOrderImport() error = %v", err)
	}
	if imp.ImportID != "import-1" || imp.Status != "processing" {
		t.Errorf("import = %+v, want importId=import-1 status=processing", imp)
	}
	if imp.Counts.Total != 10 {
		t.Errorf("Counts.Total = %d, want 10", imp.Counts.Total)
	}
}

func TestGetOrderImport_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetOrderImport(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ListOrderImportGroups ---

func TestListOrderImportGroups_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/orders/imports/import-1/groups" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"groups": [
				{
					"id": "group-1",
					"status": "success",
					"merchantReference": "STORE-ORD-12345",
					"resultReference": "https://api.podos.io/v1/orders/d90428f7-3375-4969-81f3-48a6235bfd8e",
					"message": "Order imported successfully.",
					"rowsCount": 2,
					"skus": ["BLK-TEE-M", "WHT-TEE-L"],
					"errors": []
				},
				{
					"id": "group-2",
					"status": "failed",
					"merchantReference": "STORE-ORD-12346",
					"resultReference": null,
					"message": "Variant not found",
					"rowsCount": 1,
					"skus": ["INVALID-SKU"],
					"errors": [
						{"code": "VARIANT_NOT_FOUND", "message": "Variant not found for sku: INVALID-SKU", "fieldPath": "items.sku", "sku": "INVALID-SKU"}
					]
				}
			],
			"nextPageToken": null
		}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListOrderImportGroups(context.Background(), "import-1", ListOrderImportGroupsRequest{})
	if err != nil {
		t.Fatalf("ListOrderImportGroups() error = %v", err)
	}
	if len(result.Groups) != 2 {
		t.Fatalf("len(Groups) = %d, want 2", len(result.Groups))
	}
	if result.Groups[0].Status != "success" || result.Groups[0].ResultReference == "" {
		t.Errorf("Groups[0] = %+v, want status=success with a resultReference", result.Groups[0])
	}
	if result.Groups[1].Status != "failed" || len(result.Groups[1].Errors) != 1 {
		t.Errorf("Groups[1] = %+v, want status=failed with 1 error", result.Groups[1])
	}
	if result.Groups[1].Errors[0].Code != "VARIANT_NOT_FOUND" {
		t.Errorf("Groups[1].Errors[0].Code = %q, want VARIANT_NOT_FOUND", result.Groups[1].Errors[0].Code)
	}
}

func TestListOrderImportGroups_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListOrderImportGroups(context.Background(), "import-1", ListOrderImportGroupsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- DeleteOrder ---

func TestDeleteOrder_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/orders/order-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteOrder(context.Background(), "order-1"); err != nil {
		t.Fatalf("DeleteOrder() error = %v", err)
	}
}

func TestDeleteOrder_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.DeleteOrder(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- RetryOrderPlatformPayment ---

func TestRetryOrderPlatformPayment_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/orders/order-1/retryPlatformPayment" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"order-1","status":"paid"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	order, err := c.RetryOrderPlatformPayment(context.Background(), "order-1")
	if err != nil {
		t.Fatalf("RetryOrderPlatformPayment() error = %v", err)
	}
	if order.ID != "order-1" || order.Status != "paid" {
		t.Errorf("order = %+v, want id=order-1 status=paid", order)
	}
}

func TestRetryOrderPlatformPayment_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.RetryOrderPlatformPayment(context.Background(), "order-1")
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- GetOrderInvoice ---

func TestGetOrderInvoice_Success(t *testing.T) {
	pdfBytes := []byte("%PDF-1.4 fake invoice content")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/orders/order-1/invoice" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(http.StatusOK)
		w.Write(pdfBytes)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetOrderInvoice(context.Background(), "order-1")
	if err != nil {
		t.Fatalf("GetOrderInvoice() error = %v", err)
	}
	if string(got) != string(pdfBytes) {
		t.Errorf("invoice bytes = %q, want %q", got, pdfBytes)
	}
}

func TestGetOrderInvoice_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetOrderInvoice(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// Price is in minor units, but the API's amounts are decimal major units
// (recipientCost.amount is a decimal string such as "12.50").
func TestCreateOrder_SendsRecipientCostAsDecimalMajorUnits(t *testing.T) {
	var body createOrderBody
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&body)
		w.Write([]byte(`{"id":"o","fulfillments":[{"id":"f","availableShippingMethods":[{"id":"s","totalPrice":{"amount":"1.00"}}]}]}`))
	}))
	defer srv.Close()

	c := NewClient("k", "p", WithBaseURL(srv.URL))
	if _, err := c.CreateOrder(context.Background(), CreateOrderRequest{Price: 3205, CurrencyCode: "GBP"}); err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}
	if got := body.Items[0].RecipientCost.Amount; got != "32.05" {
		t.Errorf("recipientCost.amount = %q, want 32.05", got)
	}
}

func TestCreateOrder_MultipleItemsAndFulfillments(t *testing.T) {
	var body createOrderBody
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&body)
		w.Write([]byte(`{"id":"o","fulfillments":[
			{"id":"f1","availableShippingMethods":[{"id":"s1","totalPrice":{"amount":"1.00"}}]},
			{"id":"f2","availableShippingMethods":[{"id":"s2","totalPrice":{"amount":"2.50"}}]}]}`))
	}))
	defer srv.Close()

	c := NewClient("k", "p", WithBaseURL(srv.URL))
	res, err := c.CreateOrder(context.Background(), CreateOrderRequest{
		CurrencyCode: "GBP",
		Items:        []OrderLine{{VariantRef: "a", Quantity: 2, Price: 3200}, {VariantRef: "b", Quantity: 1, Price: 1850}},
	})
	if err != nil {
		t.Fatalf("CreateOrder() error = %v", err)
	}
	if len(body.Items) != 2 || body.Items[0].Quantity != 2 || body.Items[1].VariantRef != "b" || body.Items[1].RecipientCost.Amount != "18.50" {
		t.Errorf("items = %+v", body.Items)
	}
	if len(res.Fulfillments) != 2 || res.Fulfillments[1].ID != "f2" || res.Fulfillments[1].ShippingMethods[0].CostPence != 250 {
		t.Errorf("Fulfillments = %+v", res.Fulfillments)
	}
}

func TestCreateOrder_RejectsInvalidItemsWithoutSending(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request must not be sent")
	}))
	defer srv.Close()

	c := NewClient("k", "p", WithBaseURL(srv.URL))
	for name, req := range map[string]CreateOrderRequest{
		"zero quantity":       {Items: []OrderLine{{VariantRef: "a"}}},
		"items and shorthand": {VariantRef: "a", Items: []OrderLine{{VariantRef: "b", Quantity: 1}}},
	} {
		if _, err := c.CreateOrder(context.Background(), req); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestConfirmOrderFulfillments_SendsEveryChoice(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = r.URL.Path + " " + string(b)
	}))
	defer srv.Close()

	c := NewClient("k", "p", WithBaseURL(srv.URL))
	err := c.ConfirmOrderFulfillments(context.Background(), "o", []FulfillmentChoice{{"f1", "s1"}, {"f2", "s2"}})
	if err != nil {
		t.Fatalf("ConfirmOrderFulfillments() error = %v", err)
	}
	want := `/v1/orders/o/confirm {"fulfillments":[{"fulfillmentId":"f1","shippingMethodId":"s1"},{"fulfillmentId":"f2","shippingMethodId":"s2"}]}`
	if got != want {
		t.Errorf("request = %s, want %s", got, want)
	}
}
