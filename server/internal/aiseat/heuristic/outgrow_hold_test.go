package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// outgrow_hold_test.go is #8065's Config.ReleaseBeforeOutgrow: held damage
// removal is cast while it still kills its pick.

func noOutgrowRelease() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.ReleaseBeforeOutgrow = false })
}

// hydraWithCounters is the catalog's Mossborn Hydra as the view sends it: a
// trampler with n +1/+1 counters whose landfall row doubles them.
func hydraWithCounters(id string, controller, n int) protocol.CardView {
	c := creature(id, controller, "Mossborn Hydra", n, n)
	c.ManaCost = "{2}{G}"
	c.TypeLine = "Creature — Elemental Hydra"
	c.Abilities = []string{"trample"}
	c.Counters = map[string]int{"+1/+1": n}
	c.AbilityRows = []protocol.AbilityRowView{{
		Kind: "triggered", Label: "Double its +1/+1 counters (landfall)",
		Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{DoublesCounters: true}},
	}}
	return c
}

const burstAtHydra = "Burst Lightning at the Hydra"

// hydraWindow is seed 8083056's opponent's T7: the bot (seat 0, 15 life)
// holds Burst Lightning with two untapped Mountains against a 2/2
// Mossborn Hydra. The opponent (seat 1, 18 life) has five Forests, three
// cards in hand and played landsPlayed lands this turn; it is in step.
func hydraWindow(t *testing.T, step string, landsPlayed int, stack ...protocol.StackItemView) aiseat.Input {
	t.Helper()
	hydra := hydraWithCounters(cardID(1), 1, 2)
	burst := kickableBurst(cardID(20), true)
	opp := newSeat(1, withLife(18), withHandCount(3))
	opp.LandDropsPerTurn, opp.LandsPlayedThisTurn = 1, landsPlayed
	me := newSeat(0, withLife(15), withHand(burst))
	me.LandDropsPerTurn = 1
	board := append([]protocol.CardView{hydra}, manaLands(2, 0, 100)...)
	board = append(board, manaLands(5, 1, 110)...)
	opts := []viewOpt{withBattlefield(board...), withTurn(14, 1, step)}
	if len(stack) > 0 {
		opts = append(opts, withStackItems(stack...))
	}
	v := newView([]protocol.PlayerView{me, opp}, opts...)
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), burstMove(t, burst.InstanceID, burstAtHydra, hydra.InstanceID, false))
}

// Seed 8083056: in the opponent's upkeep the 2/2 Hydra dies to Burst
// Lightning, and the land drop to come makes it 4/4.
func TestHeldBurnKillsTheHydraBeforeTheLandDrop(t *testing.T) {
	in := hydraWindow(t, "upkeep", 0)
	if got := chose(t, in, decide(t, noOutgrowRelease(), in)); got == burstAtHydra {
		t.Fatalf("with the switch off chose %q; the test no longer shows the hold", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != burstAtHydra {
		t.Errorf("chose %q, want Burst Lightning at the Hydra before the land doubles it", got)
	}
}

// Once the land is played and its trigger resolved, nothing grows the
// Hydra before the end step, so the hold stands; with the trigger still
// on the stack the bot answers it.
func TestHeldBurnAtTheHydraAfterTheLandDrop(t *testing.T) {
	in := hydraWindow(t, "precombat_main", 1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == burstAtHydra {
		t.Errorf("land drop spent: chose %q, want the hold kept", got)
	}
	trigger := protocol.StackItemView{ID: "landfall", Kind: "ability", Controller: seatID(1).String(), SourceCardID: cardID(1)}
	in = hydraWindow(t, "precombat_main", 1, trigger)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != burstAtHydra {
		t.Errorf("landfall trigger on the stack: chose %q, want Burst Lightning in response", got)
	}
}

// overrun is the catalog's Overrun on the stack: +3/+3 and trample to its
// controller's creatures.
func overrun(id string, controller int) protocol.CardView {
	c := spell(id, controller, "Overrun", "{2}{G}{G}{G}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{TeamPump: &protocol.PumpView{Power: 3, Toughness: 3, Keywords: []string{"trample"}}}
	return c
}

// Seed 8083022, the opponent's T6: Overrun on the stack, the bot with
// five Mountains and Burst Lightning against a 4/4 Wildwood Scourge, a
// 4/3 Cackling Prowler and a 2/2 Dwynen's Elite.
func overrunWindow(t *testing.T) aiseat.Input {
	t.Helper()
	scourge := creature(cardID(1), 1, "Wildwood Scourge", 4, 4)
	scourge.Counters = map[string]int{"+1/+1": 4}
	elite := creature(cardID(3), 1, "Dwynen's Elite", 2, 2)
	krenko := creature(cardID(4), 0, "Krenko, Mob Boss", 3, 3)
	gob := creature(cardID(5), 0, "Courageous Goblin", 2, 2)
	burst := kickableBurst(cardID(20), true)
	board := append([]protocol.CardView{scourge, elite, krenko, gob}, manaLands(5, 0, 100)...)
	board = append(board, manaLands(6, 1, 110)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(14), withHand(burst)), newSeat(1, withLife(13), withHandCount(2))},
		withBattlefield(board...), withTurn(12, 1, "precombat_main"), withStack(overrun(cardID(30), 1)))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		burstMove(t, burst.InstanceID, "Kicked Burst at the Scourge", scourge.InstanceID, true),
		burstMove(t, burst.InstanceID, "Burst at the Elite", elite.InstanceID, false))
}

func TestHeldBurnAnswersATeamPumpThatOutgrowsIt(t *testing.T) {
	in := overrunWindow(t)
	if got := chose(t, in, decide(t, noOutgrowRelease(), in)); got != "Pass priority" {
		t.Fatalf("with the switch off chose %q; the test no longer shows the hold", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Kicked Burst at the Scourge" {
		t.Errorf("chose %q, want the kicked Burst at the 4/4 Scourge before Overrun makes it 7/7", got)
	}
}
