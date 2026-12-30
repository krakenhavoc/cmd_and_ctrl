package testsa

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_own_mana_restricted_lasting_test.go — own-mana (#9931 case 2,
// owner decision A, 2026-12-30; ADR 0040 §4's #9931 note). Mana that
// empties at this step's end pays a generic cost before restricted mana
// that lasts. With Leyline Tyrant out, a restricted {R} (artifact spells
// only) and an unrestricted {G} floating, an artifact's {1} spent the
// restricted {R} (restricted first, ADR 0040 §4), and the {G} was lost at
// the next step.

// ownManaArtifactOnly is the "spend this mana only to cast artifact
// spells" restriction.
var ownManaArtifactOnly = []string{game.ManaRestrictCast, game.ManaRestrictType("Artifact")}

// ownManaFloat adds `restricted` as artifact-only mana and `plain` as
// unrestricted mana, in that order or the other.
func ownManaFloat(t *testing.T, g *game.Game, me *game.Player, restricted, plain string, restrictedFirst bool) {
	t.Helper()
	addR := func() {
		effectstest.MkAdd(t, g, me, restricted, game.AddManaOptions{Restrictions: ownManaArtifactOnly})
	}
	addP := func() { effectstest.MkAdd(t, g, me, plain, game.AddManaOptions{}) }
	if restrictedFirst {
		addR()
		addP()
	} else {
		addP()
		addR()
	}
}

// ownManaRestrictedLeft is how much restricted mana the pool holds.
func ownManaRestrictedLeft(me *game.Player) int {
	n := 0
	for _, tok := range me.ManaPool.Units() {
		if len(tok.Restrictions) > 0 {
			n++
		}
	}
	return n
}

// The Leyline Tyrant example: the {G} pays, and the restricted {R}
// survives the step for a later artifact.
func TestOwnManaGenericSpendsManaThatEmptiesBeforeRestrictedManaThatLasts(t *testing.T) {
	for _, params := range []game.CastSpellParams{{Strict: true}, {}, {Strict: true, AutoTap: true}} {
		for _, restrictedFirst := range []bool{true, false} {
			t.Run(fmt.Sprintf("restrictedFirst=%v/strict=%v,auto=%v", restrictedFirst, params.Strict, params.AutoTap), func(t *testing.T) {
				g, me := tap101Board(t, true)
				ownManaFloat(t, g, me, "{R}", "{G}", restrictedFirst)
				tap101Cast(t, g, me, "{1}", params)
				effectstest.MkWantPool(t, me, map[string]int{"R": 1})
				if n := ownManaRestrictedLeft(me); n != 1 {
					t.Fatalf("restricted mana left = %d, want the restricted {R}", n)
				}
				// The point: the restricted {R} is still there next step.
				effectstest.MkAdvance(t, g)
				effectstest.MkWantPool(t, me, map[string]int{"R": 1})
			})
		}
	}
}

// Guards: the order moves only between mana that empties and mana that
// lasts. Inside each, restricted mana still goes first (ADR 0040 §4).
func TestOwnManaRestrictedLastingGuards(t *testing.T) {
	t.Run("no Tyrant: restricted first, as before", func(t *testing.T) {
		g, me := tap101Board(t, false)
		ownManaFloat(t, g, me, "{R}", "{G}", false)
		tap101Cast(t, g, me, "{1}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	})
	t.Run("both empty: restricted first", func(t *testing.T) {
		g, me := tap101Board(t, true)
		ownManaFloat(t, g, me, "{G}", "{W}", false)
		tap101Cast(t, g, me, "{1}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"W": 1})
	})
	t.Run("both last: restricted first", func(t *testing.T) {
		g, me := tap101Board(t, true)
		ownManaFloat(t, g, me, "{R}", "{R}", false)
		tap101Cast(t, g, me, "{1}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"R": 1})
		if n := ownManaRestrictedLeft(me); n != 0 {
			t.Fatalf("restricted mana left = %d, want the restricted {R} spent", n)
		}
	})
	t.Run("restricted mana that empties still goes before kept red", func(t *testing.T) {
		g, me := tap101Board(t, true)
		ownManaFloat(t, g, me, "{G}", "{R}", false)
		tap101Cast(t, g, me, "{1}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"R": 1})
		if n := ownManaRestrictedLeft(me); n != 0 {
			t.Fatalf("restricted mana left = %d, want the restricted {G} spent", n)
		}
	})
	t.Run("the lasting restricted red pays once the green is spent", func(t *testing.T) {
		g, me := tap101Board(t, true)
		ownManaFloat(t, g, me, "{R}", "{G}", true)
		tap101Cast(t, g, me, "{2}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{})
	})
}
