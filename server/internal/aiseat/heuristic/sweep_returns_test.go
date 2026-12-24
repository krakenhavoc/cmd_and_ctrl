package heuristic_test

import (
	"math"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_returns_test.go is #7682: a sweep is priced net of what it gives the
// players whose permanents it takes (Config.PriceSweepReturns).

const castSweep = "Cast the sweep"

func sweepWith(s protocol.SweepView) protocol.CardView {
	c := spell(cardID(1), 0, "Oversimplify", "{3}{G}{U}")
	c.TypeLine = "Sorcery"
	c.Purpose = &protocol.PurposeView{Sweep: &s}
	return c
}

func fractals() *protocol.SweepReturnView {
	return &protocol.SweepReturnView{CreatureTokens: 1, PerPlayer: true, TotalPowerCounters: true}
}

func sweepReturnInput(t *testing.T, s protocol.SweepView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0, withHand(sweepWith(s))), newSeat(1), newSeat(2)},
		withBattlefield(append(mountains(5, 40), board...)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0), castMove(t, 0, cardID(1), castSweep))
}

func cleanSweeps() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceSweepReturns = false
	return heuristic.NewWithConfig(c)
}

// judged-bbfde25a-920-s3 in small: the bot has no creature, and each
// opponent's few become one Fractal of the same power.
func TestOversimplifyIsNoCleanWipe(t *testing.T) {
	board := []protocol.CardView{creature(cardID(20), 1, "Dragonborn Champion", 5, 3),
		creature(cardID(21), 2, "Admiral Brass", 3, 3), creature(cardID(22), 2, "Don Andres", 4, 4)}
	in := sweepReturnInput(t, protocol.SweepView{Matches: "creatures", How: "exile", Returns: fractals()}, board...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == castSweep {
		t.Error("the heuristic cast Oversimplify into three creatures that come back as two Fractals")
	}
	if got := chose(t, in, decide(t, cleanSweeps(), in)); got != castSweep {
		t.Errorf("with PriceSweepReturns off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// The same sweep with nothing given back is still cast.
	in = sweepReturnInput(t, protocol.SweepView{Matches: "creatures", How: "exile"}, board...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != castSweep {
		t.Errorf("the heuristic chose %q over a clean wipe of three creatures", got)
	}
}

// What each return is charged, against the clean sweep. With one live
// opponent hit, a value x at that seat costs OpponentMean/2 + OpponentMax of
// it when that seat is the stronger before and after.
func TestSweepReturnAmounts(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	w := cfg.Weights
	body := func(p, tough int, kw ...string) float64 {
		return w.CreatureValue(&protocol.CardView{TypeLine: "Token Creature", Power: p, Toughness: tough, IsToken: true, Abilities: kw})
	}
	// Seat 1 keeps enough lands to stay the stronger opponent.
	base := append(manaLands(12, 1, 100), creature(cardID(20), 1, "Bear", 2, 2), creature(cardID(21), 1, "Ogre", 3, 3))
	wall := creature(cardID(22), 1, "God", 4, 4, keywords("indestructible"))
	for _, tc := range []struct {
		name  string
		sweep protocol.SweepView
		extra []protocol.CardView
		want  float64
	}{
		{"a 3/3 each", protocol.SweepView{Matches: "creatures", How: "destroy",
			Returns: &protocol.SweepReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}, nil, 2 * body(3, 3)},
		{"two flying 1/1s each", protocol.SweepView{Matches: "creatures", How: "destroy",
			Returns: &protocol.SweepReturnView{CreatureTokens: 2, TokenPower: 1, TokenToughness: 1, TokenKeywords: "flying"}}, nil, 4 * body(1, 1, "flying")},
		{"none for a survivor", protocol.SweepView{Matches: "creatures", How: "destroy",
			Returns: &protocol.SweepReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}, []protocol.CardView{wall}, 2 * body(3, 3)},
		{"once a player", protocol.SweepView{Matches: "creatures", How: "destroy",
			Returns: &protocol.SweepReturnView{CreatureTokens: 1, TokenPower: 2, TokenToughness: 2, PerPlayer: true}}, nil, body(2, 2)},
		{"a Fractal of the total power", protocol.SweepView{Matches: "creatures", How: "exile", Returns: fractals()}, nil, body(5, 5)},
		{"half of a partial sweep", protocol.SweepView{Matches: "creatures", How: "exile", Partial: true,
			Returns: &protocol.SweepReturnView{Draws: 1}}, nil, w.Hand},
		{"a land each", protocol.SweepView{Matches: "creatures", How: "exile", OpponentsOnly: true,
			Returns: &protocol.SweepReturnView{Lands: 1}}, nil, 2 * w.ManaSource},
	} {
		in := sweepReturnInput(t, tc.sweep, append(append([]protocol.CardView(nil), base...), tc.extra...)...)
		got := rankValue(t, cleanSweeps(), in, castSweep) - rankValue(t, heuristic.New(), in, castSweep)
		if want := tc.want * (w.OpponentMean/2 + w.OpponentMax); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: charged %.3f, want %.3f", tc.name, got, want)
		}
	}
}

// A swing kill that waits for the sweep must still kill through the tokens
// the sweep gives the defender.
func TestSweepTokensBlockTheSwingAfterIt(t *testing.T) {
	board := append(mountains(5, 40), creature(cardID(20), 0, "Baneslayer Angel", 5, 5, keywords("flying")),
		creature(cardID(21), 1, "Bear", 2, 2), creature(cardID(60), 2, "Wurmcoil Engine", 6, 6), creature(cardID(61), 2, "Terastodon", 9, 9))
	s := protocol.SweepView{Matches: "creatures", How: "destroy", OpponentsOnly: true,
		Returns: &protocol.SweepReturnView{CreatureTokens: 1, TokenPower: 1, TokenToughness: 1, TokenKeywords: "flying"}}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(sweepWith(s))), newSeat(1, withLife(5)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0), castMove(t, 0, cardID(1), castSweep)}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 || !strings.Contains(why, "second main phase") {
		t.Errorf("chose %q (%s), want the flying kill before the sweep makes flying blockers", moves[i].Label, why)
	}
	if i, why := decideOn(t, cleanSweeps(), v, moves...); i != 1 {
		t.Errorf("with the switch off chose %q (%s); the test no longer shows the difference", moves[i].Label, why)
	}
}
