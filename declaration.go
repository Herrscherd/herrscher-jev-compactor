package jev

import (
	"math"
	"strconv"
	"strings"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	envPrefix     = "JEV_"
	helpPrefix    = "jev.setting."
	redactedValue = "<redacted>"
	switchedOff   = "false"
	noLimit       = "0"
)

type setting struct {
	key      string
	env      string
	fallback string
	required bool
	redacted bool
	unlisted bool
}

func (s setting) variable() string {
	return orDefault(s.env, envPrefix+strings.ToUpper(s.key))
}

func (s setting) listedFallback() string {
	if s.unlisted {
		return ""
	}
	return s.fallback
}

func (s setting) refused(value string) error {
	if s.redacted {
		value = redactedValue
	}
	return &settingError{key: s.key, value: value}
}

type declaration struct {
	setting

	read func(text string) bool
}

type declarations []declaration

func declare[Value any](into *declarations, declared setting, target *Value, parse func(string) (Value, bool)) {
	*into = append(*into, declaration{setting: declared, read: func(text string) bool {
		parsed, valid := parse(text)
		if valid {
			*target = parsed
		}
		return valid
	}})
}

func declareFlag(into *declarations, declared setting, target *bool) {
	declare(into, declared, target, func(text string) (bool, bool) {
		parsed, err := strconv.ParseBool(text)
		return parsed, err == nil
	})
}

func readSettings(all declarations, cfg contracts.PluginConfig) error {
	for _, declared := range all {
		text := orDefault(cfg.Get(declared.key), declared.fallback)
		if text != "" && !declared.read(text) {
			return declared.refused(text)
		}
	}
	return nil
}

func describeSettings(all declarations, texts *messages) []contracts.Setting {
	described := make([]contracts.Setting, 0, len(all))
	for _, declared := range all {
		described = append(described, contracts.Setting{
			Key:      declared.key,
			Env:      declared.variable(),
			Help:     texts.english(helpPrefix+declared.key, nil),
			Default:  declared.listedFallback(),
			Required: declared.required,
		})
	}
	return described
}

func orDefault[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}

func parseText(text string) (string, bool) { return text, true }

func parseTrimmed(text string) (string, bool) { return strings.TrimSpace(text), true }

func parseDelay(text string) (time.Duration, bool) {
	parsed, err := time.ParseDuration(text)
	return parsed, err == nil && parsed > 0
}

func parseRatio(text string) (float64, bool) {
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(parsed) || parsed < 0 || parsed > 1 {
		return 0, false
	}
	return parsed, true
}

func parseShare(text string) (float64, bool) {
	parsed, valid := parseRatio(text)
	return parsed, valid && parsed > 0
}

type optionalRatio struct {
	value float64
	set   bool
}

func (r optionalRatio) or(fallback float64) float64 {
	if r.set {
		return r.value
	}
	return fallback
}

func parseOptionalRatio(text string) (optionalRatio, bool) {
	parsed, valid := parseRatio(text)
	return optionalRatio{value: parsed, set: valid}, valid
}

func countFrom(least int) func(string) (int, bool) {
	return countBetween(least, math.MaxInt)
}

func countBetween(least, most int) func(string) (int, bool) {
	return func(text string) (int, bool) {
		parsed, err := strconv.Atoi(text)
		return parsed, err == nil && parsed >= least && parsed <= most
	}
}
