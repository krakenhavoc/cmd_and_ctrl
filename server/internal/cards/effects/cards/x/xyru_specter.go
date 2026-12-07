package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Xyru Specter — Creature — Specter {2}{B}{B}, 2/2 (Mystery Booster 2
// playtest, S82 GAP8 g001, #6479):
//
//	"Flying
//	 Whenever Xyru Specter deals damage to an opponent, that player discards
//	 a card unless they challenge you. If challenged, and you show them two
//	 black cards in your hand, they must discard two cards."
//
// The damaged opponent answers a yes/no prompt as the trigger resolves
// ("challenge you"). No challenge: they discard a card of their choice. A
// challenge: you pick two black cards from your hand to show (a pick of
// anything but two declines to show, and a hand with fewer than two black
// cards has nothing to show), the two are revealed to everyone (CR 701.20a),
// and the challenger discards two cards of their choice (CR 701.9a). A
// challenge you can't or won't meet costs them nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3b544e2b-a79b-4725-9f85-ccaa3702f371",
		Name:            "Xyru Specter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsDamageToAnOpponent("Xyru Specter — that player discards a card unless they challenge you", xyruAsk),
		},
	})
}

func xyruAsk(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ctx := effects.NewContext(g, item)
	return effects.MayChoice{
		Player:   item.Trigger.Event.Target,
		Question: "Xyru Specter — challenge its controller instead of discarding a card?",
		YesLabel: "Challenge",
		NoLabel:  "Discard a card",
		Then:     xyruAnswer,
	}.Apply(ctx)
}

// xyruAnswer is the damaged player's answer: no challenge discards a card, a
// challenge asks Xyru's controller to show two black cards. On-disk key.
var xyruAnswer = effects.MayYesNo("confirm/xyru-specter-challenge",
	func(ctx *effects.Context, r game.ConfirmAnswer) error {
		g := ctx.Game
		p := g.PlayerByIDForEffect(ctx.Controller())
		if p == nil || p.Hand == nil {
			return nil
		}
		var black []uuid.UUID
		for _, c := range p.Hand.Cards {
			if c.HasColor(ctx.TextColor("B")) {
				black = append(black, c.InstanceID)
			}
		}
		if len(black) < 2 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  ctx.Controller(),
			Source:   ctx.Source(),
			Question: "Xyru Specter — show two black cards from your hand, or none to show nothing",
			Cards:    black,
			Min:      0,
			Max:      2,
			LiveZone: game.ZoneHand,
			ThenKey:  xyruShow,
			Carry:    []uuid.UUID{r.Chooser},
			Asked:    game.NewAskedItem(ctx.Item),
		})
		return nil
	},
	func(ctx *effects.Context, r game.ConfirmAnswer) error {
		ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
			Player:   r.Chooser,
			Source:   ctx.Source(),
			N:        1,
			Question: "Xyru Specter — discard a card",
		})
		return nil
	})

// xyruShow is the controller's pick of the two cards to show: shown, they make
// the challenger discard two cards. On-disk key.
var xyruShow = effects.AskedPick("choose-cards/xyru-specter-show", func(ctx *effects.Context, c game.CardsChosen) error {
	if len(c.Picked) != 2 || len(c.Carry) == 0 {
		return nil
	}
	ctx.Game.RevealForEffect(game.RevealSpec{
		Player: c.Chooser,
		Source: ctx.Source(),
		Reason: "Xyru Specter — two black cards shown to the challenger",
		Cards:  c.Picked,
	})
	ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
		Player:   c.Carry[0],
		Source:   ctx.Source(),
		N:        2,
		Question: "Xyru Specter — you were shown two black cards: discard two cards",
	})
	return nil
})
