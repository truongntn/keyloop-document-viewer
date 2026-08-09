package mocksys_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/truongntn/keyloop-document-viewer/internal/domain"
	"github.com/truongntn/keyloop-document-viewer/internal/mocksys"
)

func TestSalesMockReturnsDocuments(t *testing.T) {
	t.Parallel()

	srv := mocksys.New(mocksys.Sales)
	req := httptest.NewRequest(http.MethodGet, "/documents?vin=WVWZZZ1JZXW000001", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}

	var payload struct {
		Documents []domain.Document `json:"documents"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Documents) < 2 {
		t.Fatalf("documents=%d", len(payload.Documents))
	}
	for _, doc := range payload.Documents {
		if doc.Source != string(mocksys.Sales) {
			t.Fatalf("unexpected source %q", doc.Source)
		}
	}
}

func TestServiceMockFailureMode(t *testing.T) {
	t.Parallel()

	srv := mocksys.New(mocksys.Service)
	srv.Fail = true
	req := httptest.NewRequest(http.MethodGet, "/documents?vin=WVWZZZ1JZXW000001", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status=%d", rec.Code)
	}
}
