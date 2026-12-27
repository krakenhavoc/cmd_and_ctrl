package game

import "github.com/google/uuid"

// commander_variants.go — S82 GAP7 seam S7-22 (#6479): the commander-rule
// variants the Mystery Booster 2 and Unknown Event playtest cards print,
// built as each card says (owner answer Q7 (a), s82/GAP7PLAN.md). The deck
// half is internal/deck/commander_variants.go; this file is the game half.
//
//	903.3  Each deck has a legendary card designated as its commander. ...
//	       This designation is not a characteristic of the object
//	       represented by the card; rather, it is an attribute of the card
//	       itself. The card retains this designation even when it changes
//	       zones.
//	903.6  At the start of the game, each player puts their commander from
//	       their deck face up into the command zone.
//	903.8  ... A commander cast from the command zone costs an additional
//	       {2} for each previous time the player casting it has cast it
//	       from the command zone that game.
//
// Everything here is DATA the engine already carries: the designation is
// Card.IsCommander, the tax count is Player.CommanderCasts, and a commander
// "promoted to legendary" carries a perpetual ModAddSupertypes record
// (perpetual.go). Nothing new is reachable from Game, so the closure census
// does not move, and the snapshot gains no field.
//
//   - "That creature becomes your commander. Any other commanders you have
//     are no longer your commander. (That creature starts with a commander
//     tax of {0}.)" (You're in Command) is MakeCommanderForEffect and
//     StopBeingCommanderForEffect.
//   - "You may put a legendary creature card from your hand into the
//     command zone. It's also your commander." (Join the Group) is
//     MakeCommanderForEffect on the moved card.
//   - "its partner" and "your Precious" are the player's other commander
//     (OwnedCommandersForEffect).
//   - "The other one is promoted to legendary" (legendary partner) and
//     "It becomes legendary and can be your commander" (Create a
//     Character) are CardDef.PromotesCommanderPartner, applied once as the
//     starting decks are set (promoteCommanderPartnersLocked).
//   - "if all your commanders have been revealed" is
//     CommandersAllRevealedForEffect.
//
// A token is never a commander (CR 903.3 designates a CARD; lobby_decks.go
// CommandersOf, commander_return.go), and neither is a copy of a card.

// commanderCandidate reports whether c may carry the commander
// designation for `owner`: a card (not a token or a copy) that owner owns.
func commanderCandidate(c *Card, owner uuid.UUID) bool {
	return c != nil && c.Owner == owner && !IsTokenPtr(c) && !c.CardCopy && !c.PrepareCopy
}

// MakeCommanderForEffect gives the card `cardID` the commander designation
// for `owner` ("becomes your commander", "It's also your commander"). The
// designation is an attribute of the card (CR 903.3), so it follows the card
// through every zone from now on. Its commander tax starts at {0}: the count
// of previous casts from the command zone (CR 903.8) is cleared, which is
// what You're in Command's reminder text says, and is already zero for a
// card that was never a commander. Reports whether the card became one: a
// token, a copy, a card another player owns and a card that is gone are not
// made commanders (CR 608.2b: the effect does as much as it can).
//
// Caller must hold g.mu in write mode.
func (g *Game) MakeCommanderForEffect(owner, cardID uuid.UUID) bool {
	c := g.findCardByIDLocked(cardID)
	if !commanderCandidate(c, owner) {
		return false
	}
	c.IsCommander = true
	if p := g.playerByIDLocked(owner); p != nil && p.CommanderCasts != nil {
		delete(p.CommanderCasts, cardID)
	}
	// A static that reads the designation ("commanders you control")
	// sees the change on the next read, not after the next event.
	g.layerVersion.Add(1)
	return true
}

