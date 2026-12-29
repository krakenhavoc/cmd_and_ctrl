package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thrashing Mudspawn — Creature — Beast {3}{B}{B}, 4/4 (Onslaught, S82, #5610):
//
//	"Whenever this creature is dealt damage, you lose that much life.
//	 Morph {1}{B}{B}"
//
// Mogg Maniac's trigger waiting for the damage to finish, so the total dealt
// together is "that much" (CR 120.3, CR 510.2); the controller loses that much
// life (a life loss, not damage). The face-down cast and the turn-up are the
// keyword's.
//
// No simplification.
func init() {
	const key = "Thrashing Mudspawn — you lose that much life"
	effects.Register(effects.Spec{
		OracleID:         "7f67b8e0-fbbd-48ef-989d-690d44b70304",
		Name:             "Thrashing Mudspawn",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{B}{B}")},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{DealtToSelfOnly: true}, // #9896
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B35SelfWasDealtDamage(ev, source)
			},
			Key:        key,
			AtBatchEnd: effects.ThatMuchDamage(),
			Effect:     effects.LoseLifeEqualToDamageDealtToThis,
		}},
	})
}
