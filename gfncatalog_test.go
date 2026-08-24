package teemillgo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListGFNStatements_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/statements" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"statements":[{"id":"s1","ref":"https://api.podos.io/v1/gfn/statements/s1","total":100,"startDate":"2020-01-01T00:00:00Z","endDate":"2020-01-31T23:59:59Z","createdAt":"2020-01-31T23:59:59Z","fulfillmentCount":10}],"nextPageToken":2}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	statements, err := c.ListGFNStatements(context.Background())
	if err != nil {
		t.Fatalf("ListGFNStatements() error = %v", err)
	}
	if len(statements) != 1 || statements[0].ID != "s1" || statements[0].FulfillmentCount != 10 {
		t.Errorf("statements = %+v, want one statement with id s1", statements)
	}
}

func TestListGFNStatements_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListGFNStatements(context.Background())
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestGetGFNStatement_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/statements/s1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"s1","ref":"https://api.podos.io/v1/gfn/statements/s1","total":100,"startDate":"2020-01-01T00:00:00Z","endDate":"2020-01-31T23:59:59Z","createdAt":"2020-01-31T23:59:59Z","fulfillmentCount":10,"issuedAt":"2020-01-31T23:59:59Z"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	statement, err := c.GetGFNStatement(context.Background(), "s1")
	if err != nil {
		t.Fatalf("GetGFNStatement() error = %v", err)
	}
	if statement.ID != "s1" || statement.Total != 100 {
		t.Errorf("statement = %+v, want id s1, total 100", statement)
	}
}

