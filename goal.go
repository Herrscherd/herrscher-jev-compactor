package jev

import (
	"strings"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

type goalSource uint8

const (
	goalSourceAuto goalSource = iota + 1
	goalSourcePrompts
	goalSourceFixed
)

func parseGoalSource(text string) (goalSource, bool) {
	switch text {
	case "auto":
		return goalSourceAuto, true
	case "prompts":
		return goalSourcePrompts, true
	case "fixed":
		return goalSourceFixed, true
	}
	return 0, false
}

const settingGoalText = "goal_text"

type goalSpec struct {
	source      goalSource
	text        string
	prompts     int
	promptRunes int
}

func declareGoal(into *declarations, target *goalSpec) {
	declare(into, setting{key: "goal_source", fallback: "auto"}, &target.source, parseGoalSource)
	declare(into, setting{key: settingGoalText}, &target.text, parseTrimmed)
	declare(into, setting{key: "goal_prompts", fallback: "3"}, &target.prompts, countFrom(1))
	declare(into, setting{key: "goal_prompt_runes", fallback: "500"}, &target.promptRunes, countFrom(1))
}

func (s goalSpec) check() error {
	if s.source == goalSourceFixed && s.text == "" {
		return &settingError{key: settingGoalText}
	}
	return nil
}

func (s goalSpec) goal(history contracts.History, instruction string) string {
	if s.source == goalSourceFixed {
		return s.text
	}
	if trimmed := strings.TrimSpace(instruction); s.source == goalSourceAuto && trimmed != "" {
		return trimmed
	}
	return s.fromPrompts(history)
}

func (s goalSpec) fromPrompts(history contracts.History) string {
	var prompts []string
	for index := range history.Messages {
		message := history.Messages[index]
		if message.Role == contracts.RoleUser && strings.TrimSpace(message.Text) != "" {
			prompts = append(prompts, truncate(message.Text, s.promptRunes))
		}
	}
	if len(prompts) > s.prompts {
		prompts = prompts[len(prompts)-s.prompts:]
	}
	return strings.Join(prompts, "\n")
}
