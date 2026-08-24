package teemillgo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUploadArtwork_Success(t *testing.T) {
	var uploadContentDisposition string
	var uploadedBody string
	var patchedPublic bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/drive/files":
			uploadContentDisposition = r.Header.Get("Content-Disposition")
			body, _ := io.ReadAll(r.Body)
			uploadedBody = string(body)
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"file":"file-1.png"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/drive/metadata/file-1.png":
			var body map[string]bool
			json.NewDecoder(r.Body).Decode(&body)
			patchedPublic = body["public"]
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"publicUrl":"https://api.podos.io/v1/drive/public/test-project/files/file-1.png"}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	url, err := c.UploadArtwork(context.Background(), []byte("fake-png-bytes"), "56.40230_-3.43920-a1b2c3d4.png")
	if err != nil {
		t.Fatalf("UploadArtwork() error = %v", err)
	}
	if want := "https://api.podos.io/v1/drive/public/test-project/files/file-1.png"; url != want {
		t.Errorf("url = %q, want %q", url, want)
	}
	if uploadedBody != "fake-png-bytes" {
		t.Errorf("uploaded body = %q, want fake-png-bytes", uploadedBody)
	}
	if !strings.Contains(uploadContentDisposition, "56.40230_-3.43920-a1b2c3d4.png") {
		t.Errorf("Content-Disposition = %q, want it to name the given filename", uploadContentDisposition)
	}
	if !patchedPublic {
		t.Error("expected the make-public PATCH to set public=true")
	}
}

func TestUploadArtwork_UploadFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UploadArtwork(context.Background(), []byte("fake-png-bytes"), "artwork.png")
	if err == nil {
		t.Fatal("expected error on upload failure, got nil")
	}
}

func TestUploadArtwork_MakePublicFails(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"file":"file-1.png"}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UploadArtwork(context.Background(), []byte("fake-png-bytes"), "artwork.png")
	if err == nil {
		t.Fatal("expected error on make-public failure, got nil")
	}
}

func TestDriveHealthz_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/healthz" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DriveHealthz(context.Background()); err != nil {
		t.Fatalf("DriveHealthz() error = %v", err)
	}
}

func TestDriveHealthz_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DriveHealthz(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestDownloadFile_Success(t *testing.T) {
	want := []byte("raw-file-bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/files/file-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(want)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.DownloadFile(context.Background(), "file-1")
	if err != nil {
		t.Fatalf("DownloadFile() error = %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("DownloadFile() = %q, want %q", got, want)
	}
}

func TestDownloadFile_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"file not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.DownloadFile(context.Background(), "missing-file")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
	var apiErr *APIError
	if !isAPIError(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("expected *APIError with status 404, got %v", err)
	}
}

func TestUploadFileAs_Success(t *testing.T) {
	var gotContentType string
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/drive/files/my-file-id" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		gotContentType = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"file":"my-file-id","name":"my-file-id","mime":"image/png","size":14,"tags":[],"sourceUrl":"https://api.podos.io/v1/drive/files/my-file-id","publicUrl":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.UploadFileAs(context.Background(), "my-file-id", []byte("fake-png-bytes"), "image/png")
	if err != nil {
		t.Fatalf("UploadFileAs() error = %v", err)
	}
	if got.File != "my-file-id" {
		t.Errorf("File = %q, want my-file-id", got.File)
	}
	if gotContentType != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", gotContentType)
	}
	if gotBody != "fake-png-bytes" {
		t.Errorf("uploaded body = %q, want fake-png-bytes", gotBody)
	}
}

func TestUploadFileAs_Conflict(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"message":"file already exists"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UploadFileAs(context.Background(), "my-file-id", []byte("fake-png-bytes"), "image/png")
	if err == nil {
		t.Fatal("expected error on 409, got nil")
	}
}

func TestDeleteDriveFile_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/drive/files/file-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteDriveFile(context.Background(), "file-1"); err != nil {
		t.Fatalf("DeleteDriveFile() error = %v", err)
	}
}

