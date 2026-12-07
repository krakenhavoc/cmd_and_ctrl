package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fountainport Charmer — Creature — Frog Bard {1}{G}, 2/3 (Alchemy:
// Bloomburrow, S82 GAP8 g005, #6479):
//
//	"Offspring {2}
//	 When Fountainport Charmer enters, creature cards in your hand
//	 perpetually gain "This spell costs {1} less to cast.""
//
// Offspring is Rust-Shield Rampager's; the token copy has the enters
// trigger too, as any copy does. The reduction is S7-04's perpetual cost
// change on every creature card in the hand as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "d1352515-228e-4cab-8db7-d9e3b2b58054",
		Name:          "Fountainport Charmer",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.Offspring("{2}")},
		Triggered: []game.TriggeredAbility{
			effects.OffspringToken("Fountainport Charmer"),
			effects.WhenThisEnters("Fountainport Charmer — creature cards in your hand perpetually gain \"This spell costs {1} less to cast.\"",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.Gap8HandCardsPerpetuallyCostLess(ctx, ctx.Controller(), effects.Gap7CreatureCard, 1)
				}))),
		},
	})
}
