package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rising Chicane — Artifact Land (Alchemy: Aetherdrift, S82 GAP7 f093,
// #6479):
//
//	"If you were the starting player, this land enters tapped.
//	 Start your engines!
//	 {T}: Add {C}.
//	 Max speed — At the beginning of combat on your turn, this land becomes
//	 a 2/2 Construct creature in addition to its other types until end of
//	 turn."
//
// The entry replacement reads game.StartingSeat as the land enters
// (CR 614.1c); the max-speed trigger is a beginning-of-combat trigger that
// checks the speed as the event is read and animates only while this is
// still the same permanent (CR 400.7), adding the Creature type, the
// Construct subtype and a 2/2 base until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "27c2fa16-2f86-4c54-bdc0-d13850e3b717",
		Name:            "Rising Chicane",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{effects.StartYourEngines},
		Replacements: []game.ReplacementEffect{
			effects.EntersTappedUnless(func(g *game.Game, src *game.Card) bool {
				return !effects.OldF093WasStartingPlayer(g, src.Controller)
			}),
		},
		ManaAbilities: []effects.ManaAbility{
			{Cost: effects.ManaAbilityCost{Tap: true}, Produced: "{C}", Label: "{T}: Add {C}."},
		},
		Triggered: []game.TriggeredAbility{
			effects.MaxSpeedTrigger(effects.AtBeginningOfYourCombat("Rising Chicane — this land becomes a 2/2 Construct creature until end of turn",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.BecomeCreatureUntilEOT{
						Types:        []string{"Creature"},
						Subtypes:     []string{"Construct"},
						SetPower:     2,
						SetToughness: 2,
						Label:        "Rising Chicane — a 2/2 Construct creature until end of turn",
					}.Apply(ctx)
				})))),
		},
	})
}
