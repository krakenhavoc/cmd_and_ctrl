package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_cast_target_test.go — #7024. A spell cast from the graveyard
// picks its target by its declared purpose, as from hand. 55701 A turn
// 21: a flashback Deep Analysis ("Target player draws two cards") went at
// baseline0, because a graveyard card carried no purpose on the wire.
// With the purpose there (every face-up graveyard card's, #6699) it
// targets the bot.
func TestFlashbackDeepAnalysisTargetsTheBot(t *testing.T) {
	build := func(declared bool) (string, string) {
		da := spell(cardID(1), 0, "Deep Analysis", "{3}{U}")
		da.TypeLine = "Sorcery"
		if declared {
			da.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Draws: 2}}}
		}
		v := newView(
			[]protocol.PlayerView{newSeat(0, withLife(37)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
			withBattlefield(manaLands(4, 0, 100)...),
			withTurn(21, 0, "precombat_main"),
		)
		v.Seats[0].Graveyard.Cards = []protocol.CardView{da}
		v.Seats[0].Graveyard.Count = 1
		mine := castMove(t, 0, da.InstanceID, "Flashback at me", playerTarget(0))
		theirs := castMove(t, 0, da.InstanceID, "Flashback at them", playerTarget(1))
		mine.Params = mustJSON(t, map[string]any{"instance_id": da.InstanceID, "from_zone": "graveyard", "alternative_cost": "flashback",
			"targets": []map[string]string{playerTarget(0)}})
		theirs.Params = mustJSON(t, map[string]any{"instance_id": da.InstanceID, "from_zone": "graveyard", "alternative_cost": "flashback",
			"targets": []map[string]string{playerTarget(1)}})
		in := input(0, v, passMove(0), theirs, mine)
		d := decide(t, heuristic.New(), in)
		return chose(t, in, d), d.Reason
	}
	if got, why := build(true); got != "Flashback at me" {
		t.Errorf("with its purpose on the wire the heuristic chose %q (%s), want the flashback at itself", got, why)
	}
	if got, _ := build(false); got == "Flashback at me" {
		t.Errorf("without a purpose the heuristic already targets itself; the test no longer shows the wire gap")
	}
}
