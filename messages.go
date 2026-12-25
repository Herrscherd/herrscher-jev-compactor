package jev

import (
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"sync"

	"github.com/Herrscherd/herrscher-contracts/i18n"
)

//go:embed locales
var localeFiles embed.FS

const (
	noteFailed             = "jev.note.failed"
	noteNoHistory          = "jev.note.no_history"
	noteNothingToPrune     = "jev.note.nothing_to_prune"
	notePruned             = "jev.note.pruned"
	notePrunedShort        = "jev.note.pruned_short"
	notePrunedStopped      = "jev.note.pruned_stopped"
	noteReverted           = "jev.note.reverted"
	noteOutOfReach         = "jev.note.out_of_reach"
	noteDryRun             = "jev.note.dry_run"
	noteSpendCapped        = "jev.note.spend_capped"
	noteCacheHits          = "jev.note.cache_hits"
	noteState              = "jev.note.state"
	noteEstimated          = "jev.note.estimated"
	errorStateAboveRequest = "jev.error.state_above_request"
)

type messages struct {
	load func() (*i18n.Catalog, error)
}

func newMessages() *messages {
	return &messages{load: sync.OnceValues(loadCatalog)}
}

// Catalog returns the message catalog of the module in every language it
// translates into. The jev-bench command renders its own text from it.
func Catalog() (*i18n.Catalog, error) {
	return loadCatalog()
}

func loadCatalog() (*i18n.Catalog, error) {
	sources, err := fs.Sub(localeFiles, "locales")
	if err != nil {
		return nil, fmt.Errorf("jev locales: %w", err)
	}
	return i18n.NewCatalog(nil, sources)
}

func (m *messages) english(key string, params map[string]any) string {
	return m.in(i18n.English, key, params)
}

func (m *messages) in(lang i18n.Language, key string, params map[string]any) string {
	catalog, err := m.load()
	if err != nil {
		slog.Warn("jev: load messages", "key", key, "err", err)
		return key
	}
	text, err := catalog.Message(lang, key, params)
	if err != nil {
		slog.Warn("jev: render message", "key", key, "err", err)
		return key
	}
	return text
}
