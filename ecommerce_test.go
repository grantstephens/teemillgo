package teemillgo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListEcommerceProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/products" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"products":[{"id":"p1","title":"A Cool T-shirt","styleCode":"RNA1","variants":[{"id":"v1","ref":"https://shop.teemill.com/api/v1/variants/v1","sku":"RNA1-Red-14","attributes":[{"name":"Colour","value":"Red"}],"retailPrice":{"amount":"20","currencyCode":"GBP"}}]}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.ListEcommerceProducts(context.Background())
	if err != nil {
		t.Fatalf("ListEcommerceProducts() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "p1" || len(got[0].Variants) != 1 || got[0].Variants[0].SKU != "RNA1-Red-14" {
		t.Errorf("ListEcommerceProducts() = %+v, want one product p1 with variant SKU RNA1-Red-14", got)
	}
}

func TestListEcommerceProducts_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.ListEcommerceProducts(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestGetEcommerceVariant_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/variants/v1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"v1","ref":"https://shop.teemill.com/api/v1/variants/v1","sku":"RNA1-Red-14","attributes":[{"name":"Colour","value":"Red"}],"retailPrice":{"amount":"20","currencyCode":"GBP"}}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetEcommerceVariant(context.Background(), "v1")
	if err != nil {
		t.Fatalf("GetEcommerceVariant() error = %v", err)
	}
	if got.ID != "v1" || got.SKU != "RNA1-Red-14" || got.RetailPrice.Amount != "20" {
		t.Errorf("GetEcommerceVariant() = %+v, want ID=v1 SKU=RNA1-Red-14 RetailPrice.Amount=20", got)
	}
}

func TestGetEcommerceVariant_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"variant not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetEcommerceVariant(context.Background(), "missing-variant")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestListEcommerceCollections_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/collections" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"collections":[{"id":"c1","title":"Summer"}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.ListEcommerceCollections(context.Background())
	if err != nil {
		t.Fatalf("ListEcommerceCollections() error = %v", err)
	}
	want := []EcommerceCollection{{ID: "c1", Title: "Summer"}}
	if len(got) != 1 || got[0] != want[0] {
		t.Errorf("ListEcommerceCollections() = %+v, want %+v", got, want)
	}
}

func TestListEcommerceCollections_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.ListEcommerceCollections(context.Background()); err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestListEcommerceOrders_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/orders" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"orders":[{"id":"o1","status":"draft","contactInformation":{"email":"a@b.com"},"shippingAddress":{"contactName":"John Smith"},"billingAddress":{},"currencyCode":"GBP","totalPrice":"20.00","items":[{"title":"A Cool T-shirt","quantity":1,"unitPrice":"20.00","totalPrice":"20.00"}]}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.ListEcommerceOrders(context.Background())
	if err != nil {
		t.Fatalf("ListEcommerceOrders() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "o1" || got[0].Status != "draft" {
		t.Errorf("ListEcommerceOrders() = %+v, want one order o1 with status draft", got)
	}
}

func TestListEcommerceOrders_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.ListEcommerceOrders(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestCreateEcommerceOrder_Success(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/orders" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"o1","status":"draft","contactInformation":{"email":"a@b.com"},"shippingAddress":{"contactName":"John Smith"},"billingAddress":{},"currencyCode":"GBP","totalPrice":"20.00","items":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	req := CreateEcommerceOrderRequest{
		ContactInformation: EcommerceContactInformation{Email: "a@b.com"},
		ShippingAddress:    EcommerceAddress{ContactName: "John Smith", Line1: "35 South St", City: "Newport", PostalCode: "PO30 1JE", Country: "GB"},
		Items:              []EcommerceOrderItemRequest{{VariantRef: "https://shop.teemill.com/api/v1/variants/v1", Quantity: 1}},
	}
	got, err := c.CreateEcommerceOrder(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateEcommerceOrder() error = %v", err)
	}
	if got.ID != "o1" {
		t.Errorf("CreateEcommerceOrder() = %+v, want ID=o1", got)
	}
	items, _ := gotBody["items"].([]any)
	if len(items) != 1 {
		t.Errorf("request body items = %+v, want one item", gotBody["items"])
	}
}

func TestCreateEcommerceOrder_ValidationError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"message":"items is required"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateEcommerceOrder(context.Background(), CreateEcommerceOrderRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

func TestGetEcommerceOrder_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/orders/o1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"o1","status":"processing","contactInformation":{"email":"a@b.com"},"shippingAddress":{},"billingAddress":{},"currencyCode":"GBP","totalPrice":"20.00","items":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetEcommerceOrder(context.Background(), "o1")
	if err != nil {
		t.Fatalf("GetEcommerceOrder() error = %v", err)
	}
	if got.ID != "o1" || got.Status != "processing" {
		t.Errorf("GetEcommerceOrder() = %+v, want ID=o1 Status=processing", got)
	}
}

