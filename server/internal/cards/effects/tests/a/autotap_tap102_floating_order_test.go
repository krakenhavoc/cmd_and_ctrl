package testsa

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap102_floating_order_test.go — tap102 (#9822, #9930). The pool
// paid a cast's generic part with floating {C} first (colourless, then
// W U B R G), even with a held card that needs {C} and a floating colour
// that could pay the generic instead. With Mind Stone's {C} and a
// Plains's {W} floating, a {1} instant spent the {C} and stranded the held
// Eldritch Immunity. An auto-paid cast now holds back the floating {C}
// its castable held cards need, as tap78 (#8987) holds back colours.

var (
	tap102MindStone = tap74Source{"Mind Stone", "Artifact", "c97361b5-af16-4a7b-af85-a429dbaf4ad2"}
	tap102Plains    = tap74Source{"Plains", "Basic Land — Plains", ""}
)

// tap102EldritchImmunityOracle is Eldritch Immunity's oracle_id.
const tap102EldritchImmunityOracle = "7dce1e8c-5cfd-4626-9f23-7bb3f1b10c1e"

// tap102Board is Mind Stone and a Plains, both tapped for mana in the
// order `order` names, a creature for Eldritch Immunity to target, and
// Eldritch Immunity in hand when `held` is set.
func tap102Board(t *testing.T, order []string, held bool) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, ids := tap74Board(t, tap102MindStone, tap102Plains)
	effectstest.B10Creature(g, me.ID, "Test Bear", "Creature — Bear", "{1}{G}", 2, 2)
	var immunity uuid.UUID
	if held {
		immunity = effectstest.HandCardOf(g, me, "Eldritch Immunity", "Kindred Instant — Eldrazi", "{C}", tap102EldritchImmunityOracle)
	}
	for _, name := range order {
		if err := g.ActivateManaAbility(me.ID, ids[name], 0, game.ManaAbilityParams{}); err != nil {
			t.Fatalf("tap %s for mana: %v", name, err)
		}
	}
	if me.ManaPool.CountColor("C") != 1 || me.ManaPool.CountColor("W") != 1 {
		t.Fatalf("pool %v, want {C}{W} floating", me.ManaPool)
	}
	return g, me, immunity
}

func TestTap102FloatingColourlessIsKeptForAHeldColourlessCard(t *testing.T) {
	for _, order := range [][]string{{"Mind Stone", "Plains"}, {"Plains", "Mind Stone"}} {
		t.Run(fmt.Sprintf("%s first", order[0]), func(t *testing.T) {
			g, me, immunity := tap102Board(t, order, true)
			trick := effectstest.HandCardOf(g, me, "Test Trick", "Instant", "{1}", "")
			if err := g.CastSpell(me.ID, trick, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
				t.Fatalf("{1}: %v", err)
			}
			effectstest.MkWantPool(t, me, map[string]int{"C": 1})
			if !tap74Offered(g, me, immunity) {
				t.Errorf("Eldritch Immunity is not offered after the {1} (pool %v)", me.ManaPool)
			}
		})
	}
}

// Guards: with nothing held that needs {C}, the generic pass is
// colourless first as before; a manual cast ignores held cards; and a
// cost that needs every floating mana still spends the {C}.
func TestTap102FloatingColourlessGuards(t *testing.T) {
	t.Run("nothing held: colourless first", func(t *testing.T) {
		g, me, _ := tap102Board(t, []string{"Plains", "Mind Stone"}, false)
		trick := effectstest.HandCardOf(g, me, "Test Trick", "Instant", "{1}", "")
		if err := g.CastSpell(me.ID, trick, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("{1}: %v", err)
		}
		effectstest.MkWantPool(t, me, map[string]int{"W": 1})
	})
	t.Run("manual cast: colourless first", func(t *testing.T) {
		g, me, _ := tap102Board(t, []string{"Plains", "Mind Stone"}, true)
		trick := effectstest.HandCardOf(g, me, "Test Trick", "Instant", "{1}", "")
		if err := g.CastSpell(me.ID, trick, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("{1}: %v", err)
		}
		effectstest.MkWantPool(t, me, map[string]int{"W": 1})
	})
	t.Run("{2} still spends the {C}", func(t *testing.T) {
		g, me, _ := tap102Board(t, []string{"Mind Stone", "Plains"}, true)
		trick := effectstest.HandCardOf(g, me, "Test Trick", "Instant", "{2}", "")
		if err := g.CastSpell(me.ID, trick, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
			t.Fatalf("{2}: %v", err)
		}
		effectstest.MkWantPool(t, me, map[string]int{})
	})
}

// #9930: a hybrid pip whose two colours are both floating spends the one
// the step's end takes before the one Leyline Tyrant keeps. The coloured
// pass's first-match walk paid {R/G} with whichever floated first, so
// with {R} first the {R} was spent and the {G} lost at the next step.
func TestTap102HybridPipSpendsTheColourThatEmptiesBeforeKeptRed(t *testing.T) {
	cases := []struct {
		name   string
		floats []string
		cost   string
		left   map[string]int
	}{
		{"{R/G}, R then G", []string{"{R}", "{G}"}, "{R/G}", map[string]int{"R": 1}},
		{"{R/G}, G then R", []string{"{G}", "{R}"}, "{R/G}", map[string]int{"R": 1}},
		{"{1}{R/G}, R then G then U", []string{"{R}", "{G}", "{U}"}, "{1}{R/G}", map[string]int{"R": 1}},
		{"{R/G}{R}, RR then G", []string{"{R}{R}", "{G}"}, "{R/G}{R}", map[string]int{"R": 1}},
	}
	for _, params := range []game.CastSpellParams{{Strict: true}, {}, {Strict: true, AutoTap: true}} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%s/strict=%v,auto=%v", tc.name, params.Strict, params.AutoTap), func(t *testing.T) {
				g, me := tap101Board(t, true)
				tap101Float(t, g, me, tc.floats...)
				tap101Cast(t, g, me, tc.cost, params)
				effectstest.MkWantPool(t, me, tc.left)
				effectstest.MkAdvance(t, g)
				effectstest.MkWantPool(t, me, tc.left)
			})
		}
	}
}

// Guards for #9930: with no Tyrant the walk's order stands; a held card
// castable now that needs the kept colour's partner wins (#9303's rule,
// which runs first); and a pip only the kept colour pays still takes it.
func TestTap102HybridPipGuards(t *testing.T) {
	t.Run("no Tyrant: first floating colour pays", func(t *testing.T) {
		g, me := tap101Board(t, false)
		tap101Float(t, g, me, "{R}", "{G}")
		tap101Cast(t, g, me, "{R/G}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	})
	t.Run("a held {G} instant keeps the {G}", func(t *testing.T) {
		g, me := tap101Board(t, true)
		g.WithWriteLock(func() { me.Hand.Cards = nil })
		effectstest.HandCardOf(g, me, "Test Growth", "Instant", "{G}", "")
		tap101Float(t, g, me, "{G}", "{R}")
		tap101Cast(t, g, me, "{R/G}", game.CastSpellParams{Strict: true, AutoTap: true})
		effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	})
	t.Run("{R/W} with only kept red and green", func(t *testing.T) {
		g, me := tap101Board(t, true)
		tap101Float(t, g, me, "{R}", "{G}")
		tap101Cast(t, g, me, "{R/W}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	})
}
