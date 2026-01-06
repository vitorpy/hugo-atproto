package atproto

import (
	"context"
	"fmt"
	"strings"

	"github.com/vitorpy/hugo-atproto/pkg/leaflet"
)

const (
	// LeafletCollection is the ATProto collection for Leaflet documents
	LeafletCollection = "pub.leaflet.document"
)

// PublishLeaflet creates a new Leaflet document record
func (c *Client) PublishLeaflet(ctx context.Context, doc *leaflet.Document) (string, string, error) {
	uri, cid, err := c.CreateRecord(ctx, LeafletCollection, doc)
	if err != nil {
		return "", "", fmt.Errorf("failed to publish leaflet: %w", err)
	}

	return uri, cid, nil
}

// UpdateLeaflet updates an existing Leaflet document
func (c *Client) UpdateLeaflet(ctx context.Context, uri, currentCID string, doc *leaflet.Document) (string, string, error) {
	// Extract rkey from URI (format: at://did:plc:xxx/collection/rkey)
	parts := strings.Split(uri, "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid URI format: %s", uri)
	}
	rkey := parts[len(parts)-1]

	newURI, newCID, err := c.PutRecord(ctx, LeafletCollection, rkey, currentCID, doc)
	if err != nil {
		return "", "", fmt.Errorf("failed to update leaflet: %w", err)
	}

	return newURI, newCID, nil
}

// GetLeaflet retrieves a Leaflet document by URI
func (c *Client) GetLeaflet(ctx context.Context, uri string) (*leaflet.Document, string, error) {
	// Parse URI to extract repo, collection, and rkey
	// Format: at://did:plc:xxx/collection/rkey
	parts := strings.Split(strings.TrimPrefix(uri, "at://"), "/")
	if len(parts) < 3 {
		return nil, "", fmt.Errorf("invalid URI format: %s", uri)
	}

	repo := parts[0]
	collection := parts[1]
	rkey := parts[2]

	value, cid, err := c.GetRecord(ctx, repo, collection, rkey)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get leaflet: %w", err)
	}

	if value == nil {
		return nil, "", nil // Not found
	}

	// Convert the interface{} to *leaflet.Document
	// In a real implementation, you'd need proper type conversion
	// For now, we'll return nil since we'd need to implement JSON marshaling
	return nil, cid, nil
}

// ListLeaflets lists all Leaflet documents for the authenticated user
func (c *Client) ListLeaflets(ctx context.Context) ([]interface{}, error) {
	return c.ListRecords(ctx, c.did, LeafletCollection)
}
