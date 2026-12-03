package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glorifying Verse — Enchantment {W/B} (Alchemy):
//
//	"Exalted
//	 Repartee — Whenever you cast an instant or sorcery spell that targets a
//	 creature, conjure a card named Glorifying Verse into your hand."
//
// Exalted is printed (CR 702.83). Repartee is an ability word (CR 207.2c):
// the trigger reads the cast spell's announced targets, as Inkling Mascot's
// does. The conjured Verse is a real card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "87330f08-07a2-4703-9535-f9c1cd546106",
		Name:            "Glorifying Verse",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"exalted"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.InformedInkwrightCast,
				"Glorifying Verse — Repartee: conjure a card named Glorifying Verse into your hand",
				effects.Do(effects.CheckConjure("Glorifying Verse",
					effects.Conjure{Names: []string{"Glorifying Verse"}, Zone: game.ZoneHand}))),
		},
	})
}
