package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Call Up Emrakul to Help — Instant {7} (Unknown Event, S82 gap7 f053,
// #6479):
//
//	"Kicker {6}
//	 Exile target nonland permanent. Create a 1/1 colorless Eldrazi Scion
//	 creature token. It has "Sacrifice this creature: Add {C}." If Call Up
//	 Emrakul to Help was kicked, instead create a token that's a copy of
//	 Emrakul, the Promised End."
//
// The copy is built from Emrakul's printed record (conjurable_cards.go, the
// engine's Oracle card reference), so the token carries the catalog card's
// own abilities. A spell whose one target is illegal as it resolves does
// nothing (CR 608.2b), so neither token is made then.
//
// No simplification.
func init() {
	effects.CheckNamedCardCopies("Call Up Emrakul to Help", []string{"Emrakul, the Promised End"})
	effects.Register(effects.Spec{
		OracleID:      "2f55eccf-39d6-471f-805a-f4206fecc4e8",
		Name:          "Call Up Emrakul to Help",
		Completeness:  effects.CompletenessFull,
		OptionalCosts: []game.AdditionalCost{effects.Kicker("{6}")},
		Targets:       effects.TargetPermanent("target nonland permanent", effects.Nonland()),
		Purpose:       game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.ExileTarget{Target: id}).Apply(ctx); err != nil {
				return err
			}
			if ctx.WasKicked() {
				tmpl, found := game.ConjurableTemplate("Emrakul, the Promised End")
				if !found {
					return nil
				}
				return effects.CreateTokenCopies(ctx, ctx.Controller(), effects.TokenCopyTemplateFromCard(tmpl), 1)
			}
			return effects.CreateToken{Template: effects.B28EldraziScionToken(), N: 1}.Apply(ctx)
		},
	})
}
