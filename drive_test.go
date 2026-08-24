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
