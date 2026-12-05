package manifest

import (
	"path/filepath"
	"testing"
)

// Latest upstream releases that the shipped example manifests target.
const (
	latestJavaVersion    = "26.3"
	latestJavaJDK        = 25
	latestBedrockVersion = "1.26.66.1"
)

type exampleManifestCase struct {
	name        string
	pattern     string
	edition     string
	wantVersion string
	wantJDK     int // 0 means the edition does not use Java
}

func TestShippedExampleManifests(t *testing.T) {
	tests := []exampleManifestCase{
		{"java examples", "../../config/java/*.yaml", "java", latestJavaVersion, latestJavaJDK},
		{"multipass java example", "../../config/multipass/server-java.yaml", "java", latestJavaVersion, latestJavaJDK},
		{"bedrock examples", "../../config/bedrock/*.yaml", "bedrock", latestBedrockVersion, 0},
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

// assertExampleManifest checks that a shipped manifest targets the expected edition and versions.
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
	if tt.wantJDK == 0 {
		return
	}
	if got := res.GetJDKVersion(); got != tt.wantJDK {
		t.Errorf("GetJDKVersion() = %d, want %d", got, tt.wantJDK)
	}
}
