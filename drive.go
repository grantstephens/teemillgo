package teemillgo

import (
	"context"
	"fmt"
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
