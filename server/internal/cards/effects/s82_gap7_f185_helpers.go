package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f185_helpers.go — shared shapes of S82 GAP7 batch f185
// (#6479), the first cards built on seam S7-13 (conjure a duplicate).

// PowerOrToughnessIs passes when the card's current power or its current
// toughness is n ("creature card with power or toughness 1", Legion
// Reconsecrator). A card off the battlefield is read with its perpetual
// changes folded in (game/perpetual.go).
func PowerOrToughnessIs(n int) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.CurrentPower() == n || c.CurrentToughness() == n
	}
}

// ChitinousCrawlerMayPlay is "You may play it" for a card in exile, offered
// as the ability resolves (CR 608.2g): first as a paid cast at its own mana
// cost, if one of its faces is a spell, then, if it isn't cast, as a land
// play of each land face (ignored with no land drop left or on another
// player's turn, CR 305.2b and 305.3). A card not played stays in exile.
func ChitinousCrawlerMayPlay(g *game.Game, player, source, cardID uuid.UUID) error {
	if z := g.FindCardZoneForEffect(cardID); z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	return g.OfferPaidCastFromExileForEffect(game.PaidCastOrElse{
		Player:       player,
		Source:       source,
		SourceName:   chitinousCrawlerName,
		IfNotCast:    chitinousCrawlerNotCast,
		DeclineLabel: "Don't cast it",
	}, cardID)
}

const chitinousCrawlerName = "Chitinous Crawler"

// chitinousCrawlerNotCast runs when the card was not cast, or has no spell to
// cast: it is offered as a land, if it is one (#9151), and otherwise stays in
// exile. An on-disk key.
var chitinousCrawlerNotCast = game.RegisterCastFollowUp("s82-gap7-f185/chitinous-crawler-not-cast", func(g *game.Game, f game.CastFollowUp) error {
	if z := g.FindCardZoneForEffect(f.Spell); z != nil && z.Kind == game.ZoneExile {
		offerPlayItLand(g, f.Player, f.Source, f.Spell, chitinousCrawlerName)
	}
	return nil
})

// The answer to the exiled land's question as it was asked before #9151.
// Nothing asks it now: it is kept for a game saved while one was open. An
// on-disk key: never renamed, never reused.
var _ = game.RegisterMayCastThen("may-cast/s82-gap7-f185-chitinous-crawler-play-land", func(g *game.Game, r game.MayCastAnswer) error {
	if !r.Accepted {
		return nil
	}
	_, err := g.PlayLandDuringResolutionForEffect(r.Chooser, r.Card)
	return err
})

// GrizzledHuntmasterExiled is Grizzled Huntmaster's "If you do, search
// your hand and library for any number of cards with the same name,
// exile them, then shuffle", told the card exiled from the hand. The hand
// is recorded as the search begins. An on-disk key.
var GrizzledHuntmasterExiled = RevealedPickThen("revealed-pick/s82-gap7-f185-grizzled-huntmaster-exiled",
	func(ctx *Context, pick game.RevealedPick) error {
		if len(pick.Chosen) == 0 {
			return nil
		}
		first := pick.Chosen[0]
		if z := ctx.Game.FindCardZoneForEffect(first.InstanceID); z == nil || z.Kind != game.ZoneExile {
			return nil
		}
		carry := []uuid.UUID{first.InstanceID}
		if p := ctx.Game.PlayerByIDForEffect(ctx.Controller()); p != nil && p.Hand != nil {
			for _, c := range p.Hand.Cards {
				carry = append(carry, c.InstanceID)
			}
		}
		return SearchLibrary{
			Player:    ctx.Controller(),
			Predicate: SharesANameWith([]string{first.Name}),
			Dest:      game.ZoneExile,
			Unbounded: true,
			AlsoHand:  true,
			BothZones: true,
			Shuffle:   true,
			Reason:    "Grizzled Huntmaster — search your hand and library for cards named " + first.Name,
			ThenTail:  WithCarry(ctx.Tail(grizzledHuntmasterSearched), carry...),
		}.Apply(ctx)
	})

// grizzledHuntmasterSearched counts the cards exiled from the hand (the
// first one, carried first, and the found cards that were in the hand as
// the search began) and asks for the creature card from outside the game.
// An on-disk key.
var grizzledHuntmasterSearched = CardTail("s82-gap7-f185/grizzled-huntmaster-searched", func(ctx *Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	inHand := map[uuid.UUID]bool{}
	for _, id := range o.Tail.Carry[1:] {
		inHand[id] = true
	}
	fromHand := []uuid.UUID{o.Tail.Carry[0]}
	for _, id := range o.IDs {
		if inHand[id] {
			fromHand = append(fromHand, id)
		}
	}
	ctx.Game.QueueOutsidePickForEffect(game.OutsidePickPrompt{
		Player:   ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Grizzled Huntmaster — choose a creature card you own from outside the game",
		Min:      1,
		Max:      1,
		Keyed:    grizzledHuntmasterPick,
		Carry:    fromHand,
	})
	return nil
})

// grizzledHuntmasterPick conjures a duplicate of the chosen creature card
// into the hand for each card exiled from the hand (the carried IDs). The
// chosen card stays outside the game. An on-disk key.
var grizzledHuntmasterPick = game.RegisterOutsidePick("outside-pick/s82-gap7-f185-grizzled-huntmaster",
	func(c game.Card, _ string) bool { return c.IsCreature() },
	func(g *game.Game, r game.CardsChosen) error {
		if !r.Answered || len(r.Picked) == 0 || len(r.Carry) == 0 {
			return nil
		}
		c, ok := g.LookupOutsideCardForEffect(r.Picked[0])
		if !ok || c.Owner != r.Chooser {
			return nil
		}
		of := make([]game.Card, len(r.Carry))
		for i := range of {
			of[i] = c
		}
		_, err := g.ConjureDuplicateOfCardsForEffect(game.ConjureSpec{Player: r.Chooser, Source: r.Source, Zone: game.ZoneHand}, of...)
		return err
	})
