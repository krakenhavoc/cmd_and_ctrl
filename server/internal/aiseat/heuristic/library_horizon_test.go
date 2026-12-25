package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_horizon_test.go covers Config.DrawsKeepHorizon (#7124): a card
// the bot takes from its library and cannot keep costs a card once the
// library is under libraryHorizonTurns (5) turns of its clock.

func noDrawHorizon() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.DrawsKeepHorizon = false
	return c
}

const castRevelation = "Cast Shamanic Revelation"

// revelationWindow is seat 0's main phase on turn `turn` of #3615's seed
// 124803 round-9 shape: twenty creatures, Shamanic Revelation and seven
// other cards in hand, six lands, `library` cards left.
func revelationWindow(turn, library int) protocol.GameView {
	bf := lands(6)
	for i := range 20 {
		bf = append(bf, creature(cardID(100+i), 0, fmt.Sprintf("Plant %d", i), 1, 1))
	}
	hand := []protocol.CardView{shamanicRevelation(cardID(1))}
	for i := range 7 {
		hand = append(hand, spell(cardID(70+i), 0, fmt.Sprintf("Filler %d", i), "{9}"))
	}
	return newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library), withHand(hand...)), newSeat(1)},
		withTurn(turn, 0, "precombat_main"), withBattlefield(bf...))
}

func decideRevelation(t *testing.T, p *heuristic.Policy, turn, library int) string {
	t.Helper()
	in := input(0, revelationWindow(turn, library), passMove(0), castMove(t, 0, cardID(1), castRevelation))
	return chose(t, in, decide(t, p, in))
}

// Seed 124803 round 9: the library lost ten cards a turn and stood at 56;
// Revelation for 20 into a full hand kept one card and took the library
// to 36, under the 50 that five turns of the clock keep. With the switch
// the 19 discarded cards cost the library and the bot keeps it; without
// it, or with no clock history (no horizon yet), it draws.
func TestShamanicRevelationPastTheHandUnderTheHorizonIsHeld(t *testing.T) {
	p := heuristic.New()
	decideRevelation(t, p, 2, 76)
	decideRevelation(t, p, 6, 66)
	if got := decideRevelation(t, p, 10, 56); got == castRevelation {
		t.Errorf("56 cards losing ten a turn: chose %q, want Revelation held", got)
	}

	off := heuristic.NewWithConfig(noDrawHorizon())
	decideRevelation(t, off, 2, 76)
	decideRevelation(t, off, 6, 66)
	if got := decideRevelation(t, off, 10, 56); got != castRevelation {
		t.Errorf("switch off: chose %q, want the quarter-card price to cast it", got)
	}

	if got := decideRevelation(t, heuristic.New(), 10, 56); got != castRevelation {
		t.Errorf("56 cards with no history: chose %q, want the draw", got)
	}
}

// landfallHorizonWindow is seat 0's main phase on turn `turn` with
// Tatyova (landfall: draw) and Icetill Explorer (landfall: mill), ten
// lands out, a Forest in hand and `library` cards left.
func landfallHorizonWindow(turn, library int) protocol.GameView {
	v := landfallDeckBoard(library)
	v.Battlefield.Cards = append(v.Battlefield.Cards, lands(10)...)
	v.Turn.Number = turn
	return v
}

func decideHorizonLand(t *testing.T, p *heuristic.Policy, turn, library int) string {
	t.Helper()
	moves := []legal.Move{passMove(0), landMove(t, 0, cardID(50))}
	d := decide(t, p, input(0, landfallHorizonWindow(turn, library), moves...))
	return moves[d.Index].Label
}

// Seed 124803 round 10: Tatyova's draw and Icetill's mill on every land,
// ten cards a turn and 20 left. Past RampWantCap mana sources the land
// drop is a late land: its landfall pays less than the mill and the draw
// cost the library, so it is not made. With a deep library, or the
// switch off, it is.
func TestALandDropUnderTheHorizonIsALateLand(t *testing.T) {
	const play = "Play Mountain"
	for _, tc := range []struct {
		name string
		cfg  heuristic.Config
		libs [3]int
		want string
	}{
		{"20 cards losing ten a turn", heuristic.DefaultConfig(), [3]int{40, 30, 20}, "Pass priority"},
		{"80 cards losing ten a turn", heuristic.DefaultConfig(), [3]int{100, 90, 80}, play},
		// #8237's floor (two turns, 20 cards here) would hold the land
		// too, so the horizon's own switch is measured with it off.
		{"switch off", noDrawHorizonOrFloor(), [3]int{40, 30, 20}, play},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := heuristic.NewWithConfig(tc.cfg)
			decideHorizonLand(t, p, 2, tc.libs[0])
			decideHorizonLand(t, p, 6, tc.libs[1])
			if got := decideHorizonLand(t, p, 10, tc.libs[2]); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDrawsKeepHorizonIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().DrawsKeepHorizon {
		t.Error("DefaultConfig: DrawsKeepHorizon off")
	}
	if heuristic.BaselineConfig().DrawsKeepHorizon {
		t.Error("BaselineConfig: DrawsKeepHorizon on")
	}
}

// noDrawHorizonOrFloor is noDrawHorizon with #8237's
// LibraryFloorGatesLands off as well.
func noDrawHorizonOrFloor() heuristic.Config {
	c := noDrawHorizon()
	c.LibraryFloorGatesLands = false
	return c
}
