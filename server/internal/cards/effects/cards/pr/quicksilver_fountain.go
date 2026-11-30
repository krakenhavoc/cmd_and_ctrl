package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quicksilver Fountain — Artifact {3} (Mirage, #5606):
//
//	"At the beginning of each player's upkeep, that player puts a flood
//	 counter on target non-Island land they control of their choice. That
//	 land is an Island for as long as it has a flood counter on it.
//	 At the beginning of each end step, if all lands on the battlefield are
//	 Islands, remove all flood counters from them."
//
// The Fountain's controller controls the trigger, but the upkeep player
// chooses its target (OfThatPlayersChoice, Oath of Druids' seam), from the
// non-Island lands they control; the trigger is removed from the stack at
// no such land (CR 603.3d). The counter and the land type are one step:
// the land BECOMES an Island, not an extra type (CR 305.7: it loses its
// other land types and the abilities those types gave) for as long as it
// has a flood counter (CR 611.2b, ADR 0109 §2). The end-step ability is an
// intervening "if" (CR 603.4): it triggers only when every land on the
// battlefield is an Island, as the layered view reads it, and is rechecked
// as it resolves. It then removes every flood counter from every land, which
// ends each land's Island effect.
//
// No simplification.
func init() {
	const name = "Quicksilver Fountain"
	effects.Register(effects.Spec{
		OracleID:     "0e7cf14a-6149-4ba9-b3f5-c5faf9f772bc",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.AtEachUpkeep(name+" — that player puts a flood counter on target non-Island land they control; it is an Island while it has one",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						return effects.CounterThenWhileItHasIt(ctx, effects.FirstLegalBattlefieldTarget(ctx), "flood",
							name+" — an Island for as long as it has a flood counter",
							game.SetBasicLandTypesMod(ctx.TextSubtypes("Island")...))
					}),
				effects.TheyControl(effects.OfThatPlayersChoice(
					effects.TargetPermanent("target non-Island land they control of their choice", effects.Land(), effects.Not(effects.HasSubtype("Island"))))),
			),
			effects.InterveningIf(quicksilverFountainAllIslands,
				effects.On(game.EventBeginEndStep, effects.OldB786EachEndStepBegan,
					name+" — remove all flood counters from the lands", func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						for _, c := range g.BattlefieldCardsForEffect() {
							if !c.IsLand() || c.Counters["flood"] <= 0 {
								continue
							}
							if err := (effects.AddCounter{Target: c.InstanceID, Kind: "flood", N: -c.Counters["flood"]}).Apply(ctx.AsGroupMember()); err != nil {
								return err
							}
						}
						return nil
					})),
		},
	})
}

var quicksilverFountainAllIslands = effects.CondBoard{
	Name: "all lands on the battlefield are Islands",
	Test: func(ctx *effects.Context) bool {
		island := ctx.TextSubtypes("Island")
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			if !c.IsLand() {
				continue
			}
			isIsland := false
			for _, word := range island {
				isIsland = isIsland || c.HasSubtype(word)
			}
			if !isIsland {
				return false
			}
		}
		return true
	},
}
