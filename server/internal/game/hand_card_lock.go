package game

import "github.com/google/uuid"

// hand_card_lock.go — S82 (#5458): ONE card in a hand that its owner
// plays with revealed and can't play, until that player's next turn.
//
// Firestorm Phoenix: "If this creature would die, return it to its
// owner's hand instead. Until that player's next turn, that player plays
// with that card revealed in their hand and can't play it."
//
// The whole-hand states already exist: ADR 0199's "play with your hand
// revealed" (hand_revealed.go) and ADR 0066's "can't play cards from
// your hand" (hand_play_ban.go). This is the per-CARD sibling of both,
// one stored record that says the two things together:
//
//   - the card is shown to every player while it lasts (CR 701.20a:
//     "show that card to all players"), so the view marks it known to
//     every seat (protocol.stampHandRevealed);
//   - its owner can't play it: CastGateLocked refuses a cast of it out
//     of the hand and LandPlayGateLocked a land play of it (CR 305.1,
//     CR 116.2a: playing is casting or playing a land), so the cast
//     path, the bot enumerator and the view's `cant_cast` stamp all see
//     it, as they see Memory Vessel's ban.
//
// The record is a ModHandCardLocked ScopedEffect, scope ScopeGame,
// naming the player in Player and the card in Objects[0] as the OBJECT
// it was in the hand (instance ID and Card.ObjectEpoch). CR 400.7: once
// the card leaves the hand it is a new object, and if it ever comes
// back it is a newer one still, so the record no longer names it and
// says nothing — the reader asks the epoch, nothing has to be swept
// when the card moves. The duration is CR 611.2a's stated one,
// UntilYourNextTurn for that player, asked on every read for the
// reason handPlayBanLocked gives.
//
// The record is written AFTER the card has landed in the hand, never
// from inside a Replace callback, because the card has no hand epoch
// until it is there and a later replacement may still send it somewhere
// else (CR 614.6: the instruction about "that card" in a hand is then
// impossible and ignored). So a replacement only DECLARES it on the move
// event (LockHandCardAfterReplacedMoveForEffect), exactly as Ugin's
// Nexus declares its extra turn (move_extra_turn.go), and the move's
// tail writes it if the card is in a hand (runMoveTailLocked).

// ModHandCardLocked is "<player> plays with <that card> revealed in
// their hand and can't play it" for a duration (S82, Firestorm Phoenix;
// CR 701.20a, CR 305.1). Scope ScopeGame. Player is the hand's owner and
// Objects[0] the card as the object it is in that hand (CR 400.7). Read
// by handCardLockLocked, which CastGateLocked and LandPlayGateLocked
// ask, and by RevealedHandCardsLocked, which the view asks. A
// ScopedEffect for ModCantPlayLands' reason: an older binary refuses a
// restore point naming the kind instead of letting the card be played.
const ModHandCardLocked ModKind = "handCardLocked"

// handCardLockReason is the clause a refused play reports, before the
// source's name.
const handCardLockReason = "This card is revealed and can't be played"

// handCardLockModProblem checks a ModHandCardLocked mod's shape: one
// named object and the player whose hand holds it. "" when the mod is
// sound, and for every other kind.
func handCardLockModProblem(m Mod) string {
	if m.Kind != ModHandCardLocked {
		return ""
	}
	if len(m.Objects) != 1 || m.Objects[0].ID == uuid.Nil {
		return "a handCardLocked mod names exactly one card"
	}
	if m.Player == uuid.Nil {
		return "a handCardLocked mod names the player whose hand holds the card"
	}
	return ""
}

// LockHandCardForEffect registers "<the hand's owner> plays with <card>
// revealed in their hand and can't play it until their next turn" over
// the card as it is in a hand right now. Reports whether a record was
// written: false when the card is in no hand, or its owner has left
// the game (CR 800.4a).
//
// Caller must hold g.mu (write).
func (g *Game) LockHandCardForEffect(sourceID, cardID uuid.UUID, label string) bool {
	z, i := g.locateCardLocked(cardID)
	if z == nil || z.Kind != ZoneHand || i < 0 || i >= len(z.Cards) {
		return false
	}
	p := g.playerByIDLocked(z.Owner)
	if p == nil || p.Eliminated {
		return false
	}
	ref := ObjectRef{ID: cardID, Epoch: z.Cards[i].ObjectEpoch}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, uuid.Nil,
		[]Mod{{Kind: ModHandCardLocked, Player: z.Owner, Objects: []ObjectRef{ref}}},
		g.UntilYourNextTurnDuration(z.Owner), label)
}

