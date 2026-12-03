package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Crucias, Titan of the Waves — Legendary Creature — Human Pirate {1}{B}{R},
// 3/1 (Alchemy: The Brothers' War, S82 GAP7 batch f106,
// #6479):
//
//	"At the beginning of your end step, you may discard a card. If you do,
//	 create a Treasure token and choose ambitious or expedient. If you chose
//	 ambitious, seek a card with greater mana value than the discarded card.
//	 If you chose expedient, seek a card with lesser mana value than the
//	 discarded card."
//
// The discard is optional (an empty hand discards nothing). When a card was
// discarded the controller gets the Treasure, then chooses ambitious or
// expedient, and the seek (seek.go, seam S7-03) is read against the
// discarded card's mana value as it is in the graveyard: strictly greater,
// or strictly less, so a land (mana value 0) discarded and "expedient"
// finds nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0e36c5a-0245-43ba-a832-95d343cae335",
		Name:         "Crucias, Titan of the Waves",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Crucias, Titan of the Waves — you may discard a card; if you do, create a Treasure and choose ambitious or expedient to seek a card with greater or lesser mana value",
				func(g *game.Game, item *game.StackItem) error {
					return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
						Player:   item.Controller,
						Source:   item.SourceCardID,
						N:        1,
						UpTo:     true,
						Question: "Crucias, Titan of the Waves — you may discard a card",
					}, cruciasDiscarded, nil)
				}),
		},
	})
}

var cruciasDiscarded = game.RegisterDiscardThen("choose-cards/crucias-discard-then-choose",
	func(g *game.Game, r game.DiscardsDone) error {
		cards := r.Discarded.Cards()
		if len(cards) == 0 {
			return nil
		}
		discarded, ok := g.LookupCardForEffect(cards[0])
		if !ok {
			return nil
		}
		ctx := effects.KeyedContext(g, r.Player, r.Source)
		if err := (effects.CreateToken{Template: effects.TreasureToken(), N: 1}).Apply(ctx); err != nil {
			return err
		}
		g.QueueOptionPickForEffect(game.OptionPickPrompt{
			Chooser:  r.Player,
			Source:   r.Source,
			Question: "Crucias, Titan of the Waves — choose ambitious or expedient",
			Options: []game.ChoiceOption{
				{Label: "Ambitious — seek a card with greater mana value than the discarded card"},
				{Label: "Expedient — seek a card with lesser mana value than the discarded card"},
			},
			ThenKey: cruciasChose,
			Carry:   []uuid.UUID{r.Player},
			Nums:    []int{discarded.ManaValue()},
		})
		return nil
	})

var cruciasChose = effects.OptionPickThen("option-pick/crucias-ambitious-or-expedient", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Index == game.NoChoiceIndex || len(r.Nums) == 0 {
		return nil
	}
	mv := r.Nums[0]
	if r.Index == 0 {
		return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.ManaValue() > mv }}.Apply(ctx)
	}
	return effects.Seek{N: 1, Match: func(c game.Card) bool { return c.ManaValue() < mv }}.Apply(ctx)
})
