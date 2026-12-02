package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gustcloak Cavalier — Creature — Human Knight {3}{W}{W}, 2/2 (Time Spiral,
// S82 OLD gap batch d096, #5596):
//
//	"Flanking
//	 Whenever this creature attacks, you may tap target creature.
//	 Whenever this creature becomes blocked, you may untap this creature and
//	 remove it from combat."
//
// Flanking is the engine keyword trigger. The attack trigger is Alaborn
// Cavalier's (target chosen as it goes on the stack, the "may" asked as it
// resolves, CR 603.5) and the blocked trigger Gustcloak Sentinel's (once per
// attacker that becomes blocked; accepting untaps it and removes it from combat
// while it is still the object that triggered, CR 400.7).
//
// No simplification.
func init() {
	const name = "Gustcloak Cavalier"
	effects.Register(effects.Spec{
		OracleID:        "2e818d7e-169c-4909-969e-42e9f5d5c08a",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flanking"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.Optional(effects.On(game.EventAttack, effects.ThisAttacked,
					name+" — you may tap target creature", effects.TapTheFirstLegalTarget),
					name+" — tap target creature?"),
				effects.TargetCreature("target creature"),
			),
			effects.Optional(effects.On(game.EventBecomesBlocked, effects.ThisBecameBlockedEvent,
				name+" — you may untap it and remove it from combat",
				effects.OldD096UntapAndRemoveFromCombat),
				name+" — untap it and remove it from combat?"),
		},
	})
}
