package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// shield_lyra_test.go is #9290's window (bot258, seed 25800001) against
// Config.ShieldCommanderBeforeCombat, which judged115-1 (#9259) shipped
// for the same loop: before combat, Lightning Greaves don't leave the
// bot's commander for another creature that can attack anyway when the
// shield is worth less there. #9295's Swiftfoot Boots on Bello's
// animated Class is Config.ShieldHostsLastTheTurn.

// greavesOffCommander is seed 25800001 turn 7 at a readable size: the
// Greaves on a big ground commander (Adeline, Resplendent Cathar, 15/5
// there and 9/5 here) beside an unsick flier (Lyra Dawnbringer, 8/6
// there and 9/7 here, with first strike and lifelink) that the body
// comparison prefers. Neither needs the haste.
func greavesOffCommander(t *testing.T, step string, sick bool) aiseat.Input {
	t.Helper()
	cmdr := creature(cardID(1), 0, "Adeline, Resplendent Cathar", 9, 5, keywords("vigilance", "menace", "can't block", "haste", "shroud"))
	cmdr.IsCommander = true
	lyra := creature(cardID(2), 0, "Lyra Dawnbringer", 9, 7, keywords("flying", "first strike", "lifelink"))
	lyra.SummoningSick = sick
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(cmdr, lyra, staticGreaves(cardID(3), 0, attachedToCard(cardID(1))), land(cardID(10), 0)),
		withTurn(9, 0, step))
	return input(0, v, passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
}

func noShieldBeforeCombatLyra() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ShieldCommanderBeforeCombat = false })
}

func TestGreavesStayOnAdelineBeforeCombat(t *testing.T) {
	in := greavesOffCommander(t, "precombat_main", false)
	if got := decide(t, heuristic.New(), in); got.Index != 0 {
		t.Errorf("chose %d (%s); want the Greaves left on the commander", got.Index, got.Reason)
	}
	if got := decide(t, noShieldBeforeCombatLyra(), in); got.Index != 1 {
		t.Errorf("switch off: chose %d (%s); the test shows nothing", got.Index, got.Reason)
	}
	// After combat the shield rule already kept them there.
	if got := decide(t, heuristic.New(), greavesOffCommander(t, "postcombat_main", false)); got.Index != 0 {
		t.Errorf("after combat: chose %d (%s)", got.Index, got.Reason)
	}
}

// The rule only refuses. A summoning-sick creature is the haste rules'
// to judge, and a move the shield pays for keeps its old price.
func TestShieldBeforeCombatOnlyRefuses(t *testing.T) {
	in := greavesOffCommander(t, "precombat_main", true)
	if on, was := decide(t, heuristic.New(), in).Index, decide(t, noShieldBeforeCombatLyra(), in).Index; on != was {
		t.Errorf("a sick Lyra: chose %d on, %d off", on, was)
	}
	for size := range 12 {
		for _, step := range []string{"precombat_main", "postcombat_main"} {
			in := shieldWindow(t, step, cardID(2), cardID(1), size)
			on, was := decide(t, heuristic.New(), in).Index, decide(t, noShieldBeforeCombatLyra(), in).Index
			if on == 1 && was == 0 {
				t.Errorf("%s, a %d/%d: the switch made a move the old rules refused", step, size, size+1)
			}
		}
		// Off the commander: at most one direction pays, or they loop (#2449).
		there := decide(t, heuristic.New(), shieldWindow(t, "precombat_main", cardID(1), cardID(2), size)).Index
		back := decide(t, heuristic.New(), shieldWindow(t, "postcombat_main", cardID(2), cardID(1), size)).Index
		if there == 1 && back == 1 {
			t.Errorf("a %d/%d: the Greaves leave the commander before combat and come back after it", size, size+1)
		}
	}
}

// #9295: seed 25800016 turn 7 at a readable size: after combat, Swiftfoot Boots
// on the commander Bello, Bard of the Brambles, and Alchemist's Talent, a
// 4/4 indestructible creature until the turn ends (Bello's animation).
func TestBootsDontLeaveTheCommanderForATurnOnlyCreature(t *testing.T) {
	bello := creature(cardID(1), 0, "Bello, Bard of the Brambles", 4, 2, keywords("hexproof", "haste"))
	bello.IsCommander = true
	talent := creature(cardID(2), 0, "Alchemist's Talent", 4, 4, keywords("indestructible", "haste"))
	talent.TypeLine = "Enchantment Creature — Class Elemental"
	talent.CreatureThisTurnOnly = true
	boots := staticGreaves(cardID(3), 0, attachedToCard(cardID(1)))
	boots.Name = "Swiftfoot Boots"
	boots.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Equipped creature has hexproof and haste."}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bello, talent, boots, land(cardID(10), 0)),
		withTurn(9, 0, "postcombat_main"))
	in := input(0, v, passMove(0), equipMove(t, 0, cardID(3), cardID(2)))
	if got := decide(t, heuristic.New(), in); got.Index != 0 {
		t.Errorf("chose %d (%s); the Boots would fall off as the turn ends", got.Index, got.Reason)
	}
	off := withConfig(func(c *heuristic.Config) { c.ShieldHostsLastTheTurn = false })
	if got := decide(t, off, in); got.Index != 1 {
		t.Errorf("switch off: chose %d (%s); the test shows nothing", got.Index, got.Reason)
	}
}
