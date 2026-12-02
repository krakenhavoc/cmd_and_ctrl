package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flowstone Embrace — Enchantment — Aura {1}{R} (Future Sight, S82, #5594):
//
//	"Enchant creature
//	 {T}: Enchanted creature gets +2/-2 until end of turn."
//
// The {T} is the Aura's own (an Aura permanent taps like any other); the
// effect finds the creature it is attached to as the ability resolves and
// pumps that object until end of turn (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "18a45b81-1946-4be6-8f2c-8c21d11c86f8",
		Name:         "Flowstone Embrace",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Enchanted creature gets +2/-2 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				src, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok || src.AttachedTo.Kind != game.TargetCard || !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.BoostUntilEOT{Target: src.AttachedTo.ID, Power: 2, Toughness: -2, Label: "Flowstone Embrace — +2/-2"}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
