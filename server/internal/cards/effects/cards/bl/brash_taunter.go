package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Brash Taunter — Creature — Goblin {4}{R}, 1/1:
//
//	"Indestructible
//	 Whenever this creature is dealt damage, it deals that much damage
//	 to target opponent.
//	 {2}{R}, {T}: This creature fights another target creature."
//
// Indestructible rides PrintedKeywords. The trigger is Screaming
// Nemesis's shape (b35SelfWasDealtDamage) with Wrathful Red Dragon's
// body (damagedCreatureReflectsChosenAmount) aimed at "target
// opponent": the controller picks the opponent as the trigger goes on
// the stack, and the Taunter, as the source, deals the event's amount
// on resolution. Its colour and keywords are what a prevention or
// lifelink check sees.
//
// The fight is Polukranos's (b30SourceFightsFirstLegalTarget): each
// deals damage equal to its power to the other (CR 701.14), and a
// Taunter that has left the battlefield fights nothing. A Taunter
// damaged by the fight reflects that damage too, since it triggers on
// any damage.
//
// The engine emits one damage event per SOURCE, so the trigger waits for
// the damage to finish (AtBatchEnd, ThatMuchDamage) and reflects the
// TOTAL the Taunter was dealt at the same time, as printed (CR 120.3, CR 510.2).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3e41648f-c5a9-4b26-b97e-8176fe5e9c85",
		Name:            "Brash Taunter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"indestructible"},
		Triggered: []game.TriggeredAbility{{
			Watches:       []game.EventKind{game.EventDealDamage},
			DamageWatch:   game.DamageWatch{DealtToSelfOnly: true}, // #9896
			DamagedPayoff: true,
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.B35SelfWasDealtDamage(ev, source)
			},
			Targets:    effects.TargetPlayer("target opponent", effects.Opponent()),
			Key:        "Brash Taunter — it deals that much damage to target opponent",
			Purpose:    effects.ForTargets(effects.ThatMuchDamageToTarget(0)), // #9418
			AtBatchEnd: effects.ThatMuchDamage(),
			Effect:     effects.DamagedCreatureReflectsChosenAmount,
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{R}, {T}: This creature fights another target creature.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.Plus(effects.ManaCost("{2}{R}"), effects.TapCost()),
			Targets: effects.Another(effects.TargetCreature("another target creature")),
			Effect:  effects.B30SourceFightsFirstLegalTarget,
		}},
	})
}
