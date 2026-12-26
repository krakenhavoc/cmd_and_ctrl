package decks

import (
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/deck"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// oathbreaker_test.go holds the curated Oathbreaker decks (ADR 0249) to
// what can be checked without a dump; the card pool is
// realdump_oathbreaker_manual_test.go.

func TestThereAreOathbreakerDecksForABot(t *testing.T) {
	ds := In(game.FormatOathbreaker)
	if len(ds) < 2 {
		t.Fatalf("%d curated Oathbreaker decks, want at least 2", len(ds))
	}
	for _, d := range ds {
		if !d.HasCommander() || d.SignatureSpell.Name == "" {
			t.Errorf("%s: an Oathbreaker deck names an Oathbreaker and a signature spell", d.ID)
		}
	}
}

// Exactly sixty, singleton but for basics.
func TestOathbreakerDecksAreLegalByTheNumbers(t *testing.T) {
	for _, d := range In(game.FormatOathbreaker) {
		if got := d.Size(); got != game.OathbreakerDeckSize {
			t.Errorf("%s: %d cards, want %d", d.ID, got, game.OathbreakerDeckSize)
		}
		seen := map[string]bool{}
		for _, c := range d.Cards() {
			if c.Basic {
				continue
			}
			if seen[c.Name] || c.Copies() != 1 {
				t.Errorf("%s: %s is not a singleton", d.ID, c.Name)
			}
			seen[c.Name] = true
			if c.Identity != "" && c.Identity != d.Identity {
				t.Errorf("%s: %s is %s, outside %s", d.ID, c.Name, c.Identity, d.Identity)
			}
		}
	}
}

func TestOathbreakerCardsAreRegisteredAndFull(t *testing.T) {
	for _, d := range In(game.FormatOathbreaker) {
		t.Run(d.ID, func(t *testing.T) {
			var bad []string
			for _, c := range d.Cards() {
				if c.Basic {
					continue
				}
				spec, ok := effects.Lookup(c.OracleID)
				switch {
				case !ok:
					bad = append(bad, c.Name+": no registered effects.Spec for "+c.OracleID)
				case spec.Name != c.Name:
					bad = append(bad, c.Name+": the catalog calls "+c.OracleID+" "+spec.Name)
				case spec.Completeness != effects.CompletenessFull:
					bad = append(bad, c.Name+": graded "+spec.Completeness.String()+", not full")
				}
			}
			if len(bad) > 0 {
				sort.Strings(bad)
				t.Fatalf("%d card(s) fail the curated bar:\n\t%s", len(bad), strings.Join(bad, "\n\t"))
			}
		})
	}
}

// The text a deck emits names both command-zone cards, through the parse
// a player's paste takes.
func TestOathbreakerDecklistParsesBothCommandZoneCards(t *testing.T) {
	for _, d := range In(game.FormatOathbreaker) {
		entries, err := deck.ParseText(d.Decklist())
		if err != nil {
			t.Fatalf("%s: ParseText: %v", d.ID, err)
		}
		entries = deck.EntriesFor(d.FormatOf(), entries)
		var cmd []string
		total := 0
		for _, e := range entries {
			total += e.Count
			if e.IsCommander {
				cmd = append(cmd, e.Name)
			}
		}
		if len(cmd) != 2 || cmd[0] != d.Commander.Name || cmd[1] != d.SignatureSpell.Name {
			t.Errorf("%s: command-zone rows %v", d.ID, cmd)
		}
		if total != game.OathbreakerDeckSize {
			t.Errorf("%s: %d rows' cards, want %d", d.ID, total, game.OathbreakerDeckSize)
		}
	}
}
