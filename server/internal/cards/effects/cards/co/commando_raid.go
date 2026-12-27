package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Commando Raid — Instant {2}{R} (Onslaught, #5610):
//
//	"Until end of turn, target creature you control gains "When this creature
//	 deals combat damage to a player, you may have it deal damage equal to its
//	 power to target creature that player controls.""
//
// Presumed Dead's duration grant of a triggered ability: the granted trigger
// belongs to the creature (a source of its own) and lasts the turn. It is
// Mordant Dragon's damage trigger: the target is a creature the damaged player
// controls, chosen as the trigger goes on the stack and judged again as it
// resolves (CR 608.2b), the "may" asked as it resolves (CR 603.5), and the
// damage is the creature's power as it last existed if it has left
// (CR 608.2h).
//
// No simplification.
func init() {
	const grant = "commando-raid/damage"
	const label = "Commando Raid — have it deal damage equal to its power to target creature that player controls"
	effects.Register(effects.Spec{
		OracleID:     "3bd57758-00a6-4d49-b1fc-b14f8203da0b",
		Name:         "Commando Raid",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerCombatGrant},
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Triggered: []game.TriggeredAbility{
				effects.Optional(game.TriggeredAbility{
					Watches:     []game.EventKind{game.EventDealDamage},
					DamageWatch: game.DamageWatch{CombatOnly: true},
					AppliesTo:   effects.ThisDealtCombatDamageToAPlayer,
					TargetsFrom: effects.S82OldB458TargetCreatureThatPlayerControls,
					Key:         label,
					Effect: func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						amount := effects.SourcePowerNow(ctx)
						if amount <= 0 {
							return nil
						}
						for _, t := range ctx.LegalTargets() {
							return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: amount}.Apply(ctx)
						}
						return nil
					},
				}, label+"?"),
			},
			Text: "When this creature deals combat damage to a player, you may have it deal damage equal to its power to target creature that player controls.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			target, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.GrantAbilitiesFor{
				Target: target,
				Keys:   []string{grant},
				Label:  "Commando Raid — it deals damage equal to its power when it deals combat damage to a player",
			}.Apply(ctx)
		},
	})
}
