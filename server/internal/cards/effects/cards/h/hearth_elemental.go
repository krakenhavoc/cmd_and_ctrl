package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hearth Elemental // Stoke Genius — Creature — Elemental {5}{R}, 4/5 //
// Sorcery — Adventure {1}{R} (Wilds of Eldraine, #4471):
//
//	Hearth Elemental — "This spell costs {X} less to cast, where X is the
//	 number of cards in your graveyard that are instant cards, sorcery
//	 cards, and/or have an Adventure."
//	Stoke Genius — "Discard your hand, then draw two cards. (Then exile
//	 this card. You may cast the creature later from exile.)"
//
// Both faces register under the Adventure keyspace (the bare oracle ID and
// "#1"). The discount is Chitin Gravestalker's: counted as the cost is
// determined (CR 601.2f) over the caster's graveyard, reducing generic
// mana only, each card once (effects.Std54InstantSorceryOrAdventure) and never itself (CR 601.2a, #9405).
// Stoke Genius discards the whole hand, which takes every card with no
// choice (Change of Fortune), then draws two.
//
// No simplification.
const HearthElementalOracleID = "f01cf0c5-0ac6-4ad3-8642-dd21c8e8563e"

func init() {
	effects.Register(effects.Spec{
		OracleID:     HearthElementalOracleID,
		Name:         "Hearth Elemental",
		Completeness: effects.CompletenessFull,
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(effects.CountCardsInYourGraveyard(func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
				return effects.Std54InstantSorceryOrAdventure(c)
			}), "This spell costs {X} less to cast, where X is the number of cards in your graveyard that are instant cards, sorcery cards, and/or have an Adventure."),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     HearthElementalOracleID + "#1",
		Name:         "Stoke Genius",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2},
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				_, err := effects.DiscardWholeHand(ctx.Game, ctx.Controller())
				return err
			}),
			effects.Instruction(effects.DrawCards{N: 2}.Apply),
		),
	})
}
