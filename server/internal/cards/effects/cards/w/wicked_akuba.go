package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wicked Akuba — Creature — Spirit {B}{B}, 2/2 (Champions of Kamigawa, S82 OLD
// gap batch d121, #5603):
//
//	"{B}: Target player dealt damage by this creature this turn loses 1 life."
//
// The target clause is judged against this object (TargetSpec.DealtDamageBySource,
// any damage, combat or not): the legal set, the announce check and the
// resolution re-check are one answer, from the turn's record of which objects
// dealt damage to which player. A Wicked Akuba that left and came back is a new
// object that dealt none (CR 400.7). Life loss, not damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1cc00abb-b130-48a2-95f9-f1f986cd75d4",
		Name:         "Wicked Akuba",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}: Target player dealt damage by this creature this turn loses 1 life.",
			Cost:    effects.ManaCost("{B}"),
			Targets: effects.DealtDamageBySource(effects.TargetPlayer("target player dealt damage by this creature this turn")),
			Effect:  effects.TargetPlayerLosesOneLife,
		}},
	})
}
