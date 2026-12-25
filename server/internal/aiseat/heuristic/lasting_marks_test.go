package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lasting_marks_test.go is #7635's Config.PriceLastingMarks.

const (
	markBig   = "Bounty Board: a bounty counter targeting Colossus"
	markSmall = "Bounty Board: a bounty counter targeting Squire"
	markOwn   = "Bounty Board: a bounty counter targeting Own Bear"
	castBear  = "Cast Bear Cub"
)

// markTable is a bot with a permanent whose row puts a counter on a target
// creature and declares lasting (empty: declares nothing), an opponent's
// 5/5 and 1/2, a 2/2 of its own, and with `cast` a 2/2 that needs both
// of its lands, one of which the row taps.
func markTable(t *testing.T, lasting string, cast bool) aiseat.Input {
	t.Helper()
	board := protocol.CardView{InstanceID: cardID(10), Name: "Bounty Board", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{3}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{1}, {T}: Put a bounty counter on target creature.", ManaCost: "{1}", TapCost: true, SorcerySpeed: true, TargetMode: "creature",
		}}}
	if lasting != "" {
		board.ActivatedAbilities[0].Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Lasting: lasting}}}
	}
	big := creature(cardID(20), 1, "Colossus", 5, 5)
	small := creature(cardID(21), 1, "Squire", 1, 2)
	own := creature(cardID(22), 0, "Own Bear", 2, 2)
	cub := creature(cardID(1), 0, "Bear Cub", 2, 2)
	cub.ManaCost = "{1}{G}"
	cost := &legal.MoveCost{Mana: "{1}"}
	moves := []legal.Move{
		passMove(0),
		activateMove(t, 0, board.InstanceID, markOwn, cost, cardTarget(own.InstanceID)),
		activateMove(t, 0, board.InstanceID, markSmall, cost, cardTarget(small.InstanceID)),
		activateMove(t, 0, board.InstanceID, markBig, cost, cardTarget(big.InstanceID)),
	}
	if cast {
		m := castMove(t, 0, cub.InstanceID, castBear)
		m.Cost = &legal.MoveCost{Mana: "{1}{G}"}
		moves = append(moves, m)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(cub)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{board, big, small, own}, manaLands(2, 0, 100)...)...),
		withTurn(4, 0, "precombat_main"))
	return input(0, v, moves...)
}

func TestLastingMarkIsNotRemoval(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.PriceLastingMarks = false
	off := heuristic.NewWithConfig(cfg)
	for _, tc := range []struct {
		name    string
		lasting string
		cast    bool
		want    string
		wantOff string
	}{
		{"a creature to cast beats a lasting harm", "harm", true, castBear, markBig},
		{"with nothing to cast it marks the best creature", "harm", false, markBig, markBig},
		{"a lasting benefit is not given to an opponent", "benefit", false, markOwn, markBig},
		{"a row that declares nothing keeps its price", "", true, markBig, markBig},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := markTable(t, tc.lasting, tc.cast)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			if got := chose(t, in, decide(t, off, in)); got != tc.wantOff {
				t.Errorf("with the switch off chose %q, want %q", got, tc.wantOff)
			}
		})
	}
}

func TestIssue7635SwitchesAreOffInTheBaseline(t *testing.T) {
	base, cur := heuristic.BaselineConfig(), heuristic.DefaultConfig()
	if base.PriceTurnedUpCounters || !cur.PriceTurnedUpCounters {
		t.Error("PriceTurnedUpCounters must be on in DefaultConfig and off in BaselineConfig")
	}
	if base.PriceLastingMarks || !cur.PriceLastingMarks {
		t.Error("PriceLastingMarks must be on in DefaultConfig and off in BaselineConfig")
	}
}
