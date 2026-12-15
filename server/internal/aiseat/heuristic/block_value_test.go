package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_value_test.go pins #6611 (Config.BlockTradesByCard): a block
// priced by what its cards are worth.

// judged-8b0e9057-955-s1: a 1/1 flying Thopter token trades with Third
// Path Iconoclast, a 2/1 with an ability row, at 24 life.
func TestATokenTradesWithACard(t *testing.T) {
	iconoclast := creature(cardID(900), 1, "Third Path Iconoclast", 2, 1)
	iconoclast.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a 1/1 Soldier"}}
	thopter := creature(cardID(1), 0, "Thopter", 1, 1, keywords("flying"))
	thopter.IsToken = true
	assertBlocks(t, 24, iconoclast, thopter, true)
}

// The same trade with a nontoken 1/1 flier is not taken: a card for a
// card, and the bot's has the better body.
func TestACardDoesNotTradeDown(t *testing.T) {
	iconoclast := creature(cardID(900), 1, "Third Path Iconoclast", 2, 1)
	bird := creature(cardID(1), 0, "Bird", 1, 1, keywords("flying"))
	assertBlocks(t, 24, iconoclast, bird, false)
}

// judged-a4c9ed68-1364-s2: Doomed Traveler chumps a 3/3 at 21 life; its
// death makes a 1/1 flying Spirit, so the block costs next to nothing.
// A 1/1 with no dies row does not.
func TestADiesTriggerChumpsAtHealthyLife(t *testing.T) {
	ooze := creature(cardID(900), 1, "Scavenging Ooze", 3, 3)
	traveler := creature(cardID(1), 0, "Doomed Traveler", 1, 1)
	traveler.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a 1/1 Spirit", Dies: true}}
	assertBlocks(t, 21, ooze, traveler, true)
	plain := creature(cardID(1), 0, "Savannah Lions", 1, 1)
	plain.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create a 1/1 Spirit"}}
	assertBlocks(t, 21, ooze, plain, false)
}

func assertBlocks(t *testing.T, life int, attacker, blocker protocol.CardView, want bool) {
	t.Helper()
	attacker.Tapped = true
	attacker.AttackingTarget = seatID(0).String()
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1)},
		withBattlefield(attacker, blocker), withTurn(9, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, blocker.InstanceID, attacker.InstanceID), finishBlocksMove(0))
	d := decideWith(t, in, nil)
	if got := strings.HasPrefix(chose(t, in, d), "Block"); got != want {
		t.Fatalf("%s on %s at %d life: blocked=%v (%s), want %v", blocker.Name, attacker.Name, life, got, d.Reason, want)
	}
	if want {
		off := decideWith(t, in, func(c *heuristic.Config) { c.BlockTradesByCard = false })
		if strings.HasPrefix(chose(t, in, off), "Block") {
			t.Fatalf("knob off: %s blocked %s; want the old no-block", blocker.Name, attacker.Name)
		}
	}
}
