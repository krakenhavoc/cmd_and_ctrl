package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Landlore Navigator — Creature — Orc Pirate {1}{U}, 2/1 (Alchemy):
//
//	"Whenever Landlore Navigator attacks, create a Map token.
//	 At the beginning of your end step, if two or more artifacts entered
//	 the battlefield under your control this turn, conjure a card named
//	 Thieving Magpie onto the battlefield."
//
// The end-step trigger is an intervening "if" (CR 603.4) read off the
// turn's entry tally (Spider-UK's), checked as the end step begins and as
// the trigger resolves; tokens count. The conjured Magpie is a real card
// (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "488aa31f-c8fa-4f28-9412-7d31578d4533",
		Name:         "Landlore Navigator",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Landlore Navigator — create a Map token",
				effects.Do(effects.CreateToken{Template: effects.MapToken(), N: 1})),
			effects.InterveningIfYou("two or more artifacts entered the battlefield under your control this turn", landloreTwoArtifacts,
				effects.AtYourEndStep("Landlore Navigator — conjure a card named Thieving Magpie onto the battlefield",
					effects.Do(effects.CheckConjure("Landlore Navigator",
						effects.Conjure{Names: []string{"Thieving Magpie"}, Zone: game.ZoneBattlefield})))),
		},
	})
}

func landloreTwoArtifacts(g *game.Game, you uuid.UUID) bool {
	return g.EnteredWithCardTypeThisTurn(you, "artifact") >= 2
}
