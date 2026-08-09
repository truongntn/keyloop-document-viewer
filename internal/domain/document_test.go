package domain_test

import (
	"testing"

	"github.com/truongntn/keyloop-document-viewer/internal/domain"
)

func TestValidateVIN(t *testing.T) {
	t.Parallel()

	valid := "WVWZZZ1JZXW000001"
	if err := domain.ValidateVIN(valid); err != nil {
		t.Fatalf("expected valid VIN, got %v", err)
	}
	if got := domain.NormalizeVIN("  wvwzzz1jzxw000001 "); got != valid {
		t.Fatalf("normalize=%q", got)
	}

	invalid := []string{"", "SHORT", "WVWZZZ1JZXW00000I", "WVWZZZ1JZXW00000O", "WVWZZZ1JZXW00000Q"}
	for _, vin := range invalid {
		if err := domain.ValidateVIN(vin); err == nil {
			t.Fatalf("expected invalid VIN %q", vin)
		}
	}
}
