package jev

import (
	"errors"
	"sync"
)

// ErrSpendCapped is returned when a request to Jev would go past the spend cap
// of the compaction. Match it with errors.Is.
var ErrSpendCapped = errors.New("jev spend cap reached")

type spendCaps struct {
	requests int
	tokens   int
}

func declareSpendCaps(into *declarations, target *spendCaps) {
	declare(into, setting{key: "max_requests", fallback: noLimit}, &target.requests, countFrom(0))
	declare(into, setting{key: "max_sent_tokens", fallback: noLimit}, &target.tokens, countFrom(0))
}

type spendLedger struct {
	mu      sync.Mutex
	caps    spendCaps
	used    sentUsage
	refused bool
}

func newSpendLedger(caps spendCaps) *spendLedger {
	return &spendLedger{caps: caps}
}

func (s *spendLedger) reserve(tokens int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.overCap(tokens) {
		s.refused = true
		return ErrSpendCapped
	}
	s.used = s.used.plus(sentUsage{requests: 1, tokens: tokens})
	return nil
}

func (s *spendLedger) overCap(tokens int) bool {
	if s.caps.requests > 0 && s.used.requests >= s.caps.requests {
		return true
	}
	return s.caps.tokens > 0 && s.used.tokens+tokens > s.caps.tokens
}

func (s *spendLedger) total() sentUsage {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.used
}

func (s *spendLedger) capped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.refused
}
