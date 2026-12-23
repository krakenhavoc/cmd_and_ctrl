package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// library_horizon_exile_test.go covers Config.HorizonKeepsPlayableExile
// (#7367): Valakut Exploration's landfall exile is a card the bot may
// play, so under the library horizon it is a card kept, not a card lost.
// judged35's jund-landfall (seed 921507, rounds 14 and 16) passed its
// main phase with three and then seven lands in hand on 18 and 9 cards,
// every land priced below nothing for Valakut's exile alone.

// valakutHorizonWindow is seat 0's main phase on turn `turn` with Valakut
// Exploration (landfall: exile the top card, which may be played), ten
// lands out, a Forest in hand and `library` cards left. With playable
// false the row declares the exile as a plain mill.
func valakutHorizonWindow(turn, library int, playable bool) protocol.GameView {
	valakut := protocol.CardView{
		InstanceID: cardID(3), Name: "Valakut Exploration", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", ManaCost: "{2}{R}", KnownByYou: true,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile the top card of your library",
			Purpose: &protocol.PurposeView{LandfallPayoff: &protocol.LandfallPayoffView{Mills: 1, MillsPlayable: playable}}}},
	}
	forest := land(cardID(50), 0)
	forest.Name, forest.TypeLine = "Forest", "Basic Land — Forest"
	bf := append([]protocol.CardView{valakut}, lands(10)...)
	return newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library), withHand(forest)), newSeat(1)},
		withBattlefield(bf...), withTurn(turn, 0, "precombat_main"))
}

func decideValakutLand(t *testing.T, p *heuristic.Policy, turn, library int, playable bool) string {
	t.Helper()
	moves := []legal.Move{passMove(0), landMove(t, 0, cardID(50))}
	d := decide(t, p, input(0, valakutHorizonWindow(turn, library, playable), moves...))
	return moves[d.Index].Label
}

func TestValakutExplorationsExileIsKeptUnderTheHorizon(t *testing.T) {
	const play = "Play Mountain" // landMove's label
	off := heuristic.DefaultConfig()
	off.HorizonKeepsPlayableExile = false
	for _, tc := range []struct {
		name     string
		cfg      heuristic.Config
		playable bool
		want     string
	}{
		{"the exile declared playable", heuristic.DefaultConfig(), true, play},
		{"switch off", off, true, "Pass priority"},
		{"a plain mill keeps its price", heuristic.DefaultConfig(), false, "Pass priority"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := heuristic.NewWithConfig(tc.cfg)
			decideValakutLand(t, p, 2, 40, tc.playable)
			decideValakutLand(t, p, 6, 30, tc.playable)
			if got := decideValakutLand(t, p, 10, 20, tc.playable); got != tc.want {
				t.Errorf("20 cards losing ten a turn: chose %q, want %q", got, tc.want)
			}
		})
	}
}

// The deck-out guard (#6696, LandfallKeepsLibrary) still reads the exile:
// a land drop whose exile takes the last card is not made.
func TestValakutExplorationsExileStillGuardsTheLastCard(t *testing.T) {
	if got := decideValakutLand(t, heuristic.New(), 10, 1, true); got != "Pass priority" {
		t.Errorf("one card left: chose %q, want the land held", got)
	}
}

func TestHorizonKeepsPlayableExileIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().HorizonKeepsPlayableExile {
		t.Error("DefaultConfig: HorizonKeepsPlayableExile off")
	}
	if heuristic.BaselineConfig().HorizonKeepsPlayableExile {
		t.Error("BaselineConfig: HorizonKeepsPlayableExile on")
	}
}
