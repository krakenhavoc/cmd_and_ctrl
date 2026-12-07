package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// face_up_discard_return.go — S82 (#5580, #5553): two more morph costs
// that are not mana.
//
//	Gathan Raiders  "Morph—Discard a card."
//	Fathom Seer     "Morph—Return two Islands you control to their
//	                 owner's hand."
//
// #6249's reveal cost (face_up_reveal.go) end to end, with a discard and
// with a return:
//
//   - the declaration carries it (FaceDownCast.FaceUpDiscard,
//     FaceDownCast.FaceUpReturn) and the offer copies it
//     (SpecialAction.DiscardCost, SpecialAction.ReturnSubtype and
//     ReturnCount);
//   - the offer is made only while the controller can pay it: a card in
//     hand, or that many Islands they control (SpecialActionsOfferedLocked
//     through faceUpDiscardReturnPayableLocked), so the enumerator, the
//     view and the engine agree;
//   - the payload names the cards (SpecialActionParams.DiscardID, wire
//     discard_id; SpecialActionParams.ReturnIDs, wire return_ids), refused
//     for any other offer and for a card that cannot pay;
//   - the view lists the candidates (FaceUpDiscardOptionsForEffect,
//     FaceUpReturnOptionsForEffect) for the client's picker, and the
//     enumerator names the first.
//
// Paying is CR 702.37e's "pay that cost, then turn the permanent face
// up": the card is discarded (CR 701.9a) as a cost (DiscardCauseCost), or
// the permanents go to their owners' hands through the cost path every
// return-to-hand cost uses, before the permanent turns face up. The
// face-down permanent itself is never one of the returned permanents: it
// could not then be turned face up.

// turnFaceUpDiscardLabel is the menu row and the log line for a discard.
const turnFaceUpDiscardLabel = "Turn face up — discard a card"

// turnFaceUpDiscardSubtypeLabel is the menu row and the log line for a
// narrowed discard: "Turn face up — discard a Zombie card" (Putrid Raptor).
func turnFaceUpDiscardSubtypeLabel(subtype string) string {
	return "Turn face up — discard " + articleFor(strings.ToLower(subtype)) + " " + subtype + " card"
}

// turnFaceUpReturnLabel is the menu row and the log line for a return:
// "Turn face up — return two Islands you control to their owner's hand".
func turnFaceUpReturnLabel(subtype string, n int) string {
	what := "a " + subtype
	if n != 1 {
		what = countWord(n) + " " + subtype + "s"
	}
	return "Turn face up — return " + what + " you control to their owner's hand"
}

// turnFaceUpSacrificeNLabel is the menu row and the log line for a
// sacrifice of several permanents: "Turn face up — sacrifice two
// Mountains" (Skirk Volcanist).
func turnFaceUpSacrificeNLabel(subtype string, n int) string {
	what := "a " + subtype
	if n != 1 {
		what = countWord(n) + " " + subtype + "s"
	}
	return "Turn face up — sacrifice " + what
}

// FaceUpDiscardOptionsForEffect is the cards in `actor`'s hand that can be
// discarded to pay this offer, in hand order: with the offer's subtype
// when it names one ("a Zombie card", Putrid Raptor). Nil for an offer with no
// discard cost.
//
// Caller must hold g.mu (read or write). Read-only.
func (g *Game) FaceUpDiscardOptionsForEffect(actor uuid.UUID, sa SpecialAction) []uuid.UUID {
	if !sa.DiscardCost {
		return nil
	}
	p := g.playerByIDLocked(actor)
	if p == nil || p.Hand == nil {
		return nil
	}
	out := make([]uuid.UUID, 0, len(p.Hand.Cards))
	for _, c := range p.Hand.Cards {
		if sa.DiscardSubtype != "" && !c.HasSubtype(sa.DiscardSubtype) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// FaceUpReturnOptionsForEffect is the permanents `actor` controls with the
// offer's land subtype, other than the face-down permanent `source`, that
// can be returned to pay it, in battlefield order. Nil for an offer with
// no return cost.
//
// Caller must hold g.mu (read or write). Read-only.
func (g *Game) FaceUpReturnOptionsForEffect(actor, source uuid.UUID, sa SpecialAction) []uuid.UUID {
	if sa.ReturnCount <= 0 || g.Battlefield == nil {
		return nil
	}
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == source || c.Controller != actor || !c.HasSubtype(sa.ReturnSubtype) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	if sa.ReturnSacrifices {
		// A permanent that can't be sacrificed can't pay (CR 701.21a).
		out = g.sacrificeableLocked(out)
	}
	return out
}

// faceUpDiscardReturnPayableLocked reports whether `actor` could pay this
// offer's discard and return costs right now. True for every offer with
// neither.
func (g *Game) faceUpDiscardReturnPayableLocked(actor, source uuid.UUID, sa SpecialAction) bool {
	if sa.DiscardCost && len(g.FaceUpDiscardOptionsForEffect(actor, sa)) == 0 {
		return false
	}
	return sa.ReturnCount <= 0 || len(g.FaceUpReturnOptionsForEffect(actor, source, sa)) >= sa.ReturnCount
}

// checkFaceUpDiscardLocked validates the card named to pay a discard: one
// is required when the offer has a discard cost and must be in the actor's
// hand; one is refused otherwise.
func (g *Game) checkFaceUpDiscardLocked(p *Player, sa SpecialAction, discardID uuid.UUID) error {
	if !sa.DiscardCost {
		if discardID != uuid.Nil {
			return ErrInvalidParam
		}
		return nil
	}
	if discardID == uuid.Nil || !slices.Contains(g.FaceUpDiscardOptionsForEffect(p.ID, sa), discardID) {
		return ErrInvalidParam
	}
	return nil
}

// checkFaceUpReturnLocked validates the permanents named to pay a return:
// exactly the offer's count of distinct candidates when it has a return
// cost; none otherwise.
func (g *Game) checkFaceUpReturnLocked(p *Player, source uuid.UUID, sa SpecialAction, ids []uuid.UUID) error {
	if sa.ReturnCount <= 0 {
		if len(ids) > 0 {
			return ErrInvalidParam
		}
		return nil
	}
	if len(ids) != sa.ReturnCount {
		return ErrInvalidParam
	}
	opts := g.FaceUpReturnOptionsForEffect(p.ID, source, sa)
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if seen[id] || !slices.Contains(opts, id) {
			return ErrInvalidParam
		}
		seen[id] = true
	}
	return nil
}

// payFaceUpDiscardLocked discards the named card as a cost (CR 701.9a).
// A no-op for an offer with no discard cost. Validated beforehand by
// checkFaceUpDiscardLocked.
func (g *Game) payFaceUpDiscardLocked(p *Player, source uuid.UUID, sa SpecialAction, discardID uuid.UUID) error {
	if !sa.DiscardCost || discardID == uuid.Nil {
		return nil
	}
	return g.discardCardsLocked(p.ID, []uuid.UUID{discardID}, discardOptions{cause: DiscardCauseCost, source: source})
}

// payFaceUpReturnLocked returns the named permanents to their owners'
// hands as a cost. A no-op for an offer with no return cost. Validated
// beforehand by checkFaceUpReturnLocked.
func (g *Game) payFaceUpReturnLocked(p *Player, source uuid.UUID, sa SpecialAction, ids []uuid.UUID) error {
	if sa.ReturnCount <= 0 || len(ids) == 0 {
		return nil
	}
	if sa.ReturnSacrifices {
		return g.payAbilityCostSacrificesLocked(source, ids, nil)
	}
	_, err := g.payReturnToHandCostLocked(p.ID, source, ids, nil)
	return err
}
