package detector

import (
	"testing"

	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/config"
	"github.com/GoodNewsRing/GoodNewsRingSecurityTests/pkg/scanner"
)

func TestSelectEndpointsByCategory(t *testing.T) {
	catalog := config.GetDefaultAPICatalog()

	tests := []struct {
		name     string
		category string
		wantLen  int
	}{
		{
			name:     "all",
			category: "all",
			wantLen:  len(catalog.GetAllEndpoints()),
		},
		{
			name:     "public",
			category: "public",
			wantLen:  len(catalog.GetPublicEndpoints()),
		},
		{
			name:     "jwt",
			category: "jwt",
			wantLen:  len(catalog.GetEndpointsByCategory("jwt_protected")),
		},
		{
			name:     "admin",
			category: "admin",
			wantLen:  len(catalog.GetEndpointsByCategory("admin")),
		},
		{
			name:     "unknown_falls_back_to_all",
			category: "unknown",
			wantLen:  len(catalog.GetAllEndpoints()),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := selectEndpointsByCategory(catalog, tt.category)
			if len(got) != tt.wantLen {
				t.Fatalf("unexpected endpoint count: got %d, want %d", len(got), tt.wantLen)
			}
		})
	}
}

func TestApplyEndpointSelection_DiscoveryAllowlist(t *testing.T) {
	catalog := config.GetDefaultAPICatalog()
	public := catalog.GetPublicEndpoints()
	if len(public) == 0 {
		t.Fatal("expected at least one public endpoint in catalog")
	}

	target := public[0]
	allow := map[string]bool{
		endpointKey(target.Method, target.Path): true,
	}

	opts := &scanner.ScanOptions{
		Category:            "all",
		DiscoveredEndpoints: allow,
	}

	got := applyEndpointSelection(catalog, opts)
	if len(got) != 1 {
		t.Fatalf("expected exactly 1 endpoint after discovery filtering, got %d", len(got))
	}
	if got[0].Method != target.Method || got[0].Path != target.Path {
		t.Fatalf("unexpected endpoint selected: got %s %s, want %s %s", got[0].Method, got[0].Path, target.Method, target.Path)
	}
}
