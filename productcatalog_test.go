package teemillgo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateProduct_WithArtwork(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/catalog/products" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		variants := body["variants"].([]interface{})
		variant := variants[0].(map[string]interface{})
		apps := variant["applications"].([]interface{})
		if len(apps) != 1 {
			t.Fatalf("applications = %v, want 1 entry", apps)
		}
		app := apps[0].(map[string]interface{})
		if app["src"] != "https://images.example.com/art.png" {
			t.Errorf("src = %v, want artwork URL", app["src"])
		}
		retailPrice := variant["retailPrice"].(map[string]interface{})
		if _, ok := retailPrice["amount"].(float64); !ok {
			t.Errorf("retailPrice.amount = %v (%T), want a number", retailPrice["amount"], retailPrice["amount"])
		}
		if retailPrice["currencyCode"] != "GBP" {
			t.Errorf("retailPrice.currencyCode = %v, want GBP", retailPrice["currencyCode"])
		}

		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"variants":[{"id":"v1","ref":"https://api.podos.io/v1/catalog/variants/v1","applications":[{"technology":"dtg","placement":"back","src":"https://images.example.com/art.png","mockup":{"file":"https://api.podos.io/v1/drive/files/mockup-1.jpeg","preview":"https://images.teemill.com/mockup-1.jpeg?project=test-project"}}]}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.CreateProduct(context.Background(), CreateProductRequest{
		GFNProductRef: "https://api.podos.io/v1/gfn/catalog/products/gfn-1",
		Title:         "EYD Contour Hoodie",
		Size:          "M",
		Colour:        "Black",
		Price:         32,
		CurrencyCode:  "GBP",
		Applications: []Application{
			{Technology: "dtg", Placement: "back", Src: "https://images.example.com/art.png"},
		},
	})
	if err != nil {
		t.Fatalf("CreateProduct() error = %v", err)
	}
	if result.VariantRef != "https://api.podos.io/v1/catalog/variants/v1" {
		t.Errorf("VariantRef = %q, want variant ref", result.VariantRef)
	}
	if want := "https://images.teemill.com/mockup-1.jpeg?project=test-project"; result.MockupPreviewURL != want {
		t.Errorf("MockupPreviewURL = %q, want %q", result.MockupPreviewURL, want)
	}
}

func TestCreateProduct_NoArtwork(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		variants := body["variants"].([]interface{})
		variant := variants[0].(map[string]interface{})
		if apps, ok := variant["applications"]; ok && len(apps.([]interface{})) > 0 {
			t.Errorf("applications = %v, want none", apps)
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"variants":[{"id":"v2","ref":"https://api.podos.io/v1/catalog/variants/v2"}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.CreateProduct(context.Background(), CreateProductRequest{
		GFNProductRef: "https://api.podos.io/v1/gfn/catalog/products/gfn-1",
		Title:         "EYD Hoodie",
		Size:          "L",
		Colour:        "Black",
		Price:         32,
		CurrencyCode:  "GBP",
	})
	if err != nil {
		t.Fatalf("CreateProduct() error = %v", err)
	}
	if result.VariantRef != "https://api.podos.io/v1/catalog/variants/v2" {
		t.Errorf("VariantRef = %q, want variant ref", result.VariantRef)
	}
	if result.MockupPreviewURL != "" {
		t.Errorf("MockupPreviewURL = %q, want empty (no artwork applied)", result.MockupPreviewURL)
	}
}

func TestCreateProduct_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateProduct(context.Background(), CreateProductRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestCreateProduct_NoVariantsInResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"variants":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateProduct(context.Background(), CreateProductRequest{})
	if err == nil {
		t.Fatal("expected error when response has no variants, got nil")
	}
}

// --- ListProducts ---

func TestListProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/products" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("search"); got != "enabled:true" {
			t.Errorf("search query = %q, want enabled:true", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"products":[{"id":"p1","ref":"https://api.podos.io/v1/catalog/products/p1","title":"Cool Tee","enabled":true}],"nextPageToken":2}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListProducts(context.Background(), ListProductsRequest{Search: "enabled:true"})
	if err != nil {
		t.Fatalf("ListProducts() error = %v", err)
	}
	if len(result.Products) != 1 || result.Products[0].ID != "p1" {
		t.Errorf("Products = %+v, want one product p1", result.Products)
	}
	if result.NextPageToken == nil || *result.NextPageToken != 2 {
		t.Errorf("NextPageToken = %v, want 2", result.NextPageToken)
	}
}

func TestListProducts_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListProducts(context.Background(), ListProductsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- BulkUpdateProducts ---

func TestBulkUpdateProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v1/catalog/products" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"products":[{"id":"p1","ref":"https://api.podos.io/v1/catalog/products/p1","title":"Renamed","enabled":false}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.BulkUpdateProducts(context.Background(), BulkUpdateProductsRequest{
		Products: []BulkProductUpdate{{ID: "p1", Title: "Renamed", Enabled: boolPtr(false)}},
	})
	if err != nil {
		t.Fatalf("BulkUpdateProducts() error = %v", err)
	}
	if len(result.Products) != 1 || result.Products[0].Title != "Renamed" {
		t.Errorf("Products = %+v, want one renamed product", result.Products)
	}
	if result.NextPageToken != nil {
		t.Errorf("NextPageToken = %v, want nil", result.NextPageToken)
	}
}

