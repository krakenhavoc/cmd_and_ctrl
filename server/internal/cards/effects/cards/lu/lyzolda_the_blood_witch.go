package cardslu

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lyzolda, the Blood Witch — Legendary Creature — Human Cleric {1}{B}{R}, 3/1
// (Dissension, S82 OLD gap d072, #5598):
//
//	"{2}, Sacrifice a creature: Lyzolda deals 2 damage to any target if the
//	 sacrificed creature was red. Draw a card if the sacrificed creature was
//	 black."
//
// The sacrifice is a cost (CR 118.8) and both riders read the sacrificed
// creature as it last existed on the battlefield (CR 608.2h; Bloodshot
// Cyclops's SacrificedPermanent): a red-and-black creature does both, a
// creature of neither colour does neither. The damage is Lyzolda's, by
// last-known information if she is gone, and needs its target legal; the draw
// does not depend on it, since the clauses are separate (CR 608.2b makes only
// the illegal target's own instruction do nothing).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0d80caeb-d2c2-4d0a-b903-dea170fee2cf",
		Name:         "Lyzolda, the Blood Witch",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Sacrifice a creature: Lyzolda deals 2 damage to any target if the sacrificed creature was red. Draw a card if the sacrificed creature was black.",
			Purpose: game.Purpose{Answers: game.AnswerRemove | game.AnswerSacOutlet, Draws: 1},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeACreature()),
			Targets: effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				info, ok := ctx.SacrificedPermanent()
				if !ok {
					return nil
				}
				if slices.Contains(info.Characteristic.Colors, "R") {
					if err := effects.SourceDealsDamageToEachLegalTarget(2)(g, item); err != nil {
						return err
					}
				}
				if slices.Contains(info.Characteristic.Colors, "B") {
					return effects.DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
