package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Valgavoth, the Lifeline — Legendary Creature — Insect Angel {2}{W}, 2/4
// (Alchemy: Reality Fracture, S82 seam S8-09, #6479):
//
//	"Flying
//	 Whenever you gain life, creature cards in your hand and graveyard
//	 perpetually get +1/+1.
//	 As long as you've gained life this turn, you may cast creature spells
//	 from your graveyard. If you cast a spell this way, that creature enters
//	 with a finality counter on it."
//
// The trigger is Laezel's perpetual pump over the creature cards in both
// zones as it resolves (perpetual.go). The cast is Leonardo, Sewer Samurai's
// standing graveyard permission (ADR 0066) with its finality-counter rider
// (CastPermission.EntersWithCounterKind), gated on the controller's life
// gained this turn (CastPermissionGate.Condition, read from the turn tally
// on every query), so it opens the moment life is gained and closes as the
// turn ends. A creature cast from the graveyard by its own text or another
// permission is not cast "this way" and gets no counter.
//
// No simplification.
func init() {
	const name = "Valgavoth, the Lifeline"
	effects.Register(effects.Spec{
		OracleID:        "81d8ba71-5412-4830-b0f7-cee52b1c0051",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouGainLife("Valgavoth, the Lifeline — creature cards in your hand and graveyard perpetually get +1/+1",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PerpetuallyPumpHandAndGraveyardCreatures(effects.NewContext(g, item), 1, 1)
				}),
		},
		GatedCastPermissions: []game.CastPermissionGate{{
			Permission: game.CastPermission{
				Zone:                  game.ZoneGraveyard,
				CastOnly:              true,
				Filter:                game.PermissionFilter{CreatureOnly: true},
				EntersWithCounterKind: game.CounterFinality,
				EntersWithCounters:    1,
				Label:                 "Cast a creature spell from your graveyard; it enters with a finality counter (" + name + ")",
			},
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				return g.TurnTallyFor(controller).LifeGained > 0
			},
		}},
	})
}
