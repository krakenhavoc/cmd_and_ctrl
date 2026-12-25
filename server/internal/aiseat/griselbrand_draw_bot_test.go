package aiseat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// griselbrand_draw_bot_test.go — #8304, whole-engine: the real catalog
// Griselbrand, the real enumerator and the real heuristic.
//
// "Pay 7 life: Draw seven cards" declared no Draws, so the heuristic read
// it as an undeclared row and paid LifePayoff for the life: a flat +1.81
// at any life, hand or library. In data97's seed 9797400 a seat at 68
// life, heads-up against 33, activated five times in one main phase and
// lost to the draw from its empty library. Declared, the draw is priced
// by drawsValue, which sees the library (#6790), and the life by #7117's
// DeclaredRowsPayLife.

// griselbrandDrawTable is the active seat's precombat main with Griselbrand
// in play, `life` life, `library` cards in its library and an empty
// hand, and nothing else on the battlefield.
func griselbrandDrawTable(t *testing.T, life, library int) aiseat.Input {
	t.Helper()
	g := newSettledTable(t, 8304)
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	everyone := seatIDs(g)
	g.WithWriteLock(func() {
		g.Battlefield.Cards = nil
		me.Hand.Cards = nil
		me.Life = life
		if len(me.Library.Cards) < library {
			t.Fatalf("library has %d cards, want at least %d", len(me.Library.Cards), library)
		}
		me.Library.Cards = me.Library.Cards[:library]
		c := game.Card{InstanceID: uuid.New(), Name: "Griselbrand", OracleID: oracleGriselbrand,
			TypeLine: "Legendary Creature — Demon", ManaCost: "{4}{B}{B}{B}{B}", Power: 7, Toughness: 7,
			Owner: me.ID, Controller: me.ID}
		c.AddKnowersAll(everyone)
		g.Battlefield.PushTop(c)
	})
	return aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID, Moves: legal.EnumerateFor(g, me.ID)}
}

func griselbrandChoice(t *testing.T, in aiseat.Input) (chosen string, offered bool) {
	t.Helper()
	for _, m := range in.Moves {
		if strings.HasPrefix(m.Label, "Griselbrand: Pay 7 life") {
			offered = true
		}
	}
	d, err := heuristic.New().Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label, offered
}

// 9797400, turn 12: the fifth activation, at 40 life with one card left.
func TestGriselbrandIsNotActivatedIntoAnEmptyLibrary(t *testing.T) {
	got, offered := griselbrandChoice(t, griselbrandDrawTable(t, 40, 1))
	if !offered {
		t.Fatal("the activation isn't offered, so the test proves nothing")
	}
	if strings.HasPrefix(got, "Griselbrand:") {
		t.Errorf("chose %q with one card in the library, want to keep the game", got)
	}
}

func TestGriselbrandDrawsSevenAtFortyLifeOnAnEmptyBoard(t *testing.T) {
	got, offered := griselbrandChoice(t, griselbrandDrawTable(t, 40, 20))
	if !offered {
		t.Fatal("the activation isn't offered")
	}
	if !strings.HasPrefix(got, "Griselbrand: Pay 7 life") {
		t.Errorf("chose %q, want seven cards for 7 of 40 life with nothing attacking", got)
	}
}

// The other pay-life draw rows #8304 found undeclared: each says how many
// cards it draws.
func TestPayLifeDrawRowsDeclareTheirDraws(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		draws        int
	}{
		{"Griselbrand", oracleGriselbrand, 7},
		{"Yawgmoth's Bargain", "f7f76f39-a0de-4bda-86b6-0f291892fcec", 1},
		{"Greed", "1ff62220-be95-4901-b8d8-812b9a1a1b0a", 1},
		{"Lunar Convocation", "cb68d1e4-36aa-4a00-b671-8959e7d526d4", 1},
		{"Sinister Monolith", "ae8003eb-9f19-4f23-be3b-0ac3ddc03a72", 2},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok {
			t.Errorf("%s: not in the catalog", tc.name)
			continue
		}
		found := false
		for _, a := range spec.Activated {
			if strings.Contains(a.Label, "life") && strings.Contains(a.Label, "Draw") {
				found = true
				if a.Purpose.Draws != tc.draws {
					t.Errorf("%s: %q declares Draws %d, want %d", tc.name, a.Label, a.Purpose.Draws, tc.draws)
				}
			}
		}
		if !found {
			t.Errorf("%s: no pay-life draw row", tc.name)
		}
	}
}
