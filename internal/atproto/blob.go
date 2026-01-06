package atproto

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"

	"github.com/vitorpy/hugo-atproto/pkg/leaflet"
)

// UploadBlob uploads a blob (image) to ATProto and returns a BlobRef
func (c *Client) UploadBlob(ctx context.Context, data []byte, mimeType string) (*leaflet.BlobRef, error) {
	url := c.pdsURL + "/xrpc/com.atproto.repo.uploadBlob"

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	req.Header.Set("Content-Type", mimeType)
	req.ContentLength = int64(len(data))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to upload blob: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("blob upload failed (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Blob struct {
			Type     string `json:"$type"`
			Ref      struct {
				Link string `json:"$link"`
			} `json:"ref"`
			MimeType string `json:"mimeType"`
			Size     int64  `json:"size"`
		} `json:"blob"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &leaflet.BlobRef{
		Type: result.Blob.Type,
		Ref: leaflet.CID{
			Link: result.Blob.Ref.Link,
		},
		MimeType: result.Blob.MimeType,
		Size:     result.Blob.Size,
	}, nil
}

// DetectMimeType detects the MIME type from a file path
func DetectMimeType(filePath string) string {
	ext := filepath.Ext(filePath)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		// Default to octet-stream if unknown
		return "application/octet-stream"
	}
	return mimeType
}
