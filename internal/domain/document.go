package domain

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Document is a single artefact returned by a dealership system.
type Document struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Source    string    `json:"source"`
	CreatedAt time.Time `json:"createdAt"`
}

// SourceStatus reports whether an upstream system contributed documents.
type SourceStatus struct {
	Status string `json:"status"` // "success" | "error"
	Error  string `json:"error,omitempty"`
}

// AggregatedDocuments is the unified VIN search response.
type AggregatedDocuments struct {
	VIN       string                  `json:"vin"`
	Documents []Document              `json:"documents"`
	Sources   map[string]SourceStatus `json:"sources"`
}

// SearchRecord is persisted audit metadata for a VIN lookup.
type SearchRecord struct {
	VIN           string
	DocumentCount int
	SalesStatus   string
	ServiceStatus string
}

var vinPattern = regexp.MustCompile(`^[A-HJ-NPR-Z0-9]{17}$`)

// NormalizeVIN uppercases and trims a VIN candidate.
func NormalizeVIN(vin string) string {
	return strings.ToUpper(strings.TrimSpace(vin))
}

// ValidateVIN enforces ISO 3779 shape used by modern passenger vehicles:
// 17 characters, alphanumeric, excluding I, O and Q.
func ValidateVIN(vin string) error {
	vin = NormalizeVIN(vin)
	if !vinPattern.MatchString(vin) {
		return fmt.Errorf("invalid VIN: expected 17 characters excluding I, O and Q")
	}
	return nil
}