func TestBulkUpdateProducts_ExplicitFalseSurvivesMarshaling(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		products := body["products"].([]interface{})
		product := products[0].(map[string]interface{})
		enabled, ok := product["enabled"]
		if !ok {
			t.Fatal("enabled field missing from request body, want explicit false")
		}
		if enabled != false {
			t.Errorf("enabled = %v, want false", enabled)
		}
		seoMetadata := product["seoMetadata"].(map[string]interface{})
		noIndex, ok := seoMetadata["noIndex"]
		if !ok {
			t.Fatal("seoMetadata.noIndex field missing from request body, want explicit false")
		}
		if noIndex != false {
			t.Errorf("seoMetadata.noIndex = %v, want false", noIndex)
		}
		includeInDataFeeds, ok := product["includeInDataFeeds"]
		if !ok {
			t.Fatal("includeInDataFeeds field missing from request body, want explicit false")
		}
		if includeInDataFeeds != false {
			t.Errorf("includeInDataFeeds = %v, want false", includeInDataFeeds)
		}
		showSaleBadge, ok := product["showSaleBadge"]
		if !ok {
			t.Fatal("showSaleBadge field missing from request body, want explicit false")
		}
		if showSaleBadge != false {
			t.Errorf("showSaleBadge = %v, want false", showSaleBadge)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"products":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.BulkUpdateProducts(context.Background(), BulkUpdateProductsRequest{
		Products: []BulkProductUpdate{{
			ID:                 "p1",
			Enabled:            boolPtr(false),
			SEOMetadata:        &CatalogSEOMetadataUpdate{NoIndex: boolPtr(false)},
			IncludeInDataFeeds: boolPtr(false),
			ShowSaleBadge:      boolPtr(false),
		}},
	})
	if err != nil {
		t.Fatalf("BulkUpdateProducts() error = %v", err)
	}
}

func TestBulkUpdateProducts_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.BulkUpdateProducts(context.Background(), BulkUpdateProductsRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- BulkDeleteProducts ---

func TestBulkDeleteProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/catalog/products" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		products := body["products"].([]interface{})
		if len(products) != 2 {
			t.Errorf("products = %v, want 2 ids", products)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.BulkDeleteProducts(context.Background(), []string{"p1", "p2"}); err != nil {
		t.Fatalf("BulkDeleteProducts() error = %v", err)
	}
}

func TestBulkDeleteProducts_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.BulkDeleteProducts(context.Background(), []string{"missing"}); err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- GetProduct ---

func TestGetProduct_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/products/p1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"p1","ref":"https://api.podos.io/v1/catalog/products/p1","title":"Cool Tee","enabled":true}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	product, err := c.GetProduct(context.Background(), "p1")
	if err != nil {
		t.Fatalf("GetProduct() error = %v", err)
	}
	if product.Title != "Cool Tee" {
		t.Errorf("Title = %q, want Cool Tee", product.Title)
	}
}

func TestGetProduct_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetProduct(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- DeleteProduct ---

func TestDeleteProduct_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/catalog/products/p1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteProduct(context.Background(), "p1"); err != nil {
		t.Fatalf("DeleteProduct() error = %v", err)
	}
}

func TestDeleteProduct_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteProduct(context.Background(), "p1"); err == nil {
		t.Fatal("expected error on 403, got nil")
	}
}

// --- UpdateProduct ---

func TestUpdateProduct_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v1/catalog/products/p1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"p1","ref":"https://api.podos.io/v1/catalog/products/p1","title":"New Title","enabled":true}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	product, err := c.UpdateProduct(context.Background(), "p1", UpdateProductRequest{Title: "New Title"})
	if err != nil {
		t.Fatalf("UpdateProduct() error = %v", err)
	}
	if product.Title != "New Title" {
		t.Errorf("Title = %q, want New Title", product.Title)
	}
}

