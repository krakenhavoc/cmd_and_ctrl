package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Emporium Thopterist — Creature — Vedalken Artificer {1}{U}, 1/1 (Alchemy):
//
//	"Thopters you control get +2/+0.
//	 At the beginning of your upkeep, conjure a card named Ornithopter into
//	 your hand."
//
// A layer 7c anthem over the controller's Thopters (Murmuration's shape),
// the type read through the source's text (CR 612.2). Ornithopter is a real
// conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a178d2de-3f1b-4e98-b657-003dff6a9171",
		Name:         "Emporium Thopterist",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.B16Anthem(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller &&
					target.HasSubtype(source.TextSubtype("Thopter"))
			}, 2, 0),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Emporium Thopterist — conjure a card named Ornithopter into your hand",
				effects.Do(effects.CheckConjure("Emporium Thopterist",
					effects.Conjure{Names: []string{"Ornithopter"}, Zone: game.ZoneHand}))),
		},
	})
}
