package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// utility_body_test.go is #3615's Config.PriceUtilityBodies: a creature
// whose worth is its ability rows, not its body.

// bloodArtist is Blood Artist's shape on the wire: a 0/1 for {1}{B} with
// its two rows (the death trigger and nothing else the body shows).
func bloodArtist(controller int) protocol.CardView {
	c := creature(cardID(1), controller, "Blood Artist", 0, 1)
	c.TypeLine = "Creature — Vampire"
	c.ManaCost = "{1}{B}"
	c.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Whenever this creature or another creature dies, target player loses 1 life and you gain 1 life."},
	}
	return c
}

func noUtilityBodies() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceUtilityBodies = false
	return heuristic.NewWithConfig(c)
}

// The arena's case: the bot's own main phase with the mana and nothing
// better to do. Priced by its 0/1 the cast sat below holding the card,
// and the aristocrats decks passed the turn with Blood Artist in hand.
func TestUtilityCreatureIsCastWithSpareMana(t *testing.T) {
	ba := bloodArtist(0)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(ba)), newSeat(1)},
		withBattlefield(manaLands(2, 0, 100)...),
		withTurn(5, 0, "postcombat_main"))
	in := input(0, v, passMove(0), castMove(t, 0, ba.InstanceID, "Cast Blood Artist"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Blood Artist" {
		t.Errorf("the heuristic chose %q, want Blood Artist cast", got)
	}
	if got := chose(t, in, decide(t, noUtilityBodies(), in)); got != "Pass priority" {
		t.Errorf("with PriceUtilityBodies off the heuristic chose %q, want the old pass", got)
	}
}

// A vanilla body has no rows to price: the floor leaves it alone, and a
// creature whose body is already worth more than the floor keeps it.
func TestUtilityFloorLeavesBodiesAlone(t *testing.T) {
	vanilla := creature(cardID(1), 0, "Grizzly Bears", 2, 2)
	big := creature(cardID(2), 0, "Ogre Enforcer", 4, 4)
	big.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "can't be destroyed by damage"}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(vanilla, big)), newSeat(1)},
		withBattlefield(manaLands(5, 0, 100)...),
		withTurn(5, 0, "precombat_main"))
	for _, c := range []protocol.CardView{vanilla, big} {
		label := "Cast " + c.Name
		in := input(0, v, passMove(0), castMove(t, 0, c.InstanceID, label))
		on, off := rankValue(t, heuristic.New(), in, label), rankValue(t, noUtilityBodies(), in, label)
		if !nearly(on, off) {
			t.Errorf("%s priced %.3f, want the unchanged %.3f", c.Name, on, off)
		}
	}
}
