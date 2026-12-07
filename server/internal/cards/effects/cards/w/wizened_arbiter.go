package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wizened Arbiter — Creature — Human Soldier Wizard {W}{W}, 2/1 (Mystery
// Booster 2 playtest, S82 seam S8-11, #6479):
//
//	"When Wizened Arbiter enters, you may reveal a white card you own from
//	 outside the game. If you do, exchange that card with a card in your
//	 hand."
//
// The reveal is a wish's pick over the owner's outside pool (the sideboard,
// or the card database for a deck that seated none: ADR 0191, ADR 0198),
// narrowed to white cards (the colour word read through the card's text,
// CR 612.2), and shown to the table. The exchange (CR 701.12a,
// 701.12d: both cards are the same player's) then asks for a card in the
// hand, and moves the two at once: the hand card out of the game into its
// owner's container (game.PutFromHandOutsideForEffect) and the revealed card
// into the hand. With an empty hand, or a revealed card that is no longer
// outside the game, the whole exchange cannot be completed, so none of it
// happens (CR 701.12a); the reveal has.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3726f4c5-c815-4368-abe4-e6463aea9e94",
		Name:         "Wizened Arbiter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Wizened Arbiter — you may reveal a white card you own from outside the game and exchange it with a card in your hand",
				func(g *game.Game, item *game.StackItem) error {
					// The colour word is read through the card's text, so a
					// text-changing effect reaches it (CR 612.2); it rides
					// the prompt for the filter.
					g.QueueOutsidePickForEffect(game.OutsidePickPrompt{
						Player:   item.Controller,
						Source:   item.SourceCardID,
						Question: "Wizened Arbiter — you may reveal a white card you own from outside the game",
						Min:      0,
						Max:      1,
						Keyed:    wizenedArbiterReveal,
						MatchArg: effects.NewContext(g, item).TextColor("W"),
					})
					return nil
				}),
		},
	})
}

// wizenedArbiterReveal is the white-card pick: the card is revealed, then the
// hand card is asked for. An on-disk key: never renamed, never reused.
var wizenedArbiterReveal = game.RegisterOutsidePick("outside-pick/s82-seam8-11-wizened-arbiter",
	func(c game.Card, color string) bool { return color != "" && c.HasColor(color) },
	func(g *game.Game, r game.CardsChosen) error {
		if !r.Answered {
			return nil
		}
		picked := g.StillOutsideForEffect(r.Chooser, r.Picked)
		if len(picked) == 0 {
			return nil
		}
		g.RevealOutsideForEffect(game.RevealSpec{
			Player: r.Chooser,
			Source: r.Source,
			Reason: "Wizened Arbiter — reveal a white card you own from outside the game",
			Cards:  picked[:1],
		})
		p := g.PlayerByIDForEffect(r.Chooser)
		if p == nil || p.Hand == nil || len(p.Hand.Cards) == 0 {
			return nil
		}
		hand := make([]uuid.UUID, 0, len(p.Hand.Cards))
		for _, c := range p.Hand.Cards {
			hand = append(hand, c.InstanceID)
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    r.Chooser,
			FromPlayer: r.Chooser,
			Source:     r.Source,
			Question:   "Wizened Arbiter — exchange the revealed card with a card in your hand",
			Cards:      hand,
			Min:        1,
			Max:        1,
			LiveZone:   game.ZoneHand,
			ThenKey:    wizenedArbiterExchange,
			Carry:      picked[:1],
		})
		return nil
	})

// wizenedArbiterExchange is the exchange: the hand card goes outside the
// game and the revealed card comes into the hand, or neither moves. An
// on-disk key: never renamed, never reused.
var wizenedArbiterExchange = game.RegisterChooseCardsThen("choose-cards/s82-seam8-11-wizened-arbiter-exchange", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) == 0 || len(r.Picked) == 0 {
		return nil
	}
	outside := g.StillOutsideForEffect(r.Chooser, r.Carry[:1])
	p := g.PlayerByIDForEffect(r.Chooser)
	if len(outside) == 0 || p == nil || p.Hand == nil || !p.Hand.Contains(r.Picked[0]) {
		return nil
	}
	if err := g.PutFromHandOutsideForEffect(r.Chooser, r.Picked[0]); err != nil {
		return nil
	}
	return g.BringFromOutsideForEffect(r.Chooser, outside[0])
})