func TestUpdateProduct_ExplicitFalseSurvivesMarshaling(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		enabled, ok := body["enabled"]
		if !ok {
			t.Fatal("enabled field missing from request body, want explicit false")
		}
		if enabled != false {
			t.Errorf("enabled = %v, want false", enabled)
		}
		includeInDataFeeds, ok := body["includeInDataFeeds"]
		if !ok {
			t.Fatal("includeInDataFeeds field missing from request body, want explicit false")
		}
		if includeInDataFeeds != false {
			t.Errorf("includeInDataFeeds = %v, want false", includeInDataFeeds)
		}
		showSaleBadge, ok := body["showSaleBadge"]
		if !ok {
			t.Fatal("showSaleBadge field missing from request body, want explicit false")
		}
		if showSaleBadge != false {
			t.Errorf("showSaleBadge = %v, want false", showSaleBadge)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"p1","ref":"https://api.podos.io/v1/catalog/products/p1","title":"T","enabled":false}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UpdateProduct(context.Background(), "p1", UpdateProductRequest{
		Enabled:            boolPtr(false),
		IncludeInDataFeeds: boolPtr(false),
		ShowSaleBadge:      boolPtr(false),
	})
	if err != nil {
		t.Fatalf("UpdateProduct() error = %v", err)
	}
}

func TestUpdateProduct_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UpdateProduct(context.Background(), "p1", UpdateProductRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- ExportProducts ---

func TestExportProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/products/export" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("id,title\np1,Cool Tee\n"))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	body, err := c.ExportProducts(context.Background(), ExportProductsRequest{Search: "enabled:true"})
	if err != nil {
		t.Fatalf("ExportProducts() error = %v", err)
	}
	if string(body) != "id,title\np1,Cool Tee\n" {
		t.Errorf("body = %q, want CSV content", body)
	}
}

func TestExportProducts_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ExportProducts(context.Background(), ExportProductsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- ImportProducts ---

func TestImportProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/catalog/products/import" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Errorf("Content-Type = %q, want text/plain; charset=utf-8", ct)
		}
		body, _ := io.ReadAll(r.Body)
		if string(body) != "data:text/csv;base64,Zm9v" {
			t.Errorf("body = %q, want data URL", body)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"importId":"13ba26b5-aeb7-44ec-bb40-cc10ff03b07b"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	importID, err := c.ImportProducts(context.Background(), "data:text/csv;base64,Zm9v")
	if err != nil {
		t.Fatalf("ImportProducts() error = %v", err)
	}
	if importID != "13ba26b5-aeb7-44ec-bb40-cc10ff03b07b" {
		t.Errorf("importID = %q, want the import UUID", importID)
	}
}

func TestImportProducts_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ImportProducts(context.Background(), "not-a-data-url")
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- AISEOOptimiseProducts ---

func TestAISEOOptimiseProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/catalog/products/ai-seo-optimise" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"message":"Products queued for optimisation."}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	msg, err := c.AISEOOptimiseProducts(context.Background(), SEOOptimiseProductsRequest{IDs: []string{"p1"}})
	if err != nil {
		t.Fatalf("AISEOOptimiseProducts() error = %v", err)
	}
	if msg != "Products queued for optimisation." {
		t.Errorf("message = %q, want queued message", msg)
	}
}

func TestAISEOOptimiseProducts_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.AISEOOptimiseProducts(context.Background(), SEOOptimiseProductsRequest{IDs: []string{"missing"}})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- AutoMerchProducts ---

func TestAutoMerchProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/catalog/products/auto-merch" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["ids"] == nil {
			t.Error("ids missing from request body")
		}
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"message":"Auto merchandising queued."}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	msg, err := c.AutoMerchProducts(context.Background(), AutoMerchProductsRequest{IDs: []string{"p1"}})
	if err != nil {
		t.Fatalf("AutoMerchProducts() error = %v", err)
	}
	if msg != "Auto merchandising queued." {
		t.Errorf("message = %q, want queued message", msg)
	}
}

func TestAutoMerchProducts_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.AutoMerchProducts(context.Background(), AutoMerchProductsRequest{IDs: []string{"p1"}})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- DuplicateProduct ---

