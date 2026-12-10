package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rule with an Even Hand — Conspiracy (Mystery Booster 2 playtest, S82 GAP11
// k007, seam S11-07, #6479):
//
//	"(Start the game with this conspiracy face up in the command zone.)
//	 You can't attack with an odd number of creatures.
//	 Whenever you attack, double target creature's power until end of turn."
//
// A face-up conspiracy (CR 315.5, ADR 0227): it starts the game in its
// owner's command zone and works from there. The restriction is the catalog
// rule CantAttackWithOddNumber, a restriction on the whole declaration (CR
// 508.1c): the owner's declaration is refused at the checkpoint while it is
// an odd number of creatures (zero is even), CR 508.1d requirements are
// obeyed as far as an even declaration allows, and a staged attacker can be
// taken back (undeclare_attacker) to make it even. "Whenever you attack" is
// Mr. Orfeo, the Boulder's trigger: once per declaration, any target
// creature, its power doubled as the trigger resolves (CR 701.10b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                "23a31434-6923-47bb-9d6e-ae774573116e",
		Name:                    "Rule with an Even Hand",
		Completeness:            effects.CompletenessFull,
		CantAttackWithOddNumber: true,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouAttackDoubleTargetCreaturesPower("Rule with an Even Hand"),
		},
	})
}
