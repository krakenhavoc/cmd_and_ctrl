package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_exile_indestructible_test.go is
// Config.StackExileIgnoresIndestructible (data70, stack_doom.go): a
// removal spell on the stack that declares it exiles takes an
// indestructible permanent too.

// #7893's OwnSpellTakesPick reads the bot's own spell at the god by itself, so
// both go off.
func stackExileDestroys() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.StackExileIgnoresIndestructible, c.OwnSpellTakesPick = false, false })
}

// seed 7007205's round 7 (data70) cut down: the bot's own Anguished
// Unmaking, which declares it exiles, is on the stack at an opponent's
// indestructible Thassa, God of the Sea, and the bot is offered Path to
// Exile at Thassa or at the opponent's Mist Dancer; the Path at Mist
// Dancer is now the better pick. In the game it spent
// Endbringer's "can't attack or block" on Thassa (+11.53) and Mist Dancer
// then blocked.
func TestStackExileTakesTheIndestructibleGod(t *testing.T) {
	god := creature(cardID(1), 1, "Thassa, God of the Sea", 5, 5, func(c *protocol.CardView) { c.Abilities = []string{"indestructible"} })
	dancer := creature(cardID(2), 1, "Mist Dancer", 3, 3)
	mine := cardID(20)
	path := spell(mine, 0, "Path to Exile", "{W}")
	path.Purpose = &protocol.PurposeView{Answers: &[]string{"remove"}, RemovesByExile: true}
	c, it := unmaking(0, cardID(30), god.InstanceID)
	c.Purpose.RemovesByExile = true
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(path)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{god, dancer}, manaLands(1, 0, 100)...)...),
		withStack(c), withStackItems(it), withTurn(7, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, mine, "Path the God", cardTarget(god.InstanceID)),
		castMove(t, 0, mine, "Path the Dancer", cardTarget(dancer.InstanceID)))
	offGod, offDancer := rankValue(t, stackExileDestroys(), in, "Path the God"), rankValue(t, stackExileDestroys(), in, "Path the Dancer")
	if offGod <= offDancer {
		t.Fatalf("with StackExileIgnoresIndestructible off the Path at the God is %.3f, at the Dancer %.3f: the test shows nothing", offGod, offDancer)
	}
	onGod, onDancer := rankValue(t, heuristic.New(), in, "Path the God"), rankValue(t, heuristic.New(), in, "Path the Dancer")
	if onGod >= onDancer {
		t.Errorf("the Path at the God is %.3f, at the Dancer %.3f: the bot's own Anguished Unmaking already exiles Thassa", onGod, onDancer)
	}
	if heuristic.BaselineConfig().StackExileIgnoresIndestructible {
		t.Error("BaselineConfig must read the stack as before")
	}
}
