package testsa

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap101_kept_colour_test.go — tap101 (#9877). A generic cost
// spends the floating mana that empties at the step's end before mana of
// another colour the player's statics or grants keep. With Leyline Tyrant
// out and {G} and {R} floating, {1} used to spend the {R} (the generic
// pass walks C W U B R G), and the {G} was lost at the next step.

// tap101Board is a catalog game in the active player's main phase, with
// Leyline Tyrant under their control when `tyrant` is set.
func tap101Board(t *testing.T, tyrant bool) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	if tyrant {
		effectstest.PushCatalogPermanent(g, me.ID, "Leyline Tyrant", "Creature — Dragon", effectstest.MkTyrantOracle, false)
	}
	return g, me
}

// tap101Float adds each symbol to the pool in turn, as separate runs.
func tap101Float(t *testing.T, g *game.Game, me *game.Player, symbols ...string) {
	t.Helper()
	for _, s := range symbols {
		effectstest.MkAdd(t, g, me, s, game.AddManaOptions{})
	}
}

// tap101Cast casts a vanilla artifact with mana cost `cost`.
func tap101Cast(t *testing.T, g *game.Game, me *game.Player, cost string, params game.CastSpellParams) {
	t.Helper()
	effectstest.CastFromHandForTest(t, g, me, "Trinket", "Artifact", cost, "", params)
}

func TestTap101GenericSpendsTheManaThatEmptiesBeforeKeptRed(t *testing.T) {
	cases := []struct {
		name   string
		floats []string
		cost   string
		left   map[string]int
	}{
		{"{1}, G then R", []string{"{G}", "{R}"}, "{1}", map[string]int{"R": 1}},
		{"{1}, R then G", []string{"{R}", "{G}"}, "{1}", map[string]int{"R": 1}},
		{"{1}{R}, G then RR", []string{"{G}", "{R}", "{R}"}, "{1}{R}", map[string]int{"R": 1}},
		{"{1}{R}, RR then G", []string{"{R}{R}", "{G}"}, "{1}{R}", map[string]int{"R": 1}},
		{"{2}, W U R", []string{"{W}", "{R}", "{U}"}, "{2}", map[string]int{"R": 1}},
	}
	for _, params := range []game.CastSpellParams{{Strict: true}, {}, {Strict: true, AutoTap: true}} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/strict=%v,auto=%v", tc.name, params.Strict, params.AutoTap), func(t *testing.T) {
				g, me := tap101Board(t, true)
				tap101Float(t, g, me, tc.floats...)
				tap101Cast(t, g, me, tc.cost, params)
				effectstest.MkWantPool(t, me, tc.left)
				// The point: what is left survives the step's end.
				effectstest.MkAdvance(t, g)
				effectstest.MkWantPool(t, me, tc.left)
			})
		}
	}
}

// The Last Agni Kai's kind of grant ("you don't lose unspent <colour>
// mana") keeps a colour the same way. White sorts before blue in the
// generic pass, so the kept {W} used to go first.
func TestTap101GenericSpendsTheManaThatEmptiesBeforeAGrantedColour(t *testing.T) {
	g, me := tap101Board(t, false)
	g.WithWriteLock(func() {
		g.GrantKeepManaForEffect(me.ID, []string{"W"}, "test grant", uuid.Nil, g.UntilEndOfTurnDuration())
	})
	tap101Float(t, g, me, "{W}", "{U}")
	tap101Cast(t, g, me, "{1}", game.CastSpellParams{Strict: true})
	effectstest.MkWantPool(t, me, map[string]int{"W": 1})
}

// Guards: the order only moves between mana that empties and mana that
// is kept. Colourless still goes first among mana that empties alike, a
// kept colour still pays when it is all there is, and with no keep the
// order is the old one.
func TestTap101KeptColourGuards(t *testing.T) {
	t.Run("colourless still first beside kept red", func(t *testing.T) {
		g, me := tap101Board(t, true)
		tap101Float(t, g, me, "{R}", "{C}", "{G}")
		tap101Cast(t, g, me, "{1}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"R": 1, "G": 1})
	})
	t.Run("kept red pays once the green is spent", func(t *testing.T) {
		g, me := tap101Board(t, true)
		tap101Float(t, g, me, "{R}{R}", "{G}")
		tap101Cast(t, g, me, "{2}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"R": 1})
	})
	t.Run("no Tyrant: the old colour order", func(t *testing.T) {
		g, me := tap101Board(t, false)
		tap101Float(t, g, me, "{G}", "{R}")
		tap101Cast(t, g, me, "{1}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	})
	t.Run("a coloured pip still takes its own colour", func(t *testing.T) {
		g, me := tap101Board(t, true)
		tap101Float(t, g, me, "{G}", "{R}")
		tap101Cast(t, g, me, "{R}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	})
}

// In the end step a grant that lasts until end of turn keeps nothing past
// cleanup, so the generic pass is the plain one: {W} first.
func TestTap101AnEndOfTurnGrantKeepsNothingFromTheEndStep(t *testing.T) {
	g, me := tap101Board(t, false)
	g.WithWriteLock(func() {
		g.GrantKeepManaForEffect(me.ID, []string{"W"}, "test grant", uuid.Nil, g.UntilEndOfTurnDuration())
	})
	effectstest.MkAdvanceTo(t, g, game.StepEnd)
	tap101Float(t, g, me, "{W}", "{U}")
	effectstest.CastFromHandForTest(t, g, me, "Trick", "Instant", "{1}", "", game.CastSpellParams{Strict: true})
	effectstest.MkWantPool(t, me, map[string]int{"U": 1})
}
