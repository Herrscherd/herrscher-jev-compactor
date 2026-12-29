package jev

import (
	"slices"
	"testing"

	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func TestTheCompactorDeclaresItsEnvPrefix(t *testing.T) {
	if !slices.Contains(plugin.Default.EnvPrefixes(), "JEV_") {
		t.Fatalf("env prefixes = %v, want JEV_ so its settings stay plain", plugin.Default.EnvPrefixes())
	}
}
