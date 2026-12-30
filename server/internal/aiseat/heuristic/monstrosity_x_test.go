package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7010: Hydra Broodmaster's "{X}{X}{G}: Monstrosity X." declares no
// counters, because X is announced. It is priced by the X the move
// announces, as a declared Monstrosity N is, and below passing once the
// creature is monstrous.

func broodmaster(id string, monstrous bool) protocol.CardView {
	c := creature(id, 0, "Hydra Broodmaster", 7, 7)
	c.ManaCost = "{4}{G}{G}"
	c.Monstrous = monstrous
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0,
		Label: "{X}{X}{G}: Monstrosity X.", ManaCost: "{X}{X}{G}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}},
	}}
	return c
}

func monstrosityXMove(t *testing.T, src string, x int) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Hydra Broodmaster: {X}{X}{G}: Monstrosity X.", Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{"source_card_id": src, "ability_index": 0, "x_value": x}),
	}
}

func TestMonstrosityXPricedByItsX(t *testing.T) {
	flat := heuristic.DefaultConfig()
	flat.PriceMonstrosityX = false
	for _, monstrous := range []bool{false, true} {
		board := append(forests(7, 40), broodmaster(cardID(1), monstrous))
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40))},
			withBattlefield(board...), withTurn(9, 0, "precombat_main"))
		moves := []legal.Move{passMove(0), monstrosityXMove(t, cardID(1), 3)}
		got, pass := valueOf(t, heuristic.New(), v, 1, moves...), valueOf(t, heuristic.New(), v, 0, moves...)
		old := valueOf(t, heuristic.NewWithConfig(flat), v, 1, moves...)
		if !monstrous && got <= heuristic.DefaultConfig().InstantThreshold {
			t.Errorf("Monstrosity X at X=3 scored %.2f: want three counters' worth", got)
		}
		if !monstrous && got <= old {
			t.Errorf("Monstrosity X at X=3 scored %.2f, the flat price %.2f: want more", got, old)
		}
		if monstrous && got >= pass {
			t.Errorf("Monstrosity X on a monstrous creature scored %.2f, passing %.2f: want below passing", got, pass)
		}
	}
}

// Monstrosity puts its counters once, so it is not a mana sink taken
// after every cast (Config.OneShotCountersNotSinks): at seven Forests its
// X=3 beats a cheap 2/2, where as a sink it went last and the cast spent
// the mana.
func TestMonstrosityXIsNotASink(t *testing.T) {
	bear := greenCreature(cardID(2), "Grizzly Bears", "{1}{G}", 2, 2)
	board := append(forests(7, 40), broodmaster(cardID(1), false))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bear)), newSeat(1, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	monster := monstrosityXMove(t, cardID(1), 3)
	in := input(0, v, passMove(0), castMove(t, 0, cardID(2), "Cast Grizzly Bears"), monster)
	sink := heuristic.DefaultConfig()
	sink.OneShotCountersNotSinks = false
	// #10204 (sink_over_line.go, under KillSinkFirst) takes the same sink first: off too.
	sink.KillSinkFirst = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(sink), in)); got == monster.Label {
		t.Fatalf("with monstrosity a sink the heuristic still chose it: the test shows nothing")
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != monster.Label {
		t.Errorf("the heuristic chose %q, want Monstrosity X at X=3 over a 2/2", got)
	}
}
