package manifest

import (
	"path/filepath"
	"regexp"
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

const (
	javaEdition        = "java"
	motdKey            = "motd"
	maxPlayersOverride = "max-players=100"
	emptyLevelSeed     = "level-seed="
)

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
	tests := []exampleManifestCase{
		{"java examples", "../../config/java/*.yaml", javaEdition, latestJavaVersion, latestJavaJDK, nil, nil},
		{"bedrock examples", "../../config/bedrock/*.yaml", "bedrock", latestBedrockVersion, 0, bedrockWantProps, bedrockUnwantProps},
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

// The example property blocks only hold intentional overrides of the server's own defaults,
// because minectl writes spec.minecraft.properties as the whole server.properties file and
// every omitted key falls back to the server default. Each edition shares one block across
// all clouds; only the per-cloud label (motd or server-name) may differ.

// javaOverrides are the overrides shared by vanilla Java and the Java-based server editions.
// white-list=false matters: the Java 26.x default is white-list=true.
var javaOverrides = []string{"level-seed=minectlrocks", maxPlayersOverride, "white-list=false", "enforce-whitelist=false"}

// javaObsoleteKeys are keys that Java 1.21.9 and later no longer read (most moved to gamerules).
var javaObsoleteKeys = []string{
	"snooper-enabled", "spawn-animals", "spawn-monsters", "spawn-npcs",
	"pvp", "allow-nether", "enable-command-block", "previews-chat",
}

type editionPropertiesCase struct {
	edition   string
	labelKey  string   // per-cloud key that may differ between clouds
	overrides []string // the exact lines besides the label; together with labelKey they form the allowlist
	obsolete  []string // keys the current server no longer reads
}

var editionPropertiesCases = []editionPropertiesCase{
	{
		edition:   "bedrock",
		labelKey:  "server-name",
		overrides: append([]string{"allow-list=false", maxPlayersOverride, "difficulty=normal", emptyLevelSeed}, bedrockWantProps...),
		obsolete: []string{
			"white-list", "correct-player-movement", "player-movement-score-threshold",
			"player-movement-distance-threshold", "player-movement-duration-threshold-in-ms",
			"server-authoritative-movement", "server-authoritative-block-breaking",
		},
	},
	{edition: javaEdition, labelKey: motdKey, overrides: javaOverrides, obsolete: javaObsoleteKeys},
	{edition: "papermc", labelKey: motdKey, overrides: javaOverrides, obsolete: javaObsoleteKeys},
	{edition: "purpur", labelKey: motdKey, overrides: javaOverrides, obsolete: javaObsoleteKeys},
	{edition: "spigot", labelKey: motdKey, overrides: javaOverrides, obsolete: javaObsoleteKeys},
	{edition: "craftbukkit", labelKey: motdKey, overrides: javaOverrides, obsolete: javaObsoleteKeys},
	{edition: "fabric", labelKey: motdKey, overrides: javaOverrides, obsolete: javaObsoleteKeys},
	{edition: "forge", labelKey: motdKey, overrides: javaOverrides, obsolete: javaObsoleteKeys},
	{
		// Nukkit master defaults to difficulty=2 and enable-query=false, and no longer reads spawn-animals/spawn-mobs.
		edition:   "nukkit",
		labelKey:  motdKey,
		overrides: []string{"sub-motd=https://nukkitx.com", maxPlayersOverride, "white-list=off", "difficulty=1", "enable-query=on", emptyLevelSeed},
		obsolete:  []string{"spawn-animals", "spawn-mobs"},
	},
	{
		// PowerNukkit 1.6.0.1-PN already defaults to difficulty=1 and enable-query=true.
		edition:   "powernukkit",
		labelKey:  motdKey,
		overrides: []string{"sub-motd=https://nukkitx.com", maxPlayersOverride, "white-list=off", emptyLevelSeed},
	},
}

// propertyKeyPattern matches a well-formed server.properties key.
var propertyKeyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)

func TestShippedExamplePropertyBlocks(t *testing.T) {
	covered := map[string]bool{}
	for _, tc := range editionPropertiesCases {
		covered[tc.edition] = true
		t.Run(tc.edition, func(t *testing.T) {
			assertEditionPropertyBlocks(t, tc)
		})
	}
	// Every edition directory with server manifests needs a case, so new editions get checked too.
	for _, file := range globManifests(t, "../../config/*/server-*.yaml") {
		if dir := filepath.Base(filepath.Dir(file)); !covered[dir] {
			t.Errorf("%s: no property block case for edition directory %q", file, dir)
		}
	}
}

// assertEditionPropertyBlocks checks every server manifest of one edition and that all of
// them share the same block apart from the per-cloud label.
func assertEditionPropertyBlocks(t *testing.T, tc editionPropertiesCase) {
	t.Helper()
	var wantBlock, wantFile string
	for _, file := range globManifests(t, "../../config/"+tc.edition+"/server-*.yaml") {
		block := assertManifestPropertyBlock(t, file, tc)
		switch {
		case wantFile == "":
			wantBlock, wantFile = block, filepath.Base(file)
		case block != wantBlock:
			t.Errorf("%s: properties differ from %s apart from %s:\n%s\nwant:\n%s",
				filepath.Base(file), wantFile, tc.labelKey, block, wantBlock)
		}
	}
}

// assertManifestPropertyBlock checks one manifest's properties against the edition case and
// returns the block without the per-cloud label line.
func assertManifestPropertyBlock(t *testing.T, file string, tc editionPropertiesCase) string {
	t.Helper()
	res, err := NewMinecraftResource(file)
	if err != nil {
		t.Fatalf("%s: NewMinecraftResource() error = %v", file, err)
	}
	if got := res.GetEdition(); got != tc.edition {
		t.Errorf("%s: GetEdition() = %q, want %q", file, got, tc.edition)
	}
	allowed := map[string]bool{tc.labelKey: true}
	for _, o := range tc.overrides {
		key, _, _ := strings.Cut(o, "=")
		allowed[key] = true
	}

	name := filepath.Base(file)
	seen := map[string]bool{}
	var rest []string
	for _, line := range propertyLines(res.GetProperties()) {
		key := assertPropertyLine(t, name, line, allowed, tc.obsolete)
		if seen[key] {
			t.Errorf("%s: key %q is set more than once", name, key)
		}
		seen[key] = true
		if key != tc.labelKey {
			rest = append(rest, line)
		}
	}
	if !seen[tc.labelKey] {
		t.Errorf("%s: properties missing per-cloud %s", name, tc.labelKey)
	}
	for _, o := range tc.overrides {
		if !slices.Contains(rest, o) {
			t.Errorf("%s: properties missing override %q", name, o)
		}
	}
	return strings.Join(rest, "\n")
}

// assertPropertyLine checks that a line is a well-formed key=value pair with an allowed,
// non-obsolete key, and returns the key.
func assertPropertyLine(t *testing.T, name, line string, allowed map[string]bool, obsolete []string) string {
	t.Helper()
	key, _, found := strings.Cut(line, "=")
	if !found || !propertyKeyPattern.MatchString(key) {
		t.Errorf("%s: malformed property line %q", name, line)
		return key
	}
	if slices.Contains(obsolete, key) {
		t.Errorf("%s: obsolete key %q (the current server ignores it)", name, key)
	}
	if !allowed[key] {
		t.Errorf("%s: key %q is not an allowed override; drop it if it matches the server default", name, key)
	}
	return key
}

// propertyLines returns the trimmed, non-empty, non-comment lines of server.properties content.
func propertyLines(properties string) []string {
	var lines []string
	for line := range strings.SplitSeq(properties, "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	return lines
}
