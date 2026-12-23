package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cinnamon, Seasoned Steed — Legendary Artifact Creature — Food Horse {1},
// 1/1 (Unknown Event, S82 gap7 f054, #6479):
//
//	"Other Food creatures you control have horsemanship. (They can't be
//	 blocked except by creatures with horsemanship.)
//	 At the beginning of your combat step, you may put a +1/+1 counter on
//	 target noncreature Food you control. If you do, it becomes a 0/0 Knight
//	 creature in addition to its other types.
//	 {2}, {T}, Sacrifice Cinnamon, Seasoned Steed: You gain 3 life."
//
// Rootwise Survivor's shape: the counter goes on first, through the CR 614
// placement window, then the Food becomes a 0/0 Knight creature with no
// duration (CR 611.2a), pinned to that object so it ends if the Food leaves
// (CR 400.7). The Food is a creature afterwards, so it is no longer a legal
// target, and is itself one of the "other Food creatures" the static helps.
//
// No simplification.
func init() {
	otherFoodCreatures := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return effects.OtherCreaturesYouControl(target, g, source) && effects.FoodFor(g, source.Controller, *target)
	}
	effects.Register(effects.Spec{
		OracleID:     "b6f27e98-6c12-453c-8321-891f2f7c2bbb",
		Name:         "Cinnamon, Seasoned Steed",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.Labelled(effects.B16GrantKeywords(otherFoodCreatures, "horsemanship"), "Other Food creatures you control have horsemanship."),
		},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.AtBeginningOfYourCombat("Cinnamon, Seasoned Steed — put a +1/+1 counter on target noncreature Food you control; it becomes a 0/0 Knight creature",
				effects.Do(
					effects.Instruction(func(ctx *effects.Context) error {
						if id, ok := effects.B16FirstLegalTargetCard(ctx); ok {
							return effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
						}
						return nil
					}),
					effects.Instruction(func(ctx *effects.Context) error {
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						mods := append([]game.Mod{game.AddTypesMod("Creature"), game.AddSubtypesMod(ctx.TextSubtype("Knight"))},
							game.SetBasePTMods(0, 0)...)
						return effects.ScopedEffectFor{
							Target:   id,
							Mods:     mods,
							Duration: game.IndefiniteDuration(),
							Label:    "Cinnamon, Seasoned Steed — becomes a 0/0 Knight creature in addition to its other types",
						}.Apply(ctx)
					}),
				)),
				effects.TargetPermanent("target noncreature Food you control", effects.HasSubtype("Food"), effects.Not(effects.Creature()), effects.YouControl())),
				"Cinnamon, Seasoned Steed — put a +1/+1 counter on a noncreature Food you control?"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Sacrifice Cinnamon, Seasoned Steed: You gain 3 life.",
			Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 3},
			Cost:    game.AbilityCost{Mana: "{2}", Tap: true, SacrificeSelf: true},
			Effect:  effects.Do(effects.GainLife{Amount: 3}),
		}},
	})
}
