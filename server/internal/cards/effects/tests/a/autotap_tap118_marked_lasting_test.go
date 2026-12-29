package testsa

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap118_marked_lasting_test.go — tap118 (#9931, case 1). The
// generic pass spends the floating mana this step's end takes before mana
// that stays, read per token from the sweep's own rule, so a mark on the
// mana counts across colours. A Karn-style {C} marked "until end of turn"
// beside an unmarked {G} used to pay {1} (colourless first), and the {G}
// was lost at the next step; firebending's "until end of combat" {R} did
// the same in combat.

func tap118Mark(kind game.ManaRiderKind) game.AddManaOptions {
	return game.AddManaOptions{Riders: []game.ManaSpendRider{{Kind: kind}}}
}

// tap118Float adds the marked mana and the plain mana as separate runs,
// marked first when markedFirst is set.
func tap118Float(t *testing.T, g *game.Game, me *game.Player, marked string, kind game.ManaRiderKind, plain string, markedFirst bool) {
	t.Helper()
	if markedFirst {
		effectstest.MkAdd(t, g, me, marked, tap118Mark(kind))
	}
	effectstest.MkAdd(t, g, me, plain, game.AddManaOptions{})
	if !markedFirst {
		effectstest.MkAdd(t, g, me, marked, tap118Mark(kind))
	}
}

var tap118Modes = []game.CastSpellParams{{Strict: true}, {}, {Strict: true, AutoTap: true}}

func TestTap118GenericSpendsUnmarkedManaBeforeAMarkedColourless(t *testing.T) {
	for _, params := range tap118Modes {
		for _, first := range []bool{true, false} {
			t.Run(fmt.Sprintf("markedFirst=%v/strict=%v,auto=%v", first, params.Strict, params.AutoTap), func(t *testing.T) {
				g, me := tap101Board(t, false)
				tap118Float(t, g, me, "{C}", game.ManaRiderKeepUntilEndOfTurn, "{G}", first)
				tap101Cast(t, g, me, "{1}", params)
				effectstest.MkWantPool(t, me, map[string]int{"C": 1})
				// The point: the {C} survives the step's end.
				effectstest.MkAdvance(t, g)
				effectstest.MkWantPool(t, me, map[string]int{"C": 1})
			})
		}
	}
}

func TestTap118GenericSpendsUnmarkedManaBeforeFirebendingRedInCombat(t *testing.T) {
	for _, params := range tap118Modes {
		for _, first := range []bool{true, false} {
			t.Run(fmt.Sprintf("markedFirst=%v/strict=%v,auto=%v", first, params.Strict, params.AutoTap), func(t *testing.T) {
				g, me := tap101Board(t, false)
				effectstest.MkAdvanceTo(t, g, game.StepBeginCombat)
				tap118Float(t, g, me, "{R}", game.ManaRiderKeepUntilEndOfCombat, "{G}", first)
				effectstest.CastFromHandForTest(t, g, me, "Trick", "Instant", "{1}", "", params)
				effectstest.MkWantPool(t, me, map[string]int{"R": 1})
				effectstest.MkAdvance(t, g)
				effectstest.MkWantPool(t, me, map[string]int{"R": 1})
			})
		}
	}
}

// Guards: when this step's end takes both mana alike, the order is the
// old one (colourless first, then C W U B R G).
func TestTap118MarksThatEndWithTheStepChangeNothing(t *testing.T) {
	t.Run("end of turn mark in the end step", func(t *testing.T) {
		g, me := tap101Board(t, false)
		effectstest.MkAdvanceTo(t, g, game.StepEnd)
		tap118Float(t, g, me, "{C}", game.ManaRiderKeepUntilEndOfTurn, "{G}", false)
		effectstest.CastFromHandForTest(t, g, me, "Trick", "Instant", "{1}", "", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	})
	t.Run("end of combat mark in the end of combat step", func(t *testing.T) {
		g, me := tap101Board(t, false)
		effectstest.MkAdvanceTo(t, g, game.StepEndCombat)
		tap118Float(t, g, me, "{R}", game.ManaRiderKeepUntilEndOfCombat, "{G}", false)
		effectstest.CastFromHandForTest(t, g, me, "Trick", "Instant", "{1}", "", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{"G": 1})
	})
	t.Run("marked colourless still pays when it is all there is", func(t *testing.T) {
		g, me := tap101Board(t, false)
		tap118Float(t, g, me, "{C}", game.ManaRiderKeepUntilEndOfTurn, "{G}", true)
		tap101Cast(t, g, me, "{2}", game.CastSpellParams{Strict: true})
		effectstest.MkWantPool(t, me, map[string]int{})
	})
}
