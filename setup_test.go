package jev

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/i18n/i18ntest"
)

func TestTheRegisteredSetupIsValid(t *testing.T) {
	plugins := contracts.Default.Plugins()
	found := false
	for index := range plugins {
		if plugins[index].Manifest.Kind != compactorKind {
			continue
		}
		found = plugins[index].Setup != nil
		if err := contracts.ValidateSetup(&plugins[index]); err != nil {
			t.Fatalf("ValidateSetup = %v, want nil", err)
		}
	}
	if !found {
		t.Fatal("the plugin registers no setup")
	}
	i18ntest.Check(t, setupCatalog{})
}