// StopBeingCommanderForEffect takes the commander designation off the card
// `cardID` that `owner` owns ("Any other commanders you have are no longer
// your commander"). It is no longer that player's commander anywhere: it is
// not returned to the command zone (CR 903.9 reads the designation), its
// damage is no longer commander damage from now on, and it no longer counts
// toward its owner's commander colour identity. Damage it dealt as a
// commander stays recorded (CR 903.10a counts damage "dealt by" a commander
// as it was dealt). Reports whether it was one.
//
// Caller must hold g.mu in write mode.
func (g *Game) StopBeingCommanderForEffect(owner, cardID uuid.UUID) bool {
	c := g.findCardByIDLocked(cardID)
	if c == nil || c.CommanderPlayer() != owner || !c.IsCommander {
		return false
	}
	c.IsCommander = false
	c.CommanderOf = uuid.Nil
	g.layerVersion.Add(1)
	return true
}

// MakeCommanderOfForEffect gives the card `cardID` the commander
// designation for `player` whoever owns it (Barce, Friend Finder, S10-03:
// "It replaces one of your commanders", read under owner answer Q27 as
// "becomes your commander even if another player owns it; ownership does
// not change"). A card another player owns records `player` in
// CommanderOf, which every "your commander" read asks through
// CommanderPlayer: the CR 903.9 returns go to that player's command zone
// and it is cast from there under CR 903.8 with that player's tax. The
// tax starts at {0} (CR 903.8 counts the player's casts of it). A copy is
// not made one; a token may be (it is in no zone a commander returns to,
// and ceases to exist there, CR 704.5d). Reports whether it became one.
//
// Caller must hold g.mu in write mode.
func (g *Game) MakeCommanderOfForEffect(player, cardID uuid.UUID) bool {
	c := g.findCardByIDLocked(cardID)
	if c == nil || c.CardCopy || c.PrepareCopy || g.playerByIDLocked(player) == nil {
		return false
	}
	c.IsCommander = true
	c.CommanderOf = uuid.Nil
	if c.Owner != player {
		c.CommanderOf = player
	}
	if p := g.playerByIDLocked(player); p.CommanderCasts != nil {
		delete(p.CommanderCasts, cardID)
	}
	g.layerVersion.Add(1)
	return true
}

// CommandersOfForEffect is every object in the game that is `player`'s
// commander (CommanderPlayer), in zone-walk order: the cards they own and
// any Barce made theirs, and a token made a commander (The Tale of
// Jimothy's Jimothy). "One of your commanders".
//
// Caller must hold g.mu.
func (g *Game) CommandersOfForEffect(player uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.CommanderForEffect() && c.CommanderPlayer() == player && !c.CardCopy && !c.PrepareCopy {
				out = append(out, c.InstanceID)
			}
		}
		return false
	})
	return out
}

// OwnedCommandersForEffect is every card `owner` owns that is their
// commander, in any zone of the game (CR 903.3: the designation stays with
// the card through every zone change), in zone-walk order. Tokens and copies
// are never commanders. Cards outside the game are not in it.
//
// Caller must hold g.mu.
func (g *Game) OwnedCommandersForEffect(owner uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.CommanderForEffect() && commanderCandidate(c, owner) {
				out = append(out, c.InstanceID)
			}
		}
		return false
	})
	return out
}

// CommandersAllRevealedForEffect is "if all your commanders have been
// revealed" (the Unknown Event detectives). Every commander begins the game
// face up in the command zone (CR 903.6), so it has been revealed, and a
// commander made later (MakeCommanderForEffect) is a card the game already
// shows or one put into the public command zone. The one hidden commander
// is a secret one (Command From the Shadows, S10-03, secret_commanders.go),
// revealed by its first cast: at such a table, a commander of `owner`'s in
// a command zone or a hand that some seated player does not yet know is
// not revealed. The answer is yes for a player
// with no commander at all ("all" of none). A player who is not seated has
// none to reveal and answers no.
//
// Caller must hold g.mu.
func (g *Game) CommandersAllRevealedForEffect(owner uuid.UUID) bool {
	if g.playerByIDLocked(owner) == nil {
		return false
	}
	if !g.secretCommandersLocked() {
		return true
	}
	// A secret commander not yet revealed waits in its command zone, or
	// in a hand an effect put it into: the zones where it can be one some
	// player has never seen. Anywhere else it has been public.
	revealed := true
	g.eachIndexedZoneLocked(func(_ cardSlot, _ int, z *Zone) bool {
		if z.Kind != ZoneCommand && z.Kind != ZoneHand {
			return false
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.CommanderForEffect() && c.CommanderPlayer() == owner && !g.commanderRevealedLocked(c) {
				revealed = false
				return true
			}
		}
		return false
	})
	return revealed
}

