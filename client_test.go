package teemillgo

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewClient_Defaults(t *testing.T) {
	c := NewClient("key", "proj")
	if c.baseURL != defaultBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, defaultBaseURL)
	}
	if c.http.Timeout != defaultTimeout {
		t.Errorf("http.Timeout = %v, want %v", c.http.Timeout, defaultTimeout)
	}
}

func TestWithBaseURL(t *testing.T) {
	c := NewClient("key", "proj", WithBaseURL("http://example.test"))
	if c.baseURL != "http://example.test" {
		t.Errorf("baseURL = %q, want http://example.test", c.baseURL)
	}
}

func TestWithHTTPClient(t *testing.T) {
	custom := &http.Client{Timeout: 5 * time.Second}
	c := NewClient("key", "proj", WithHTTPClient(custom))
	if c.http != custom {
		t.Error("expected WithHTTPClient to install the given *http.Client")
	}
}

func TestDo_JSONBodyAndProjectQueryParam(t *testing.T) {
	var gotAuth, gotProject, gotContentType string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotProject = r.URL.Query().Get("project")
		gotContentType = r.Header.Get("Content-Type")
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	var out struct {
		OK bool `json:"ok"`
	}
	err := c.do(context.Background(), requestSpec{
		method:   http.MethodPost,
		path:     "/v1/thing",
		jsonBody: map[string]string{"name": "widget"},
	}, &out)
	if err != nil {
		t.Fatalf("do() error = %v", err)
	}
	if !out.OK {
		t.Error("expected decoded out.OK = true")
	}
	if gotAuth != "test-key" {
		t.Errorf("Authorization header = %q, want test-key", gotAuth)
	}
	if gotProject != "test-project" {
		t.Errorf("project query param = %q, want test-project", gotProject)
	}
	if gotContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if gotBody["name"] != "widget" {
		t.Errorf("body[name] = %v, want widget", gotBody["name"])
	}
}

func TestDo_RawBodyAndHeaders(t *testing.T) {
	var gotContentType, gotDisposition string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		gotDisposition = r.Header.Get("Content-Disposition")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.do(context.Background(), requestSpec{
		method:      http.MethodPost,
		path:        "/v1/upload",
		rawBody:     []byte("binary-data"),
		contentType: "image/png",
		headers:     map[string]string{"Content-Disposition": `attachment; filename="a.png"`},
	}, nil)
	if err != nil {
		t.Fatalf("do() error = %v", err)
	}
	if gotContentType != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", gotContentType)
	}
	if gotDisposition != `attachment; filename="a.png"` {
		t.Errorf("Content-Disposition = %q, want the given header", gotDisposition)
	}
	if string(gotBody) != "binary-data" {
		t.Errorf("body = %q, want binary-data", gotBody)
	}
}

func TestDo_NonSuccessReturnsAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"message":"bad input"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	err := c.do(context.Background(), requestSpec{method: http.MethodGet, path: "/v1/thing"}, nil)
	if err == nil {
		t.Fatal("expected error on 400, got nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want 400", apiErr.StatusCode)
	}
	if !strings.Contains(string(apiErr.Body), "bad input") {
		t.Errorf("Body = %q, want it to contain the response body", apiErr.Body)
	}
}

func TestDo_EmptyResponseBodySkipsDecode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	var out struct{ X string }
	if err := c.do(context.Background(), requestSpec{method: http.MethodGet, path: "/v1/thing"}, &out); err != nil {
		t.Fatalf("do() error = %v", err)
	}
}
