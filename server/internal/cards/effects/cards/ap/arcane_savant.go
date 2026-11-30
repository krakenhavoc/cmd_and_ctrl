package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arcane Savant — Creature — Human Wizard {3}{U}{U}, 3/3 (Conspiracy: Take
// the Crown, #5540):
//
//	"Before you shuffle your deck to start the game, you may reveal this
//	 card from your deck and exile an instant or sorcery card you drafted
//	 that isn't in your deck.
//	 When this creature enters, copy a card you exiled with cards named
//	 Arcane Savant. You may cast the copy without paying its mana cost."
//
// The first line is DraftPregameExile: a drafted player is asked as the
// deal begins, before the shuffle, and the card goes from the sideboard to
// exile linked to the name (game/draft_pregame.go, #6102). The enters
// trigger copies one such card still in exile, chosen when there are
// several (CR 707.12), and offers a free cast of the copy during the
// resolution (CR 608.2g); a copy not cast ceases to exist (CR 704.5e).
// Outside a draft nothing was exiled and the trigger does nothing (#5724's
// blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "6b8c69ac-1856-4070-9489-798a6b224268",
		Name:              "Arcane Savant",
		Completeness:      effects.CompletenessFull,
		DraftPregameExile: effects.SavantPregame(),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Arcane Savant — copy a card you exiled with it, and you may cast the copy free",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.DraftExiledWithName(g, item.Controller, "Arcane Savant")
					switch len(ids) {
					case 0:
						return nil
					case 1:
						return effects.CopyAndCast{Cards: ids, Free: true}.Apply(ctx)
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser: item.Controller, Source: item.SourceCardID,
						Question: "Arcane Savant — choose a card you exiled with it to copy",
						Cards:    ids, Min: 1, Max: 1,
						ThenKey: arcaneSavantPick, Asked: game.NewAskedItem(item),
					})
					return nil
				}),
		},
	})
}

// arcaneSavantPick copies the chosen card and offers its free cast. An
// on-disk key.
var arcaneSavantPick = effects.AskedPick("choose-cards/arcane-savant-copy", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return effects.CopyAndCast{Cards: r.Picked, Free: true}.Apply(ctx)
})