// CatalogPromotesCommanderPartner is the catalog hook for a card whose text
// promotes the deck's other commander to legendary; carddef.go's init wires
// it. Nil (no catalog) means no card does.
var CatalogPromotesCommanderPartner func(oracleID string) bool

// promotesCommanderPartner reports whether c's catalog definition says the
// other commander "is promoted to legendary".
func promotesCommanderPartner(c *Card) bool {
	key := CatalogKey(*c)
	return CatalogPromotesCommanderPartner != nil && key != "" && CatalogPromotesCommanderPartner(key)
}

// commanderPromotionSource names the record a promotion leaves on the card.
const commanderPromotionSource = "commander promoted to legendary"

// promoteCommanderPartnersLocked is the start-of-game half of "Legendary
// partner (You can have two commanders if this is one of them. The other
// one is promoted to legendary.)" and "Create a Character (Any nonlegendary
// creature can choose this as its Background. It becomes legendary and can
// be your commander.)": when one of p's commanders prints it, each of p's
// other commanders that is not legendary becomes legendary for the rest of
// the game, in every zone. The change belongs to the card, so it is a
// perpetual ModAddSupertypes record (perpetual.go), which follows the card
// through every zone change and is carried by the snapshot as it is.
// Run once, as the starting decks are set (stampStartingDecksLocked).
//
// Caller must hold g.mu in write mode.
func (g *Game) promoteCommanderPartnersLocked(p *Player) {
	if p == nil || p.Command == nil {
		return
	}
	var promoters, others []uuid.UUID
	for i := range p.Command.Cards {
		c := &p.Command.Cards[i]
		if !c.IsCommander || !commanderCandidate(c, p.ID) {
			continue
		}
		if promotesCommanderPartner(c) {
			promoters = append(promoters, c.InstanceID)
		}
		others = append(others, c.InstanceID)
	}
	if len(promoters) == 0 {
		return
	}
	for _, id := range others {
		if len(promoters) == 1 && promoters[0] == id {
			continue
		}
		c := g.findCardByIDLocked(id)
		if c == nil || c.HasSupertype("Legendary") {
			continue
		}
		_ = g.PerpetuallyModifyForEffect(id, commanderPromotionSource, AddSupertypesMod("Legendary"))
	}
}

// PutFromHandIntoCommandZoneAsCommanderForEffect is Join the Group's "You
// may put a legendary creature card from your hand into the command zone.
// It's also your commander.": the card `cardID` in `owner`'s hand gets the
// commander designation for `owner` (MakeCommanderForEffect) and moves into
// their command zone through the routed move every zone change shares. The
// designation is given first, so the card arrives as a commander whatever
// the move does. A card no longer in that hand is left alone and reports
// false.
//
// Caller must hold g.mu in write mode.
func (g *Game) PutFromHandIntoCommandZoneAsCommanderForEffect(owner, cardID uuid.UUID) (bool, error) {
	p := g.playerByIDLocked(owner)
	if p == nil || p.Hand == nil || !p.Hand.Contains(cardID) {
		return false, nil
	}
	if !g.MakeCommanderForEffect(owner, cardID) {
		return false, nil
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{CardID: cardID, Dst: ZoneCommand, Actor: owner})
	return err == nil, err
}
