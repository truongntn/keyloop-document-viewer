package mocksys

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/truongntn/keyloop-document-viewer/internal/domain"
)

// Source identifies which mocked dealership system is serving documents.
type Source string

const (
	Sales   Source = "sales-system"
	Service Source = "service-system"
)

// Server is a lightweight HTTP mock of a dealership document API.
type Server struct {
	Source Source
	Delay  time.Duration
	Fail   bool
	mux    *http.ServeMux
}

// New creates a mock system HTTP handler.
func New(source Source) *Server {
	s := &Server{Source: source, mux: http.NewServeMux()}
	s.mux.HandleFunc("/documents", s.handleDocuments)
	s.mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "source": string(source)})
	})
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleDocuments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}
	if s.Delay > 0 {
		timer := time.NewTimer(s.Delay)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-r.Context().Done():
			http.Error(w, `{"error":"request cancelled"}`, http.StatusRequestTimeout)
			return
		}
	}
	if s.Fail {
		http.Error(w, `{"error":"upstream unavailable"}`, http.StatusBadGateway)
		return
	}

	vin := domain.NormalizeVIN(r.URL.Query().Get("vin"))
	docs := documentsFor(s.Source, vin)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"documents": docs})
}

func documentsFor(source Source, vin string) []domain.Document {
	now := time.Date(2024, 6, 15, 10, 0, 0, 0, time.UTC)
	switch source {
	case Sales:
		return salesDocuments(vin, now)
	default:
		return serviceDocuments(vin, now)
	}
}

func salesDocuments(vin string, now time.Time) []domain.Document {
	base := []domain.Document{
		{
			ID:        "sales-contract-" + short(vin),
			Name:      "Sales Contract",
			Type:      "contract",
			Source:    string(Sales),
			CreatedAt: now.Add(-90 * 24 * time.Hour),
		},
		{
			ID:        "sales-invoice-" + short(vin),
			Name:      "Vehicle Invoice",
			Type:      "invoice",
			Source:    string(Sales),
			CreatedAt: now.Add(-89 * 24 * time.Hour),
		},
	}
	if strings.HasSuffix(vin, "001") {
		base = append(base, domain.Document{
			ID:        "sales-finance-" + short(vin),
			Name:      "Finance Agreement",
			Type:      "finance",
			Source:    string(Sales),
			CreatedAt: now.Add(-88 * 24 * time.Hour),
		})
	}
	return base
}

func serviceDocuments(vin string, now time.Time) []domain.Document {
	base := []domain.Document{
		{
			ID:        "service-history-" + short(vin),
			Name:      "Service History Report",
			Type:      "history",
			Source:    string(Service),
			CreatedAt: now.Add(-30 * 24 * time.Hour),
		},
		{
			ID:        "service-warranty-" + short(vin),
			Name:      "Warranty Certificate",
			Type:      "warranty",
			Source:    string(Service),
			CreatedAt: now.Add(-60 * 24 * time.Hour),
		},
	}
	if strings.HasSuffix(vin, "001") {
		base = append(base, domain.Document{
			ID:        "service-mot-" + short(vin),
			Name:      "MOT Certificate",
			Type:      "inspection",
			Source:    string(Service),
			CreatedAt: now.Add(-10 * 24 * time.Hour),
		})
	}
	return base
}

func short(vin string) string {
	if len(vin) < 6 {
		return vin
	}
	return vin[len(vin)-6:]
}
