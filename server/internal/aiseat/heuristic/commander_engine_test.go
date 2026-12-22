package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_engine_test.go covers Config.CommanderCapYield (#7212): #2679's
// cap on removal at an opposing commander counts a turn of its engine.

func commanderCapPower() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CommanderCapYield = false
	return heuristic.NewWithConfig(c)
}

// pingerOnTable is judged-f50eed11-668-s1's Brimstone Vandal: a 2/3 whose
// trigger declares nothing.
func pingerOnTable(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Brimstone Vandal", 2, 3)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to each opponent"}}
	return c
}

// judged-f50eed11-668-s1's choice: Vindicate at seat 1's commander
// Purphoros, below its devotion, or at its 2/3 pinger. A turn without the
// God is a turn without its damage, so Vindicate takes it.
func TestRemovalTakesAnEngineCommanderOverAPinger(t *testing.T) {
	in := vindicateWindow(t, nil, nil, purphorosOnTable(cardID(40), 1, commander()), pingerOnTable(cardID(31), 1))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Vindicate targeting Purphoros, God of the Forge" {
		t.Errorf("chose %q, want Purphoros", got)
	}
	if got := chose(t, in, decide(t, commanderCapPower(), in)); got == "Cast Vindicate targeting Purphoros, God of the Forge" {
		t.Errorf("with CommanderCapYield off it chose %q; the test no longer shows the difference", got)
	}
}

// A commander with no declared engine keeps the cap: Vindicate takes a
// bigger non-commander body over a 4/4 commander that comes back.
func TestRemovalStillCapsACommanderWithNoEngine(t *testing.T) {
	cmdr := creature(cardID(40), 1, "Vanilla Commander", 4, 4, commander())
	cmdr.ManaCost = "{3}{G}"
	big := creature(cardID(31), 1, "Colossal Dreadmaw", 6, 6, keywords("trample"))
	in := vindicateWindow(t, nil, nil, cmdr, big)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Vindicate targeting Colossal Dreadmaw" {
		t.Errorf("chose %q; a commander with no engine comes back for its tax", got)
	}
}
