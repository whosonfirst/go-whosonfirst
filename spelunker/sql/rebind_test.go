package sql

import (
	"testing"
)

func TestBooleanSearchTerms(t *testing.T) {

	tests := map[string]string{
		"The Isle of Man":   "+Isle +Man",
		`st. john's -x (`:   "+john",
		"stratford-up* of*": "+stratford +up* +of*",
		"":                  "",
	}

	for query, expected := range tests {

		if got := booleanSearchTerms(query); got != expected {
			t.Errorf("Unexpected terms for '%s', %s", query, got)
		}
	}
}

func TestRebind(t *testing.T) {

	q := `SELECT id FROM spr WHERE country = ? AND name != '?' AND placetype = ?`

	tests := map[string]string{
		"postgres": `SELECT id FROM spr WHERE country = $1 AND name != '?' AND placetype = $2`,
		"mysql":    q,
		"sqlite3":  q,
	}

	for engine, want := range tests {

		s := &SQLSpelunker{engine: engine}

		if got := s.rebind(q); got != want {
			t.Errorf("%s: got %s", engine, got)
		}
	}
}
