package jev

import (
	"strconv"
	"time"
)

const (
	settingMaxStateTokens   = "max_state_tokens"
	settingMaxRequestTokens = "max_request_tokens"
)

type requestLimits struct {
	stateTokens   int
	requestTokens int
	timeout       time.Duration
	parallel      int
}

func declareRequestLimits(into *declarations, target *requestLimits) {
	declare(into, setting{key: settingMaxStateTokens, fallback: "25000"}, &target.stateTokens, countFrom(1))
	declare(into, setting{key: settingMaxRequestTokens, fallback: "30000"}, &target.requestTokens, countFrom(1))
	declare(into, setting{key: "timeout", fallback: "2m0s"}, &target.timeout, parseDelay)
	declare(into, setting{key: "max_parallel", fallback: "4"}, &target.parallel, countFrom(1))
}

func (l requestLimits) check() error {
	if l.stateTokens < l.requestTokens {
		return nil
	}
	return &incoherentError{
		message: newMessages().english(errorStateAboveRequest, map[string]any{"State": l.stateTokens, "Request": l.requestTokens}),
		setting: settingMaxStateTokens + ", " + settingMaxRequestTokens,
		value:   strconv.Itoa(l.stateTokens) + ", " + strconv.Itoa(l.requestTokens),
	}
}
