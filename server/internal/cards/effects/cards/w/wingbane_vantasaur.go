package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wingbane Vantasaur — Creature — Dinosaur {2}{G}{G}, 4/5 (Alchemy):
//
//	"Reach
//	 When Wingbane Vantasaur enters, choose one —
//	 • Conjure a card named Savage Stomp into your hand.
//	 • Conjure a card named Naturalize into your hand."
//
// The conjured cards are real cards (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	enters := effects.WhenThisEnters("Wingbane Vantasaur — choose one",
		func(*game.Game, *game.StackItem) error { return nil })
	enters.Modes = effects.ChooseOne(
		effects.ModeDoing("Conjure a card named Savage Stomp into your hand.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error { return wingbaneStomp.Apply(ctx) }),
		effects.ModeDoing("Conjure a card named Naturalize into your hand.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error { return wingbaneNaturalize.Apply(ctx) }),
	)
	effects.Register(effects.Spec{
		OracleID:        "ab96c929-f855-40c2-b726-11c4a0ffb59e",
		Name:            "Wingbane Vantasaur",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered:       []game.TriggeredAbility{enters},
	})
}

var (
	wingbaneStomp      = effects.CheckConjure("Wingbane Vantasaur", effects.Conjure{Names: []string{"Savage Stomp"}, Zone: game.ZoneHand})
	wingbaneNaturalize = effects.CheckConjure("Wingbane Vantasaur", effects.Conjure{Names: []string{"Naturalize"}, Zone: game.ZoneHand})
)
