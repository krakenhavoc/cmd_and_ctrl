package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// owner_leaves_test.go is #7022's Config.ReanimateLeavesWithOwner. 52012
// B turn 27: the bot reanimated baseline2's Consecrated Sphinx, then
// swung all-in and killed baseline2 at 5; the Sphinx left the game with
// its owner (CR 800.4a). Here Reanimate stays in hand while the bot's
// board kills the Sphinx's owner this turn, and is cast when it does not.
func TestReanimateNotCastOnTheCardOfTheSeatItKills(t *testing.T) {
	re := spell(cardID(1), 0, "Reanimate", "{B}")
	re.TypeLine = "Sorcery"
	re.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Reanimates: true}}}
	sphinx := creature(cardID(3), 1, "Consecrated Sphinx", 4, 6, keywords("flying"))
	sphinx.ManaCost = "{4}{U}{U}"
	sphinx.Owner = seatID(1).String()
	konrad := creature(cardID(10), 0, "Syr Konrad", 5, 4)
	build := func(life int, cfg heuristic.Config) string {
		v := newView([]protocol.PlayerView{
			newSeat(0, withHand(re), withLife(26)),
			newSeat(1, withLife(life), withGraveyardCards(sphinx)),
		}, withBattlefield(append([]protocol.CardView{konrad}, manaLands(3, 0, 100)...)...),
			withTurn(27, 0, "precombat_main"))
		m := castMove(t, 0, re.InstanceID, "Cast Reanimate targeting Consecrated Sphinx")
		m.Params = mustJSON(t, map[string]any{"instance_id": re.InstanceID, "from_zone": "hand",
			"targets": []map[string]string{cardTarget(sphinx.InstanceID)}})
		var in aiseat.Input = input(0, v, []legal.Move{passMove(0), m}...)
		return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
	}
	if got := build(40, heuristic.DefaultConfig()); got == "Pass priority" {
		t.Fatalf("with the Sphinx's owner at 40 the heuristic passed; the test shows nothing")
	}
	if got := build(5, heuristic.DefaultConfig()); got != "Pass priority" {
		t.Errorf("with the Sphinx's owner at 5 against an open 5-power swing the heuristic chose %q, want Reanimate kept", got)
	}
	off := heuristic.DefaultConfig()
	off.ReanimateLeavesWithOwner = false
	if got := build(5, off); got == "Pass priority" {
		t.Errorf("with ReanimateLeavesWithOwner off the heuristic passed; the test no longer shows the difference")
	}
}
