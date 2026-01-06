package atproto

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client wraps ATProto API interactions
type Client struct {
	pdsURL      string
	handle      string
	httpClient  *http.Client
	session     *Session
	did         string
	accessToken string
}

// Session represents an ATProto session
type Session struct {
	DID         string `json:"did"`
	Handle      string `json:"handle"`
	AccessJwt   string `json:"accessJwt"`
	RefreshJwt  string `json:"refreshJwt"`
}

// NewClient creates a new ATProto client and authenticates
func NewClient(pdsURL, handle, appPassword string) (*Client, error) {
	client := &Client{
		pdsURL: pdsURL,
		handle: handle,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}

	// Authenticate
	if err := client.CreateSession(context.Background(), handle, appPassword); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return client, nil
}

// CreateSession authenticates with the PDS
func (c *Client) CreateSession(ctx context.Context, identifier, password string) error {
	url := c.pdsURL + "/xrpc/com.atproto.server.createSession"

	reqBody := map[string]string{
		"identifier": identifier,
		"password":   password,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("authentication failed (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var session Session
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return fmt.Errorf("failed to decode session: %w", err)
	}

	c.session = &session
	c.did = session.DID
	c.accessToken = session.AccessJwt

	return nil
}

// GetDID returns the authenticated user's DID
func (c *Client) GetDID() string {
	return c.did
}

// makeAuthenticatedRequest makes an authenticated HTTP request
func (c *Client) makeAuthenticatedRequest(ctx context.Context, method, endpoint string, body interface{}) (*http.Response, error) {
	url := c.pdsURL + endpoint

	var reqBody io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return c.httpClient.Do(req)
}

// CreateRecord creates a new record in a repository
func (c *Client) CreateRecord(ctx context.Context, collection string, record interface{}) (string, string, error) {
	reqBody := map[string]interface{}{
		"repo":       c.did,
		"collection": collection,
		"record":     record,
	}

	resp, err := c.makeAuthenticatedRequest(ctx, "POST", "/xrpc/com.atproto.repo.createRecord", reqBody)
	if err != nil {
		return "", "", fmt.Errorf("failed to create record: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("create record failed (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		URI string `json:"uri"`
		CID string `json:"cid"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.URI, result.CID, nil
}

// PutRecord updates an existing record
func (c *Client) PutRecord(ctx context.Context, collection, rkey, swapCID string, record interface{}) (string, string, error) {
	reqBody := map[string]interface{}{
		"repo":       c.did,
		"collection": collection,
		"rkey":       rkey,
		"record":     record,
	}

	if swapCID != "" {
		reqBody["swapRecord"] = swapCID
	}

	resp, err := c.makeAuthenticatedRequest(ctx, "POST", "/xrpc/com.atproto.repo.putRecord", reqBody)
	if err != nil {
		return "", "", fmt.Errorf("failed to put record: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", "", fmt.Errorf("put record failed (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		URI string `json:"uri"`
		CID string `json:"cid"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.URI, result.CID, nil
}

// GetRecord retrieves a record from the repository
func (c *Client) GetRecord(ctx context.Context, repo, collection, rkey string) (interface{}, string, error) {
	url := fmt.Sprintf("%s/xrpc/com.atproto.repo.getRecord?repo=%s&collection=%s&rkey=%s",
		c.pdsURL, repo, collection, rkey)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get record: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, "", nil // Record not found
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("get record failed (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Value interface{} `json:"value"`
		CID   string      `json:"cid"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, "", fmt.Errorf("failed to decode response: %w", err)
	}

	return result.Value, result.CID, nil
}

// ListRecords lists all records in a collection
func (c *Client) ListRecords(ctx context.Context, repo, collection string) ([]interface{}, error) {
	url := fmt.Sprintf("%s/xrpc/com.atproto.repo.listRecords?repo=%s&collection=%s",
		c.pdsURL, repo, collection)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to list records: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list records failed (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Records []struct {
			URI   string      `json:"uri"`
			Value interface{} `json:"value"`
		} `json:"records"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	values := make([]interface{}, len(result.Records))
	for i, record := range result.Records {
		values[i] = record.Value
	}

	return values, nil
}
