package manifest

import "testing"

func TestRecommendedJDK(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    string
	}{
		{"latest Java release", "26.3", "25"},
		{"26.x without patch", "26.1", "25"},
		{"latest 1.21 release", "1.21.11", "21"},
		{"1.21 without patch", "1.21", "21"},
		{"first release on Java 21", "1.20.5", "21"},
		{"last release on Java 17", "1.20.4", "17"},
		{"1.18", "1.18", "17"},
		{"older than 1.17", "1.16.5", "17"},
		{"suffixed build version", "1.20.4-388", "17"},
		{"suffixed 1.21 build version", "1.21.1-52.0.16", "21"},
		{"surrounding whitespace", " 1.21.4 ", "21"},
		{"empty", "", "25"},
		{"unparseable", "latest", "25"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RecommendedJDK(tt.version); got != tt.want {
				t.Errorf("RecommendedJDK(%q) = %q, want %q", tt.version, got, tt.want)
			}
		})
	}
}