func TestGetEcommerceOrder_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"order not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetEcommerceOrder(context.Background(), "missing-order")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestConfirmEcommerceOrder_Success(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/orders/o1/confirm" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"o1","status":"processing","contactInformation":{"email":"a@b.com"},"shippingAddress":{},"billingAddress":{},"currencyCode":"GBP","totalPrice":"20.00","items":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	req := ConfirmEcommerceOrderRequest{
		BillingAddress:      EcommerceAddress{ContactName: "John Smith", Line1: "35 South St", City: "Newport", PostalCode: "PO30 1JE", Country: "GB"},
		ConfirmationTokenID: "123456",
	}
	got, err := c.ConfirmEcommerceOrder(context.Background(), "o1", req)
	if err != nil {
		t.Fatalf("ConfirmEcommerceOrder() error = %v", err)
	}
	if got.Status != "processing" {
		t.Errorf("ConfirmEcommerceOrder() status = %q, want processing", got.Status)
	}
	if gotBody["confirmationTokenId"] != "123456" {
		t.Errorf("request body confirmationTokenId = %v, want 123456", gotBody["confirmationTokenId"])
	}
}

func TestConfirmEcommerceOrder_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"order not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ConfirmEcommerceOrder(context.Background(), "missing-order", ConfirmEcommerceOrderRequest{})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestGetEcommerceOrderInvoice_Success(t *testing.T) {
	want := []byte("%PDF-1.4 fake invoice bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/orders/o1/invoice" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(http.StatusOK)
		w.Write(want)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetEcommerceOrderInvoice(context.Background(), "o1")
	if err != nil {
		t.Fatalf("GetEcommerceOrderInvoice() error = %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("GetEcommerceOrderInvoice() = %q, want %q", got, want)
	}
}

func TestGetEcommerceOrderInvoice_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"order not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetEcommerceOrderInvoice(context.Background(), "missing-order")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestCreateCustomProduct_Success(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/custom-products" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"cp1","title":"My Design Tee","slug":"my-design-tee","customisable":false,"variants":[{"id":"cpv1","attributes":[{"name":"Colour","value":"White"}],"retailPrice":19}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	req := CreateCustomProductRequest{
		BaseProductRef: "https://api.podos.io/api/v1/custom-products/catalog/c1",
		Title:          "My Design Tee",
		Colours:        []string{"White"},
		RetailPrice:    19,
		Applications: []EcommerceCustomProductApplication{
			{Technology: "dtg", Placement: "front", Src: "https://images.teemill.com/design.png"},
		},
	}
	got, err := c.CreateCustomProduct(context.Background(), req)
	if err != nil {
		t.Fatalf("CreateCustomProduct() error = %v", err)
	}
	if got.ID != "cp1" || len(got.Variants) != 1 {
		t.Errorf("CreateCustomProduct() = %+v, want ID=cp1 with one variant", got)
	}
	if gotBody["baseProductRef"] != req.BaseProductRef {
		t.Errorf("request body baseProductRef = %v, want %v", gotBody["baseProductRef"], req.BaseProductRef)
	}
}

func TestCreateCustomProduct_ValidationError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"message":"title is required"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateCustomProduct(context.Background(), CreateCustomProductRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

func TestListCustomProductCatalog_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/custom-products/catalog" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"products":[{"id":"c1","ref":"https://api.podos.io/api/v1/custom-products/catalog/c1","title":"Basic Tee","styleCode":"RNA1"}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.ListCustomProductCatalog(context.Background())
	if err != nil {
		t.Fatalf("ListCustomProductCatalog() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "c1" || got[0].StyleCode != "RNA1" {
		t.Errorf("ListCustomProductCatalog() = %+v, want one entry c1 with StyleCode=RNA1", got)
	}
}

func TestListCustomProductCatalog_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.ListCustomProductCatalog(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestGetCustomProductCatalogEntry_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/custom-products/catalog/c1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"c1","ref":"https://api.podos.io/api/v1/custom-products/catalog/c1","title":"Basic Tee","styleCode":"RNA1","variants":[{"id":"cv1","attributes":[{"name":"Colour","value":"White"}]}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetCustomProductCatalogEntry(context.Background(), "c1")
	if err != nil {
		t.Fatalf("GetCustomProductCatalogEntry() error = %v", err)
	}
	if got.ID != "c1" || len(got.Variants) != 1 || got.Variants[0].ID != "cv1" {
		t.Errorf("GetCustomProductCatalogEntry() = %+v, want ID=c1 with one variant cv1", got)
	}
}

func TestGetCustomProductCatalogEntry_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"product not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetCustomProductCatalogEntry(context.Background(), "missing-product")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}
