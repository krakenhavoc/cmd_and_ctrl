package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lord_anthem_test.go covers Config.PriceLordAnthems (#7214): removal at
// a lord counts what its anthem gives the creatures it reaches.

func noLordAnthems() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceLordAnthems = false
	return heuristic.NewWithConfig(c)
}

// chiefBoard is fbec3218-635's (190202, C, T4) shape: seat 1's Chief of
// the Foundry, 2/3, beside its flying Thopter tokens, each a 1/1 the
// Chief makes 2/2. The view lists the Thopters under the Chief's anthem.
func chiefBoard(controller, thopters int) []protocol.CardView {
	chief := creature(cardID(40), controller, "Chief of the Foundry", 2, 3)
	chief.TypeLine = "Artifact Creature — Construct"
	chief.ManaCost = "{3}"
	chief.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Gives +1/+1."}}
	a := protocol.AnthemView{Power: 1, Toughness: 1}
	out := []protocol.CardView{}
	for i := 0; i < thopters; i++ {
		th := creature(cardID(50+i), controller, "Thopter", 2, 2, keywords("flying"))
		th.TypeLine = "Token Artifact Creature — Thopter"
		th.IsToken = true
		a.Creatures = append(a.Creatures, th.InstanceID)
		out = append(out, th)
	}
	chief.Anthems = []protocol.AnthemView{a}
	return append(out, chief)
}

func boltTable(t *testing.T, controller, thopters int) aiseat.Input {
	t.Helper()
	kill := spell(cardID(1), 0, "Murder", "{1}{B}{B}")
	bf := append(lands(3), chiefBoard(controller, thopters)...)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(kill)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Chief", cardTarget(cardID(40))),
		castMove(t, 0, kill.InstanceID, "Cast Murder targeting Thopter", cardTarget(cardID(50))))
}

// The removal takes the Chief, which shrinks every Thopter, over one
// Thopter. With the switch off it takes the Thopter, as in the audit.
func TestRemovalTakesTheChiefOverItsThopter(t *testing.T) {
	in := boltTable(t, 1, 3)
	if got := chose(t, in, decide(t, noLordAnthems(), in)); got != "Cast Murder targeting Thopter" {
		t.Fatalf("with PriceLordAnthems off it chose %q, want the Thopter; the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Murder targeting Chief" {
		t.Errorf("chose %q, want Chief of the Foundry", got)
	}
}

// boltChiefTable is boltTable with a Lightning Bolt that declares its 3
// damage, priced through the damage path.
func boltChiefTable(t *testing.T, thopters int) aiseat.Input {
	t.Helper()
	b := boltWith(cardID(1))
	bf := append(manaLands(1, 0, 100), chiefBoard(1, thopters)...)
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(b)), newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3)), newSeat(3, withHandCount(3)),
	}, withBattlefield(bf...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0),
		castMove(t, 0, b.InstanceID, "Bolt the Chief", cardTarget(cardID(40))),
		castMove(t, 0, b.InstanceID, "Bolt a Thopter", cardTarget(cardID(50))))
}

// fbec3218-635 itself (190202, C, T4): Lightning Bolt, priced through the
// declared-damage path, with one Thopter beside the Chief. Bolting the
// Chief kills a 2/3 and makes the Thopter a 1/1; the switch off took the
// Thopter.
func TestBoltTakesTheChiefOverItsOneThopter(t *testing.T) {
	in := boltChiefTable(t, 1)
	off := noLordAnthems()
	if c, th := rankValue(t, off, in, "Bolt the Chief"), rankValue(t, off, in, "Bolt a Thopter"); c >= th {
		t.Fatalf("with PriceLordAnthems off Bolt the Chief %.2f is not below Bolt a Thopter %.2f; the test shows nothing", c, th)
	}
	on := heuristic.New()
	if c, th := rankValue(t, on, in, "Bolt the Chief"), rankValue(t, on, in, "Bolt a Thopter"); c <= th {
		t.Errorf("Bolt the Chief %.2f is not above Bolt a Thopter %.2f", c, th)
	}
}

// A lord's anthem that reaches the bot's own creature counts against
// removing it: a Goblin King's +1/+1 on the bot's Goblins too.
func TestAnAnthemOnOurOwnCreaturesCountsAgainst(t *testing.T) {
	in := boltChiefTable(t, 1)
	mine := creature(cardID(60), 0, "Our Thopter", 2, 2, keywords("flying"))
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, mine)
	for i := range in.View.Battlefield.Cards {
		c := &in.View.Battlefield.Cards[i]
		if c.InstanceID == cardID(40) {
			c.Anthems[0].Creatures = append(c.Anthems[0].Creatures, mine.InstanceID)
		}
	}
	both := rankValue(t, heuristic.New(), in, "Bolt the Chief")
	only := rankValue(t, heuristic.New(), boltChiefTable(t, 1), "Bolt the Chief")
	if both >= only {
		t.Errorf("Bolt the Chief priced %.2f with our own Thopter under its anthem, %.2f without; want less", both, only)
	}
}
