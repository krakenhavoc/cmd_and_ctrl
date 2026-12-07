package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mzed, Mercenary Leader — Legendary Creature — Human Mercenary {3}{R}, 4/2 (Unknown Event playtest):
//
//	"Mono Eminence — If Mzed is on the battlefield or in your command zone and your deck's color identity is mono-red,
//	 creatures you control have haste.
//	 At the beginning of your combat step, create a 1/1 red Mercenary creature token with "This creature can't block."
//	 Partner (You can have two commanders if both have partner.)"
//
// The haste grant is Fervor's layer-6 grant, declared for the battlefield and for the command zone (CR 113.6) and
// gated on a mono-red deck identity (effects.DeckColorIdentityIs). "The beginning of your combat step" is the
// beginning of combat on your turn. The Mercenary is a catalog token template because its can't-block clause is a
// static it always prints.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "762a51ac-4391-41f9-a88d-d8cb7af85d87",
		Name:            "Mzed, Mercenary Leader",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"partner"},
		Static: effects.MonoEminenceStatics("R",
			"Mono Eminence — creatures you control have haste.",
			effects.TribalKeywordGrant(effects.TribeFilter{YoursOnly: true}, "haste")),
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Mzed — create a 1/1 red Mercenary creature token with \"This creature can't block.\"",
				effects.Do(effects.CreateToken{Template: effects.MercenaryCantBlockToken(), N: 1})),
		},
		Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1},
	})
}
