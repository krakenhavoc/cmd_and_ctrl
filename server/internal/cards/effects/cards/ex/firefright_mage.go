package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Firefright Mage — Creature — Goblin Spellshaper {R}, 1/1 (Time Spiral, #5595,
// S82 gap batch d082):
//
//	"{1}{R}, {T}, Discard a card: Target creature can't be blocked this turn
//	 except by artifact creatures and/or red creatures."
//
// Joven's Tools' scoped block restriction, whose allowed set now also names card
// types (CantBeBlockedThisTurnExceptBy.Types): a creature blocker that is an
// artifact, or red, may block it. Both are read live as blockers are declared.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9a0bb238-f832-4b37-97ae-520899798e7a",
		Name:         "Firefright Mage",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}, {T}, Discard a card: Target creature can't be blocked this turn except by artifact creatures and/or red creatures.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)),
			Cost:    effects.Plus(effects.ManaCost("{1}{R}"), effects.TapCost(), effects.DiscardACard()),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.CantBeBlockedThisTurnExceptBy{
					Target: id,
					Types:  []string{"artifact"},
					Colors: []string{"R"},
					Text:   "artifact creatures and/or red creatures",
					Label:  "Firefright Mage — can't be blocked except by artifact creatures and/or red creatures",
				}.Apply(ctx)
			},
		}},
	})
}
