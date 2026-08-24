package teemillgo

import (
	"context"
	"encoding/json"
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
