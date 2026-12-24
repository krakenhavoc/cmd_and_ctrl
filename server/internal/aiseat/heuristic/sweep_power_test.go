package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_power_test.go: Elspeth, Sun's Champion's −3 ("Destroy all
// creatures with power 4 or greater") declares the class it removes,
// creatures_power_4_or_greater. Declared as every creature, partial, it
// was priced at half of every opposing creature, so on wide table D
// (seed 9021, turn 6) the bot spent three loyalty destroying nothing and
// lost Elspeth the next turn.

const (
	elspethPlus  = "Elspeth, Sun's Champion: +1: Create three 1/1 white Soldier creature tokens."
	elspethMinus = "Elspeth, Sun's Champion: −3: Destroy all creatures with power 4 or greater."
)

// elspethTable is seat 0 in its main phase with Elspeth on 4 loyalty,
// offered the +1 and the −3, and `others` on the battlefield.
func elspethTable(t *testing.T, sweep protocol.SweepView, others ...protocol.CardView) aiseat.Input {
	t.Helper()
	e := protocol.CardView{
		InstanceID: cardID(1), Name: "Elspeth, Sun's Champion",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Elspeth", ManaCost: "{4}{W}{W}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 4}, StartingLoyalty: 4,
		ActivatedAbilities: []protocol.ActivatedAbilityView{
			{Index: 0, Ref: "own:0", Label: "+1: Create three 1/1 white Soldier creature tokens.", SorcerySpeed: true, LoyaltyCost: loyaltyp(1)},
			{Index: 1, Ref: "own:1", Label: "−3: Destroy all creatures with power 4 or greater.", SorcerySpeed: true, LoyaltyCost: loyaltyp(-3),
				Purpose: &protocol.PurposeView{Sweep: &sweep}},
		},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{e}, others...)...), withTurn(21, 0, "precombat_main"),
	)
	v.Turn.PriorityHolder = 0
	row := func(i, loyalty int, label string) legal.Move {
		return legal.Move{
			Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
			Label: label, Source: uuid.MustParse(e.InstanceID),
			Params: mustJSON(t, map[string]any{"source_card_id": e.InstanceID, "ability_index": i}),
			Cost:   &legal.MoveCost{Loyalty: loyalty},
		}
	}
	return input(0, v, passMove(0), row(0, 1, elspethPlus), row(1, -3, elspethMinus))
}

var (
	powerSweep   = protocol.SweepView{Matches: "creatures_power_4_or_greater", How: "destroy"}
	partialSweep = protocol.SweepView{Matches: "creatures", How: "destroy", Partial: true}
)

// The board of seed 9021: Meren 3/4, Bloodletter of Aclazotz 2/4, two
// 1/1s. Nothing has power 4, so the −3 destroys nothing.
func smallCreatures() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(2), 2, "Meren of Clan Nel Toth", 3, 4),
		creature(cardID(3), 1, "Bloodletter of Aclazotz", 2, 4),
		creature(cardID(4), 1, "Vampire", 1, 1),
		creature(cardID(5), 3, "Esper Sentinel", 1, 1),
	}
}

func TestPowerSweepWithNothingToHitIsNotUsed(t *testing.T) {
	in := elspethTable(t, partialSweep, smallCreatures()...)
	// #7720's charge for the walker left in reach is off here: the
	// difference shown is the sweep's declaration.
	cfg := heuristic.DefaultConfig()
	cfg.PriceExposedLoyalty = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in)); got != elspethMinus {
		t.Fatalf("declared as every creature, partial, the heuristic chose %q: the test shows nothing", got)
	}
	in = elspethTable(t, powerSweep, smallCreatures()...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == elspethMinus {
		t.Errorf("no creature has power 4, and the heuristic still chose the −3")
	}
}

// With an opposing 7/7 and nothing of the bot's own in range, the −3
// is still taken.
func TestPowerSweepHitsTheBigCreature(t *testing.T) {
	big := creature(cardID(6), 1, "Wurmcoil Engine", 6, 6)
	big.ManaCost = "{6}"
	dragon := creature(cardID(7), 2, "Dragonlord Ojutai", 5, 4)
	dragon.ManaCost = "{3}{W}{W}{U}"
	in := elspethTable(t, powerSweep, append(smallCreatures(), big, dragon)...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != elspethMinus {
		t.Errorf("an opposing 6/6 and 5/4 in range, the heuristic chose %q, want the −3", got)
	}
}

func loyaltyp(i int) *int { return &i }
