package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skywriter Djinn — Creature — Djinn {3}{U}, 3/4 (Alchemy: Dominaria United,
// Arena; S82 gap7 batch f208, #6479):
//
//	"Flying
//	 Domain — When Skywriter Djinn enters, conjure a random card from
//	 Skywriter Djinn's spellbook into your hand. Then if you have fewer cards
//	 in hand than the number of basic land types among lands you control,
//	 repeat this process."
//
// Domain is an ability word (CR 207.2c). One random card is conjured into the
// hand (the S7-18 list, on the keyed pick stream: a restore replays it), then
// the hand and the domain count are compared as the process comes round again,
// so a fifth basic land type played in response is counted (the count is read
// each time, CR 608.2c); the hand grows by one each time, so the loop ends.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "873f362b-1307-4464-980d-8f064b9382f0",
		Name:            "Skywriter Djinn",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Skywriter Djinn — Domain: conjure a random card from Skywriter Djinn's spellbook into your hand; repeat while you have fewer cards in hand than basic land types among lands you control",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					for {
						if err := (effects.ConjureRandomFromSpellbook{Book: effects.CheckSpellbook("Skywriter Djinn"), Zone: game.ZoneHand}).Apply(ctx); err != nil {
							return err
						}
						p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
						if p == nil || p.Hand == nil || len(p.Hand.Cards) >= effects.DomainCount(ctx.Game, ctx.Controller()) {
							return nil
						}
					}
				}))),
		},
	})
}
