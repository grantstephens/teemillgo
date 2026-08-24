package teemillgo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// UploadArtwork uploads a PNG to Drive and makes it publicly accessible,
// returning the resulting public URL for use as a design application's
// src. Drive uploads require a Content-Disposition header naming the
// file — undocumented in the OpenAPI spec, found by testing directly
// against the live API. filename must be unique per upload: Drive 409s on
// a repeat of an already-used filename (confirmed live — a static
// filename would silently break artwork for every order after the first).
//
// Every Drive path in the vendored OpenAPI spec (docs/drive.yaml) is
// documented without a /v1/drive prefix, but the live API requires it —
// confirmed by testing directly against the live API (this is the bug
// fixed in eyd commit b726eee). Every Drive method in this library
// prepends /v1/drive to spec paths for that reason.
func (c *Client) UploadArtwork(ctx context.Context, png []byte, filename string) (publicURL string, err error) {
	fileID, err := c.uploadFile(ctx, png, filename)
	if err != nil {
		return "", fmt.Errorf("teemillgo: upload file: %w", err)
	}
	publicURL, err = c.makePublic(ctx, fileID)
	if err != nil {
		return "", fmt.Errorf("teemillgo: make file public: %w", err)
	}
	return publicURL, nil
}

func (c *Client) uploadFile(ctx context.Context, png []byte, filename string) (fileID string, err error) {
	var body struct {
		File string `json:"file"`
	}
	err = c.do(ctx, requestSpec{
		method:      "POST",
		path:        "/v1/drive/files",
		rawBody:     png,
		contentType: "image/png",
		headers: map[string]string{
			"Content-Disposition": fmt.Sprintf(`attachment; filename="%s"`, filename),
		},
	}, &body)
	if err != nil {
		return "", err
	}
	return body.File, nil
}

func (c *Client) makePublic(ctx context.Context, fileID string) (publicURL string, err error) {
	var body struct {
		PublicURL string `json:"publicUrl"`
	}
	err = c.do(ctx, requestSpec{
		method:   "PATCH",
		path:     "/v1/drive/metadata/" + fileID,
		jsonBody: map[string]bool{"public": true},
	}, &body)
	if err != nil {
		return "", err
	}
	return body.PublicURL, nil
}

// doRaw executes req against the PodOS API exactly like do, but returns the
// raw response body instead of JSON-decoding it. Used for endpoints that
// return file bytes rather than JSON, e.g. DownloadFile and
// DownloadPublicFile.
func (c *Client) doRaw(ctx context.Context, req requestSpec) ([]byte, error) {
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

// DriveFileMetadata is the metadata PodOS Drive tracks for an uploaded
// file.
type DriveFileMetadata struct {
	File      string   `json:"file"`
	Name      string   `json:"name"`
	Mime      string   `json:"mime"`
	Size      int64    `json:"size"`
	Tags      []string `json:"tags"`
	SourceURL string   `json:"sourceUrl"`
	PublicURL string   `json:"publicUrl"`
}

// Healthz reports whether the Drive API is up.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) Healthz(ctx context.Context) error {
	return c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/healthz"}, nil)
}

// DownloadFile downloads the raw content of the given file.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DownloadFile(ctx context.Context, fileID string) ([]byte, error) {
	return c.doRaw(ctx, requestSpec{method: "GET", path: "/v1/drive/files/" + fileID})
}

// UploadFileAs uploads content to Drive under a caller-chosen fileID,
// rather than letting Drive generate one (as UploadArtwork/uploadFile do).
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) UploadFileAs(ctx context.Context, fileID string, content []byte, contentType string) (DriveFileMetadata, error) {
	var out DriveFileMetadata
	err := c.do(ctx, requestSpec{
		method:      "POST",
		path:        "/v1/drive/files/" + fileID,
		rawBody:     content,
		contentType: contentType,
	}, &out)
	if err != nil {
		return DriveFileMetadata{}, err
	}
	return out, nil
}

// DeleteFile permanently deletes a file and its metadata.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DeleteFile(ctx context.Context, fileID string) error {
	return c.do(ctx, requestSpec{method: "DELETE", path: "/v1/drive/files/" + fileID}, nil)
}

// DownloadPublicFile downloads the raw content of a file that has been
// marked public, without requiring authentication.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DownloadPublicFile(ctx context.Context, project, fileID string) ([]byte, error) {
	return c.doRaw(ctx, requestSpec{method: "GET", path: "/v1/drive/public/" + project + "/files/" + fileID})
}

