package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Cheetah Planet — Plane — Outside Mutter's Spiral (Doctor Who, #5473):
//
//	"When you planeswalk to The Cheetah Planet and at the beginning of your
//	 upkeep, put two +1/+1 counters on target non-Cat creature you control. It
//	 becomes a Cat in addition to its other types.
//	 Whenever chaos ensues, all Cats gain provoke until end of turn."
//
// The Cat type is Antarctic Research Base's Plant: pinned to the creature with
// no duration. The provoke grant reaches the Cats on the battlefield as the
// ability resolves (CR 611.2c), every player's, until end of turn.
//
// No simplification.
func init() {
	const provoke = "the-cheetah-planet/provoke"
	effects.Register(effects.Spec{
		OracleID:     "0c4679a1-f92f-44a9-9a44-066a137c8cd7",
		Name:         "The Cheetah Planet",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       provoke,
			Triggered: []game.TriggeredAbility{effects.Provoke()},
			Text:      "Provoke (Whenever this creature attacks, you may have target creature defending player controls untap and block it if able.)",
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("The Cheetah Planet — put two +1/+1 counters on target non-Cat creature you control; it becomes a Cat in addition to its other types",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					if err := (effects.AddCounter{Target: t, Kind: game.CounterPlusOne, N: 2}).Apply(ctx); err != nil {
						return err
					}
					return effects.ScopedEffectFor{
						Target:   t,
						Mods:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtype("Cat"))},
						Duration: g.PinnedTo(game.IndefiniteDuration(), t),
						Label:    "The Cheetah Planet — a Cat in addition to its other types",
					}.Apply(ctx)
				}),
				effects.TargetCreature("target non-Cat creature you control", effects.Not(effects.OfSubtype("Cat")), effects.YouControl())),
			effects.WheneverChaosEnsues("The Cheetah Planet — all Cats gain provoke until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.GrantAbilitiesFor{Match: effects.And(effects.Creature(), effects.OfSubtype("Cat")), Keys: []string{provoke}, Label: "The Cheetah Planet — provoke"}.Apply(ctx.AsGroupMember())
				}),
		},
	})
}
