package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goblin_surprise_pump_test.go — #7188: Goblin Surprise's +2/+0 mode
// declares its team pump, so with Config.PriceModeTeamPumps it is worth
// the attack or blocks it changes, and nothing on a board where no
// creature of the bot's can attack or block. Duel1's Goblin Rush games
// cast the pump mode in 66 of 66 casts, all in the bot's own precombat
// main with no attack declared, 9 of them with no creature at all.

func goblinSurprise(id string) protocol.CardView {
	c := spell(id, 0, "Goblin Surprise", "{2}{R}")
	c.Modes = &protocol.ModeSpecView{Prompt: "Choose one", Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Creatures you control get +2/+0 until end of turn.",
			Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}, TeamPump: &protocol.PumpView{Power: 2}}},
		{Label: "Create two 1/1 red Goblin creature tokens.",
			Purpose: &protocol.PurposeView{Tokens: 2, CreatureTokens: 2}},
	}}
	return c
}

func surpriseMoves(t *testing.T, id string) []legal.Move {
	return []legal.Move{
		passMove(0),
		willCast(t, id, "Cast Goblin Surprise (+2/+0)", 0),
		willCast(t, id, "Cast Goblin Surprise (tokens)", 1),
	}
}

// gr-og 200102 (01) turns 7 and 8, gr-gr 200112 turn 4: the bot's own
// precombat main with no creature on its side. The pump reaches nothing,
// so it is priced at or below passing and below the tokens; with the
// switch off it keeps the mana-value proxy and outbids the tokens.
func TestGoblinSurprisePumpWithNoCreatureIsNotCast(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0, withHand(goblinSurprise(cardID(1))), withLife(12)), newSeat(1, withLife(15))},
		withBattlefield(mountains(4, 40)...), withTurn(7, 0, "precombat_main"))
	moves := surpriseMoves(t, cardID(1))
	in := input(0, v, moves...)
	pump, tokens := rankValue(t, heuristic.New(), in, moves[1].Label), rankValue(t, heuristic.New(), in, moves[2].Label)
	if pump > 0 || pump >= tokens {
		t.Errorf("the +2/+0 on an empty board is priced %.2f (tokens %.2f), want at most passing and below the tokens", pump, tokens)
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("cast the pump with no creature: %s", why)
	}
	if i, _ := decideOn(t, flatModePumps(), v, moves...); i != 1 {
		t.Errorf("PriceModeTeamPumps off did not cast the pump; the back-out should keep the proxy, which cast it")
	}
}

// After blocks on its own turn: a 2/2 Goblin blocked by a 3/3 trades
// down; +2/+0 makes it kill the blocker. The pump is worth more than
// passing.
func TestGoblinSurprisePumpIsWorthTheBlockItTurns(t *testing.T) {
	gob := creature(cardID(20), 0, "Goblin", 2, 2, tapped(), attacking(1))
	gob.TypeLine = "Creature — Goblin"
	wall := creature(cardID(30), 1, "Bear", 2, 3, blocking(gob.InstanceID))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(goblinSurprise(cardID(1)))), newSeat(1, withLife(15))},
		withBattlefield(append(mountains(4, 40), gob, wall)...), withTurn(7, 0, "declare_blockers"))
	moves := surpriseMoves(t, cardID(1))
	if pump := rankValue(t, heuristic.New(), input(0, v, moves...), moves[1].Label); pump <= 0 {
		t.Errorf("the +2/+0 that wins a block is priced %.2f, want above passing", pump)
	}
}

// Config.ModePumpsBeforeCombat: in its own precombat main with three
// Goblins that can attack a seat with no blockers, the +2/+0 is worth the
// six damage it adds, and it is cast over the tokens. Held for the blocks
// (the switch off) it is worth nothing there, and the attack decision
// never sees it in hand.
func TestGoblinSurprisePumpBeforeCombatIsWorthTheAttack(t *testing.T) {
	var board []protocol.CardView
	for i := range 3 {
		board = append(board, creature(cardID(20+i), 0, "Goblin", 2, 2))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(goblinSurprise(cardID(1)))), newSeat(1, withLife(15))},
		withBattlefield(append(mountains(4, 40), board...)...), withTurn(7, 0, "precombat_main"))
	moves := surpriseMoves(t, cardID(1))
	in := input(0, v, moves...)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 {
		t.Errorf("chose %d (%s); want the +2/+0 before an open attack", i, why)
	}
	cfg := heuristic.DefaultConfig()
	cfg.ModePumpsBeforeCombat = false
	if held := rankValue(t, heuristic.NewWithConfig(cfg), in, moves[1].Label); held > 0 {
		t.Errorf("held for the blocks, the +2/+0 is priced %.2f before combat, want nothing", held)
	}
}

func TestModePumpsBeforeCombatIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().ModePumpsBeforeCombat {
		t.Error("DefaultConfig holds a mode's team pump for the blocks")
	}
	if heuristic.BaselineConfig().ModePumpsBeforeCombat {
		t.Error("BaselineConfig prices a mode's team pump before combat; want it off")
	}
}
