package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Afterlife Insurance — Instant {1}{W/B} (Ravnica: Clue Edition):
//
//	"Creatures you control gain afterlife 1 until end of turn. Draw a card."
//
// Whisperwood Elemental's mass grant: every creature its controller controls
// as the spell resolves (CR 611.2c) gains the afterlife trigger (CR 702.135a,
// Tithe Taker's dies-trigger shape) until end of turn; a creature that enters
// later gets nothing.
//
// No simplification.
const afterlifeInsuranceAfterlife = "afterlife-insurance/afterlife-1"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "05501e88-d4c3-4474-92a9-c02ab15b107b",
		Name:         "Afterlife Insurance",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerSurvive},
		Grants: []effects.AbilityGrant{{
			Key: afterlifeInsuranceAfterlife,
			Triggered: []game.TriggeredAbility{
				// #8834: the granted row declares the Spirit it leaves.
				effects.TriggerWithPurpose(effects.WhenThisDies("Afterlife Insurance — afterlife 1: create a 1/1 white and black Spirit creature token with flying",
					effects.Do(effects.CreateToken{Template: effects.KayasGuileSpirit(), N: 1})),
					game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "flying"}),
			},
			Text: "Afterlife 1 (When this creature dies, create a 1/1 white and black Spirit creature token with flying.)",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.Controller != ctx.Controller() || !c.IsCreature() {
					continue
				}
				if err := (effects.GrantAbilitiesFor{
					Target: c.InstanceID,
					Keys:   []string{afterlifeInsuranceAfterlife},
					Label:  "Afterlife Insurance — afterlife 1 until end of turn",
				}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
	})
}
