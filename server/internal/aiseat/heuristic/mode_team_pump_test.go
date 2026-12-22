package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_team_pump_test.go — #7155: Return of the Wildspeaker's +3/+3 mode
// (Config.PriceModeTeamPumps) is worth what the pump does now, not the
// mana-value proxy.

func wildspeaker(id string) protocol.CardView {
	c := spell(id, 0, "Return of the Wildspeaker", "{4}{G}")
	c.Modes = &protocol.ModeSpecView{Prompt: "Choose one", Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Draw cards equal to the greatest power among non-Human creatures you control.",
			Purpose: &protocol.PurposeView{DrawsCounted: "greatest_power_non_human", Answers: &[]string{"value"}}},
		{Label: "Non-Human creatures you control get +3/+3 until end of turn.",
			Purpose: &protocol.PurposeView{Answers: &[]string{"pump"},
				TeamPump: &protocol.PumpView{Power: 3, Toughness: 3}, TeamPumpExceptSubtype: "Human"}},
	}}
	return c
}

func wildspeakerPump(t *testing.T, id string) legal.Move {
	return willCast(t, id, "Cast Return of the Wildspeaker (+3/+3)", 1)
}

func flatModePumps() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceModeTeamPumps = false
	return heuristic.NewWithConfig(cfg)
}

// 4797f0f7 s2 seq 1597: its own precombat main with no creature, and
// 2375e93c s0 seq 1835: an opponent's main phase over one tapped
// Wurmcoil Engine. The pump reaches nothing that can attack or block
// this turn, so the card stays in hand; the proxy cast it.
func TestWildspeakerPumpWithNothingToPumpIsNotCast(t *testing.T) {
	wurm := creature(cardID(20), 0, "Wurmcoil Engine", 6, 6, tapped())
	wurm.TypeLine = "Artifact Creature — Phyrexian Wurm"
	for name, tc := range map[string]struct {
		board  []protocol.CardView
		active int
	}{
		"no creatures, own main":           {finisherForests(6, 40), 0},
		"tapped Wurmcoil, opponent's main": {append(finisherForests(6, 40), wurm), 1},
	} {
		t.Run(name, func(t *testing.T) {
			v := newView([]protocol.PlayerView{newSeat(0, withHand(wildspeaker(cardID(1)))), newSeat(1)},
				withBattlefield(tc.board...), withTurn(9, tc.active, "precombat_main"))
			moves := []legal.Move{passMove(0), wildspeakerPump(t, cardID(1))}
			if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
				t.Errorf("cast the pump with nothing to pump: %s", why)
			}
			if i, _ := decideOn(t, flatModePumps(), v, moves...); i != 1 {
				t.Errorf("PriceModeTeamPumps off passed; the back-out should keep the proxy, which cast it")
			}
		})
	}
}

// After blocks on its own turn: a 2/2 attacker blocked by a 4/4 now kills
// it and lives. The same block with a Human attacker gains nothing: the
// pump leaves Humans out.
func TestWildspeakerPumpIsWorthTheBlocksItTurns(t *testing.T) {
	price := func(human bool) float64 {
		bear := creature(cardID(20), 0, "Bear", 2, 2, tapped(), attacking(1))
		if human {
			bear.TypeLine = "Creature — Human Soldier"
		}
		wall := creature(cardID(30), 1, "Ogre", 4, 4, blocking(bear.InstanceID))
		v := newView([]protocol.PlayerView{newSeat(0, withHand(wildspeaker(cardID(1)))), newSeat(1, withLife(30))},
			withBattlefield(append(finisherForests(6, 40), bear, wall)...), withTurn(9, 0, "declare_blockers"))
		moves := []legal.Move{passMove(0), wildspeakerPump(t, cardID(1))}
		return rankValue(t, heuristic.New(), input(0, v, moves...), moves[1].Label)
	}
	beast, human := price(false), price(true)
	if beast <= 0 {
		t.Errorf("the pump that wins a block is priced %.2f, want above passing", beast)
	}
	if human >= beast || human > 0 {
		t.Errorf("a Human attacker: %.2f, a non-Human: %.2f; the pump does not reach the Human", human, beast)
	}
}

// The draw mode keeps its price whatever the switch says.
func TestWildspeakerDrawModeIsNotAPump(t *testing.T) {
	beast := creature(cardID(20), 0, "Beast", 4, 4)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(wildspeaker(cardID(1)))), newSeat(1)},
		withBattlefield(append(finisherForests(6, 40), beast)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), willCast(t, cardID(1), "Cast Return of the Wildspeaker (draw)", 0)}
	in := input(0, v, moves...)
	if on, off := rankValue(t, heuristic.New(), in, moves[1].Label), rankValue(t, flatModePumps(), in, moves[1].Label); on != off {
		t.Errorf("the draw mode is priced %.2f with the switch, %.2f without; want the same", on, off)
	}
}

func TestModeTeamPumpSwitchIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceModeTeamPumps {
		t.Error("DefaultConfig does not price a mode's team pump")
	}
	if heuristic.BaselineConfig().PriceModeTeamPumps {
		t.Error("BaselineConfig prices a mode's team pump; want it off")
	}
}
