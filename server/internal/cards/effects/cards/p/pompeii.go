package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Pompeii — Plane — Earth (Doctor Who, #5473):
//
//	"When you planeswalk to Pompeii and at the beginning of your upkeep, put
//	 an eruption counter on it.
//	 Whenever you roll a blank on the planar die, scry 2. Then put an eruption
//	 counter on Pompeii.
//	 When chaos ensues, Pompeii deals damage to each creature and each player
//	 equal to the number of eruption counters on Pompeii. Each player
//	 sacrifices a land of their choice. Then planeswalk."
//
// The counters are on the face-up plane itself (PutCountersOnFaceUpPlanarCard
// ForEffect, as Aplan Mortarium's). The damage is dealt by the plane, all at
// once; the lands are an edict (each player chooses their own), and the
// planeswalk is the edict's keyed "then", so it happens after every land has
// gone (CR 701.31a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5dc1deab-ce04-45c0-a4ff-c526a948e500",
		Name:         "Pompeii",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 2},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Pompeii — put an eruption counter on it", pompeiiCounter),
			{
				Watches: []game.EventKind{game.EventRollDie}, Key: "Pompeii — whenever you roll a blank on the planar die, scry 2, then put an eruption counter on it",
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.PlanarFace == game.PlanarFaceBlank && ev.Actor == source.Controller
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					if err := (effects.Scry{Player: item.Controller, N: 2}).Apply(effects.NewContext(g, item)); err != nil {
						return err
					}
					return pompeiiCounter(g, item)
				},
			},
			effects.TriggerEdict(effects.WheneverChaosEnsues("Pompeii — deals damage to each creature and each player equal to its eruption counters; each player sacrifices a land; then planeswalk",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					// The plane's own counters, or those of the permanent
					// the row is lent to (Polis the Planeshifter).
					n := g.CountersOnPlanarSourceForEffect(item.SourceCardID, pompeiiEruption)
					if n > 0 {
						if err := effects.DamageEachMatchingAndEachPlayerThen(ctx, effects.Creature(), n, effects.RecipientThen{}); err != nil {
							return err
						}
					}
					return effects.EachPlayerSacrifices{Match: effects.Land(), Label: "a land", Keyed: pompeiiThenPlaneswalk}.Apply(ctx)
				})),
		},
	})
}

const pompeiiEruption = "eruption"

func pompeiiCounter(g *game.Game, item *game.StackItem) error {
	g.PutCountersOnFaceUpPlanarCardForEffect(item.SourceCardID, pompeiiEruption, 1)
	return nil
}

var pompeiiThenPlaneswalk = effects.RegisterEdictThen("run/pompeii-planeswalk", func(ctx *effects.Context, _ game.PromptedSacrifices) error {
	return ctx.Game.PlaneswalkForEffect(ctx.Controller())
})
