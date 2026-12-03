package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Izzet Polarizer — Creature — Lizard Wizard {U}{R}, 2/1 (Alchemy):
//
//	"When Izzet Polarizer dies, conjure a card named Ionize or a card named
//	 Electrolyze into your hand. (Your choice is not revealed to other
//	 players.)"
//
// The choice is made as the ability resolves, in a private prompt to its
// controller, and a card conjured into a hand is hidden from the other
// players, so the choice is not revealed. Both are real conjured cards (ADR
// 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8418af3b-61fe-43c1-8aae-1107224b6bde",
		Name:         "Izzet Polarizer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Izzet Polarizer — conjure a card named Ionize or a card named Electrolyze into your hand",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PickOption{
						Question: "Izzet Polarizer — conjure a card named Ionize or a card named Electrolyze?",
						Options:  []game.ChoiceOption{{Label: "Ionize"}, {Label: "Electrolyze"}},
						ThenKey:  izzetPolarizerChosen,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var izzetPolarizerNames = []string{"Ionize", "Electrolyze"}

var izzetPolarizerConjures = [2]effects.Conjure{
	effects.CheckConjure("Izzet Polarizer", effects.Conjure{Names: []string{"Ionize"}, Zone: game.ZoneHand}),
	effects.CheckConjure("Izzet Polarizer", effects.Conjure{Names: []string{"Electrolyze"}, Zone: game.ZoneHand}),
}

// izzetPolarizerChosen conjures the chosen card. Nobody chose (the controller
// left the game): nothing happens. An on-disk key.
var izzetPolarizerChosen = effects.OptionPickThen("option-pick/gap7-f034-izzet-polarizer", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil || r.Index < 0 || r.Index >= len(izzetPolarizerNames) {
		return nil
	}
	return izzetPolarizerConjures[r.Index].Apply(ctx)
})
