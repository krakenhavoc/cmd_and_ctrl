package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Primal Forcemage — Creature — Elf Shaman {2}{G}, 2/2 (Time Spiral, #5596):
//
//	"Whenever another creature you control enters, that creature gets +3/+3
//	 until end of turn."
//
// Ambuscade Shaman's trigger and boost for creatures other than the Forcemage
// itself (EnteredCreatureGetsUntilEOT): the creature that entered gets +3/+3
// only while it is still on the battlefield as the ability resolves. Tokens
// count; creatures under an opponent's control do not.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0daed54c-ced9-4910-b62f-693f25190607",
		Name:         "Primal Forcemage",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.AnotherCreatureEnteredUnderYourControl,
				"Primal Forcemage — that creature gets +3/+3 until end of turn",
				effects.EnteredCreatureGetsUntilEOT("Primal Forcemage", 3, 3)),
		},
	})
}
