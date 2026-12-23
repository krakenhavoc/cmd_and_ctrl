package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_first_sight_test.go is #7372 (#3615 data38), Config.DoomedAtFirstSight:
// seed 940003 B, turn 8, blc-squirreled-away. Calamity of Cinders was on
// the stack, and each Squirrel sacrificed to Woe Strider made a Treasure
// (Pitiless Plunderer) and a new Squirrel (Chatterfang). The new one was
// doomed too, and the bot sacrificed 118 times until the wall clock ran
// out.

// doomedTable is the window: an opponent's sweep on the stack, a free
// sacrifice outlet, and the Squirrel squirrel.
func doomedTable(squirrel string) protocol.GameView {
	seer := viscera(cardID(1), 0)
	sq := tokenOf(creature(squirrel, 0, "Squirrel", 1, 1))
	calamity := spell(cardID(9), 1, "Calamity of Cinders", "{5}{R}{R}") // read as a destroy sweep: the price is the same once the share is whole
	calamity.TypeLine = "Sorcery"
	calamity.Purpose = &protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}}
	item := protocol.StackItemView{ID: "calamity", Kind: "spell", Controller: seatID(1).String(), SourceCardID: cardID(9)}
	return newView(
		[]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(seer, sq),
		withStack(calamity), withStackItems(item),
		withTurn(8, 1, "precombat_main"),
	)
}

// The Squirrel on the battlefield when the sweep was cast goes to the
// outlet; the one its sacrifice made, under the same sweep, does not.
func TestASquirrelMadeUnderTheSweepIsNotSacrificedAgain(t *testing.T) {
	for _, on := range []bool{true, false} {
		cfg := heuristic.DefaultConfig()
		cfg.DoomedAtFirstSight = on
		p := heuristic.NewWithConfig(cfg)

		first := doomedTable(cardID(3))
		in := input(0, first, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Squirrel", cardID(3)))
		if got := chose(t, in, decide(t, p, in)); got != "Sacrifice Squirrel" {
			t.Fatalf("switch %v: the first Squirrel: chose %q, want Sacrifice Squirrel", on, got)
		}

		again := doomedTable(cardID(4))
		in = input(0, again, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Squirrel", cardID(4)))
		want := "Pass priority"
		if !on {
			want = "Sacrifice Squirrel"
		}
		if got := chose(t, in, decide(t, p, in)); got != want {
			t.Errorf("switch %v: the Squirrel made in response: chose %q, want %q", on, got, want)
		}
	}
}

// A new sweep is a new first sight: the Squirrel that was there when it
// was cast is doomed by it, and goes to the outlet.
func TestANewSweepSeesTheSquirrelAfresh(t *testing.T) {
	p := heuristic.New()
	in := input(0, doomedTable(cardID(3)), passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Squirrel", cardID(3)))
	decide(t, p, in)

	v := doomedTable(cardID(4))
	v.StackItems[0].ID = "calamity-2"
	in = input(0, v, passMove(0), sacMove(t, 0, cardID(1), "Sacrifice Squirrel", cardID(4)))
	if got := chose(t, in, decide(t, p, in)); got != "Sacrifice Squirrel" {
		t.Errorf("under a second sweep the heuristic chose %q, want Sacrifice Squirrel", got)
	}
}