func TestGetGFNStatement_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetGFNStatement(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestListGFNTransactions_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/transactions" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("statementId"); got != "s1" {
			t.Errorf("statementId query param = %q, want s1", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"transactions":[{"id":"t1","ref":"https://api.podos.io/v1/gfn/transactions/t1","type":"application","taxable":true,"description":"Application cost","cost":3.4,"fulfillmentId":12345,"orderId":12345,"createdAt":"2020-01-01T00:00:00Z","quantity":1}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	transactions, err := c.ListGFNTransactions(context.Background(), ListGFNTransactionsRequest{StatementID: "s1"})
	if err != nil {
		t.Fatalf("ListGFNTransactions() error = %v", err)
	}
	if len(transactions) != 1 || transactions[0].ID != "t1" || transactions[0].Cost != 3.4 {
		t.Errorf("transactions = %+v, want one transaction with id t1, cost 3.4", transactions)
	}
}

func TestListGFNTransactions_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListGFNTransactions(context.Background(), ListGFNTransactionsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestGetGFNTransaction_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/transactions/t1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"t1","ref":"https://api.podos.io/v1/gfn/transactions/t1","type":"shipping","taxable":false,"cost":5,"createdAt":"2020-01-01T00:00:00Z","quantity":1}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	transaction, err := c.GetGFNTransaction(context.Background(), "t1")
	if err != nil {
		t.Fatalf("GetGFNTransaction() error = %v", err)
	}
	if transaction.ID != "t1" || transaction.Type != "shipping" {
		t.Errorf("transaction = %+v, want id t1, type shipping", transaction)
	}
}

func TestGetGFNTransaction_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetGFNTransaction(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestListGFNTransactionFulfillments_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/transactions/fulfillments" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("statementId"); got != "s1" {
			t.Errorf("statementId query param = %q, want s1", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"fulfillments":[{"id":1234,"merchantRef":"TM1234","total":100,"createdAt":"2020-01-31T23:59:59Z"}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	fulfillments, err := c.ListGFNTransactionFulfillments(context.Background(), ListGFNTransactionFulfillmentsRequest{StatementID: "s1"})
	if err != nil {
		t.Fatalf("ListGFNTransactionFulfillments() error = %v", err)
	}
	if len(fulfillments) != 1 || fulfillments[0].ID != 1234 || fulfillments[0].MerchantRef != "TM1234" {
		t.Errorf("fulfillments = %+v, want one fulfillment with id 1234", fulfillments)
	}
}

func TestListGFNTransactionFulfillments_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListGFNTransactionFulfillments(context.Background(), ListGFNTransactionFulfillmentsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestExportGFNTransactions_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/gfn/transactions/export" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("id,cost\nt1,3.4\n"))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	csv, err := c.ExportGFNTransactions(context.Background(), ExportGFNTransactionsRequest{Statement: "s1"})
	if err != nil {
		t.Fatalf("ExportGFNTransactions() error = %v", err)
	}
	if string(csv) != "id,cost\nt1,3.4\n" {
		t.Errorf("csv = %q, want %q", string(csv), "id,cost\nt1,3.4\n")
	}
}

func TestExportGFNTransactions_Queued(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	body, err := c.ExportGFNTransactions(context.Background(), ExportGFNTransactionsRequest{})
	if err != nil {
		t.Fatalf("ExportGFNTransactions() error = %v", err)
	}
	if len(body) != 0 {
		t.Errorf("body = %q, want empty (queued)", body)
	}
}

func TestExportGFNTransactions_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ExportGFNTransactions(context.Background(), ExportGFNTransactionsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestListGFNCatalogProducts_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/catalog/products" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("search"); got != "styleCode:RNA1" {
			t.Errorf("search query param = %q, want styleCode:RNA1", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"products":[{"id":"gfn-1","ref":"https://api.podos.io/v1/gfn/catalog/products/gfn-1","title":"Unisex Hoodie","styleCode":"RNA1","variants":[{"id":"v1","ref":"https://api.podos.io/v1/gfn/catalog/variants/v1"}],"attributes":[{"name":"Colour","sortOrder":1,"values":[{"sortOrder":1,"value":"Black"}]}]}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	products, err := c.ListGFNCatalogProducts(context.Background(), ListGFNCatalogProductsRequest{Search: "styleCode:RNA1"})
	if err != nil {
		t.Fatalf("ListGFNCatalogProducts() error = %v", err)
	}
	if len(products) != 1 || products[0].ID != "gfn-1" || products[0].Title != "Unisex Hoodie" {
		t.Errorf("products = %+v, want one product with id gfn-1, title Unisex Hoodie", products)
	}
}

func TestListGFNCatalogProducts_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListGFNCatalogProducts(context.Background(), ListGFNCatalogProductsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestGetGFNCatalogProduct_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/catalog/products/gfn-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"gfn-1","ref":"https://api.podos.io/v1/gfn/catalog/products/gfn-1","title":"Unisex Hoodie","styleCode":"RNA1","variants":[],"attributes":[]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	product, err := c.GetGFNCatalogProduct(context.Background(), "gfn-1")
	if err != nil {
		t.Fatalf("GetGFNCatalogProduct() error = %v", err)
	}
	if product.ID != "gfn-1" || product.StyleCode != "RNA1" {
		t.Errorf("product = %+v, want id gfn-1, styleCode RNA1", product)
	}
}

func TestGetGFNCatalogProduct_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetGFNCatalogProduct(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestListGFNCatalogVariants_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/catalog/variants" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("search"); got != "product_id:gfn-1" {
			t.Errorf("search query param = %q, want product_id:gfn-1", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"variants":[{"id":"v1","ref":"https://api.podos.io/v1/gfn/catalog/variants/v1","sku":"RNA1-Black-XS","product":{"id":"gfn-1","name":"Unisex Hoodie","ref":"https://api.podos.io/v1/gfn/catalog/products/gfn-1"},"attributes":[{"name":"Colour","value":"Black"}],"stock":{"level":100,"locations":[{"country":"GB","level":100}]}}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	variants, err := c.ListGFNCatalogVariants(context.Background(), ListGFNCatalogVariantsRequest{Search: "product_id:gfn-1"})
	if err != nil {
		t.Fatalf("ListGFNCatalogVariants() error = %v", err)
	}
	if len(variants) != 1 || variants[0].ID != "v1" || variants[0].SKU != "RNA1-Black-XS" || variants[0].Stock.Level != 100 {
		t.Errorf("variants = %+v, want one variant with id v1, sku RNA1-Black-XS, stock level 100", variants)
	}
}

func TestListGFNCatalogVariants_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListGFNCatalogVariants(context.Background(), ListGFNCatalogVariantsRequest{})
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestGetGFNCatalogVariant_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/catalog/variants/v1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"v1","ref":"https://api.podos.io/v1/gfn/catalog/variants/v1","sku":"RNA1-Black-XS","product":{"id":"gfn-1","name":"Unisex Hoodie","ref":"https://api.podos.io/v1/gfn/catalog/products/gfn-1"},"attributes":[{"name":"Colour","value":"Black"}],"stock":{"level":100,"locations":[]}}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	variant, err := c.GetGFNCatalogVariant(context.Background(), "v1")
	if err != nil {
		t.Fatalf("GetGFNCatalogVariant() error = %v", err)
	}
	if variant.ID != "v1" || variant.Product.ID != "gfn-1" {
		t.Errorf("variant = %+v, want id v1, product id gfn-1", variant)
	}
}

func TestGetGFNCatalogVariant_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetGFNCatalogVariant(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestListGFNCatalogStock_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/catalog/stock" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"variants":[{"id":"v1","name":"Men's Basic T-shirt","sku":"cnr1-123","ref":"https://api.podos.io/v1/gfn/catalog/variants/v1","productRef":"https://api.podos.io/v1/gfn/catalog/products/gfn-1","stock":{"level":411,"locations":[{"country":"GB","level":324},{"country":"US","level":87}]}}],"nextPageToken":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	stock, err := c.ListGFNCatalogStock(context.Background())
	if err != nil {
		t.Fatalf("ListGFNCatalogStock() error = %v", err)
	}
	if len(stock) != 1 || stock[0].ID != "v1" || stock[0].Stock.Level != 411 {
		t.Errorf("stock = %+v, want one entry with id v1, stock level 411", stock)
	}
}

func TestListGFNCatalogStock_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.ListGFNCatalogStock(context.Background())
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}

func TestGetGFNCatalogStock_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gfn/catalog/stock/v1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"v1","name":"Men's Basic T-shirt","sku":"cnr1-123","ref":"https://api.podos.io/v1/gfn/catalog/variants/v1","productRef":"https://api.podos.io/v1/gfn/catalog/products/gfn-1","stock":{"level":411,"locations":[{"country":"GB","level":324}]}}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	stock, err := c.GetGFNCatalogStock(context.Background(), "v1")
	if err != nil {
		t.Fatalf("GetGFNCatalogStock() error = %v", err)
	}
	if stock.ID != "v1" || stock.Stock.Level != 411 {
		t.Errorf("stock = %+v, want id v1, stock level 411", stock)
	}
}

func TestGetGFNCatalogStock_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetGFNCatalogStock(context.Background(), "v1")
	if err == nil {
		t.Fatal("expected error on 500, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Errorf("error = %v, want *APIError", err)
	}
}
