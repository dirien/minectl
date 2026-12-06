package provisioner

import (
	"testing"

	"github.com/dirien/minectl-sdk/model"
)

// TestProviderIdentifiers pins the provider strings that users write in
// manifests (spec.server.cloud) to the minectl-sdk constants that
// getProvisioner switches on. An SDK bump that changes a value would
// silently break provider selection for existing manifests.
func TestProviderIdentifiers(t *testing.T) {
	tests := []struct {
		manifestValue string
		constant      string
	}{
		{"hetzner", model.ProviderHetzner},
		{"do", model.ProviderDigitalocean},
		{"civo", model.ProviderCivo},
		{"scaleway", model.ProviderScaleway},
		{"akamai", model.ProviderAkamai},
		{"ovh", model.ProviderOvh},
		{"gce", model.ProviderGce},
		{"vultr", model.ProviderVultr},
		{"azure", model.ProviderAzure},
		{"oci", model.ProviderOci},
		{"aws", model.ProviderAws},
		{"fuga", model.ProviderFuga},
		{"exoscale", model.ProviderExoscale},
	}

	for _, tt := range tests {
		t.Run(tt.manifestValue, func(t *testing.T) {
			if tt.constant != tt.manifestValue {
				t.Errorf("provider constant = %q, want %q", tt.constant, tt.manifestValue)
			}
		})
	}
}

func TestGetProvisionerUnknownProvider(t *testing.T) {
	tests := []struct {
		name     string
		provider string
	}{
		{"unknown provider", "does-not-exist"},
		{"empty provider", ""},
		{"wrong case", "HETZNER"},
		{"removed provider vexxhost", "vexxhost"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := getProvisioner(tt.provider, "")
			if err == nil {
				t.Fatalf("getProvisioner(%q) error = nil, want unknown-provider error", tt.provider)
			}
			want := "Could not find provider " + tt.provider
			if err.Error() != want {
				t.Errorf("getProvisioner(%q) error = %q, want %q", tt.provider, err.Error(), want)
			}
			if p != nil {
				t.Errorf("getProvisioner(%q) = %v, want nil", tt.provider, p)
			}
		})
	}
}