func TestDeleteDriveFile_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"file not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteDriveFile(context.Background(), "missing-file"); err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestDownloadPublicFile_Success(t *testing.T) {
	want := []byte("public-raw-file-bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/public/other-project/files/file-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(want)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.DownloadPublicFile(context.Background(), "other-project", "file-1")
	if err != nil {
		t.Fatalf("DownloadPublicFile() error = %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("DownloadPublicFile() = %q, want %q", got, want)
	}
}

func TestDownloadPublicFile_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"file not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.DownloadPublicFile(context.Background(), "other-project", "missing-file")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestListDriveMetadata_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/metadata" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"metadata":[{"file":"file-1","name":"a.png","mime":"image/png","size":100,"tags":["a"],"sourceUrl":"https://x/file-1","publicUrl":null}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.ListDriveMetadata(context.Background())
	if err != nil {
		t.Fatalf("ListDriveMetadata() error = %v", err)
	}
	if len(got) != 1 || got[0].File != "file-1" {
		t.Errorf("ListDriveMetadata() = %+v, want one entry with File=file-1", got)
	}
}

func TestListDriveMetadata_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.ListDriveMetadata(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestGetDriveMetadata_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/metadata/file-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"file":"file-1","name":"a.png","mime":"image/png","size":100,"tags":[],"sourceUrl":"https://x/file-1","publicUrl":null}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetDriveMetadata(context.Background(), "file-1")
	if err != nil {
		t.Fatalf("GetDriveMetadata() error = %v", err)
	}
	if got.File != "file-1" || got.Mime != "image/png" {
		t.Errorf("GetDriveMetadata() = %+v, want File=file-1 Mime=image/png", got)
	}
}

func TestGetDriveMetadata_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"file not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetDriveMetadata(context.Background(), "missing-file")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestTriggerDriveSync_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/sync" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"attempted":100,"successful":95,"existing":5}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.TriggerDriveSync(context.Background())
	if err != nil {
		t.Fatalf("TriggerDriveSync() error = %v", err)
	}
	want := DriveSyncResult{Attempted: 100, Successful: 95, Existing: 5}
	if got != want {
		t.Errorf("TriggerDriveSync() = %+v, want %+v", got, want)
	}
}

func TestTriggerDriveSync_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.TriggerDriveSync(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestGetDriveSyncStatus_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/sync/status" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"total":500,"synced":350,"pending":150}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetDriveSyncStatus(context.Background())
	if err != nil {
		t.Fatalf("GetDriveSyncStatus() error = %v", err)
	}
	want := DriveSyncStatus{Total: 500, Synced: 350, Pending: 150}
	if got != want {
		t.Errorf("GetDriveSyncStatus() = %+v, want %+v", got, want)
	}
}

func TestGetDriveSyncStatus_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.GetDriveSyncStatus(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestListDriveTags_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/tags" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"tags":[{"name":"landscape","count":42}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.ListDriveTags(context.Background())
	if err != nil {
		t.Fatalf("ListDriveTags() error = %v", err)
	}
	want := []DriveTag{{Name: "landscape", Count: 42}}
	if len(got) != 1 || got[0] != want[0] {
		t.Errorf("ListDriveTags() = %+v, want %+v", got, want)
	}
}

func TestListDriveTags_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.ListDriveTags(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestListDriveAdminProjects_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/admin/projects" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"projects":[{"id":"my-project","createdAt":"2024-01-01T00:00:00Z","updatedAt":"2024-01-02T00:00:00Z"}]}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.ListDriveAdminProjects(context.Background())
	if err != nil {
		t.Fatalf("ListDriveAdminProjects() error = %v", err)
	}
	if len(got) != 1 || got[0].ID != "my-project" {
		t.Errorf("ListDriveAdminProjects() = %+v, want one entry with ID=my-project", got)
	}
}

func TestListDriveAdminProjects_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if _, err := c.ListDriveAdminProjects(context.Background()); err == nil {
		t.Fatal("expected error on 500, got nil")
	}
}

func TestGetDriveAdminProject_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/admin/projects/my-project" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"my-project","createdAt":"2024-01-01T00:00:00Z","updatedAt":"2024-01-02T00:00:00Z"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetDriveAdminProject(context.Background(), "my-project")
	if err != nil {
		t.Fatalf("GetDriveAdminProject() error = %v", err)
	}
	if got.ID != "my-project" {
		t.Errorf("GetDriveAdminProject() = %+v, want ID=my-project", got)
	}
}

func TestGetDriveAdminProject_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"project not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetDriveAdminProject(context.Background(), "missing-project")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestCreateDriveAdminProject_Success(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/drive/admin/projects/new-project" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"new-project","createdAt":"2024-01-01T00:00:00Z","updatedAt":"2024-01-01T00:00:00Z"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.CreateDriveAdminProject(context.Background(), "new-project", map[string]any{"type": "gcs"})
	if err != nil {
		t.Fatalf("CreateDriveAdminProject() error = %v", err)
	}
	if got.ID != "new-project" {
		t.Errorf("CreateDriveAdminProject() = %+v, want ID=new-project", got)
	}
	if sa, _ := gotBody["serviceAccount"].(map[string]any); sa["type"] != "gcs" {
		t.Errorf("request body serviceAccount = %+v, want type=gcs", gotBody["serviceAccount"])
	}
}

