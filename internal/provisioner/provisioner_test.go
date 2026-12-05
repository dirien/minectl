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
		{"vexxhost", model.ProviderVexxhost},
		{"fuga", model.ProviderFuga},
		{"exoscale", model.ProviderExoscale},
		{"multipass", model.ProviderMultipass},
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
	p, err := getProvisioner("does-not-exist", "")
	if err == nil {
		t.Fatal("getProvisioner() error = nil, want error for unknown provider")
	}
	if p != nil {
		t.Errorf("getProvisioner() = %v, want nil", p)
	}
}