func TestDuplicateProduct_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/catalog/products/duplicate" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"message":"Products queued for duplication."}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	msg, err := c.DuplicateProduct(context.Background(), DuplicateProductsRequest{
		IDs:      []string{"p1"},
		Projects: []string{"other-project"},
	})
	if err != nil {
		t.Fatalf("DuplicateProduct() error = %v", err)
	}
	if msg != "Products queued for duplication." {
		t.Errorf("message = %q, want queued message", msg)
	}
}

func TestDuplicateProduct_ExplicitFalseSurvivesMarshaling(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		skipExisting, ok := body["skipExisting"]
		if !ok {
			t.Fatal("skipExisting field missing from request body, want explicit false")
		}
		if skipExisting != false {
			t.Errorf("skipExisting = %v, want false", skipExisting)
		}
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte(`{"message":"queued"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.DuplicateProduct(context.Background(), DuplicateProductsRequest{
		IDs:          []string{"p1"},
		Projects:     []string{"other-project"},
		SkipExisting: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("DuplicateProduct() error = %v", err)
	}
}

func TestDuplicateProduct_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.DuplicateProduct(context.Background(), DuplicateProductsRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- ListVariants ---

func TestListVariants_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/variants" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"variants":[{"id":"v1","ref":"https://api.podos.io/v1/catalog/variants/v1"}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListVariants(context.Background(), ListVariantsRequest{})
	if err != nil {
		t.Fatalf("ListVariants() error = %v", err)
	}
	if len(result.Variants) != 1 || result.Variants[0].ID != "v1" {
		t.Errorf("Variants = %+v, want one variant v1", result.Variants)
	}
}

func TestListVariants_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListVariants(context.Background(), ListVariantsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- GetVariant ---

func TestGetVariant_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/variants/v1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"v1","ref":"https://api.podos.io/v1/catalog/variants/v1"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	variant, err := c.GetVariant(context.Background(), "v1")
	if err != nil {
		t.Fatalf("GetVariant() error = %v", err)
	}
	if variant.ID != "v1" {
		t.Errorf("variant.ID = %q, want v1", variant.ID)
	}
}

func TestGetVariant_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetVariant(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ListApplicationTechnologies ---

func TestListApplicationTechnologies_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/applications/technologies" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"applicationTechnologies":[{"id":"t1","name":"DTG","code":"dtg"}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	technologies, err := c.ListApplicationTechnologies(context.Background(), ListApplicationTechnologiesRequest{})
	if err != nil {
		t.Fatalf("ListApplicationTechnologies() error = %v", err)
	}
	if len(technologies) != 1 || technologies[0].Code != "dtg" {
		t.Errorf("technologies = %+v, want one dtg technology", technologies)
	}
}

func TestListApplicationTechnologies_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListApplicationTechnologies(context.Background(), ListApplicationTechnologiesRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- ListApplicationSets ---

func TestListApplicationSets_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/applications/sets" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"applicationSets":[{"id":"s1","ref":"https://api.podos.io/v1/catalog/applications/sets/s1","name":"T-shirt","width":1000,"height":1000,"dpi":300,"records":[]}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListApplicationSets(context.Background(), ListApplicationSetsRequest{})
	if err != nil {
		t.Fatalf("ListApplicationSets() error = %v", err)
	}
	if len(result.ApplicationSets) != 1 || result.ApplicationSets[0].Name != "T-shirt" {
		t.Errorf("ApplicationSets = %+v, want one T-shirt set", result.ApplicationSets)
	}
}

func TestListApplicationSets_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListApplicationSets(context.Background(), ListApplicationSetsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- CreateApplicationSet ---

func TestCreateApplicationSet_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/catalog/applications/sets" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["name"] != "T-shirt" {
			t.Errorf("name = %v, want T-shirt", body["name"])
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"s1","ref":"https://api.podos.io/v1/catalog/applications/sets/s1","name":"T-shirt","width":1000,"height":1000,"dpi":300,"records":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	set, err := c.CreateApplicationSet(context.Background(), CreateApplicationSetRequest{
		Name:   "T-shirt",
		Width:  1000,
		Height: 1000,
		DPI:    300,
		Records: []CatalogApplicationSetRecord{
			{
				Attributes:   []CatalogAttribute{{Name: "Size", Value: "XL"}},
				Applications: []Application{{Technology: "dtg", Placement: "front", Src: "https://images.example.com/art.png"}},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateApplicationSet() error = %v", err)
	}
	if set.ID != "s1" {
		t.Errorf("set.ID = %q, want s1", set.ID)
	}
}

func TestCreateApplicationSet_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateApplicationSet(context.Background(), CreateApplicationSetRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- GetApplicationSet ---

func TestGetApplicationSet_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/applications/sets/s1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"s1","ref":"https://api.podos.io/v1/catalog/applications/sets/s1","name":"T-shirt","width":1000,"height":1000,"dpi":300,"records":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	set, err := c.GetApplicationSet(context.Background(), "s1")
	if err != nil {
		t.Fatalf("GetApplicationSet() error = %v", err)
	}
	if set.Name != "T-shirt" {
		t.Errorf("Name = %q, want T-shirt", set.Name)
	}
}

func TestGetApplicationSet_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetApplicationSet(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- UpdateApplicationSet ---

func TestUpdateApplicationSet_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v1/catalog/applications/sets/s1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"s1","ref":"https://api.podos.io/v1/catalog/applications/sets/s1","name":"New Name","width":1000,"height":1000,"dpi":300,"records":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	set, err := c.UpdateApplicationSet(context.Background(), "s1", UpdateApplicationSetRequest{Name: "New Name"})
	if err != nil {
		t.Fatalf("UpdateApplicationSet() error = %v", err)
	}
	if set.Name != "New Name" {
		t.Errorf("Name = %q, want New Name", set.Name)
	}
}

func TestUpdateApplicationSet_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UpdateApplicationSet(context.Background(), "s1", UpdateApplicationSetRequest{})
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- DeleteApplicationSet ---

func TestDeleteApplicationSet_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/catalog/applications/sets/s1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteApplicationSet(context.Background(), "s1"); err != nil {
		t.Fatalf("DeleteApplicationSet() error = %v", err)
	}
}

func TestDeleteApplicationSet_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteApplicationSet(context.Background(), "missing"); err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ListApplicationGroups ---

func TestListApplicationGroups_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/applications/groups" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"applicationGroups":[{"id":"g1","ref":"https://api.podos.io/v1/catalog/applications/groups/g1","name":"Logo 1","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListApplicationGroups(context.Background(), ListApplicationGroupsRequest{})
	if err != nil {
		t.Fatalf("ListApplicationGroups() error = %v", err)
	}
	if len(result.ApplicationGroups) != 1 || result.ApplicationGroups[0].Name != "Logo 1" {
		t.Errorf("ApplicationGroups = %+v, want one Logo 1 group", result.ApplicationGroups)
	}
}

func TestListApplicationGroups_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListApplicationGroups(context.Background(), ListApplicationGroupsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- CreateApplicationGroup ---

func TestCreateApplicationGroup_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/catalog/applications/groups" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body map[string]interface{}
		json.NewDecoder(r.Body).Decode(&body)
		if body["name"] != "Logo 1" {
			t.Errorf("name = %v, want Logo 1", body["name"])
		}
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"g1","ref":"https://api.podos.io/v1/catalog/applications/groups/g1","name":"Logo 1","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	group, err := c.CreateApplicationGroup(context.Background(), "Logo 1")
	if err != nil {
		t.Fatalf("CreateApplicationGroup() error = %v", err)
	}
	if group.ID != "g1" {
		t.Errorf("group.ID = %q, want g1", group.ID)
	}
}

func TestCreateApplicationGroup_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateApplicationGroup(context.Background(), "")
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- GetApplicationGroup ---

func TestGetApplicationGroup_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/applications/groups/g1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"g1","ref":"https://api.podos.io/v1/catalog/applications/groups/g1","name":"Logo 1","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	group, err := c.GetApplicationGroup(context.Background(), "g1")
	if err != nil {
		t.Fatalf("GetApplicationGroup() error = %v", err)
	}
	if group.Name != "Logo 1" {
		t.Errorf("Name = %q, want Logo 1", group.Name)
	}
}

func TestGetApplicationGroup_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetApplicationGroup(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- UpdateApplicationGroup ---

func TestUpdateApplicationGroup_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v1/catalog/applications/groups/g1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"g1","ref":"https://api.podos.io/v1/catalog/applications/groups/g1","name":"Logo 2","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	group, err := c.UpdateApplicationGroup(context.Background(), "g1", "Logo 2")
	if err != nil {
		t.Fatalf("UpdateApplicationGroup() error = %v", err)
	}
	if group.Name != "Logo 2" {
		t.Errorf("Name = %q, want Logo 2", group.Name)
	}
}

func TestUpdateApplicationGroup_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UpdateApplicationGroup(context.Background(), "g1", "Logo 2")
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
}

// --- DeleteApplicationGroup ---

func TestDeleteApplicationGroup_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/catalog/applications/groups/g1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteApplicationGroup(context.Background(), "g1"); err != nil {
		t.Fatalf("DeleteApplicationGroup() error = %v", err)
	}
}

func TestDeleteApplicationGroup_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteApplicationGroup(context.Background(), "missing"); err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// --- ListCatalogAnalytics ---

func TestListCatalogAnalytics_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/analytics" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"analytics":[{"id":"p1","sales":10,"traffic":100,"conversionRate":10,"basketRate":20,"revenue":500}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	items, err := c.ListCatalogAnalytics(context.Background(), ListCatalogAnalyticsRequest{})
	if err != nil {
		t.Fatalf("ListCatalogAnalytics() error = %v", err)
	}
	if len(items) != 1 || items[0].Revenue != 500 {
		t.Errorf("items = %+v, want one item with revenue 500", items)
	}
}

func TestListCatalogAnalytics_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListCatalogAnalytics(context.Background(), ListCatalogAnalyticsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- ExportCatalogAnalytics ---

func TestExportCatalogAnalytics_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/analytics/export" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("id,revenue\np1,500\n"))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	body, err := c.ExportCatalogAnalytics(context.Background(), ExportCatalogAnalyticsRequest{})
	if err != nil {
		t.Fatalf("ExportCatalogAnalytics() error = %v", err)
	}
	if string(body) != "id,revenue\np1,500\n" {
		t.Errorf("body = %q, want CSV content", body)
	}
}

func TestExportCatalogAnalytics_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ExportCatalogAnalytics(context.Background(), ExportCatalogAnalyticsRequest{})
	if err == nil {
		t.Fatal("expected error on 403, got nil")
	}
}

// --- GetCatalogAnalyticsSummary ---

func TestGetCatalogAnalyticsSummary_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/analytics/summary" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"summary":"The CR% is up but the AOV is down","recommendations":[],"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	summary, err := c.GetCatalogAnalyticsSummary(context.Background())
	if err != nil {
		t.Fatalf("GetCatalogAnalyticsSummary() error = %v", err)
	}
	if summary.Summary != "The CR% is up but the AOV is down" {
		t.Errorf("Summary = %q, want the AI summary text", summary.Summary)
	}
}

func TestGetCatalogAnalyticsSummary_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetCatalogAnalyticsSummary(context.Background())
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- ListProductTypes ---

func TestListProductTypes_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/product-types" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"productTypes":[{"id":"pt1","name":"Printed T-Shirt"}],"nextPageToken":2}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	result, err := c.ListProductTypes(context.Background(), ListProductTypesRequest{})
	if err != nil {
		t.Fatalf("ListProductTypes() error = %v", err)
	}
	if len(result.ProductTypes) != 1 || result.ProductTypes[0].Name != "Printed T-Shirt" {
		t.Errorf("ProductTypes = %+v, want one Printed T-Shirt type", result.ProductTypes)
	}
	if result.NextPageToken == nil || *result.NextPageToken != 2 {
		t.Errorf("NextPageToken = %v, want 2", result.NextPageToken)
	}
}

func TestListProductTypes_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListProductTypes(context.Background(), ListProductTypesRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

// --- ListCreators ---

func TestListCreators_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/catalog/creators" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"creators":[{"id":"u1","username":"grant","avatar":{"thumbnail":null,"original":null}}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	creators, err := c.ListCreators(context.Background(), ListCreatorsRequest{})
	if err != nil {
		t.Fatalf("ListCreators() error = %v", err)
	}
	if len(creators) != 1 || creators[0].Username != "grant" {
		t.Errorf("creators = %+v, want one creator grant", creators)
	}
}

func TestListCreators_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListCreators(context.Background(), ListCreatorsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestCreateProduct_SendsRetailPriceInMajorUnits(t *testing.T) {
	var body struct {
		Variants []struct {
			RetailPrice struct {
				Amount float64 `json:"amount"`
			} `json:"retailPrice"`
		} `json:"variants"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&body)
		w.Write([]byte(`{"variants":[{"ref":"v"}]}`))
	}))
	defer srv.Close()

	c := NewClient("k", "p", WithBaseURL(srv.URL))
	if _, err := c.CreateProduct(context.Background(), CreateProductRequest{Price: 1999, CurrencyCode: "GBP"}); err != nil {
		t.Fatalf("CreateProduct() error = %v", err)
	}
	if got := body.Variants[0].RetailPrice.Amount; got != 19.99 {
		t.Errorf("retailPrice.amount = %v, want 19.99", got)
	}
}
