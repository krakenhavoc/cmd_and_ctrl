package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Parallel Evolution — Sorcery {3}{G}{G} (Torment, #5612):
//
//	"For each creature token on the battlefield, its controller creates a
//	 token that's a copy of that creature.
//	 Flashback {4}{G}{G}{G}"
//
// The creature tokens are fixed as the spell starts to resolve, so the
// copies are not themselves copied. Each controller's copies are one
// creation instruction (CreateTokenCopiesTogether), made in turn order
// from the caster, so a token-doubling replacement doubles every one of a
// controller's copies. Flashback is the shared alternative cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "963cfdbe-775c-4267-a617-66f10e9d7f4f",
		Name:             "Parallel Evolution",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Tokens: 1},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{4}{G}{G}{G}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			byController := map[uuid.UUID][]uuid.UUID{}
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.IsToken() && c.IsCreature() {
					byController[c.Controller] = append(byController[c.Controller], c.InstanceID)
				}
			}
			for _, p := range effects.PlayersInTurnOrderFrom(ctx.Game, item.Controller) {
				ids := byController[p]
				if len(ids) == 0 {
					continue
				}
				if err := (effects.CreateTokenCopiesTogether{Controller: p, Copies: ids}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
