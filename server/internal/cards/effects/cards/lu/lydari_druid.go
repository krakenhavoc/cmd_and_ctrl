package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lydari Druid — Creature — Druid {2}{G}, 2/2 (Astral, digital):
//
//	"When Lydari Druid enters, for each land on the battlefield, choose a basic
//	 land type at random. Those lands become the land types chosen this way.
//	 (This effect lasts indefinitely.)"
//
// Every land on the battlefield as the trigger resolves, anyone's, the Druid's
// controller's included, is given one basic land type drawn separately from the
// keyed pick stream, each of the five equally likely, in battlefield order. A
// land that becomes a basic land type loses its other land types and its
// abilities and has that type's mana ability (CR 305.7); the effect has no
// end but the land leaving the battlefield (a new object, CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e4afa53e-435e-4d0f-918b-e7b603c52f9c",
		Name:         "Lydari Druid",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Lydari Druid — each land becomes a random basic land type indefinitely", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, c := range g.BattlefieldCardsForEffect() {
					if !c.IsLand() {
						continue
					}
					kind := game.BasicLandTypes[effects.OldF092RandomBetween(g, item.Controller, item.SourceCardID, 0, len(game.BasicLandTypes)-1)]
					if err := (effects.ScopedEffectFor{
						Target:   c.InstanceID,
						Mods:     []game.Mod{game.SetBasicLandTypesMod(ctx.TextSubtypes(kind)...)},
						Duration: g.PinnedTo(game.IndefiniteDuration(), c.InstanceID),
						Label:    "Lydari Druid — becomes a " + kind,
					}).Apply(ctx.AsGroupMember()); err != nil {
						return err
					}
				}
				return nil
			}),
		},
	})
}
