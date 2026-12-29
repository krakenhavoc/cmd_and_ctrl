package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_gang_removal_test.go pins Config.BlockGangRemovalRisk
// (block_gang_removal.go, #10154): a gang whose kill needs every member
// is charged for a removal of one of them after blocks.

func noGangRemoval(c *heuristic.Config) { c.BlockGangRemovalRisk = false }

// sheoldredGang is seed 3292008 T6: Sheoldred, the Apocalypse (4/5
// deathtouch) attacks simic-ramp on 27, which has two 4/4 Beast tokens
// and Rampaging Baloths (6/6 trample) home. esper-control holds `hand`
// unseen cards with `open` lands untapped.
func sheoldredGang(hand, open int) blockTable {
	sheoldred := creature(cardID(900), 1, "Sheoldred, the Apocalypse", 4, 5, keywords("deathtouch"))
	sheoldred.ManaCost = "{2}{B}{B}"
	sheoldred.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "Whenever an opponent draws a card, they lose 2 life.",
		Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 2},
	}}
	var cards []protocol.CardView
	for i := range hand {
		cards = append(cards, theirs(protocol.CardView{InstanceID: cardID(950 + i)}, false))
	}
	var lands []protocol.CardView
	for i := range open {
		lands = append(lands, land(cardID(960+i), 1))
	}
	return blockTable{
		life:      27,
		attackers: []protocol.CardView{sheoldred},
		blockers: []protocol.CardView{
			asToken(creature(cardID(1), 0, "Beast", 4, 4)),
			asToken(creature(cardID(2), 0, "Beast", 4, 4)),
			creature(cardID(3), 0, "Rampaging Baloths", 6, 6, keywords("trample")),
		},
		opp:    []seatOpt{withHand(cards...)},
		others: lands,
	}
}

// 3292008 T6 seq 1091: with the switch off the bot opens the double
// block of Beasts; with it on, against 7 cards and 6 open lands, it
// takes the 4 instead.
func TestGangBlockFearsRemovalAfterBlocks(t *testing.T) {
	b := sheoldredGang(7, 6)
	if got := b.decide(t, noGangRemoval); !strings.HasPrefix(got, "Block Sheoldred, the Apocalypse with Beast") {
		t.Fatalf("switch off: chose %q; want the old double block with a Beast", got)
	}
	if got := b.decide(t, nil); got != "No blocks" {
		t.Errorf("chose %q; a removal on one Beast loses both to deathtouch for nothing", got)
	}
}

// With no card in hand, or no mana open, nothing can break the gang, and
// one card is a small enough chance: the double block stands.
func TestGangBlockWithoutRemovalStands(t *testing.T) {
	for _, tc := range []struct {
		name       string
		hand, open int
	}{{"empty hand", 0, 6}, {"tapped out", 7, 0}, {"one card", 1, 6}} {
		b := sheoldredGang(tc.hand, tc.open)
		on, off := b.decide(t, nil), b.decide(t, noGangRemoval)
		if on != off || !strings.HasPrefix(on, "Block Sheoldred, the Apocalypse with Beast") {
			t.Errorf("%s: chose %q on and %q off; want the double block both ways", tc.name, on, off)
		}
	}
}
