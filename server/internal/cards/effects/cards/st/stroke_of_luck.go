package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stroke of Luck — Sorcery {1}{B} (Baldur's Gate Heroes, Alchemy):
//
//	"Look at the top four cards of your library. Choose one of them and put
//	 all cards with the same name as the chosen card from among them into
//	 your hand. You lose 1 life for each card put into your hand this way.
//	 Put the rest on the bottom of your library in a random order."
//
// A look, so only the caster sees the four. The pick is mandatory (a floor of
// one). Every looked-at card still in the library whose name is the chosen
// card's goes to the hand in one move; the life loss is one per card that
// really reached a hand (CR 400.7), and "the rest" is whatever of the four is
// still in the library, bottomed in a random order. With an empty library
// nothing happens; a short library is looked at as far as it goes.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "88260cfe-5520-497a-8712-c83ea098a866",
		Name:         "Stroke of Luck",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			player := ctx.Controller()
			cards := ctx.Game.LookAtTopOfLibraryForEffect(player, 4)
			if len(cards) == 0 {
				return nil
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:  player,
				Source:   item.SourceCardID,
				Question: "Stroke of Luck — choose one of them: every card with its name goes into your hand (you lose 1 life for each); the rest go on the bottom in a random order",
				Cards:    cards,
				Min:      1,
				Max:      1,
				LiveZone: game.ZoneLibrary,
				ThenKey:  strokeOfLuckPicked,
				Carry:    cards,
			})
			return nil
		},
	})
}

// strokeOfLuckPicked is the answer: every looked-at card in the library that
// shares the chosen card's name moves to the hand together. An on-disk key.
var strokeOfLuckPicked = game.RegisterChooseCardsThen("choose-cards/stroke-of-luck-pick", func(g *game.Game, r game.CardsChosen) error {
	still := effects.CardsStillInALibrary(g, r.Carry)
	var same, rest []uuid.UUID
	name := ""
	if len(r.Picked) > 0 {
		if c, ok := g.LookupCardForEffect(r.Picked[0]); ok {
			name = c.Name
		}
	}
	for _, id := range still {
		if c, ok := g.LookupCardForEffect(id); ok && name != "" && c.Name == name {
			same = append(same, id)
			continue
		}
		rest = append(rest, id)
	}
	tail := game.KeyedTail{Ref: strokeOfLuckMoved, Player: r.Chooser, Source: r.Source, Carry: rest}
	if len(same) == 0 {
		return tail.Run(g, nil)
	}
	return g.TakeFromLibraryToHandKeyedForEffect(r.Chooser, same, tail)
})

// strokeOfLuckMoved is what follows the move: the life loss for each card that
// reached a hand, then the rest on the bottom in a random order. An on-disk key.
var strokeOfLuckMoved = game.RegisterTail("stroke-of-luck/moved", func(g *game.Game, o game.TailOutcome) error {
	if n := len(o.IDs); n > 0 {
		if err := g.ChangePlayerLifeForEffect(o.Tail.Source, o.Tail.Player, -n); err != nil {
			return err
		}
	}
	return g.PutOnBottomInRandomOrderForEffect(o.Tail.Player, game.ZoneLibrary, effects.CardsStillInALibrary(g, o.Tail.Carry))
})
