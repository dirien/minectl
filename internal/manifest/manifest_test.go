package manifest

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
)

// versionsFile holds the latest upstream releases that the shipped example manifests
// target. `make bump-versions` rewrites it together with the manifests and docs.
const versionsFile = "../../versions.yaml"

type latestVersions struct {
	Java struct {
		Version string `json:"version"`
		JDK     int    `json:"jdk"`
	} `json:"java"`
	Bedrock struct {
		Version string `json:"version"`
	} `json:"bedrock"`
}

// loadLatestVersions reads versionsFile and fails the test if a value is missing.
func loadLatestVersions(t *testing.T) latestVersions {
	t.Helper()
	data, err := os.ReadFile(versionsFile)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", versionsFile, err)
	}
	var v latestVersions
	if err := yaml.UnmarshalStrict(data, &v); err != nil {
		t.Fatalf("Unmarshal(%q) error = %v", versionsFile, err)
	}
	if v.Java.Version == "" || v.Java.JDK == 0 || v.Bedrock.Version == "" {
		t.Fatalf("%s must set java.version, java.jdk and bedrock.version, got %+v", versionsFile, v)
	}
	return v
}

// Bedrock 1.26.x only accepts players over NetherNet: the signaling handshake uses TCP
// server-port and gameplay uses UDP on server-udp-ports. With transport=raknet the server
// answers RakNet pings, but players can't join. The <public_ip> prefix in server-udp-ports
// lets players join on clouds that NAT the public IP; minectl-sdk resolves it on the server.
var (
	bedrockWantProps   = []string{"transport=nethernet", "server-udp-ports=<public_ip>:19132:19132"}
	bedrockUnwantProps = []string{"transport=raknet", "server-udp-ports=19132"}
)

type exampleManifestCase struct {
	name        string
	pattern     string
	edition     string
	wantVersion string
	wantJDK     int      // 0 means the edition does not use Java
	wantProps   []string // server.properties lines that must be present
	unwantProps []string // server.properties lines that must be absent
}

func TestShippedExampleManifests(t *testing.T) {
	latest := loadLatestVersions(t)
	tests := []exampleManifestCase{
		{"java examples", "../../config/java/*.yaml", "java", latest.Java.Version, latest.Java.JDK, nil, nil},
		{"bedrock examples", "../../config/bedrock/*.yaml", "bedrock", latest.Bedrock.Version, 0, bedrockWantProps, bedrockUnwantProps},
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
	assertProperties(t, res.GetProperties(), tt.wantProps, tt.unwantProps)
	if tt.wantJDK == 0 {
		return
	}
	if got := res.GetJDKVersion(); got != tt.wantJDK {
		t.Errorf("GetJDKVersion() = %d, want %d", got, tt.wantJDK)
	}
}

// assertProperties checks that every wanted line is present and every unwanted line is
// absent in the server.properties content.
func assertProperties(t *testing.T, properties string, want, unwant []string) {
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
	for _, u := range unwant {
		if slices.Contains(lines, u) {
			t.Errorf("properties must not contain %q", u)
		}
	}
}
