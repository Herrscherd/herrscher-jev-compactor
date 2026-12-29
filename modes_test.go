package jev

import (
	"errors"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

func TestParseOptionsRefusesBadModes(t *testing.T) {
	cases := map[string]string{
		"max_parallel": "0",
		"on_short":     "undo",
		"dry_run":      "maybe",
	}
	for key, value := range cases {
		_, err := parseOptions(contracts.PluginConfig{Settings: map[string]string{"api_key": "key", key: value}})
		if !errors.Is(err, ErrInvalidSetting) {
			t.Errorf("parseOptions(%s=%q) error = %v, want ErrInvalidSetting", key, value, err)
		}
	}
}

func TestParseOptionsReadsTheModes(t *testing.T) {
	opts, err := parseOptions(contracts.PluginConfig{Settings: map[string]string{
		"api_key": "key", "max_parallel": "2", "on_short": "done", "dry_run": "true",
	}})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if opts.limits.parallel != 2 || opts.reduction.onShort != onShortDone || !opts.reduction.dryRun {
		t.Fatalf("parseOptions = %+v, want parallel 2, on_short done, dry run", opts)
	}
}

func TestOptionsModesFallBackToTheDefaults(t *testing.T) {
	opts := unsetOptions(t)
	if opts.limits.parallel != 4 || opts.reduction.onShort != onShortKeep || opts.reduction.dryRun {
		t.Fatalf("no mode set = parallel %d, reduction %+v, want the defaults", opts.limits.parallel, opts.reduction)
	}
}

func TestCompactDryRunPlansWithoutPruning(t *testing.T) {
	stage := newTestCompactor(t, &fakeJev{answers: sessionAnswers()}, map[string]string{"dry_run": "true"})
	editor := &fakeHistory{history: sessionHistory(), outcome: contracts.PruneOutcome{Edited: 2, CharsBefore: 1000, CharsAfter: 600}}
	result, err := stage.Compact(t.Context(), backend.CompactRequest{History: editor}, nil)
	if err != nil {
		t.Fatalf("Compact: %v", err)
	}
	if len(editor.pruned) != 0 {
		t.Fatalf("dry run pruned %+v, want nothing", editor.pruned)
	}
	if result.Done || !strings.HasPrefix(result.Note, "Jev would prune 2 tool calls, dry run: the history is unchanged") {
		t.Fatalf("result = %+v, want the next stage and the dry run note", result)
	}
}

func TestCompactOnShortDoneStopsTheStack(t *testing.T) {
	stage := newTestCompactor(t, &fakeJev{answers: sessionAnswers()}, map[string]string{"on_short": "done"})
	editor := &fakeHistory{history: sessionHistory(), outcome: contracts.PruneOutcome{Edited: 1, CharsBefore: 1000, CharsAfter: 900}}
	result, err := stage.Compact(t.Context(), backend.CompactRequest{History: editor}, nil)
	if err != nil {
		t.Fatalf("Compact: %v", err)
	}
	if !result.Done || !strings.HasPrefix(result.Note, "Jev reviewed 5 tool calls: 3 kept, 1 truncated, 1 removed, the history is 9% smaller, short of the 25% aimed for, so the stack stops here") {
		t.Fatalf("result = %+v, want the stack to stop", result)
	}
}
