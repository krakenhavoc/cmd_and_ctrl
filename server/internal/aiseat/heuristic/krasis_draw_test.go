package heuristic_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// krasis_draw_test.go covers Config.PriceHalfXDraws (#7138): Hydroid
// Krasis's cast trigger draws half X, rounded down, and that draw is
// priced, so the hand room and the library horizon (#7124) see it.

func hydroidKrasis(id string) protocol.CardView {
	c := creature(id, 0, "Hydroid Krasis", 0, 0)
	c.ManaCost = "{X}{G}{U}"
	c.TypeLine = "Creature — Jellyfish Hydra Beast"
	c.Purpose = &protocol.PurposeView{
		DrawsIsX: true, GainLifeX: true, HalvesX: true,
		EntryCounters: &[]protocol.EntryCounterView{{Kind: "+1/+1", AmountIsX: true}},
	}
	return c
}

func castKrasisMove(t *testing.T, id string, x int) legal.Move {
	t.Helper()
	return legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: fmt.Sprintf("Cast Hydroid Krasis (X=%d)", x), Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "x_value": x}),
	}
}

// krasisWindow is seat 0's main phase on turn `turn` of seed 124803's
// round-11 shape: 24 lands, Hydroid Krasis and eight other cards in hand,
// `library` cards left.
func krasisWindow(turn, library int) protocol.GameView {
	hand := []protocol.CardView{hydroidKrasis(cardID(1))}
	for i := range 8 {
		hand = append(hand, spell(cardID(70+i), 0, fmt.Sprintf("Filler %d", i), "{9}"))
	}
	return newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library), withHand(hand...)), newSeat(1)},
		withTurn(turn, 0, "precombat_main"), withBattlefield(lands(24)...))
}

func krasisMoves(t *testing.T) []legal.Move {
	return []legal.Move{passMove(0), castKrasisMove(t, cardID(1), 20), castKrasisMove(t, cardID(1), 4)}
}

func decideKrasis(t *testing.T, p *heuristic.Policy, turn, library int) string {
	t.Helper()
	moves := krasisMoves(t)
	d := decide(t, p, input(0, krasisWindow(turn, library), moves...))
	return moves[d.Index].Label
}

// Seed 124803 round 11: ten cards a turn and 22 left; Krasis for X=20
// draws ten into a full hand, nine of them discarded at cleanup, and the
// library is 12. With the draw priced the horizon charges those cards,
// and the bot does not cast it for 20 (today it passes: even X=4's two
// cards are under the horizon). Without it the body alone is priced, and
// X=20 is the biggest body.
func TestHydroidKrasisForTwentyAtATwentyTwoCardLibraryIsNotCast(t *testing.T) {
	const big = "Cast Hydroid Krasis (X=20)"
	for _, tc := range []struct {
		name   string
		cfg    heuristic.Config
		wantNo bool
	}{
		{"draw priced", heuristic.DefaultConfig(), true},
		{"switch off", func() heuristic.Config { c := heuristic.DefaultConfig(); c.PriceHalfXDraws = false; return c }(), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := heuristic.NewWithConfig(tc.cfg)
			decideKrasis(t, p, 2, 42)
			decideKrasis(t, p, 6, 32)
			got := decideKrasis(t, p, 10, 22)
			if tc.wantNo && got == big {
				t.Errorf("22 cards losing ten a turn: chose %q", got)
			}
			if !tc.wantNo && got != big {
				t.Errorf("chose %q, want %q (the body alone)", got, big)
			}
		})
	}
}

// Krasis's draw is half X rounded down: on a deep library with room in
// hand, X=7 adds three cards over X=1's none, beyond what the bigger body
// adds; with the switch off X moves only the body.
func TestHydroidKrasisDrawsHalfX(t *testing.T) {
	rank := func(cfg heuristic.Config, x int) float64 {
		v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(80), withHand(hydroidKrasis(cardID(1)))), newSeat(1)},
			withTurn(6, 0, "precombat_main"), withBattlefield(lands(10)...))
		for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), input(0, v, passMove(0), castKrasisMove(t, cardID(1), x))) {
			if r.Index == 1 {
				return r.Value
			}
		}
		t.Fatal("cast not ranked")
		return 0
	}
	on := heuristic.DefaultConfig()
	off := on
	off.PriceHalfXDraws = false
	dOn := rank(on, 7) - rank(on, 1)
	dOff := rank(off, 7) - rank(off, 1)
	if got, want := dOn-dOff, 3*on.Weights.Hand; got < want-1e-9 || got > want+1e-9 {
		t.Errorf("X=7 over X=1 gains %.2f more with the draw priced, want three cards (%.2f)", got, want)
	}
}

func TestPriceHalfXDrawsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().PriceHalfXDraws {
		t.Error("DefaultConfig: PriceHalfXDraws off")
	}
	if heuristic.BaselineConfig().PriceHalfXDraws {
		t.Error("BaselineConfig: PriceHalfXDraws on")
	}
}
