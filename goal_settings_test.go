package jev

import (
	"errors"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func parseGoalSettings(t *testing.T, pairs map[string]string) (options, error) {
	t.Helper()
	settings := map[string]string{"api_key": "key"}
	for key, value := range pairs {
		settings[key] = value
	}
	return parseOptions(contracts.PluginConfig{Settings: settings})
}

func goalHistory() contracts.History {
	return contracts.History{Messages: []contracts.HistoryMessage{
		{Role: contracts.RoleUser, Text: "one"},
		{Role: contracts.RoleAssistant, Text: "reply"},
		{Role: contracts.RoleUser, Text: "two"},
		{Role: contracts.RoleUser, Text: "three"},
		{Role: contracts.RoleUser, Text: "four"},
	}}
}

func TestGoalSourceIsRead(t *testing.T) {
	cases := []struct {
		value string
		want  goalSource
	}{
		{"", goalSourceAuto},
		{"auto", goalSourceAuto},
		{"prompts", goalSourcePrompts},
		{"fixed", goalSourceFixed},
	}
	for _, tc := range cases {
		opts, err := parseGoalSettings(t, map[string]string{"goal_source": tc.value, "goal_text": "ship it"})
		if err != nil {
			t.Fatalf("goal_source=%q: %v", tc.value, err)
		}
		if got := opts.goal.source; got != tc.want {
			t.Errorf("goal_source=%q reads %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestGoalSettingsRefuseBadValues(t *testing.T) {
	cases := []map[string]string{
		{"goal_source": "everything"},
		{"goal_source": "fixed"},
		{"goal_source": "fixed", "goal_text": "   "},
		{"goal_prompts": "0"},
		{"goal_prompts": "many"},
		{"goal_prompt_runes": "-1"},
		{"goal_prompt_runes": "0"},
	}
	for _, pairs := range cases {
		_, err := parseGoalSettings(t, pairs)
		if !errors.Is(err, ErrInvalidSetting) {
			t.Errorf("parseOptions(%v) error = %v, want ErrInvalidSetting", pairs, err)
		}
	}
}

func TestGoalSettingsKeepTheDefaults(t *testing.T) {
	opts, err := parseGoalSettings(t, nil)
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	want := goalSpec{source: goalSourceAuto, prompts: 3, promptRunes: 500}
	if got := opts.goal; got != want {
		t.Errorf("goal = %+v, want %+v", got, want)
	}
}

func TestGoalFollowsItsSource(t *testing.T) {
	cases := []struct {
		name        string
		pairs       map[string]string
		instruction string
		want        string
	}{
		{"auto takes the instruction", nil, "  ship it  ", "ship it"},
		{"auto falls back to the prompts", nil, " ", "two\nthree\nfour"},
		{"prompts ignore the instruction", map[string]string{"goal_source": "prompts"}, "ship it", "two\nthree\nfour"},
		{"fixed ignores everything", map[string]string{"goal_source": "fixed", "goal_text": " reply fast "}, "ship it", "reply fast"},
		{"fewer prompts", map[string]string{"goal_source": "prompts", "goal_prompts": "2"}, "", "three\nfour"},
		{"more prompts than there are", map[string]string{"goal_source": "prompts", "goal_prompts": "9"}, "", "one\ntwo\nthree\nfour"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := parseGoalSettings(t, tc.pairs)
			if err != nil {
				t.Fatalf("parseOptions: %v", err)
			}
			if got := opts.goal.goal(goalHistory(), tc.instruction); got != tc.want {
				t.Errorf("goal = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestGoalPromptRunesCutEachPrompt(t *testing.T) {
	history := contracts.History{Messages: []contracts.HistoryMessage{
		{Role: contracts.RoleUser, Text: "abcdefgh"},
	}}
	opts, err := parseGoalSettings(t, map[string]string{"goal_source": "prompts", "goal_prompt_runes": "4"})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	if got, want := opts.goal.goal(history, ""), truncate("abcdefgh", 4); got != want {
		t.Errorf("goal = %q, want %q", got, want)
	}
}
