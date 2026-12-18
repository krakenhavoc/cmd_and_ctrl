package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_clock_test.go covers Config.PriceLibraryClock (#6790): the
// bot's own draws are priced against the cards left in its library.

func noLibraryClock() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceLibraryClock = false
	return c
}

const castDivination = "Cast Divination"

// divinationWindow is seat 0's main phase on turn `turn` with a
// Divination in hand, four lands and `library` cards left.
func divinationWindow(turn, library int) protocol.GameView {
	div := sorcery(cardID(1), 0, "Divination", "{2}{U}", &protocol.PurposeView{Draws: 2})
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library), withHand(div)), newSeat(1)},
		withTurn(turn, 0, "precombat_main"), withBattlefield(lands(4)...))
	return v
}

func decideDivination(t *testing.T, p *heuristic.Policy, turn, library int) string {
	t.Helper()
	v := divinationWindow(turn, library)
	in := input(0, v, passMove(0), castMove(t, 0, cardID(1), castDivination))
	return chose(t, in, decide(t, p, in))
}

// En-9042 seq 3565: Lord Windgrace's +2 with no card left in the
// library. A draw past the last card loses the game (CR 704.5b).
func TestADrawPastTheLibraryIsRefused(t *testing.T) {
	for _, tc := range []struct {
		library int
		want    bool
	}{{0, false}, {1, false}, {60, true}} {
		if got := decideDivination(t, heuristic.New(), 9, tc.library); (got == castDivination) != tc.want {
			t.Errorf("library %d: chose %q, want cast=%v", tc.library, got, tc.want)
		}
	}
	if got := decideDivination(t, heuristic.NewWithConfig(noLibraryClock()), 9, 1); got != castDivination {
		t.Errorf("nolibraryclock at 1 card chose %q; the old price drew", got)
	}
}

// A table that takes ten cards a turn from the bot's library (group
// hug's Howling Mine, Rites of Flourishing, its own dredges) leaves
// twenty cards two turns of life: the draws under that floor buy
// nothing, so Divination waits. With no history the floor is two cards.
func TestDrawsUnderTheLibraryClockBuyNothing(t *testing.T) {
	p := heuristic.New()
	decideDivination(t, p, 2, 40)
	decideDivination(t, p, 6, 30)
	if got := decideDivination(t, p, 10, 20); got == castDivination {
		t.Errorf("at 20 cards losing ten a turn: chose %q, want the draw held", got)
	}
	if got := decideDivination(t, heuristic.New(), 10, 20); got != castDivination {
		t.Errorf("at 20 cards with no history: chose %q, want the draw", got)
	}
}
