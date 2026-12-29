package jev

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

func TestReductionUnitDefaultsToCharacters(t *testing.T) {
	opts, err := parseOptions(contracts.PluginConfig{Settings: map[string]string{"api_key": "key"}})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if opts.reduction.unit != unitCharacters {
		t.Fatalf("reduction unit = %v, want characters", opts.reduction.unit)
	}
}

func TestReductionUnitReadsTheTwoUnitsAndRefusesOthers(t *testing.T) {
	opts, err := parseOptions(contracts.PluginConfig{Settings: map[string]string{"api_key": "key", "reduction_unit": "tokens"}})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if opts.reduction.unit != unitEstimated {
		t.Fatalf("reduction unit = %v, want estimated", opts.reduction.unit)
	}
	_, err = parseOptions(contracts.PluginConfig{Settings: map[string]string{"api_key": "key", "reduction_unit": "words"}})
	if !errors.Is(err, ErrInvalidSetting) {
		t.Fatalf("parseOptions(reduction_unit=words) error = %v, want ErrInvalidSetting", err)
	}
}

func TestReductionUnitTokensMeasuresTheTargetInTokens(t *testing.T) {
	outcome := contracts.PruneOutcome{Edited: 2, CharsBefore: 1000, CharsAfter: 0}
	history := sessionHistory()

	chars := newTestCompactor(t, &fakeJev{answers: sessionAnswers()}, map[string]string{"min_reduction": "0.9"})
	charEditor := &fakeHistory{history: history, outcome: outcome}
	charResult, err := chars.Compact(t.Context(), backend.CompactRequest{History: charEditor}, nil)
	if err != nil {
		t.Fatalf("Compact in characters: %v", err)
	}
	if !charResult.Done {
		t.Fatalf("characters: Done = false, want the outcome's characters to reach 0.9")
	}

	tokens := newTestCompactor(t, &fakeJev{answers: sessionAnswers()}, map[string]string{"min_reduction": "0.9", "reduction_unit": "tokens"})
	tokenEditor := &fakeHistory{history: history, outcome: outcome}
	tokenResult, err := tokens.Compact(t.Context(), backend.CompactRequest{History: tokenEditor}, nil)
	if err != nil {
		t.Fatalf("Compact in tokens: %v", err)
	}
	if tokenResult.Done {
		t.Fatalf("tokens: Done = true, want the plan's share in tokens to fall short of 0.9")
	}
	if len(tokenEditor.pruned) != 1 {
		t.Fatalf("tokens: PruneHistory calls = %d, want the edits applied under keep", len(tokenEditor.pruned))
	}
}

func prunedSessionHistory() contracts.History {
	history := sessionHistory()
	long := strings.Repeat("line of output\n", 100)
	calls := history.Messages[1].Calls
	calls[1].Result = long[:declaredTruncateHead] + "\n" + fmt.Sprintf(prunedResultNote, runeCount(long[declaredTruncateHead:]))
	calls[2].Result = prunedCallNote
	return history
}

func TestReductionUnitTokensReachesATargetItsPlanMeets(t *testing.T) {
	stage := newTestCompactor(t, &fakeJev{answers: sessionAnswers()}, map[string]string{"min_reduction": "0.2", "reduction_unit": "tokens"})
	after := prunedSessionHistory()
	editor := &fakeHistory{history: sessionHistory(), afterPrune: &after, outcome: contracts.PruneOutcome{Edited: 2, CharsBefore: 1000, CharsAfter: 600}}
	result, err := stage.Compact(t.Context(), backend.CompactRequest{History: editor}, nil)
	if err != nil {
		t.Fatalf("Compact: %v", err)
	}
	if !result.Done {
		t.Fatalf("Done = false, want the plan's token share to reach 0.2")
	}
}

func TestRevertInTokensLeavesTheHistoryWhenNoPruningCouldReachTheTarget(t *testing.T) {
	server := &fakeJev{answers: sessionAnswers()}
	stage := newTestCompactor(t, server, map[string]string{"on_short": "revert", "min_reduction": "0.9", "reduction_unit": "tokens"})
	editor := &fakeHistory{history: sessionHistory()}
	result, err := stage.Compact(t.Context(), backend.CompactRequest{History: editor}, nil)
	if err != nil {
		t.Fatalf("Compact: %v", err)
	}
	if len(editor.pruned) != 0 || result.Done {
		t.Fatalf("pruned = %d, done = %v, want the history left alone in tokens", len(editor.pruned), result.Done)
	}
	if got := server.askedQuestions(); len(got) != 0 {
		t.Fatalf("Jev was asked %v, want no question", got)
	}
}

func TestEstimatedReductionSaysItIsAnEstimate(t *testing.T) {
	stage := newTestCompactor(t, &fakeJev{answers: sessionAnswers()}, map[string]string{"min_reduction": "0.2", "reduction_unit": "tokens"})
	editor := &fakeHistory{
		history:       sessionHistory(),
		outcome:       contracts.PruneOutcome{Edited: 2, CharsBefore: 1000, CharsAfter: 600},
		afterPruneErr: errors.New("history unreadable after the prune"),
	}
	result, err := stage.Compact(t.Context(), backend.CompactRequest{History: editor}, nil)
	if err != nil {
		t.Fatalf("Compact: %v", err)
	}
	if len(editor.pruned) != 1 {
		t.Fatalf("PruneHistory calls = %d, want the edits applied", len(editor.pruned))
	}
	if want := stage.texts.english(noteEstimated, nil); !strings.Contains(result.Note, want) {
		t.Fatalf("note = %q, want it to say the reduction is an estimate: %q", result.Note, want)
	}
}