func TestCreateDriveAdminProject_Conflict(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"message":"project already exists"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.CreateDriveAdminProject(context.Background(), "existing-project", map[string]any{"type": "gcs"})
	if err == nil {
		t.Fatal("expected error on 409, got nil")
	}
}

func TestUpdateDriveAdminProject_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/v1/drive/admin/projects/my-project" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"my-project","createdAt":"2024-01-01T00:00:00Z","updatedAt":"2024-01-03T00:00:00Z"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.UpdateDriveAdminProject(context.Background(), "my-project", map[string]any{"type": "gcs"})
	if err != nil {
		t.Fatalf("UpdateDriveAdminProject() error = %v", err)
	}
	if got.UpdatedAt != "2024-01-03T00:00:00Z" {
		t.Errorf("UpdatedAt = %q, want 2024-01-03T00:00:00Z", got.UpdatedAt)
	}
}

func TestUpdateDriveAdminProject_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"project not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.UpdateDriveAdminProject(context.Background(), "missing-project", map[string]any{"type": "gcs"})
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestDeleteDriveAdminProject_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/drive/admin/projects/my-project" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteDriveAdminProject(context.Background(), "my-project"); err != nil {
		t.Fatalf("DeleteDriveAdminProject() error = %v", err)
	}
}

func TestDeleteDriveAdminProject_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"project not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	if err := c.DeleteDriveAdminProject(context.Background(), "missing-project"); err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestGetDriveAdminProjectMetrics_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/admin/projects/my-project/metrics" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("start"); got != "2024-01-01T00:00:00Z" {
			t.Errorf("start query = %q, want 2024-01-01T00:00:00Z", got)
		}
		if got := r.URL.Query().Get("end"); got != "2024-02-01T00:00:00Z" {
			t.Errorf("end query = %q, want 2024-02-01T00:00:00Z", got)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"range":{"start":"2024-01-01T00:00:00Z","end":"2024-02-01T00:00:00Z"},"storage":{"files":10,"bytes":{"total":2048,"avg":204,"min":10,"max":500},"size":{"total":"2 KB","avg":"204 B","min":"10 B","max":"500 B"}},"billable":{"storage":{"files":10,"byteHours":100},"network":{"upload":{"count":1,"bytes":100},"download":{"count":1,"bytes":100}}}}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetDriveAdminProjectMetrics(context.Background(), "my-project", "2024-01-01T00:00:00Z", "2024-02-01T00:00:00Z")
	if err != nil {
		t.Fatalf("GetDriveAdminProjectMetrics() error = %v", err)
	}
	if got.Storage.Files != 10 || got.Storage.Bytes.Total != 2048 {
		t.Errorf("GetDriveAdminProjectMetrics() = %+v, want Storage.Files=10 Storage.Bytes.Total=2048", got)
	}
}

func TestGetDriveAdminProjectMetrics_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"project not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetDriveAdminProjectMetrics(context.Background(), "missing-project", "2024-01-01T00:00:00Z", "2024-02-01T00:00:00Z")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

func TestGetDriveAdminMetrics_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/drive/admin/metrics" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"project":"my-project","range":{"start":"2024-01-01T00:00:00Z","end":"2024-02-01T00:00:00Z"},"storage":{"files":10,"bytes":{"total":2048,"avg":204,"min":10,"max":500},"size":{"total":"2 KB","avg":"204 B","min":"10 B","max":"500 B"}},"billable":{"storage":{"files":10,"byteHours":100},"network":{"upload":{"count":1,"bytes":100},"download":{"count":1,"bytes":100}}}}]`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	got, err := c.GetDriveAdminMetrics(context.Background(), "2024-01-01T00:00:00Z", "2024-02-01T00:00:00Z")
	if err != nil {
		t.Fatalf("GetDriveAdminMetrics() error = %v", err)
	}
	if len(got) != 1 || got[0].Project != "my-project" || got[0].Storage.Files != 10 {
		t.Errorf("GetDriveAdminMetrics() = %+v, want one entry with Project=my-project Storage.Files=10", got)
	}
}

func TestGetDriveAdminMetrics_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	c := NewClient("test-key", "test-project", WithBaseURL(srv.URL))
	_, err := c.GetDriveAdminMetrics(context.Background(), "2024-01-01T00:00:00Z", "2024-02-01T00:00:00Z")
	if err == nil {
		t.Fatal("expected error on 404, got nil")
	}
}

// isAPIError is a small helper so 404-specific tests can assert on
// APIError.StatusCode rather than just "an error occurred".
func isAPIError(err error, target **APIError) bool {
	apiErr, ok := err.(*APIError)
	if !ok {
		return false
	}
	*target = apiErr
	return true
}
