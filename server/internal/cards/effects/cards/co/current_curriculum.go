package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Current Curriculum — Enchantment {1}{W} (Year of Eldraine Cottage, Arena
// Alchemy; #6479):
//
//	"The first Merfolk spell you cast each turn has convoke.
//	 At the beginning of your end step, if you control two or more tapped
//	 creatures, conjure a card named Stonybrook Schoolmaster onto the battlefield
//	 tapped."
//
// The first line is a granted convoke tap cost (CR 702.51) whose filter asks for
// a Merfolk spell while the caster has cast no Merfolk spell yet this turn (the
// tally is bumped once a spell is cast, CastTally.MerfolkSpells). The end-step
// trigger carries its intervening "if" (CR 603.4), checked as it triggers and
// again as it resolves, and conjures the Schoolmaster tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2b204c47-1d9e-413d-b963-683918b45d2f",
		Name:         "Current Curriculum",
		Completeness: effects.CompletenessFull,
		GrantedTapCosts: []game.GrantedTapCost{effects.SpellsYouCastHaveConvoke(
			"The first Merfolk spell you cast each turn has convoke.", firstMerfolkSpellThisTurn)},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "you control two or more tapped creatures", Test: effects.TwoOrMoreTappedCreatures},
				effects.AtYourEndStep("Current Curriculum — conjure a card named Stonybrook Schoolmaster onto the battlefield tapped",
					effects.Do(effects.CheckConjure("Current Curriculum", effects.Conjure{Names: []string{"Stonybrook Schoolmaster"}, Zone: game.ZoneBattlefield, Tapped: true})))),
		},
	})
}

// firstMerfolkSpellThisTurn is the grant's filter: a Merfolk spell, cast while
// its caster has cast no Merfolk spell so far this turn.
func firstMerfolkSpellThisTurn(g *game.Game, caster uuid.UUID, spell game.Card, _ game.ZoneKind) bool {
	return spell.HasSubtypeWord("Merfolk") && g.CastTallyFor(caster).MerfolkSpells == 0
}
