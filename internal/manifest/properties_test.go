package manifest

import (
	"strings"
	"testing"
)

const (
	bedrockEdition      = "bedrock"
	levelSeed           = "level-seed=abc"
	bedrockUDPPortsLine = "server-udp-ports=<public_ip>:19132:19132"
	bedrockDefaults     = "transport=nethernet\n" + bedrockUDPPortsLine
)

func TestWithEditionDefaultProperties(t *testing.T) {
	tests := []struct {
		name       string
		edition    string
		properties string
		want       string
	}{
		{"bedrock empty", bedrockEdition, "", bedrockDefaults},
		{"bedrock appends", bedrockEdition, "level-seed=abc\nview-distance=10", "level-seed=abc\nview-distance=10\n" + bedrockDefaults},
		{"bedrock trailing newline", bedrockEdition, levelSeed + "\n", levelSeed + "\n" + bedrockDefaults},
		{"bedrock keeps user transport", bedrockEdition, "transport=custom", "transport=custom\n" + bedrockUDPPortsLine},
		{"bedrock keeps spaced user transport", bedrockEdition, "level-seed=abc\n  transport = custom", "level-seed=abc\n  transport = custom\n" + bedrockUDPPortsLine},
		{"bedrock keeps user udp ports", bedrockEdition, "server-udp-ports=20000", "server-udp-ports=20000\ntransport=nethernet"},
		{"bedrock keeps both user values", bedrockEdition, "transport=nethernet\nserver-udp-ports=20000", "transport=nethernet\nserver-udp-ports=20000"},
		{"java untouched", javaEdition, levelSeed, levelSeed},
		{"nukkit untouched", "nukkit", "", ""},
		{"powernukkit untouched", "powernukkit", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WithEditionDefaultProperties(tt.edition, tt.properties); got != tt.want {
				t.Errorf("WithEditionDefaultProperties(%q, %q) = %q, want %q", tt.edition, tt.properties, got, tt.want)
			}
		})
	}
}

func TestWithEditionDefaultPropertiesNeverAddsRakNet(t *testing.T) {
	for _, props := range []string{"", levelSeed, "server-udp-ports=19132"} {
		if got := WithEditionDefaultProperties(bedrockEdition, props); strings.Contains(got, "transport=raknet") {
			t.Errorf("WithEditionDefaultProperties(%q, %q) = %q, must not contain transport=raknet", bedrockEdition, props, got)
		}
	}
}
