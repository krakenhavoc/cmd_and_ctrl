package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lasting_shrinks_test.go is #8557's Config.PriceLastingShrinks.

const (
	shrinkBig   = "Scar Engine: a -1/-1 counter targeting Colossus"
	shrinkSmall = "Scar Engine: a -1/-1 counter targeting Pest"
	shrinkOwn   = "Scar Engine: a -1/-1 counter targeting Own Bear"
)

// scarTable is a bot with a permanent whose row puts a -1/-1 counter on
// a target creature and, with declared, says so (a lasting harm of -1/-1),
// an opponent's 6/5 and 1/1, and a 2/2 of its own.
func scarTable(t *testing.T, declared bool) aiseat.Input {
	t.Helper()
	engine := protocol.CardView{InstanceID: cardID(10), Name: "Scar Engine", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Artifact", ManaCost: "{3}", KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{1}, {T}: Put a -1/-1 counter on target creature.", ManaCost: "{1}", TapCost: true, TargetMode: "creature",
			Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}},
		}}}
	if declared {
		engine.ActivatedAbilities[0].Purpose.Targets = &[]protocol.TargetPurposeView{{Slot: 0, Lasting: "harm", Pump: &protocol.PumpView{Power: -1, Toughness: -1}}}
	}
	big := creature(cardID(20), 1, "Colossus", 6, 5)
	small := creature(cardID(21), 1, "Pest", 1, 1)
	own := creature(cardID(22), 0, "Own Bear", 2, 2)
	cost := &legal.MoveCost{Mana: "{1}"}
	moves := []legal.Move{
		passMove(0),
		activateMove(t, 0, engine.InstanceID, shrinkOwn, cost, cardTarget(own.InstanceID)),
		activateMove(t, 0, engine.InstanceID, shrinkSmall, cost, cardTarget(small.InstanceID)),
		activateMove(t, 0, engine.InstanceID, shrinkBig, cost, cardTarget(big.InstanceID)),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(append([]protocol.CardView{engine, big, small, own}, manaLands(2, 0, 100)...)...),
		withTurn(4, 0, "precombat_main"))
	return input(0, v, moves...)
}

// TestLastingShrinkKillsOnlyWhatItKills: declared, the counter goes on the
// 1/1 it kills rather than the 6/5 it only shrinks; with the switch off,
// or undeclared, every opposing pick is removal and the 6/5 is the best.
func TestLastingShrinkKillsOnlyWhatItKills(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.PriceLastingShrinks = false
	off := heuristic.NewWithConfig(cfg)
	for _, tc := range []struct {
		name     string
		declared bool
		want     string
		wantOff  string
	}{
		{"declared: the counter kills the 1/1", true, shrinkSmall, shrinkBig},
		{"undeclared: removal of the biggest", false, shrinkBig, shrinkBig},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := scarTable(t, tc.declared)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			if got := chose(t, in, decide(t, off, in)); got != tc.wantOff {
				t.Errorf("with the switch off chose %q, want %q", got, tc.wantOff)
			}
		})
	}
}

func TestIssue8557SwitchIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().PriceLastingShrinks || !heuristic.DefaultConfig().PriceLastingShrinks {
		t.Error("PriceLastingShrinks must be on in DefaultConfig and off in BaselineConfig")
	}
}
