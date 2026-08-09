package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/truongntn/keyloop-document-viewer/internal/domain"
	"github.com/truongntn/keyloop-document-viewer/internal/service"
)

// Handler exposes the unified document viewer HTTP API.
type Handler struct {
	Service *service.Service
}

// GetDocuments handles GET /api/v1/vehicles/{vin}/documents.
func (h *Handler) GetDocuments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	vin, ok := extractVIN(r.URL.Path)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	if err := domain.ValidateVIN(vin); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	result := h.Service.GetDocuments(r.Context(), vin)
	writeJSON(w, http.StatusOK, result)
}

func extractVIN(path string) (string, bool) {
	const prefix = "/api/v1/vehicles/"
	const suffix = "/documents"
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) {
		return "", false
	}
	vin := strings.TrimPrefix(path, prefix)
	vin = strings.TrimSuffix(vin, suffix)
	vin = strings.Trim(vin, "/")
	if vin == "" || strings.Contains(vin, "/") {
		return "", false
	}
	return vin, true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
