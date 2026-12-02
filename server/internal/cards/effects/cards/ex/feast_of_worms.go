package cardsex

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Feast of Worms — Sorcery — Arcane {3}{G}{G} (Champions of Kamigawa, S82
// #5603):
//
//	"Destroy target land. If that land was legendary, its controller
//	 sacrifices another land of their choice."
//
// Legendary and the controller are read before the destruction, as the land
// last existed on the battlefield (CR 608.2h). The sacrifice is "another land"
// of that controller's choice, so the destroyed land (which may have
// survived, being indestructible or regenerated) is not among the choices; a
// controller with no other land sacrifices nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "905889fb-a123-4f7a-afc6-b4c6ccac9105",
		Name:         "Feast of Worms",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPermanent("target land", effects.Land()),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			land, ok := ctx.Game.LookupCardForEffect(id)
			if !ok {
				return nil
			}
			// Legendary and the controller are read before the destruction;
			// the sacrifice rides the destruction's continuation, so it
			// comes after a replacement prompt has settled, and it does not
			// depend on the land having been destroyed ("if that land was
			// legendary").
			var carry []uuid.UUID
			if land.IsLegendary() && ctx.Game.PlayerByIDForEffect(land.Controller) != nil {
				carry = []uuid.UUID{land.Controller, id}
			}
			return ctx.Game.DestroyPermanentsKeyedForEffect([]uuid.UUID{id}, effects.WithCarry(ctx.ItemTail(feastOfWormsSacrifice), carry...))
		},
	})
}

// feastOfWormsSacrifice is "its controller sacrifices another land of their
// choice", once the destruction has settled: Carry is the controller and the
// destroyed land (which is not "another" land, and may have survived), empty
// when the land was not legendary. An on-disk key: never renamed, never reused.
var feastOfWormsSacrifice = effects.CardTail("then/s82-old-d108-feast-of-worms-sacrifice", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) < 2 {
		return nil
	}
	controller, destroyed := o.Tail.Carry[0], o.Tail.Carry[1]
	ctx.Game.PlayerSacrificesForEffect(ctx.Source(), controller,
		effects.SacrificeSpec("another land", func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
			return c.IsLand() && c.InstanceID != destroyed
		}), "Feast of Worms — sacrifice another land")
	return nil
})
