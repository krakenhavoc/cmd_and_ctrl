package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Caller of the Untamed — Creature — Elf Shaman {3}{G}, 2/4 (Conspiracy:
// Take the Crown, #5540):
//
//	"Before you shuffle your deck to start the game, you may reveal this
//	 card from your deck and exile a creature card you drafted that isn't
//	 in your deck.
//	 {X}, {T}: Create a token that's a copy of a card you exiled with cards
//	 named Caller of the Untamed. X is the mana value of that card."
//
// The first line is DraftPregameExile (game/draft_pregame.go, #6102). The
// activated ability is paid with X; as it resolves, the card copied is one
// exiled with cards named Caller of the Untamed whose mana value is X,
// chosen when several share it. X is defined by that card (CR 107.3c), so
// an X no such card has makes nothing. Outside a draft nothing was exiled
// and the ability makes nothing (#5724's blank value).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "da81d8ad-b2f8-4d7c-bc41-749c95c967b5",
		Name:              "Caller of the Untamed",
		Completeness:      effects.CompletenessFull,
		DraftPregameExile: effects.CreaturePregame(0),
		XMatters:          true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: Create a token that's a copy of a card you exiled with cards named Caller of the Untamed. X is the mana value of that card.",
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
			Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerMakesBlocker},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ids := effects.DraftExiledWithManaValue(g, item.Controller, "Caller of the Untamed", ctx.X())
				switch len(ids) {
				case 0:
					return nil
				case 1:
					return effects.CreateTokenCopy{Controller: item.Controller, Copy: ids[0], N: 1}.Apply(ctx)
				}
				g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
					Chooser: item.Controller, Source: item.SourceCardID,
					Question: "Caller of the Untamed — choose the card to copy",
					Cards:    ids, Min: 1, Max: 1,
					ThenKey: callerOfTheUntamedPick, Asked: game.NewAskedItem(item),
				})
				return nil
			},
		}},
	})
}

// callerOfTheUntamedPick makes the token copy of the chosen card. An
// on-disk key.
var callerOfTheUntamedPick = effects.AskedPick("choose-cards/caller-of-the-untamed-copy", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return effects.CreateTokenCopy{Controller: ctx.Controller(), Copy: r.Picked[0], N: 1}.Apply(ctx)
})
