package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func preconRowsFlat() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PricePreconRows = false })
}

// Redemption Arc's "{1}{W}: Exile enchanted creature" (#7081).
func arcTable(t *testing.T, seats int, owner int) aiseat.Input {
	t.Helper()
	host := creature(cardID(1), owner, "Ogre", 6, 6, keywords("indestructible"))
	host.GoadedBy, host.Goaders = seatID(0).String(), []string{seatID(0).String()}
	arc := protocol.CardView{InstanceID: cardID(2), Name: "Redemption Arc", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment — Aura", ManaCost: "{2}{W}", KnownByYou: true, AttachedTo: &protocol.TargetRefView{Kind: "card", ID: host.InstanceID},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{Index: 0, ManaCost: "{1}{W}", Label: "{1}{W}: Exile enchanted creature.",
			Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}, ExilesHost: true}}}}
	bf := []protocol.CardView{host, arc, basicOf(cardID(100), "Plains", "{W}"), basicOf(cardID(101), "Plains", "{W}")}
	ps := []protocol.PlayerView{newSeat(0)}
	for i := 1; i < seats; i++ {
		ps = append(ps, newSeat(i))
	}
	v := newView(ps, withBattlefield(bf...), withTurn(20, 0, "precombat_main"), withUpcoming("declare_attackers", "postcombat_main", "end"))
	return input(0, v, passMove(0), activateMove(t, 0, arc.InstanceID, "exile", nil))
}

func TestAuraExilesItsHostForWhatItIsWorth(t *testing.T) {
	in := arcTable(t, 2, 1)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "exile" {
		t.Errorf("chose %q (%s): the goaded 6/6 can only attack the bot", chose(t, in, d), d.Reason)
	}
	if v, flat := valueOfMove(t, heuristic.New(), in, 1), valueOfMove(t, preconRowsFlat(), in, 1); v <= flat+1 {
		t.Errorf("the exile scored %.2f, %.2f flat; want the creature's worth", v, flat)
	}
	in = arcTable(t, 4, 1)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) == "exile" {
		t.Errorf("exiled a goaded creature that attacks another opponent (%s)", d.Reason)
	}
	in = arcTable(t, 2, 0)
	if d := decide(t, heuristic.New(), in); chose(t, in, d) == "exile" {
		t.Errorf("exiled the bot's own creature (%s)", d.Reason)
	}
}

// Growth Spiral puts a land from the hand: with one to spare it is ramp,
// without one it is a draw and no more.
func TestHandLandNeedsALandInHand(t *testing.T) {
	build := func(step string, active int, lands int) aiseat.Input {
		spiral := spell(cardID(20), 0, "Growth Spiral", "{G}{U}")
		spiral.TypeLine = "Instant"
		spiral.Purpose = &protocol.PurposeView{Draws: 1, Lands: 1, LandsUntapped: 1, LandsFromHand: true, Answers: &[]string{"value"}}
		hand := []protocol.CardView{spiral}
		for i := range lands {
			c := basicOf(cardID(30+i), "Forest", "{G}")
			hand = append(hand, c)
		}
		seat := newSeat(0, withHand(hand...))
		seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, 1
		v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2)},
			withBattlefield(basicOf(cardID(100), "Forest", "{G}"), basicOf(cardID(101), "Island", "{U}")), withTurn(5, active, step))
		v.Turn.PriorityHolder = 0
		return input(0, v, passMove(0), castMove(t, 0, spiral.InstanceID, "spiral"))
	}
	with, without := build("precombat_main", 0, 1), build("precombat_main", 0, 0)
	if a, b := valueOfMove(t, heuristic.New(), with, 1), valueOfMove(t, heuristic.New(), without, 1); a < b+0.5 {
		t.Errorf("with a land to spare the cast scored %.2f and without %.2f, want a land's worth between them", a, b)
	}
	if a, b := valueOfMove(t, preconRowsFlat(), with, 1), valueOfMove(t, preconRowsFlat(), without, 1); a != b {
		t.Errorf("with the switch off the hand's land is read: %.2f and %.2f", a, b)
	}
	// With no land to put, it waits for the end step before the bot's turn
	// and is cast there.
	if d := decide(t, heuristic.New(), without); chose(t, without, d) == "spiral" {
		t.Errorf("cast in the main phase for one card (%s)", d.Reason)
	}
	last := build("end", 2, 0)
	if d := decide(t, heuristic.New(), last); chose(t, last, d) != "spiral" {
		t.Errorf("end step before its turn: chose %q (%s), want Growth Spiral", chose(t, last, d), d.Reason)
	}
}
