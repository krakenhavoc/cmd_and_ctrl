package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Seed 13110200, round 6, as recorded (#10007): the bot's own main phase,
// Dragonlord Ojutai tapped from its attack, Generous Gift in hand.
func TestGiftGoesAtTappedOjutaiBeforeItUntaps(t *testing.T) {
	in := loadTestdataInput(t, "testdata/10007-gift-at-tapped-ojutai.json.gz")
	const want = "Cast Generous Gift targeting Dragonlord Ojutai"
	if got := windowPick(t, in, nil); !strings.HasPrefix(got, want) {
		t.Errorf("chose %q, want %q: Ojutai's hexproof returns at its untap", got, want)
	}
	if got := windowPick(t, in, func(c *Config) { c.UntapHexproofReleasesHold = false }); strings.HasPrefix(got, want) {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}

func TestUntapHexproofReadsOnlyTheUntappedGrant(t *testing.T) {
	row := func(l string) *protocol.CardView {
		return &protocol.CardView{AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: l}}}
	}
	for l, want := range map[string]bool{
		"Dragonlord Ojutai has hexproof as long as it's untapped.": true,
		"Paradise Druid has hexproof as long as it's untapped.":    true,
		"Hexproof":                             false,
		"Creatures you control have hexproof.": false,
		"Lumbering Falls has hexproof as long as it's a creature.": false,
	} {
		if got := untapHexproof(row(l)); got != want {
			t.Errorf("%q: got %v, want %v", l, got, want)
		}
	}
	if untapHexproof(&protocol.CardView{AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "has hexproof as long as it's untapped"}}}) {
		t.Error("a triggered row is not the grant")
	}
}
