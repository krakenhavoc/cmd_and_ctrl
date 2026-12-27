package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Try-My-Deck Elemental — Creature — Elemental {3}{W}, 4/3 (Unknown Event, S82
// gap7 f079, #6479):
//
//	"Flying
//	 Commander spells you cast have demonstrate. (When you cast a commander
//	 spell, you may copy it. If you do, choose an opponent to also copy it. The
//	 copies become tokens.)
//	 The "legend rule" doesn't apply to commanders you control."
//
// Silverquill Lecturer's grant of demonstrate (a trigger on the battlefield
// watching the controller's casts) with Flamekin Herald's condition, that the
// spell is a commander, from any zone it is cast from. The legend-rule
// exemption is Mirror Box's, narrowed to the controller's permanents that are
// commanders right now (game.LegendRuleExemptYourCommanders): a legendary
// non-commander of theirs, and an opponent's commander, still answer to
// CR 704.5j.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1a9ebfcf-3392-40a0-84fa-d195dc2adc5a",
		Name:            "Try-My-Deck Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.GapB45GrantsDemonstrate("Try-My-Deck Elemental", func(spell game.Card, _ *game.Card, _ *game.Game) bool {
				return spell.CommanderForEffect()
			}),
		},
		LegendRuleExemptions: effects.LegendRuleDoesntApplyToYourCommanders(),
	})
}
