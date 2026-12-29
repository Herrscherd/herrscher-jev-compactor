package jev

import (
	"errors"
	"strings"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

const (
	declaredModel         = "jev-latest"
	declaredTruncateHead  = 300
	declaredStateTokens   = 25000
	declaredRequestTokens = 30000
)

func unsetOptions(t *testing.T) options {
	t.Helper()
	opts, err := readOptions(contracts.PluginConfig{})
	if err != nil {
		t.Fatalf("readOptions without any setting: %v", err)
	}
	return opts
}

func TestParseOptionsAppliesTheDefaults(t *testing.T) {
	opts, err := parseOptions(contracts.PluginConfig{Settings: map[string]string{"api_key": "key"}})
	if err != nil {
		t.Fatalf("parseOptions: %v", err)
	}
	groups := map[string]struct{ got, want any }{
		"access":    {opts.access, jevAccess{apiKey: "key", model: declaredModel, endpoint: "https://api.typesafe.ai/v1/systemone"}},
		"keep":      {opts.keep, keepThresholds{common: 0.5}},
		"preserve":  {opts.preserve, preservation{recent: 6, first: true}},
		"cut":       {opts.cut, truncation{head: declaredTruncateHead}},
		"reduction": {opts.reduction, reductionTarget{minimum: 0.25, onShort: onShortKeep, unit: unitCharacters}},
		"limits": {opts.limits, requestLimits{
			stateTokens: declaredStateTokens, requestTokens: declaredRequestTokens, timeout: 2 * time.Minute, parallel: 4,
		}},
		"trigger": {opts.triggerPercent, 0},
		"budget":  {opts.budget, budget{maxRemovedShare: 1}},
		"state": {opts.state, stateShape{
			ladder: inputLadder{full: 1000, short: 200, line: 60}, textHead: 400, textTail: 150,
			context: defaultStateContext, stages: defaultStageOrder(),
		}},
		"goal":    {opts.goal, goalSpec{source: goalSourceAuto, prompts: 3, promptRunes: 500}},
		"retry":   {opts.retry, retryPolicy{backoff: time.Second}},
		"spend":   {opts.spend, spendCaps{}},
		"records": {opts.records, records{}},
	}
	for name, group := range groups {
		if group.got != group.want {
			t.Errorf("%s = %+v, want %+v", name, group.got, group.want)
		}
	}
	policy := opts.policy
	if policy.rules != nil || policy.pins != nil || policy.keepErrors || policy.includeEmpty || policy.incremental || policy.minResultChars != 0 {
		t.Errorf("policy = %+v, want no rule, no pin and every switch off", policy)
	}
}

func TestEverySettingHasItsText(t *testing.T) {
	seen := make(map[string]bool)
	for _, declared := range settings(newMessages()) {
		if declared.Help == "" || declared.Help == helpPrefix+declared.Key {
			t.Errorf("%s has no text in the catalogue", declared.Key)
		}
		if seen[declared.Key] {
			t.Errorf("%s is declared twice", declared.Key)
		}
		seen[declared.Key] = true
	}
}

func TestParseOptionsReadsTheDeclaredDefaults(t *testing.T) {
	cfg, err := plugin.Resolve(settings(newMessages()), func(name string) string {
		if name == typesafeEnv {
			return "key"
		}
		return ""
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	opts, err := parseOptions(cfg)
	if err != nil || opts.limits.timeout != 2*time.Minute || opts.keep.common != 0.5 {
		t.Fatalf("parseOptions(declared defaults) = %+v, %v", opts, err)
	}
}

func TestParseOptionsRefusesBadValues(t *testing.T) {
	cases := map[string]string{
		"endpoint":           "http://api.typesafe.ai/v1/systemone",
		"keep_threshold":     "1.5",
		"min_reduction":      "NaN",
		"preserve_recent":    "-1",
		"truncate_tail":      "-1",
		"max_state_tokens":   "0",
		"max_request_tokens": "lots",
		"timeout":            "0s",
		"trigger_percent":    "101",
	}
	for key, value := range cases {
		_, err := parseOptions(contracts.PluginConfig{Settings: map[string]string{"api_key": "key", key: value}})
		if !errors.Is(err, ErrInvalidSetting) {
			t.Errorf("parseOptions(%s=%q) error = %v, want ErrInvalidSetting", key, value, err)
		}
		if notice := contracts.NoticeOf(err); notice.Code != contracts.CodeSettingInvalid {
			t.Errorf("notice of %s = %+v, want CodeSettingInvalid", key, notice)
		}
	}
}

func TestParseOptionsNeedsAnAPIKey(t *testing.T) {
	_, err := parseOptions(contracts.PluginConfig{})
	if !errors.Is(err, ErrMissingAPIKey) || contracts.NoticeOf(err).Code != contracts.CodeSettingMissing {
		t.Fatalf("parseOptions error = %v, want ErrMissingAPIKey with CodeSettingMissing", err)
	}
}

func TestParseOptionsRefusesIncoherentSettings(t *testing.T) {
	cases := map[string]map[string]string{
		"state as large as the request": {"max_state_tokens": "30000", "max_request_tokens": "30000"},
		"state larger than the request": {"max_state_tokens": "40000", "max_request_tokens": "30000"},
		"target above the removal cap":  {"min_reduction": "0.5", "max_removed_share": "0.3"},
		"tokens target above the cap":   {"reduction_unit": "tokens", "min_reduction": "0.5", "max_removed_share": "0.3"},
	}
	for name, settings := range cases {
		settings["api_key"] = "key"
		_, err := parseOptions(contracts.PluginConfig{Settings: settings})
		if !errors.Is(err, ErrInvalidSetting) {
			t.Errorf("%s: parseOptions error = %v, want ErrInvalidSetting", name, err)
		}
	}
	coherent := map[string]string{
		"api_key":            "key",
		"min_reduction":      "0.2",
		"max_removed_share":  "0.3",
		"reduction_unit":     "tokens",
		"max_state_tokens":   "20000",
		"max_request_tokens": "30000",
	}
	if _, err := parseOptions(contracts.PluginConfig{Settings: coherent}); err != nil {
		t.Fatalf("parseOptions(coherent) error = %v, want none", err)
	}
}

func TestParseOptionsNamesBothTokenSettingsWhenStateIsAboveRequest(t *testing.T) {
	settings := map[string]string{"api_key": "key", "max_state_tokens": "40000", "max_request_tokens": "30000"}
	_, err := parseOptions(contracts.PluginConfig{Settings: settings})
	for _, name := range []string{"max_state_tokens", "max_request_tokens"} {
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("parseOptions error = %v, want it to name %s", err, name)
		}
	}
}

func TestTriggerPercentReachesTheHostThroughStageTrigger(t *testing.T) {
	var stage backend.Compactor = newTestCompactor(t, &fakeJev{}, map[string]string{"trigger_percent": "70"})
	trigger, ok := stage.(backend.StageTrigger)
	if !ok {
		t.Fatal("the Jev stage does not implement backend.StageTrigger")
	}
	if got := trigger.TriggerPercent(); got != 70 {
		t.Fatalf("TriggerPercent = %d, want 70 from trigger_percent", got)
	}
}

func TestTriggerPercentDefaultsToTheHostThreshold(t *testing.T) {
	if got := newTestCompactor(t, &fakeJev{}, nil).TriggerPercent(); got != 0 {
		t.Fatalf("TriggerPercent = %d, want 0 without trigger_percent", got)
	}
}

func TestTriggerPercentRefusesANegativeValue(t *testing.T) {
	_, err := parseOptions(contracts.PluginConfig{Settings: map[string]string{"api_key": "key", "trigger_percent": "-1"}})
	if !errors.Is(err, ErrInvalidSetting) {
		t.Fatalf("parseOptions(trigger_percent=-1) error = %v, want ErrInvalidSetting", err)
	}
}
