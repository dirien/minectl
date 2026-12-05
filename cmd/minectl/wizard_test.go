package minectl

import "testing"

const bedrockEdition = "bedrock"

func TestWithEditionDefaultProperties(t *testing.T) {
	tests := []struct {
		name       string
		edition    string
		properties string
		want       string
	}{
		{"bedrock empty", bedrockEdition, "", "transport=raknet"},
		{"bedrock appends", bedrockEdition, "level-seed=abc\nview-distance=10", "level-seed=abc\nview-distance=10\ntransport=raknet"},
		{"bedrock trailing newline", bedrockEdition, "level-seed=abc\n", "level-seed=abc\ntransport=raknet"},
		{"bedrock keeps user transport", bedrockEdition, "transport=nethernet", "transport=nethernet"},
		{"bedrock keeps spaced user transport", bedrockEdition, "level-seed=abc\n  transport = raknet", "level-seed=abc\n  transport = raknet"},
		{"java untouched", "java", "level-seed=abc", "level-seed=abc"},
		{"nukkit untouched", "nukkit", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := withEditionDefaultProperties(tt.edition, tt.properties); got != tt.want {
				t.Errorf("withEditionDefaultProperties(%q, %q) = %q, want %q", tt.edition, tt.properties, got, tt.want)
			}
		})
	}
}
