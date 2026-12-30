package testsa

import (
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_own_pool_kept_lands_first_test.go — own-pool (#9932, owner
// decision of 2026-12-30; ADR 0118 §1's kept-mana amendment). When a
// static keeps pool mana past this step (Leyline Tyrant's red), the
// auto-tapper taps untapped lands before it spends the kept mana. With
// Leyline Tyrant, two untapped Forests and {R} floating, an auto-paid
// {1}{G} spent the {R} on the {1} and left a Forest untapped. Manual
// payment still spends the pool first.

// ownPoolLands seeds untapped basic lands under `me`, one per name.
func ownPoolLands(g *game.Game, me *game.Player, names ...string) []uuid.UUID {
	color := map[string]string{"Forest": "G", "Mountain": "R", "Island": "U"}
	var out []uuid.UUID
	for _, n := range names {
		out = append(out, effectstest.SeedManaLand(g, me.ID, n, "Basic Land — "+n, color[n]))
	}
	return out
}

// ownPoolUntapped is how many of `ids` are untapped.
func ownPoolUntapped(g *game.Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if !effectstest.PermanentTapped(g, id) {
			n++
		}
	}
	return n
}

var ownPoolAuto = game.CastSpellParams{Strict: true, AutoTap: true}

// The issue's board: both Forests are tapped and the kept {R} survives
// the step, in either float order.
func TestOwnPoolAutoTapTapsLandsBeforeKeptMana(t *testing.T) {
	cases := []struct {
		name          string
		floats        []string
		lands         []string
		cost          string
		left          map[string]int
		stillUntapped int
	}{
		{"{1}{G}, R kept, two Forests", []string{"{R}"}, []string{"Forest", "Forest"}, "{1}{G}", map[string]int{"R": 1}, 0},
		{"{1}{G}, G then R, one Forest", []string{"{G}", "{R}"}, []string{"Forest"}, "{1}{G}", map[string]int{"R": 1}, 0},
		{"{1}{G}, R then G, one Forest", []string{"{R}", "{G}"}, []string{"Forest"}, "{1}{G}", map[string]int{"R": 1}, 0},
		{"{2}, RR kept, two Forests", []string{"{R}{R}"}, []string{"Forest", "Forest"}, "{2}", map[string]int{"R": 2}, 0},
		{"{1}{R}, R kept, Mountain and Forest", []string{"{R}"}, []string{"Mountain", "Forest"}, "{1}{R}", map[string]int{"R": 1}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, me := tap101Board(t, true)
			lands := ownPoolLands(g, me, tc.lands...)
			tap101Float(t, g, me, tc.floats...)
			tap101Cast(t, g, me, tc.cost, ownPoolAuto)
			effectstest.MkWantPool(t, me, tc.left)
			if n := ownPoolUntapped(g, lands); n != tc.stillUntapped {
				t.Fatalf("untapped lands = %d, want %d", n, tc.stillUntapped)
			}
			// The point: the kept mana is still there next step.
			effectstest.MkAdvance(t, g)
			effectstest.MkWantPool(t, me, tc.left)
		})
	}
}

// Guards: the kept mana still pays when the lands can't, the pool still
// goes first without a keep, and manual payment spends what it spends.
func TestOwnPoolKeptManaGuards(t *testing.T) {
	t.Run("lands short: the kept red pays the rest", func(t *testing.T) {
		g, me := tap101Board(t, true)
		lands := ownPoolLands(g, me, "Forest")
		tap101Float(t, g, me, "{R}")
		tap101Cast(t, g, me, "{1}{G}", ownPoolAuto)
		effectstest.MkWantPool(t, me, map[string]int{})
		if n := ownPoolUntapped(g, lands); n != 0 {
			t.Fatalf("untapped lands = %d, want the Forest tapped", n)
		}
	})
	t.Run("no Tyrant: the pool still goes first", func(t *testing.T) {
		g, me := tap101Board(t, false)
		lands := ownPoolLands(g, me, "Forest", "Forest")
		tap101Float(t, g, me, "{R}")
		tap101Cast(t, g, me, "{1}{G}", ownPoolAuto)
		effectstest.MkWantPool(t, me, map[string]int{})
		if n := ownPoolUntapped(g, lands); n != 1 {
			t.Fatalf("untapped lands = %d, want one Forest left", n)
		}
	})
	t.Run("mana that empties still goes first", func(t *testing.T) {
		g, me := tap101Board(t, true)
		lands := ownPoolLands(g, me, "Forest", "Forest")
		tap101Float(t, g, me, "{G}")
		tap101Cast(t, g, me, "{1}{G}", ownPoolAuto)
		effectstest.MkWantPool(t, me, map[string]int{})
		if n := ownPoolUntapped(g, lands); n != 1 {
			t.Fatalf("untapped lands = %d, want one Forest left", n)
		}
	})
	for _, params := range []game.CastSpellParams{{Strict: true}, {}} {
		t.Run(fmt.Sprintf("manual payment spends the kept red (strict=%v)", params.Strict), func(t *testing.T) {
			g, me := tap101Board(t, true)
			lands := ownPoolLands(g, me, "Forest", "Forest")
			tap101Float(t, g, me, "{R}", "{G}")
			tap101Cast(t, g, me, "{1}{G}", params)
			effectstest.MkWantPool(t, me, map[string]int{})
			if n := ownPoolUntapped(g, lands); n != 2 {
				t.Fatalf("untapped lands = %d, want both Forests untouched", n)
			}
		})
	}
}

// An auto-paid activation taps lands before the kept mana too: Jayemdae
// Tome's {4} with {R} kept and four Forests taps all four, and without
// Leyline Tyrant the {R} pays as before and a Forest stays untapped.
func TestOwnPoolAutoTapActivationTapsLandsBeforeKeptMana(t *testing.T) {
	for _, tyrant := range []bool{true, false} {
		t.Run(fmt.Sprintf("tyrant=%v", tyrant), func(t *testing.T) {
			g, me := tap101Board(t, tyrant)
			tome := effectstest.PushCatalogPermanent(g, me.ID, "Jayemdae Tome", "Artifact", tap104JayemdaeTome, false)
			lands := ownPoolLands(g, me, "Forest", "Forest", "Forest", "Forest")
			tap101Float(t, g, me, "{R}")
			if err := g.ActivateCatalogAbility(me.ID, tome, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			want, free := map[string]int{"R": 1}, 0
			if !tyrant {
				want, free = map[string]int{}, 1
			}
			effectstest.MkWantPool(t, me, want)
			if n := ownPoolUntapped(g, lands); n != free {
				t.Fatalf("untapped lands = %d, want %d", n, free)
			}
		})
	}
}
