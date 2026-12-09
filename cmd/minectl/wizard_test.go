package minectl

import (
	"testing"

	"github.com/dirien/minectl/internal/manifest"
)

func TestJavaVersionOptionsOnlySupportedJDKs(t *testing.T) {
	want := []string{"17", "21", "25"}
	if len(javaVersionOptions) != len(want) {
		t.Fatalf("javaVersionOptions has %d options, want %d", len(javaVersionOptions), len(want))
	}
	for i, o := range javaVersionOptions {
		if o.Value != want[i] {
			t.Errorf("javaVersionOptions[%d] = %q, want %q", i, o.Value, want[i])
		}
	}
}

func TestJavaVersionOptionsForMarksRecommended(t *testing.T) {
	tests := []struct {
		version string
		want    string
	}{
		{"26.3", "Java 25 (recommended)"},
		{"1.21.11", "Java 21 (recommended)"},
		{"1.20.4", "Java 17 (recommended)"},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			var recommended []string
			for _, o := range javaVersionOptionsFor(tt.version) {
				if o.Key != "Java "+o.Value {
					recommended = append(recommended, o.Key)
				}
			}
			if len(recommended) != 1 || recommended[0] != tt.want {
				t.Errorf("recommended options = %v, want [%s]", recommended, tt.want)
			}
		})
	}
	if javaVersionOptions[2].Key != "Java 25" {
		t.Errorf("javaVersionOptionsFor modified javaVersionOptions: %q", javaVersionOptions[2].Key)
	}
}

func TestJDKAccessor(t *testing.T) {
	version := ""
	jdk := manifest.RecommendedJDK(version)
	a := &jdkAccessor{version: &version, jdk: &jdk}

	if got := a.Get(); got != "25" {
		t.Fatalf("Get() before any input = %q, want 25", got)
	}

	version = "1.20.4"
	if got := a.Get(); got != "17" {
		t.Errorf("Get() for %s = %q, want 17 (recommended)", version, got)
	}

	a.Set("21")
	if got := a.Get(); got != "21" {
		t.Errorf("Get() after user picked 21 = %q, want 21", got)
	}
	if jdk != "21" {
		t.Errorf("jdk = %q, want 21", jdk)
	}

	version = "26.3"
	if got := a.Get(); got != "25" {
		t.Errorf("Get() after version changed to %s = %q, want 25 (recommended)", version, got)
	}
}
