package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tornellan Protector — Creature — Cleric {2}{W}, 1/2 (Shadows of the
// Dark Ages, S82 S9-20, #6479):
//
//	"{T}: Until end of turn, each time damage is dealt to target creature
//	 or player, prevent X of that damage, where X is a number from 1 to 3
//	 chosen at random each time."
//
// One preventFromSource shield over the target (a pinned creature, or the
// player), from any source, until end of turn, with an amount per damage
// event rather than a charge (game.DamageShield.EachRandomUpTo, CR 615.10):
// each event the shield meets draws its own X from 1 to 3, and the shield
// is never used up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a232b511-b521-47e6-a3b7-e4eff0392c22",
		Name:         "Tornellan Protector",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Until end of turn, each time damage is dealt to target creature or player, prevent X of that damage, where X is a number from 1 to 3 chosen at random each time.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent},
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreatureOrPlayer("target creature or player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ts := effects.NewContext(g, item).LegalTargets()
				if len(ts) == 0 {
					return nil
				}
				s := game.DamageShield{
					EffectSource:   item.SourceCardID,
					Controller:     item.Controller,
					EachRandomUpTo: 3,
					Label:          "Tornellan Protector: prevent 1 to 3 of each damage",
				}
				if ts[0].Kind == game.TargetPlayer {
					s.ProtectPlayer = ts[0].ID
				} else {
					s.ProtectPermanent = ts[0].ID
				}
				g.PreventDamageFromSourceThisTurnForEffect(s)
				return nil
			},
		}},
	})
}
