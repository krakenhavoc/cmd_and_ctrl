package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elvish Impersonation Contest — Phenomenon (Unknown Event playtest):
//
//	"When you encounter this phenomenon, each player creates an Elvish
//	 Impersonators token. You become the monarch. (It's a green Elf
//	 creature with "As this creature enters, roll a six-sided die twice.
//	 Its base power becomes the first result and its base toughness becomes
//	 the second result." and flavor text "Uh-hunh.")
//	 (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (ADR 0216 slice 5); "you" is the planar controller, and the
// walk away is the engine's (CR 704.6f). This token is the one this
// phenomenon's reminder text describes in full (S82 seams S8-36 and S9-01,
// Q18 (a)): named Elvish Impersonators, green, an Elf creature, no mana cost
// (unlike the plane's {3}{G} one), with S8-05's entry roll. Its flavor text
// is not a characteristic and does nothing (CR 207.2). Each player creates
// one under their own control, in APNAP order, then the planar controller
// becomes the monarch.
//
// No simplification.
func init() {
	const oracle = "55e61466-eda1-4079-95e7-05cf3a20f48f"
	token := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug:         "elvish-impersonation-contest-phenomenon-impersonators",
		Card:         game.Card{Name: elvishImpersonatorsName, TypeLine: "Token Creature — Elf", Colors: []string{"G"}},
		Text:         elvishImpersonatorsRollText,
		Replacements: []game.ReplacementEffect{elvishImpersonatorsRoll()},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Elvish Impersonation Contest (Phenomenon)",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Elvish Impersonation Contest — each player creates an Elvish Impersonators token; you become the monarch",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, p := range effects.ApnapPlayers(g) {
						if err := g.CreateTokenForEffect(p, ctx.TextToken(token), 1); err != nil {
							return err
						}
					}
					return effects.BecomeTheMonarch{}.Apply(ctx)
				}),
		},
	})
}
