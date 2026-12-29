package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// flash_hold_same_card_test.go is #9887's Config.FlashHoldKeepsOtherCasts
// (flash_hold_same_card.go).

// emergeHorrorTable is bot293's seed 2930501, turn 8, cut down: seat 0
// holds a 7/8 flash Kraken for {5}{R}{R} with emerge granted, seven
// Mountains open and a 1/1 Bird to sacrifice, in seat `active`'s `step`.
// The moves are the plain cast and the emerge cast off the Bird.
func emergeHorrorTable(t *testing.T, active int, step string) aiseat.Input {
	t.Helper()
	horror := creature(cardID(20), 0, "Horror", 7, 8, keywords("flash"))
	horror.TypeLine = "Creature — Kraken Horror"
	horror.ManaCost = "{5}{R}{R}"
	horror.AlternativeCosts = []protocol.AlternativeCostView{{Key: "granted-emerge", Label: "Emerge {5}{R}{R}", ManaCost: "{5}{R}{R}",
		ReducesByManaValue: true, SacrificeOptions: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{cardID(30)}}}}
	bird := creature(cardID(30), 0, "Bird", 1, 1)
	bird.ManaCost = "{G}"
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(horror), landPlayed(1)),
			newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append(manaLands(7, 0, 100), bird)...),
		withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	plain := castMove(t, 0, horror.InstanceID, "Cast Horror")
	plain.Cost = &legal.MoveCost{Mana: "{5}{R}{R}"}
	emerge := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Cast Horror (Emerge {5}{R}{R}, exiling Bird)", Source: plain.Source,
		Params: mustJSON(t, map[string]any{"instance_id": horror.InstanceID, "from_zone": "hand",
			"alternative_cost": "granted-emerge", "alt_cost_ids": []string{bird.InstanceID}}),
		Cost: &legal.MoveCost{Mana: "{4}{R}{R}"},
	}
	return input(0, v, passMove(0), plain, emerge)
}

func withoutSameCardHold() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.FlashHoldKeepsOtherCasts = false
	return heuristic.NewWithConfig(c)
}

// At its own beginning of combat the hold keeps the plain cast, and the
// emerge cast of the same card waits with it.
func TestHeldFlashCardIsNotEmergedAtBeginningOfCombat(t *testing.T) {
	in := emergeHorrorTable(t, 0, "begin_combat")
	if got := chose(t, in, decide(t, withoutSameCardHold(), in)); got != "Cast Horror (Emerge {5}{R}{R}, exiling Bird)" {
		t.Fatalf("without the switch the heuristic chose %q: the test shows nothing", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("the heuristic chose %q, want the held card to wait whole", got)
	}
}

// In the end step before its turn the hold lets go, and the plain cast,
// worth more, is the one cast.
func TestHeldFlashCardIsCastPlainInTheEndStepBeforeMyTurn(t *testing.T) {
	in := emergeHorrorTable(t, 3, "end")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Horror" {
		t.Errorf("in the end step before its turn the heuristic chose %q, want the plain cast", got)
	}
}
