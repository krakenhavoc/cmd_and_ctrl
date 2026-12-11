package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Command the Chaff — Instant {4}{U}{U} (Mystery Booster 2 Commander
// playtest card, S82 GAP11 k009, seam S11-09):
//
//	"Look at target opponent's sideboard. You may cast a card from that
//	 sideboard without paying its mana cost.
//	 Exile Command the Chaff."
//
// The look is a look (CR 701.20e): you alone learn the cards of that
// player's seated sideboard (game.LookAtSideboardForEffect), which stay
// outside the game. A sideboard is the cards a player set aside at the start
// of the game (CR 100.4, CR 103.2a); a deck that seated none, which is every
// Commander deck (CR 903.5e), has no sideboard to look at, and the clause
// does nothing. The card database ADR 0198 gives such a player is their own
// collection, never a sideboard another player can look at.
//
// The cast is made while the spell resolves (CR 608.2g), through the
// resolution_cast prompt over the sideboard's cards a spell can be made of:
// one free, any-timing, pass-closed permission over those card objects in
// that player's container (game.GrantForeignOutsideCastForEffect), spent by
// the first cast ("a card": one). You control the spell; its owner keeps the
// card (CR 108.3b), so it goes to that player's graveyard. X is 0 and
// additional costs are still paid (CR 107.3b, CR 118.9). A land is played,
// never cast (CR 305.9), so none is offered. Declining leaves every card in
// that sideboard.
//
// Command the Chaff then exiles itself, after the cast is decided, as the
// last instruction of its resolution. A spell countered or fizzled goes to
// the graveyard as any spell does (CR 608.2b).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1b8145a-7c54-49fb-b1be-9c745a581e56",
		Name:         "Command the Chaff",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			g, you := ctx.Game, ctx.Controller()
			var offered []uuid.UUID
			if opp := effects.OpponentTarget(ctx); opp != uuid.Nil {
				seen := g.LookAtSideboardForEffect(you, opp)
				perm := g.FreeCastFromOutsidePermission(you, item.SourceCardID, "Command the Chaff")
				offered = g.GrantForeignOutsideCastForEffect(perm, seen)
			}
			g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
				Chooser:      you,
				Source:       item.SourceCardID,
				Reason:       "Command the Chaff",
				Cards:        offered,
				Keyword:      game.MayCastKeywordFreeCast,
				AcceptLabel:  "Cast it free",
				DeclineLabel: "Leave it in their sideboard",
				Then:         commandTheChaffExile,
			})
			return nil
		},
	})
}

// commandTheChaffExile is "Exile Command the Chaff.", run once the cast is
// decided. An on-disk key: never renamed, never reused.
var commandTheChaffExile = game.RegisterChooseCardsThen("resolution-cast/command-the-chaff-exile",
	func(g *game.Game, r game.CardsChosen) error {
		return g.ExileCardForEffect(r.Source)
	})
