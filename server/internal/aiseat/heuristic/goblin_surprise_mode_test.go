package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goblin_surprise_mode_test.go — #7188: Goblin Surprise's +2/+0 mode
// declares its team pump, so Config.PriceModeTeamPumps prices it by what
// it does now and the tokens mode is the cast on a board it pumps nothing.

func goblinSurprise(id string) protocol.CardView {
	c := spell(id, 0, "Goblin Surprise", "{2}{R}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"pump", "makes_blocker"}}
	c.Modes = &protocol.ModeSpecView{Prompt: "Choose one", Min: 1, Max: 1, Options: []protocol.ModeOptionView{
		{Label: "Creatures you control get +2/+0 until end of turn.",
			Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}, TeamPump: &protocol.PumpView{Power: 2}}},
		{Label: "Create two 1/1 red Goblin creature tokens.",
			Purpose: &protocol.PurposeView{Tokens: 2, CreatureTokens: 2}},
	}}
	return c
}

// gr-og 200102 (first seating) T7 and T8, gr-gr 200112 T4: the bot's
// own precombat main with no creature of its own, and the pump was cast.
func TestGoblinSurpriseMakesGoblinsOnAnEmptyBoard(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0, withLife(20), withHand(goblinSurprise(cardID(1)))), newSeat(1, withLife(20))},
		withBattlefield(append(manaLands(3, 0, 100), creature(cardID(30), 1, "Beast-Kin Ranger", 3, 3))...),
		withTurn(7, 0, "precombat_main"))
	moves := []legal.Move{
		passMove(0),
		willCast(t, cardID(1), "Cast Goblin Surprise (+2/+0)", 0),
		willCast(t, cardID(1), "Cast Goblin Surprise (two Goblins)", 1),
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 1 {
		t.Errorf("cast the pump with no creature: %s", why)
	}
	if i, _ := decideOn(t, flatModePumps(), v, moves...); i != 1 {
		t.Errorf("PriceModeTeamPumps off did not cast the pump; the test no longer shows the proxy")
	}
}
