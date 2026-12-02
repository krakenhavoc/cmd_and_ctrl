package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jade Idol — Artifact {4} (Champions of Kamigawa, #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, this artifact becomes a 4/4
//	 Spirit artifact creature until end of turn."
//
// Slumbering Tora's animation with a fixed size and a cast trigger: one
// until-end-of-turn record where layer 4 adds Creature and Spirit (it stays an
// artifact) and layer 7b sets the base power and toughness to 4/4. "This
// artifact" is pinned to the object it was (CR 400.7), and the effect ends in
// the cleanup step (CR 514.2).
//
// No simplification.
func init() {
	const label = "Jade Idol — becomes a 4/4 Spirit artifact creature until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "36b4daf5-6568-402b-a4f9-fe3ffddc847c",
		Name:         "Jade Idol",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return effects.ScopedEffectFor{
					Target: item.SourceCardID,
					Mods: append([]game.Mod{
						game.AddTypesMod("Creature"),
						game.AddSubtypesMod(ctx.TextSubtype("Spirit")),
					}, game.SetBasePTMods(4, 4)...),
					Duration: effects.DurationUntilEndOfTurn(ctx),
					Label:    label,
				}.Apply(ctx)
			}),
		},
	})
}
