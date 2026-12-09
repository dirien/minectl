package manifest

import (
	"regexp"
	"strconv"
	"strings"
)

// Supported OpenJDK versions for Java-based editions, oldest first.
const (
	JDK17 = "17"
	JDK21 = "21"
	JDK25 = "25"
)

// minecraftVersionRegex matches the leading major.minor[.patch] part of a Minecraft
// version and ignores build suffixes such as "-388" in "1.20.4-388".
var minecraftVersionRegex = regexp.MustCompile(`^(\d+)(?:\.(\d+))?(?:\.(\d+))?`)

// RecommendedJDK returns the OpenJDK version that a Minecraft: Java Edition server needs:
//
//   - 26.x and later: 25
//   - 1.20.5 to 1.21.x: 21
//   - anything older than 1.20.5: 17
//
// Empty or unparseable input returns the JDK for the latest release.
func RecommendedJDK(version string) string {
	m := minecraftVersionRegex.FindStringSubmatch(strings.TrimSpace(version))
	if m == nil {
		return JDK25
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])

	switch {
	case major > 1, major == 1 && minor > 21:
		return JDK25
	case major == 1 && (minor == 21 || minor == 20 && patch >= 5):
		return JDK21
	default:
		return JDK17
	}
}
