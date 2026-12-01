package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Phosphorescent Feast — Sorcery {2}{G}{G}{G} (Eventide, #5590):
//
//	"Chroma — Reveal any number of cards in your hand. You gain 2 life for
//	 each green mana symbol in those cards' mana costs."
//
// The caster picks any number of the cards in their hand (none is legal)
// as the spell resolves, the picks are revealed to the table (CR 701.20a),
// and the life gain counts the green symbols in their mana costs, a hybrid
// symbol that offers green counting once (S82OldB521Symbols, CR 700.5). A
// card with no mana cost, and a land, counts none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e728a67f-764c-4d4a-81a2-7580ef9d6244",
		Name:         "Phosphorescent Feast",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			p := ctx.PlayerByID(ctx.Controller())
			if p == nil || p.Hand == nil || len(p.Hand.Cards) == 0 {
				return nil
			}
			var hand []uuid.UUID
			for _, c := range p.Hand.Cards {
				hand = append(hand, c.InstanceID)
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:  ctx.Controller(),
				Source:   ctx.Source(),
				Question: "Phosphorescent Feast — reveal any number of cards in your hand",
				Cards:    hand,
				Min:      0,
				Max:      len(hand),
				LiveZone: game.ZoneHand,
				ThenKey:  phosphorescentFeastRevealed,
				Asked:    game.NewAskedItem(ctx.Item),
			})
			return nil
		},
	})
}

// phosphorescentFeastRevealed reveals the picked cards and gains 2 life per
// green symbol in their mana costs. An on-disk key: never renamed, never
// reused.
var phosphorescentFeastRevealed = effects.AskedPick("choose-cards/s82-old-c022-phosphorescent-feast-reveal", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{
		Player: r.Chooser, Source: ctx.Source(), Cards: r.Picked,
		Reason: "Phosphorescent Feast — reveal cards from your hand",
	})
	symbols := 0
	for _, id := range r.Picked {
		if c, ok := ctx.Game.LookupCardForEffect(id); ok {
			symbols += effects.S82OldB521Symbols(c.ManaCost, "G")
		}
	}
	if symbols == 0 {
		return nil
	}
	return effects.GainLife{Player: r.Chooser, Amount: 2 * symbols}.Apply(ctx)
})
