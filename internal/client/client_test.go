package client_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/truongntn/keyloop-document-viewer/internal/client"
	"github.com/truongntn/keyloop-document-viewer/internal/domain"
)

func TestHTTPClientGetDocuments(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/documents" || r.URL.Query().Get("vin") == "" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"documents": []domain.Document{{ID: "1", Name: "Doc", Source: "sales-system", CreatedAt: time.Now().UTC()}},
		})
	}))
	defer srv.Close()

	c := client.NewHTTPClient("sales", srv.URL, time.Second)
	docs, err := c.GetDocuments(context.Background(), "WVWZZZ1JZXW000001")
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 || docs[0].ID != "1" {
		t.Fatalf("docs=%+v", docs)
	}
}

func TestHTTPClientPropagatesUpstreamError(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"boom"}`, http.StatusBadGateway)
	}))
	defer srv.Close()

	c := client.NewHTTPClient("service", srv.URL, time.Second)
	_, err := c.GetDocuments(context.Background(), "WVWZZZ1JZXW000001")
	if err == nil {
		t.Fatal("expected error")
	}
}
