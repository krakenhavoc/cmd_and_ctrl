package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// walker_ping_test.go covers Config.DamageKillsWalker (#7296): a damage
// row that kills an opponent's planeswalker is priced at what removing
// the walker is worth. #3615's judged29 (judged-533c30aa-971-s0) saw a
// summoning-sick Walking Ballista with one counter pass with the
// opposing commander Lord Windgrace on 1 loyalty; Windgrace then went
// to 3 and the later ping only took it to 2.

// windgraceWindow is the judged window cut down: jund-landfall's (seat
// 1's) precombat main with a spell on the stack, the bot holding
// priority with its sick 1-counter Ballista; Windgrace, seat 1's
// commander, on loyalty.
func windgraceWindow(t *testing.T, loyalty int) aiseat.Input {
	t.Helper()
	b := ballista(cardID(1), 1, sick())
	windgrace := walkerCard(cardID(2), 1, "Lord Windgrace", loyalty)
	windgrace.TypeLine, windgrace.ManaCost, windgrace.IsCommander = "Legendary Planeswalker — Windgrace", "{2}{B}{R}{G}", true
	growth := spell(cardID(9), 1, "Explosive Vegetation", "{3}{G}")
	growth.TypeLine = "Sorcery"
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(swamps(3, 40), b, windgrace)...),
		withTurn(20, 1, "precombat_main"), withStack(growth))
	v.Turn.PriorityHolder = 0
	atWalker := activateMove(t, 0, cardID(1), "Walking Ballista: ping Lord Windgrace", counterCost(cardID(1), "+1/+1", 1))
	atWalker.Params = mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 1,
		"targets": []map[string]string{{"kind": "card", "id": cardID(2)}}})
	face := pingMove(t, cardID(1), 1, 1, "Walking Ballista: ping Seat1")
	face.Cost = counterCost(cardID(1), "+1/+1", 1)
	return input(0, v, passMove(0), atWalker, face)
}

func TestDamageKillsWalkerSwitch(t *testing.T) {
	if heuristic.BaselineConfig().DamageKillsWalker || !heuristic.DefaultConfig().DamageKillsWalker {
		t.Error("want DamageKillsWalker on in DefaultConfig and off in BaselineConfig")
	}
}

// The window: the ping kills Windgrace, so the bot takes it.
func TestABallistaPingKillsAOneLoyaltyCommanderWalker(t *testing.T) {
	in := windgraceWindow(t, 1)
	d := decide(t, heuristic.New(), in)
	t.Logf("ranks %v, chose %q (%s)", rankAll(heuristic.DefaultConfig(), in), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("chose %q (%s), want the ping at Lord Windgrace", in.Moves[d.Index].Label, d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.DamageKillsWalker = false
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index == 1 {
		t.Errorf("with DamageKillsWalker off it pinged Windgrace too; the test no longer shows the difference")
	}
}
