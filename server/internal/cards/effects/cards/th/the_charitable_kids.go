package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Charitable Kids — Legendary Creature — Human Advisor {1}{W}, 2/6
// (Unknown Event playtest, S82 seam S8-11, #6479):
//
//	"At the beginning of your precombat main phase, you may gift a nonland
//	 card you own from outside the game to an opponent. If you do, they may
//	 cast it without paying its mana cost. (The gift's recipient [misspelt on the card] owns that
//	 card. For real. Forever. Unless they regift it, I guess.)
//	 Whenever you give a gift, you draw a card, gain 2 life, and put two
//	 +1/+1 counters on The Charitable Kids."
//
// The gift is a pick over the controller's outside pool (the sideboard, or
// the card database for a deck that seated none: ADR 0191, ADR 0198),
// narrowed to nonland cards and optional, then "to an opponent": the
// controller chooses one (game.GiftOpponentsLocked's list, CR 702.174a's
// "an opponent"). The card moves into that opponent's container and becomes
// theirs (game.GiveOutsideCardForEffect), the gift is announced as given
// (game.EventGiftGiven, which "whenever you give a gift" reads, CR 702.174c),
// and the recipient is asked to cast it free from outside the game during the
// resolution (CR 608.2g, #9256). A card they do not cast then stays theirs,
// outside the game, and can't be cast later. With no opponent left to receive
// it, nothing is gifted.
//
// The second ability is Jolly Gerbils' trigger with the Kids' three
// instructions.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "416151f2-8913-4b6e-bc66-134f07da92ac",
		Name:         "The Charitable Kids",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.AtYourPrecombatMain("The Charitable Kids — you may gift a nonland card you own from outside the game to an opponent; they may cast it without paying its mana cost",
				func(g *game.Game, item *game.StackItem) error {
					if len(g.GiftOpponentsLocked(item.Controller)) == 0 {
						return nil
					}
					g.QueueOutsidePickForEffect(game.OutsidePickPrompt{
						Player:   item.Controller,
						Source:   item.SourceCardID,
						Question: "The Charitable Kids — you may gift a nonland card you own from outside the game to an opponent",
						Min:      0,
						Max:      1,
						Keyed:    charitableKidsGiftPick,
					})
					return nil
				}),
			effects.On(game.EventGiftGiven, effects.ByYou, "The Charitable Kids — draw a card, gain 2 life, and put two +1/+1 counters on The Charitable Kids",
				effects.Do(effects.DrawCards{N: 1}, effects.GainLife{Amount: 2}, effects.CounterOnThis{Kind: game.CounterPlusOne, N: 2})),
		},
	})
}

// charitableKidsGiftPick is the card to gift; the opponent is asked next. An
// on-disk key: never renamed, never reused.
var charitableKidsGiftPick = game.RegisterOutsidePick("outside-pick/s82-seam8-11-charitable-kids-gift",
	func(c game.Card, _ string) bool { return !c.IsLand() },
	func(g *game.Game, r game.CardsChosen) error {
		if !r.Answered {
			return nil
		}
		picked := g.StillOutsideForEffect(r.Chooser, r.Picked)
		if len(picked) == 0 {
			return nil
		}
		g.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{
			Chooser:  r.Chooser,
			Among:    g.GiftOpponentsLocked(r.Chooser),
			Source:   r.Source,
			Question: "The Charitable Kids — choose an opponent to gift the card to",
			ThenKey:  charitableKidsGiftTo,
			Carry:    picked[:1],
		})
		return nil
	})

// charitableKidsGiftTo is the opponent chosen: the card becomes theirs and
// they may cast it free. An on-disk key: never renamed, never reused.
var charitableKidsGiftTo = game.RegisterOptionPickThen("option-pick/s82-seam8-11-charitable-kids-recipient", func(g *game.Game, r game.OptionPicked) error {
	if r.Option == nil || r.Option.Player == uuid.Nil || len(r.Carry) == 0 {
		return nil
	}
	card, to := r.Carry[0], r.Option.Player
	if !g.GiveOutsideCardForEffect(r.Chooser, to, card) {
		return nil
	}
	g.GiftGivenForEffect(r.Chooser, to, r.Source)
	effects.OfferFreeCastsFromOutside(g, to, r.Source, "The Charitable Kids", card)
	return nil
})
