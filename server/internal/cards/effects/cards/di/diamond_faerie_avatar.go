package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Diamond Faerie Avatar — Vanguard (MTGO Vanguard, hand +0, life +5):
//
//	"{S}: Target creature you control gets +1/+1 until end of turn."
//
// An activated ability of a vanguard, activated from its owner's command
// zone (CR 902.7, ADR 0232). {S} is one mana from a snow source (CR
// 107.4h). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ccec9306-f1c0-4c24-89c0-40163ba22e66",
		Name:         "Diamond Faerie Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{S}: Target creature you control gets +1/+1 until end of turn.",
			Zones:   effects.VanguardZone,
			Purpose: effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1)), game.AnswerPump),
			Cost:    effects.ManaCost("{S}"),
			Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect:  effects.BoostTargetUntilEOT("Diamond Faerie Avatar — +1/+1", 1, 1),
		}},
	})
}
