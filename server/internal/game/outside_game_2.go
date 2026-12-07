package game

import "github.com/google/uuid"

// outside_game_2.go — outside the game II (S82 seam S8-11, #6479).
//
// ADR 0191 made a deck's sideboard the player's outside-the-game pool and
// ADR 0198 the card database for a deck that seated none; both end with
// the cards in Player.Sideboard, a ZoneOutside container. Its doors were
// one-way and led to the hand, the library or the stack
// (BringFromOutsideForEffect, PutFromOutsideIntoLibraryForEffect, the
// cast permissions of cast_outside.go). This file adds the doors the
// next cards print, every one of them an effect that brings a card in or
// sends one out by name (CR 400.11b, 400.11c):
//
//   - OUTSIDE TO EXILE. "Choose a playtest card you own from outside the
//     game. Exile it" (Fear of the Unknown) and "look at four random
//     cards from your sideboard and exile one face down" (Compleated
//     Clone Shell): ExileFromOutsideForEffect, face up or face down and
//     linked to the exiling object (CR 607.2a, 406.3).
//   - HAND TO OUTSIDE. "Exchange that card with a card in your hand"
//     (Wizened Arbiter, CR 701.12a/d): PutFromHandOutsideForEffect, the
//     move the other way. A card that leaves the game is a new object
//     with no memory of the old one (CR 400.7), and it is its owner's,
//     in their container, where every wish can find it again.
//   - OWNER TO OWNER. "Gift a nonland card you own from outside the game
//     to an opponent ... The gift's recipient owns that card" (The
//     Charitable Kids): GiveOutsideCardForEffect moves the card into the
//     recipient's container and makes them its owner.
//   - A RANDOM LOOK. "Look at four random cards from your sideboard":
//     LookAtRandomOutsideCardsForEffect, from the pick stream.
//
// All of it is data: no func reaches Game, and the cards' continuations
// are registered keys.

// OutsideExile is ExileFromOutsideForEffect's request.
type OutsideExile struct {
	// Player owns the card and its container. Required.
	Player uuid.UUID
	// CardID is the card in Player's container. Required.
	CardID uuid.UUID
	// Source is the card whose effect exiles it, stamped on the event.
	Source uuid.UUID
	// FaceDown exiles the card face down (CR 406.3): FaceDownHidden is
	// the imprint and hideaway kind, whose viewer is the controller of
	// Link (Clone Shell's "exile one face down"). FaceDownNone is face up.
	FaceDown FaceDownKind
	// Link is the CR 607.2a "exiled with" object, the zero ref for none.
	// A FaceDownHidden exile names it as its hider too.
	Link PermissionCardRef
}

// ExileFromOutsideForEffect moves a card `e.Player` owns outside the game
// into exile, and reports whether it did: false when the card is not in
// that player's container. The card lands as every exile does (MoveCard's
// CR 400.7 resets), public when face up, seen only by Link's controller
// when hidden, linked to Link (Card.ExiledWith) and marked as exiled by
// the resolving ability's controller (Card.ExiledByAbilityOf), and the
// move is announced as a zone change from outside the game.
//
// No replacement window opens: a card outside the game is not a card a
// "would be put into exile" replacement can name before it is in the game,
// as BringFromOutsideForEffect's move into a hand opens none.
//
// Caller must hold g.mu (write).
func (g *Game) ExileFromOutsideForEffect(e OutsideExile) bool {
	p := g.playerByIDLocked(e.Player)
	if p == nil || p.Sideboard == nil || g.Exile == nil || !p.Sideboard.Contains(e.CardID) {
		return false
	}
	if _, err := MoveCard(p.Sideboard, g.Exile, e.CardID); err != nil {
		return false
	}
	c := findZoneCard(g.Exile, e.CardID)
	if c == nil {
		return false
	}
	c.Owner = p.ID
	c.Controller = p.ID
	if e.FaceDown == FaceDownNone {
		g.markCardKnownInZoneLocked(g.Exile, e.CardID)
	} else {
		if e.FaceDown == FaceDownHidden {
			c.HiddenBy = e.Link
		}
		g.applyFaceDownLandingLocked(g.Exile, e.CardID, e.FaceDown, nil)
	}
	if e.Link.ID != uuid.Nil {
		stampExiledWithLocked(g.Exile, e.CardID, e.Link, g.linkedExileAbilityLocked(e.Link), g.Turn.Seq)
	}
	g.stampExiledByAbilityLocked(g.Exile, e.CardID, g.resolutionCauseLocked())
	g.EmitEvent(Event{
		Kind:    EventZoneMove,
		Actor:   p.ID,
		Source:  e.Source,
		CardID:  e.CardID,
		OldZone: ZoneOutside,
		NewZone: ZoneExile,
	})
	return true
}

