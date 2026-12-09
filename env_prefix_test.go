package jev

import (
	"slices"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestTheCompactorDeclaresItsEnvPrefix(t *testing.T) {
	if !slices.Contains(contracts.Default.EnvPrefixes(), "JEV_") {
		t.Fatalf("env prefixes = %v, want JEV_ so its settings stay plain", contracts.Default.EnvPrefixes())
	}
}
