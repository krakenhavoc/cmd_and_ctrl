package effectstest

import (
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_12.go — S82 seam S8-12 (#6479): a stand-in for the card
// database's oracle-text reader (game.OracleTextFacts), for card tests.

// OracleText is one card's oracle text and Scryfall keyword list.
type OracleText struct {
	Text     string
	Keywords []string
	// Land marks a land card, for the nonland card-name check.
	Land bool
	Name string
}

// FakeOracleFacts is a game.OracleFactsSource over a few cards by oracle ID.
type FakeOracleFacts map[string]OracleText

// OracleFacts reads the text of one oracle ID.
func (f FakeOracleFacts) OracleFacts(oracleID string, _ int) (game.OracleFacts, bool) {
	o, ok := f[oracleID]
	if !ok {
		return game.OracleFacts{}, false
	}
	return game.OracleFactsFromText([]string{o.Name}, o.Text, o.Keywords, false), true
}

// PrintedCounterKinds is every kind the fake's texts refer to.
func (f FakeOracleFacts) PrintedCounterKinds() []string {
	var out []string
	for id := range f {
		k, _ := f.OracleFacts(id, -1)
		out = append(out, k.CounterKinds...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// NonlandCardName answers by the fake's names.
func (f FakeOracleFacts) NonlandCardName(name string) (string, bool) {
	for _, o := range f {
		if o.Name != "" && strings.EqualFold(o.Name, strings.TrimSpace(name)) && !o.Land {
			return o.Name, true
		}
	}
	return "", false
}

// InstallOracleFacts installs f as game.OracleTextFacts for the test.
func InstallOracleFacts(t *testing.T, f FakeOracleFacts) {
	t.Helper()
	prev := game.OracleTextFacts
	game.OracleTextFacts = f
	t.Cleanup(func() { game.OracleTextFacts = prev })
}
