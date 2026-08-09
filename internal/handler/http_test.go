package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/truongntn/keyloop-document-viewer/internal/domain"
	"github.com/truongntn/keyloop-document-viewer/internal/handler"
	"github.com/truongntn/keyloop-document-viewer/internal/service"
)

type stubClient struct {
	docs []domain.Document
}

func (s stubClient) GetDocuments(context.Context, string) ([]domain.Document, error) {
	return s.docs, nil
}

func TestGetDocumentsRejectsInvalidVIN(t *testing.T) {
	t.Parallel()

	h := &handler.Handler{Service: &service.Service{Sales: stubClient{}, Service: stubClient{}}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/vehicles/BAD/documents", nil)
	rec := httptest.NewRecorder()
	h.GetDocuments(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestGetDocumentsSuccess(t *testing.T) {
	t.Parallel()

	h := &handler.Handler{Service: &service.Service{
		Sales:   stubClient{docs: []domain.Document{{ID: "1", Name: "Contract", Source: "sales-system"}}},
		Service: stubClient{docs: []domain.Document{{ID: "2", Name: "MOT", Source: "service-system"}}},
	}}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/vehicles/WVWZZZ1JZXW000001/documents", nil)
	rec := httptest.NewRecorder()
	h.GetDocuments(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	var got domain.AggregatedDocuments
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.VIN != "WVWZZZ1JZXW000001" || len(got.Documents) != 2 {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestGetDocumentsMethodNotAllowed(t *testing.T) {
	t.Parallel()

	h := &handler.Handler{Service: &service.Service{Sales: stubClient{}, Service: stubClient{}}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vehicles/WVWZZZ1JZXW000001/documents", nil)
	rec := httptest.NewRecorder()
	h.GetDocuments(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status=%d", rec.Code)
	}
}
