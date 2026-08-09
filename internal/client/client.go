package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/truongntn/keyloop-document-viewer/internal/domain"
)

// DocumentClient fetches documents for a VIN from one external system.
type DocumentClient interface {
	GetDocuments(ctx context.Context, vin string) ([]domain.Document, error)
}

// HTTPClient calls a remote document API shaped like:
//
//	GET {BaseURL}/documents?vin={vin}
type HTTPClient struct {
	Name    string
	BaseURL string
	Client  *http.Client
}

// NewHTTPClient builds a client with a bounded timeout.
func NewHTTPClient(name, baseURL string, timeout time.Duration) *HTTPClient {
	return &HTTPClient{
		Name:    name,
		BaseURL: baseURL,
		Client:  &http.Client{Timeout: timeout},
	}
}

type documentsResponse struct {
	Documents []domain.Document `json:"documents"`
}

func (c *HTTPClient) GetDocuments(ctx context.Context, vin string) ([]domain.Document, error) {
	endpoint, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("%s: invalid base URL: %w", c.Name, err)
	}
	endpoint.Path = joinPath(endpoint.Path, "/documents")
	q := endpoint.Query()
	q.Set("vin", vin)
	endpoint.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("%s: build request: %w", c.Name, err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: request failed: %w", c.Name, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("%s: read body: %w", c.Name, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: unexpected status %d: %s", c.Name, resp.StatusCode, truncate(string(body), 200))
	}

	var parsed documentsResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("%s: decode response: %w", c.Name, err)
	}
	if parsed.Documents == nil {
		parsed.Documents = []domain.Document{}
	}
	return parsed.Documents, nil
}

func joinPath(base, suffix string) string {
	if base == "" || base == "/" {
		return suffix
	}
	if base[len(base)-1] == '/' {
		return base[:len(base)-1] + suffix
	}
	return base + suffix
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
