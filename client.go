// Package teemillgo talks to Teemill's PodOS platform: Drive, GFN Catalog,
// Product Catalog, Orders, Pickfaces, and Ecommerce APIs. See docs/ for the
// vendored OpenAPI specs and a worked custom-artwork-order walkthrough.
package teemillgo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.teemill.com"
const defaultTimeout = 30 * time.Second

// Client talks to Teemill's PodOS platform.
type Client struct {
	apiKey  string
	project string
	baseURL string
	http    *http.Client
}

// Option configures a Client constructed by NewClient.
type Option func(*Client)

// WithHTTPClient overrides the default *http.Client (e.g. for a different
// timeout, custom transport, or retry logic).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.http = hc }
}

// WithBaseURL overrides the default PodOS base URL. Mainly useful for
// pointing at a test server.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = baseURL }
}

// NewClient creates a Client. project is the PodOS project slug, sent as a
// required query parameter on every request.
func NewClient(apiKey, project string, opts ...Option) *Client {
	c := &Client{
		apiKey:  apiKey,
		project: project,
		baseURL: defaultBaseURL,
		http:    &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// APIError is returned for any non-2xx response from the PodOS API.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Body       []byte
}

func (e *APIError) Error() string {
	body := strings.TrimSpace(string(e.Body))
	if body == "" {
		return fmt.Sprintf("teemillgo: %s %s: status %d", e.Method, e.Path, e.StatusCode)
	}
	return fmt.Sprintf("teemillgo: %s %s: status %d: %s", e.Method, e.Path, e.StatusCode, body)
}

// requestSpec describes one HTTP request to the PodOS API.
type requestSpec struct {
	method      string
	path        string            // e.g. "/v1/drive/files"
	query       url.Values        // optional, merged with the required project param
	jsonBody    any               // marshaled as JSON if set; mutually exclusive with rawBody
	rawBody     []byte            // used instead of jsonBody for binary payloads
	contentType string            // required when rawBody is set; defaults to application/json for jsonBody
	headers     map[string]string // extra headers, e.g. Content-Disposition
}

// doRequest executes req against the PodOS API and returns the raw response
// body. Used directly by endpoints that return non-JSON bytes (e.g.
// DownloadFile, DownloadPublicFile), and by do for the JSON-decoding case.
// On a non-2xx response it returns *APIError.
func (c *Client) doRequest(ctx context.Context, req requestSpec) ([]byte, error) {
	query := url.Values{}
	for k, vals := range req.query {
		query[k] = append([]string(nil), vals...)
	}
	query.Set("project", c.project)

	fullURL := c.baseURL + req.path + "?" + query.Encode()

	var bodyReader io.Reader
	contentType := req.contentType
	switch {
	case req.rawBody != nil:
		bodyReader = bytes.NewReader(req.rawBody)
	case req.jsonBody != nil:
		payload, err := json.Marshal(req.jsonBody)
		if err != nil {
			return nil, fmt.Errorf("teemillgo: marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(payload)
		if contentType == "" {
			contentType = "application/json"
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, req.method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("teemillgo: build request: %w", err)
	}
	httpReq.Header.Set("Authorization", c.apiKey)
	if contentType != "" {
		httpReq.Header.Set("Content-Type", contentType)
	}
	for k, v := range req.headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("teemillgo: %s %s: %w", req.method, req.path, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("teemillgo: %s %s: read response: %w", req.method, req.path, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Method: req.method, Path: req.path, Body: respBody}
	}

	return respBody, nil
}

// do executes req against the PodOS API and, on a 2xx response, decodes the
// JSON body into out (skipped if out is nil or the body is empty). On a
// non-2xx response it returns *APIError.
func (c *Client) do(ctx context.Context, req requestSpec, out any) error {
	respBody, err := c.doRequest(ctx, req)
	if err != nil {
		return err
	}
	if out == nil || len(respBody) == 0 {
		return nil
	}
	if err := json.Unmarshal(respBody, out); err != nil {
		return fmt.Errorf("teemillgo: %s %s: decode response: %w", req.method, req.path, err)
	}
	return nil
}
