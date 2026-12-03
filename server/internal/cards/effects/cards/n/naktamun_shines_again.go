package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Naktamun Shines Again — Enchantment — Saga {2}{W} (Alchemy: Aetherdrift / Arena
// Historic, S82 GAP7 f119, #6479):
//
//	"I — All creature cards you own with mana value 2 or less perpetually get
//	 +1/+0.
//	 II — Seek a creature card with mana value 2 or less and put it onto the
//	 battlefield.
//	 III — Creatures you control with mana value 2 or less gain flying until
//	 end of turn."
//
// Chapter I changes each such card you own in a hand, library, graveyard, exile
// or the command zone (a permanent is not a card, CR 108.1). Chapter II is the
// engine's seek (S7-03) onto the battlefield; chapter III is read as it
// resolves.
//
// No simplification.
func init() {
	const name = "Naktamun Shines Again"
	effects.Register(effects.Spec{
		OracleID:     "79b6af53-e6bc-402f-ad93-e12dea2cea1e",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1, "all creature cards you own with mana value 2 or less perpetually get +1/+0"),
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, id := range effects.Gap7OwnedCardsOffBattlefield(g, item.Controller, effects.Gap7SmallCreatureCard) {
						if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 0)); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.ChapterTrigger(2, effects.SagaChapterLabel(name, 2, "seek a creature card with mana value 2 or less and put it onto the battlefield"),
				effects.Do(effects.Seek{N: 1, Match: effects.Gap7SmallCreatureCard, Dest: game.ZoneBattlefield})),
			effects.ChapterTrigger(3, effects.SagaChapterLabel(name, 3, "creatures you control with mana value 2 or less gain flying until end of turn"),
				effects.Do(effects.GrantKeywordUntilEOT{
					Match:    effects.And(effects.Creature(), effects.YouControl(), func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.ManaValue() <= 2 }),
					Keywords: []string{"flying"},
					Label:    "Naktamun Shines Again — creatures you control with mana value 2 or less gain flying",
				})),
		},
	})
}
