package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lurking Spinecrawler — Creature — Horror {3}{B}, 5/4 (Alchemy: Murders at
// Karlov Manor, S82 GAP8 g005, #6479):
//
//	"When Lurking Spinecrawler enters, you may choose a nonland card in your
//	 hand. If you do, that card perpetually incorporates {1}{B} and gains
//	 "When you cast this spell, each opponent sacrifices a creature. Each
//	 opponent who can't discards a card."
//	 Whenever you cast a multicolored spell, for each of that spell's colors,
//	 each opponent loses 1 life and you gain 1 life."
//
// Incorporate is S8-01's. The gained ability is a bundle this card registers
// (ADR 0093), read from the card's perpetual grants while it is a spell; its
// edict is Momentum Breaker's (an opponent never asked is one who can't, and
// discards a card of their choice). The colour count is read as the drain
// trigger is put on the stack.
//
// No simplification.
func init() {
	const key = "lurking-spinecrawler/cast-edict"
	effects.Register(effects.Spec{
		OracleID:     "77673184-b102-4119-bace-18b4676c9057",
		Name:         "Lurking Spinecrawler",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			Triggered: []game.TriggeredAbility{
				effects.TriggerEdict(effects.WhenYouCastThisSpell("This spell — each opponent sacrifices a creature; each who can't discards a card",
					func(g *game.Game, item *game.StackItem) error {
						return effects.EachPlayerSacrifices{
							ExceptController: true,
							Match:            effects.Creature(),
							Label:            "a creature",
							Keyed:            lurkingSpinecrawlerEdicted,
						}.Apply(effects.NewContext(g, item))
					})),
			},
			Text: "When you cast this spell, each opponent sacrifices a creature. Each opponent who can't discards a card.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Lurking Spinecrawler — you may choose a nonland card in your hand; it perpetually incorporates {1}{B} and gains a cast trigger edict",
				effects.Gap7MayChooseInHand("choose-cards/lurking-spinecrawler-incorporate",
					"Lurking Spinecrawler — you may choose a nonland card in your hand",
					func(c game.Card) bool { return !c.IsLand() },
					effects.Gap8IncorporateAndGrant("Lurking Spinecrawler", "{1}{B}", key))),
			effects.Gap8WheneverYouCastAMulticoloredSpell("Lurking Spinecrawler — for each of that spell's colors, each opponent loses 1 life and you gain 1 life",
				func(g *game.Game, item *game.StackItem) error {
					n := item.Params.Amount
					if n <= 0 {
						return nil
					}
					if err := effects.EachOpponentLosesLifeNow(g, item, n); err != nil {
						return err
					}
					return effects.GainLife{Player: item.Controller, Amount: n}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// lurkingSpinecrawlerEdicted is the discard for each opponent who could not
// sacrifice, keyed.
var lurkingSpinecrawlerEdicted = effects.RegisterEdictThen("prompt-run/lurking-spinecrawler-discard",
	effects.Gap8EachOpponentWhoCouldntDiscards("Lurking Spinecrawler — discard a card"))