// PutFromHandOutsideForEffect moves a card from `playerID`'s hand to
// outside the game, into their own container (Wizened Arbiter's exchange,
// CR 701.12d: the two cards are the same player's). The card is a new
// object there (CR 400.7) that only its owner knows, and it stays theirs
// to bring back by any later effect. ErrCardNotFound when it is not in
// that hand.
//
// Caller must hold g.mu (write).
func (g *Game) PutFromHandOutsideForEffect(playerID, cardID uuid.UUID) error {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Hand == nil || !p.Hand.Contains(cardID) {
		return ErrCardNotFound
	}
	if p.Sideboard == nil {
		p.Sideboard = newZone(ZoneOutside, p.ID)
	}
	if _, err := MoveCard(p.Hand, p.Sideboard, cardID); err != nil {
		return ErrCardNotFound
	}
	if c := findZoneCard(p.Sideboard, cardID); c != nil {
		c.Owner = p.ID
		c.Controller = p.ID
		c.ClearKnown()
		c.AddKnower(p.ID)
	}
	g.EmitEvent(Event{
		Kind:    EventZoneMove,
		Actor:   p.ID,
		CardID:  cardID,
		OldZone: ZoneHand,
		NewZone: ZoneOutside,
	})
	return nil
}

// GiveOutsideCardForEffect moves a card `from` owns outside the game into
// `to`'s container and makes `to` its owner (The Charitable Kids: "The
// gift's recipient owns that card"). The recipient is told the card; it
// stays outside the game, where a permission granted to them can open it.
// Reports whether the card moved: false when it is not in `from`'s
// container, or `to` is not a player in the game.
//
// Caller must hold g.mu (write).
func (g *Game) GiveOutsideCardForEffect(from, to, cardID uuid.UUID) bool {
	src := g.playerByIDLocked(from)
	dst := g.playerByIDLocked(to)
	if src == nil || dst == nil || dst.Eliminated || src.Sideboard == nil || !src.Sideboard.Contains(cardID) {
		return false
	}
	if dst.Sideboard == nil {
		dst.Sideboard = newZone(ZoneOutside, dst.ID)
	}
	c, err := src.Sideboard.Remove(cardID)
	if err != nil {
		return false
	}
	c.Owner = dst.ID
	c.Controller = dst.ID
	c.IsSideboard = false
	c.AddKnower(dst.ID)
	dst.Sideboard.PushTop(c)
	return true
}

// LookAtRandomOutsideCardsForEffect is "look at N random cards from your
// sideboard": up to n cards of `player`'s outside pool, drawn from the
// game's pick stream, which the owner already knows. A seated sideboard
// (Player.HasSideboard) offers its own cards; without one the pool is the
// card database (ADR 0198), and each card is a random card of the C2
// catalog (CatalogCardPool, the owner's answer to GAP7 Q2) minted into
// the container as a pick is. Nil when the pool is closed (a player out
// of the game, or one whose decisions someone else makes: ADR 0167 §5).
//
// Caller must hold g.mu (write).
func (g *Game) LookAtRandomOutsideCardsForEffect(player, source uuid.UUID, n int) []uuid.UUID {
	p := g.playerByIDLocked(player)
	if p == nil || n <= 0 || !g.outsidePoolOpenLocked(player) {
		return nil
	}
	draw := RandomDraw{Player: player, Source: source}
	if p.HasSideboard {
		var ids []uuid.UUID
		for _, c := range p.SideboardCards() {
			if !c.CardCopy {
				ids = append(ids, c.InstanceID)
			}
		}
		return g.ChooseAtRandomForEffect(draw, ids, n)
	}
	var out []uuid.UUID
	for range n {
		template, ok := g.RandomCatalogCardForEffect(draw, CatalogCardFilter{})
		if !ok {
			break
		}
		if id := g.mintFromCollectionLocked(player, template); id != uuid.Nil {
			out = append(out, id)
		}
	}
	return out
}

// OutsidePlayPlaytestRightPermission is Playtest Wish's "You may play a
// playtest card you own from outside the game this turn, and mana of any
// type can be spent to cast it": Wish's standing one-use right
// (OutsidePlayRightPermission) narrowed to playtest cards, with mana of
// any type (CR 106.1b) spendable on the spell.
//
// Caller must hold g.mu.
func (g *Game) OutsidePlayPlaytestRightPermission(player, source uuid.UUID, sourceName string) CastPermission {
	perm := g.OutsidePlayRightPermission(player, source, sourceName)
	perm.Filter = PermissionFilter{PlaytestOnly: true}
	perm.AnyColor = true
	perm.AnyType = true
	perm.Label = sourceName + " — play a playtest card from outside the game; mana of any type can be spent to cast it"
	return perm
}

// GrantOutsidePlayPlaytestRightForEffect stores that right for `player`.
// Reports whether it was stored: nothing is granted to a player whose
// outside pool is closed (ADR 0167 §5).
//
// Caller must hold g.mu (write).
func (g *Game) GrantOutsidePlayPlaytestRightForEffect(player, source uuid.UUID, sourceName string) bool {
	if !g.outsidePoolOpenLocked(player) {
		return false
	}
	g.GrantCastPermissionForEffect(g.OutsidePlayPlaytestRightPermission(player, source, sourceName))
	return true
}

// outsidePickPlaytest is the naming pick of a right that opens only
// playtest cards: the database offers only names whose printing is a
// playtest card. An on-disk key: never renamed, never reused.
var outsidePickPlaytest = RegisterOutsidePick("engine/outside-pick-playtest",
	func(c Card, _ string) bool { return PermissionFilter{PlaytestOnly: true}.Matches(c) },
	func(*Game, CardsChosen) error { return nil })