// ListMetadata lists file metadata for the project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListMetadata(ctx context.Context) ([]DriveFileMetadata, error) {
	var out struct {
		Metadata []DriveFileMetadata `json:"metadata"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/metadata"}, &out); err != nil {
		return nil, err
	}
	return out.Metadata, nil
}

// GetMetadata retrieves the metadata for a single file.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetMetadata(ctx context.Context, fileID string) (DriveFileMetadata, error) {
	var out DriveFileMetadata
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/metadata/" + fileID}, &out); err != nil {
		return DriveFileMetadata{}, err
	}
	return out, nil
}

// DriveSyncResult reports the outcome of a TriggerSync call.
type DriveSyncResult struct {
	Attempted  int `json:"attempted"`
	Successful int `json:"successful"`
	Existing   int `json:"existing"`
}

// TriggerSync migrates files from a previous storage system into the
// current Drive project. Files already present in Drive are skipped.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) TriggerSync(ctx context.Context) (DriveSyncResult, error) {
	var out DriveSyncResult
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/sync"}, &out); err != nil {
		return DriveSyncResult{}, err
	}
	return out, nil
}

// DriveSyncStatus reports the progress of an in-flight (or completed) file
// migration into Drive.
type DriveSyncStatus struct {
	Total   int `json:"total"`
	Synced  int `json:"synced"`
	Pending int `json:"pending"`
}

// GetSyncStatus reports the progress of the file migration into Drive.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetSyncStatus(ctx context.Context) (DriveSyncStatus, error) {
	var out DriveSyncStatus
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/sync/status"}, &out); err != nil {
		return DriveSyncStatus{}, err
	}
	return out, nil
}

// DriveTag is a tag used across files in a Drive project, with its usage
// count.
type DriveTag struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ListTags lists all tags used across files in the project, with their
// usage counts.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListTags(ctx context.Context) ([]DriveTag, error) {
	var out struct {
		Tags []DriveTag `json:"tags"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/tags"}, &out); err != nil {
		return nil, err
	}
	return out.Tags, nil
}

// DriveProject is a configured Drive project (x-podos-internal admin
// surface).
type DriveProject struct {
	ID        string `json:"id"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	DeletedAt string `json:"deletedAt,omitempty"`
}

// ListAdminProjects lists all configured Drive projects.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) ListAdminProjects(ctx context.Context) ([]DriveProject, error) {
	var out struct {
		Projects []DriveProject `json:"projects"`
	}
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/admin/projects"}, &out); err != nil {
		return nil, err
	}
	return out.Projects, nil
}

// GetAdminProject retrieves the configuration details of a specific Drive
// project.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetAdminProject(ctx context.Context, projectID string) (DriveProject, error) {
	var out DriveProject
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/admin/projects/" + projectID}, &out); err != nil {
		return DriveProject{}, err
	}
	return out, nil
}

// CreateAdminProject provisions a new Drive project with the given cloud
// storage service account credentials.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) CreateAdminProject(ctx context.Context, projectID string, serviceAccount map[string]any) (DriveProject, error) {
	var out DriveProject
	err := c.do(ctx, requestSpec{
		method: "POST",
		path:   "/v1/drive/admin/projects/" + projectID,
		jsonBody: map[string]any{
			"serviceAccount": serviceAccount,
		},
	}, &out)
	if err != nil {
		return DriveProject{}, err
	}
	return out, nil
}

// UpdateAdminProject updates an existing Drive project's cloud storage
// service account credentials.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) UpdateAdminProject(ctx context.Context, projectID string, serviceAccount map[string]any) (DriveProject, error) {
	var out DriveProject
	err := c.do(ctx, requestSpec{
		method: "PATCH",
		path:   "/v1/drive/admin/projects/" + projectID,
		jsonBody: map[string]any{
			"serviceAccount": serviceAccount,
		},
	}, &out)
	if err != nil {
		return DriveProject{}, err
	}
	return out, nil
}

// DeleteAdminProject permanently removes a Drive project and all its
// associated configuration.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) DeleteAdminProject(ctx context.Context, projectID string) error {
	return c.do(ctx, requestSpec{method: "DELETE", path: "/v1/drive/admin/projects/" + projectID}, nil)
}

// DriveProjectMetrics carries storage usage metrics for a Drive project
// over a time range.
type DriveProjectMetrics struct {
	Range struct {
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"range"`
	Storage struct {
		Files int64 `json:"files"`
		Bytes struct {
			Total int64 `json:"total"`
		} `json:"bytes"`
	} `json:"storage"`
}

// GetAdminProjectMetrics retrieves storage and usage metrics for a
// specific Drive project within the given ISO 8601 time range.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetAdminProjectMetrics(ctx context.Context, projectID, start, end string) (DriveProjectMetrics, error) {
	query := url.Values{}
	query.Set("start", start)
	query.Set("end", end)

	var out DriveProjectMetrics
	err := c.do(ctx, requestSpec{
		method: "GET",
		path:   "/v1/drive/admin/projects/" + projectID + "/metrics",
		query:  query,
	}, &out)
	if err != nil {
		return DriveProjectMetrics{}, err
	}
	return out, nil
}

// DriveMetrics carries storage usage metrics for one Drive project, as
// returned by GetAdminMetrics's aggregate-across-all-projects listing.
type DriveMetrics struct {
	Project string `json:"project"`
	DriveProjectMetrics
}

// GetAdminMetrics retrieves aggregated storage and usage metrics across
// all Drive projects within the given ISO 8601 time range.
//
// Ported from the OpenAPI spec only — not yet exercised against the live
// PodOS API.
func (c *Client) GetAdminMetrics(ctx context.Context, start, end string) ([]DriveMetrics, error) {
	query := url.Values{}
	query.Set("start", start)
	query.Set("end", end)

	var out []DriveMetrics
	if err := c.do(ctx, requestSpec{method: "GET", path: "/v1/drive/admin/metrics", query: query}, &out); err != nil {
		return nil, err
	}
	return out, nil
}
