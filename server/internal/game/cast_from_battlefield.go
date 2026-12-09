package game

import "github.com/google/uuid"

// cast_from_battlefield.go — S82 GAP11 seam S11-09 (#6479): "Spellmorph
// {B} (You may cast this card face down as a 2/2 creature for {3}. Cast it
// any time for its spellmorph cost.)" (Spellmorph Raise Dead, a Mystery
// Booster 2 playtest card).
//
// The face-down half is morph's (CR 702.37a), declared with a FaceDownCast
// that offers no way face up (FaceDownCast.NoTurnFaceUp): the card is an
// instant, and an instant or sorcery card is never turned face up
// (CR 701.40g, 701.58g, 730.2g say so of every other face-down route).
//
// The other half is a cast whose source is the BATTLEFIELD: the face-down
// permanent's card is cast as the spell it is, for its spellmorph cost, the
// way morph's own face-up half works "any time the card is face down"
// (CR 702.37a). The pieces are the ones every other cast source has:
//
//   - the zone. castZoneFromWire("battlefield"), and castSourceZoneLocked
//     answers the battlefield only for a face-down permanent the caster
//     controls whose card declares the battlefield among its CastableZones
//     (Spec.CastableZones), with the price on a zone-bound AlternativeCost
//     (FromZone: ZoneBattlefield) as flashback's is on the graveyard;
//   - the card. The cast is judged on the CARD (CR 601.2a moves the card,
//     not the 2/2 projection; CR 708.9 reveals it as it leaves): CastSpell
//     turns its value copy face up before any gate reads it
//     (castCardFromBattlefield);
//   - the move. A permanent leaving the battlefield is a battlefield exit,
//     whatever its destination: the exit's LKI, the forget of what the
//     object did this turn, the zone-move and leaves-the-battlefield events
//     and the prompt pruning all run (castLeaveBattlefieldLocked), and
//     MoveCard's exit cleanup ends the face-down state, the counters, the
//     damage and the combat role with the object (CR 400.7);
//   - the readers. The enumerator walks the seat's face-down permanents
//     (CastFromBattlefieldCandidateLocked) and the view stamps the same
//     card for its controller.

// castsFromBattlefieldLocked reports whether `player` may cast the card
// under face-down permanent `c` from the battlefield: c is face down, they
// control it, and its card declares the battlefield a place it is cast
// from. Caller must hold g.mu.
func (g *Game) castsFromBattlefieldLocked(player uuid.UUID, c *Card) bool {
	if c == nil || !c.faceDownPermanent() || c.Controller != player {
		return false
	}
	return CardCastableFromZone(faceUpCatalogKey(*c), ZoneBattlefield)
}

// CastFromBattlefieldCandidateLocked is the card a cast of face-down
// permanent `id` from the battlefield by `player` would be, turned face up
// (castCardFromBattlefield), or false when no such cast exists. The
// enumerator's and the view's question.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastFromBattlefieldCandidateLocked(player, id uuid.UUID) (Card, bool) {
	c := findBattlefieldCard(g, id)
	if !g.castsFromBattlefieldLocked(player, c) {
		return Card{}, false
	}
	return castCardFromBattlefield(*c), true
}

// castCardFromBattlefield is the card a face-down permanent is cast as: its
// own face up, with none of the permanent's state or its layered view
// (the 2/2 creature), which end with the object as it moves (CR 400.7).
// The value copy is put through MoveCard's own forgetting, on throwaway
// zones, so nothing the move would clear is read by an announce gate.
func castCardFromBattlefield(c Card) Card {
	src := newZone(ZoneBattlefield, c.Owner)
	src.PushTop(c)
	if moved, err := MoveCard(src, newZone(ZoneStack, c.Owner), c.InstanceID); err == nil {
		c = moved
	}
	c.ClearFaceDown()
	c.effective = nil
	return c
}

// castLeaveBattlefieldLocked moves a permanent being cast from the
// battlefield to the stack as a battlefield exit (executeBattlefieldLeaveLocked's
// bookkeeping, with the stack for a destination). Caller must hold g.mu.
func (g *Game) castLeaveBattlefieldLocked(cardID uuid.UUID) error {
	owner := uuid.Nil
	if c := findBattlefieldCard(g, cardID); c != nil {
		owner = c.Owner
	}
	lki := g.battlefieldExitLocked(cardID)
	if _, err := MoveCard(g.Battlefield, g.Stack, cardID); err != nil {
		return err
	}
	g.EmitEvent(Event{Kind: EventZoneMove, Actor: owner, CardID: cardID, OldZone: ZoneBattlefield, NewZone: ZoneStack})
	ltb := Event{Kind: EventLTB, CardID: cardID, Actor: owner, NewZone: ZoneStack}
	lki.stamp(&ltb)
	g.EmitEvent(ltb)
	g.pruneSacrificeChoicesLocked()
	g.pruneCardSetChoicesLocked()
	g.pruneStaleZoneChangeChoicesLocked()
	return nil
}
