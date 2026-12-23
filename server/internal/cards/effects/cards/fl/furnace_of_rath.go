package cardsfl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Furnace of Rath — Enchantment {1}{R}{R}{R} (Eighth Edition, #5607):
//
//	"If a source would deal damage to a permanent or player, it deals double
//	 that damage to that permanent or player instead."
//
// One replacement over every damage event whatever the source, combat or
// noncombat, and whoever controls the source or receives it (CR 614.1,
// 120.3). A damage event of zero is not replaced. With a second doubler the
// affected permanent's controller or the damaged player orders them (CR 616.1),
// and two Furnaces make it x4 either way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "68715465-6cf9-4006-87e9-31f227fe9ed3",
		Name:         "Furnace of Rath",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return src != nil && ev.Kind == game.RepEventDamage && ev.DamageAmount > 0
			},
			Commutes: game.CommuteDamageMultiply,
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.DamageAmount *= 2
				return nil
			},
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Furnace of Rath: double the damage",
		}},
	})
}