// handCardLockLocked is THE reader: does a live record stop `player`
// playing `card` from their hand right now? It returns the clause, with
// the source's name, and the source. A record whose card has left the
// hand since (another epoch) or whose duration has run out says nothing.
//
// Caller must hold g.mu (read or write).
func (g *Game) handCardLockLocked(player uuid.UUID, card Card) (reason string, source uuid.UUID, locked bool) {
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		for _, m := range e.Mods {
			if m.Kind != ModHandCardLocked || m.Player != player || len(m.Objects) != 1 {
				continue
			}
			if m.Objects[0].ID != card.InstanceID || m.Objects[0].Epoch != card.ObjectEpoch {
				continue
			}
			if g.durationExpiredLocked(e.Duration, false) {
				continue
			}
			reason = handCardLockReason
			if e.SourceName != "" {
				reason += " — " + e.SourceName
			}
			return reason, e.Source.ID, true
		}
	}
	return "", uuid.Nil, false
}

// RevealedHandCardsLocked returns the cards in `player`'s hand that a
// live ModHandCardLocked record reveals to every player right now (CR
// 701.20a), in hand order. Empty when there are none. The view marks
// each one known to every seat.
//
// Caller must hold g.mu (read or write).
func (g *Game) RevealedHandCardsLocked(player uuid.UUID) []uuid.UUID {
	p := g.playerByIDLocked(player)
	if p == nil || p.Hand == nil {
		return nil
	}
	var out []uuid.UUID
	for i := range p.Hand.Cards {
		if _, _, ok := g.handCardLockLocked(player, p.Hand.Cards[i]); ok {
			out = append(out, p.Hand.Cards[i].InstanceID)
		}
	}
	return out
}

// handLockInstruction is one declared hand lock: the source the record
// and the log credit, and the label it is written under. Fixed as the
// replacement applies.
type handLockInstruction struct {
	Source uuid.UUID
	Label  string
}

// LockHandCardAfterReplacedMoveForEffect declares, from a replacement's
// Replace callback, that the modified zone-change event also locks the
// moved card in the hand it lands in ("return it to its owner's hand
// instead. Until that player's next turn, that player plays with that
// card revealed in their hand and can't play it"). The move's tail
// writes the record once the card is there (runMoveTailLocked); a card
// a later replacement sent anywhere but a hand gets none (CR 614.6).
//
// Returns ErrInvalidParam for an event that is not a zone change.
//
// Caller must hold g.mu (Replace callbacks always do).
func (g *Game) LockHandCardAfterReplacedMoveForEffect(ev *ReplacementEvent, source uuid.UUID, label string) error {
	if ev == nil || ev.Kind != RepEventMove {
		return ErrInvalidParam
	}
	// A fresh backing array, for the reason the extra turns take one.
	n := len(ev.handLocksAfterMove)
	ev.handLocksAfterMove = append(ev.handLocksAfterMove[:n:n], handLockInstruction{Source: source, Label: label})
	return nil
}

// lockHandCardsAfterMoveLocked writes each declared hand lock if the
// card landed in a hand, and clears the list so a re-entered tail
// cannot write them twice.
//
// Caller must hold g.mu.
func (g *Game) lockHandCardsAfterMoveLocked(ev *ReplacementEvent) {
	if ev == nil || len(ev.handLocksAfterMove) == 0 {
		return
	}
	in := ev.handLocksAfterMove
	ev.handLocksAfterMove = nil
	if ev.Canceled {
		return
	}
	for _, l := range in {
		g.LockHandCardForEffect(l.Source, ev.CardID, l.Label)
	}
}
