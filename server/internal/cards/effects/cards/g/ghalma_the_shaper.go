package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ghalma the Shaper — Legendary Creature — Elephant Artificer {1}{W}{W}, 3/3
// (Alchemy):
//
//	"Vigilance
//	 Whenever Ghalma the Shaper attacks, conjure a card named Tempered Steel
//	 into your hand, then create a 1/1 colorless Myr artifact creature token."
//
// One sentence, in order: the conjure, then the token. Tempered Steel is a
// real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bac5a457-22f7-457b-a3b6-300092472ff2",
		Name:            "Ghalma the Shaper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Ghalma the Shaper — conjure a card named Tempered Steel into your hand, then create a 1/1 colorless Myr artifact creature token",
				effects.Do(
					effects.CheckConjure("Ghalma the Shaper", effects.Conjure{Names: []string{"Tempered Steel"}, Zone: game.ZoneHand}),
					effects.CreateToken{Template: effects.TokenCard("1/1 colorless Myr artifact"), N: 1})),
		},
	})
}
