package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7811: Everflowing Chalice's mana is its charge counters, one per kick.
// bot59's games (seed 5959100, game 23ab6efd, turn 3) cast it unkicked
// with three lands up, an artifact that makes nothing, because every kick
// count read as the same one-mana rock and the cheapest cast won the tie.
func TestChaliceIsCastKicked(t *testing.T) {
	chalice := protocol.CardView{
		InstanceID: cardID(2), Name: "Everflowing Chalice",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{0}", KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Label: "{T}: Add {C} for each charge counter on this artifact"}},
		Purpose:       &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "charge", AmountPerKick: 1}}},
	}
	big := creature(cardID(3), 0, "Dragon", 6, 6)
	big.ManaCost = "{4}{R}{R}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(chalice, big)), newSeat(1)},
		withTurn(3, 0, "precombat_main"),
		withBattlefield(land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0)))
	plain := castMove(t, 0, cardID(2), "Cast Everflowing Chalice")
	plain.Cost = &legal.MoveCost{}
	kicked := castMove(t, 0, cardID(2), "Cast Everflowing Chalice (Multikicker {2})")
	kicked.Params = mustJSON(t, map[string]any{"instance_id": cardID(2), "from_zone": "hand", "optional_costs": []int{0}})
	kicked.Cost = &legal.MoveCost{Mana: "{2}"}
	in := input(0, v, passMove(0), plain, kicked)

	if got := chose(t, in, decide(t, heuristic.New(), in)); got != kicked.Label {
		t.Errorf("chose %q, want the kicked Chalice", got)
	}
	off := heuristic.DefaultConfig()
	off.RockCountsCastCounters = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != plain.Label {
		t.Errorf("switch off: chose %q, want the unkicked Chalice it chose before #7811", got)
	}

	// With only the unkicked cast on offer, the Chalice is not cast as a
	// mana source: it would make nothing.
	in = input(0, v, passMove(0), plain)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == plain.Label {
		t.Errorf("chose the unkicked Chalice, a rock with no counters")
	}
}

// #7811: kicked casts are not turn-plan members (they pay an optional
// cost), so the plan only ever saw the unkicked Chalice, a free cast it
// read as one more mana: "plan: Everflowing Chalice → Izzet Signet →
// Arcane Signet" (seed 7811200, game d3c331b8, turn 2). It makes none.
func TestUnkickedChaliceFundsNoPlan(t *testing.T) {
	chalice := protocol.CardView{
		InstanceID: cardID(2), Name: "Everflowing Chalice",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{0}", KnownByYou: true,
		ManaAbilities: []protocol.ManaAbilityView{{Index: 0, TapCost: true, Label: "{T}: Add {C} for each charge counter on this artifact"}},
		Purpose:       &protocol.PurposeView{EntryCounters: &[]protocol.EntryCounterView{{Kind: "charge", AmountPerKick: 1}}},
	}
	bear := creature(cardID(3), 0, "Bear", 2, 2)
	elf := creature(cardID(4), 0, "Elf", 1, 1)
	elf.ManaCost = "{R}"
	big := creature(cardID(5), 0, "Dragon", 6, 6)
	big.ManaCost = "{4}{R}{R}"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(chalice, bear, elf, big)), newSeat(1)},
		withTurn(3, 0, "precombat_main"),
		withBattlefield(land(cardID(10), 0), land(cardID(11), 0)))
	plain := castMove(t, 0, cardID(2), "Cast Everflowing Chalice")
	plain.Cost = &legal.MoveCost{}
	bearCast := castMove(t, 0, cardID(3), "Cast Bear")
	bearCast.Cost = &legal.MoveCost{Mana: "{1}{R}"}
	elfCast := castMove(t, 0, cardID(4), "Cast Elf")
	elfCast.Cost = &legal.MoveCost{Mana: "{R}"}
	in := input(0, v, passMove(0), plain, bearCast, elfCast)

	if got := chose(t, in, decide(t, heuristic.New(), in)); got == plain.Label {
		t.Errorf("chose the unkicked Chalice to fund a plan it makes no mana for")
	}
	off := heuristic.DefaultConfig()
	off.RockCountsCastCounters = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != plain.Label {
		t.Errorf("switch off: chose %q, want the plan that led with the Chalice before #7811", got)
	}
}
