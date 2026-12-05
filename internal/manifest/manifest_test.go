package manifest

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Latest upstream releases that the shipped example manifests target.
const (
	latestJavaVersion    = "26.3"
	latestJavaJDK        = 25
	latestBedrockVersion = "1.26.66.1"
)

// bedrockRakNetTransport makes Bedrock 1.26.x listen for RakNet on server-port.
// Without it the server defaults to NetherNet and clients can't connect by IP and port.
const bedrockRakNetTransport = "transport=raknet"

type exampleManifestCase struct {
	name        string
	pattern     string
	edition     string
	wantVersion string
	wantJDK     int      // 0 means the edition does not use Java
	wantProps   []string // server.properties lines that must be present
}

func TestShippedExampleManifests(t *testing.T) {
	tests := []exampleManifestCase{
		{"java examples", "../../config/java/*.yaml", "java", latestJavaVersion, latestJavaJDK, nil},
		{"bedrock examples", "../../config/bedrock/*.yaml", "bedrock", latestBedrockVersion, 0, []string{bedrockRakNetTransport}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, file := range globManifests(t, tt.pattern) {
				t.Run(filepath.Base(file), func(t *testing.T) {
					assertExampleManifest(t, file, tt)
				})
			}
		})
	}
}

// globManifests returns the files matching pattern and fails the test if none match.
func globManifests(t *testing.T, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("Glob(%q) error = %v", pattern, err)
	}
	if len(files) == 0 {
		t.Fatalf("Glob(%q) matched no files", pattern)
	}
	return files
}

// assertExampleManifest checks that a shipped manifest targets the expected edition, versions and properties.
func assertExampleManifest(t *testing.T, file string, tt exampleManifestCase) {
	t.Helper()
	res, err := NewMinecraftResource(file)
	if err != nil {
		t.Fatalf("NewMinecraftResource() error = %v", err)
	}
	if got := res.GetEdition(); got != tt.edition {
		t.Errorf("GetEdition() = %q, want %q", got, tt.edition)
	}
	if got := res.GetVersion(); got != tt.wantVersion {
		t.Errorf("GetVersion() = %q, want %q", got, tt.wantVersion)
	}
	assertProperties(t, res.GetProperties(), tt.wantProps)
	if tt.wantJDK == 0 {
		return
	}
	if got := res.GetJDKVersion(); got != tt.wantJDK {
		t.Errorf("GetJDKVersion() = %d, want %d", got, tt.wantJDK)
	}
}

// assertProperties checks that every wanted line is present in the server.properties content.
func assertProperties(t *testing.T, properties string, want []string) {
	t.Helper()
	lines := strings.Split(properties, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	for _, w := range want {
		if !slices.Contains(lines, w) {
			t.Errorf("properties missing %q", w)
		}
	}
}
