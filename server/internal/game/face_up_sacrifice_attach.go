package game

import (
	"slices"

	"github.com/google/uuid"
)

// face_up_sacrifice_attach.go — S82 (#5458): Gift of Doom.
//
//	"Morph—Sacrifice another creature. (You may cast this card face down
//	 as a 2/2 creature for {3}. Turn it face up any time for its morph
//	 cost.)
//	 As this Aura is turned face up, you may attach it to a creature."
//
// # A morph cost that is a sacrifice
//
// #6249's reveal cost (face_up_reveal.go) end to end, with a sacrifice:
// the declaration carries it (FaceDownCast.FaceUpSacrificeAnotherCreature),
// the offer copies it (SpecialAction.SacrificeAnotherCreature) and is made
// only while the controller controls another creature that can be
// sacrificed, the payload names it (SpecialActionParams.SacrificeID, wire
// sacrifice_id, the same field ignore_effect uses), the view lists the
// candidates (FaceUpSacrificeOptionsForEffect) and the enumerator names the
// first. Paying it is CR 702.37e's "pay that cost": the creature is
// sacrificed (CR 701.21a) through the cost path every sacrifice cost uses,
// before the permanent is turned face up. "Another": never the face-down
// permanent itself.
//
// # "As this Aura is turned face up, you may attach it to a creature"
//
// CR 708.11 applies an "As [this permanent] is turned face up" ability
// while the permanent is being turned face up, not afterward, so for the
// special action the choice rides the payload (SpecialActionParams.AttachID,
// wire attach_id; uuid.Nil is "don't"), is validated before anything is
// paid against the card as it will be face up (its enchant clause and any
// protection, CR 303.4a, 702.16), and the Aura is attached before
// EventTurnedFaceUp goes out (finishTurnFaceUpLocked). It is not
// targeted, so hexproof and shroud do not stop it (CR 115.10a's "attach"
// is not "target"). An Aura not attached is put into its owner's
// graveyard by the state-based actions (CR 704.5m), as printed.
//
// When an EFFECT turns the card face up (CR 708.8) there is no payload, so
// its controller is asked with a may-pick over the same hosts
// (faceUpAttachPick) while the resolution that turned it is held open.

// turnFaceUpSacrificeLabel is the menu row and the log line for the cost.
const turnFaceUpSacrificeLabel = "Turn face up — sacrifice another creature"

// faceUpSacrificeOffered reports whether an offer's cost includes a
// sacrifice.
func faceUpSacrificeOffered(sa SpecialAction) bool { return sa.SacrificeAnotherCreature }

// FaceUpSacrificeOptionsForEffect is the creatures `actor` controls, other
// than the face-down permanent `source`, that can be sacrificed to pay this
// offer, in battlefield order. Nil for an offer with no sacrifice cost.
//
// Caller must hold g.mu (read or write). Read-only.
func (g *Game) FaceUpSacrificeOptionsForEffect(actor, source uuid.UUID, sa SpecialAction) []uuid.UUID {
	if !faceUpSacrificeOffered(sa) || g.Battlefield == nil {
		return nil
	}
	var ids []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == source || c.Controller != actor || !c.IsCreature() {
			continue
		}
		ids = append(ids, c.InstanceID)
	}
	return g.sacrificeableLocked(ids)
}

// faceUpSacrificePayableLocked reports whether `actor` could pay this
// offer's sacrifice right now. True for every offer with none.
func (g *Game) faceUpSacrificePayableLocked(actor, source uuid.UUID, sa SpecialAction) bool {
	return !faceUpSacrificeOffered(sa) || len(g.FaceUpSacrificeOptionsForEffect(actor, source, sa)) > 0
}

// checkFaceUpSacrificeLocked validates the creature named to pay: one is
// required when the offer has a sacrifice cost and must be one of
// FaceUpSacrificeOptionsForEffect; one is refused otherwise.
func (g *Game) checkFaceUpSacrificeLocked(p *Player, source uuid.UUID, sa SpecialAction, sacrificeID uuid.UUID) error {
	if !faceUpSacrificeOffered(sa) {
		if sacrificeID != uuid.Nil {
			return ErrInvalidParam
		}
		return nil
	}
	if sacrificeID == uuid.Nil || !slices.Contains(g.FaceUpSacrificeOptionsForEffect(p.ID, source, sa), sacrificeID) {
		return ErrInvalidParam
	}
	return nil
}

// payFaceUpSacrificeLocked sacrifices the named creature (CR 701.21a). A
// no-op for an offer with no sacrifice cost. Validated beforehand by
// checkFaceUpSacrificeLocked.
func (g *Game) payFaceUpSacrificeLocked(sa SpecialAction, sacrificeID uuid.UUID) error {
	if !faceUpSacrificeOffered(sa) || sacrificeID == uuid.Nil {
		return nil
	}
	return g.payCostSacrificesLocked([]uuid.UUID{sacrificeID}, nil)
}

// faceUpMayAttachLocked reports whether the card the face-down permanent
// `c` is says "As this Aura is turned face up, you may attach it to a
// creature" (FaceDownCast.AsTurnedFaceUpMayAttach), read off its catalog
// row as finishTurnFaceUpLocked reads AsTurnedFaceUp.
func faceUpMayAttachLocked(c *Card) bool {
	alt := FaceDownCastFor(faceUpCatalogKey(*c))
	return alt != nil && alt.FaceDown != nil && alt.FaceDown.AsTurnedFaceUpMayAttach
}

// FaceUpAttachOptionsForEffect is the creatures the face-down permanent
// `source` could be attached to as it is turned face up, judged as the
// card it will be (its enchant clause and protection), excluding
// `except` (the creature a sacrifice cost is giving up). Nil when the
// card prints no such clause.
//
// Caller must hold g.mu (read or write). Read-only.
func (g *Game) FaceUpAttachOptionsForEffect(source, except uuid.UUID) []uuid.UUID {
	c := findBattlefieldCard(g, source)
	if c == nil || g.Battlefield == nil || !faceUpMayAttachLocked(c) {
		return nil
	}
	probe := *c
	probe.ClearFaceDown()
	probe.effective = nil
	var out []uuid.UUID
	for i := range g.Battlefield.Cards {
		h := &g.Battlefield.Cards[i]
		if h.InstanceID == source || h.InstanceID == except || !h.IsCreature() {
			continue
		}
		if g.attachmentLegalOnLocked(&probe, TargetRef{Kind: TargetCard, ID: h.InstanceID}, 0) {
			out = append(out, h.InstanceID)
		}
	}
	return out
}

// checkFaceUpAttachLocked validates the host named for "you may attach it
// to a creature": none is always allowed (the "may"), one is refused for a
// card that prints no such clause, and must otherwise be one of
// FaceUpAttachOptionsForEffect.
func (g *Game) checkFaceUpAttachLocked(source, sacrificeID, attachID uuid.UUID) error {
	if attachID == uuid.Nil {
		return nil
	}
	if !slices.Contains(g.FaceUpAttachOptionsForEffect(source, sacrificeID), attachID) {
		return ErrInvalidParam
	}
	return nil
}

// attachAsTurnedFaceUpLocked attaches the just-turned-up Aura to `host`, or
// (host uuid.Nil, fromEffect) asks its controller where, for a card that
// prints the clause. A host that is no longer legal is not attached to.
//
// Caller must hold g.mu (write).
func (g *Game) attachAsTurnedFaceUpLocked(cardID, host uuid.UUID, fromEffect bool) {
	c := findBattlefieldCard(g, cardID)
	if c == nil {
		return
	}
	alt := FaceDownCastFor(faceUpCatalogKey(*c))
	if alt == nil || alt.FaceDown == nil || !alt.FaceDown.AsTurnedFaceUpMayAttach {
		return
	}
	if host != uuid.Nil {
		if g.AttachLegalForEffect(cardID, host) {
			_ = g.AttachForEffect(cardID, TargetRef{Kind: TargetCard, ID: host})
		}
		return
	}
	if !fromEffect {
		return
	}
	var options []uuid.UUID
	for i := range g.Battlefield.Cards {
		h := &g.Battlefield.Cards[i]
		if h.InstanceID != cardID && h.IsCreature() && g.AttachLegalForEffect(cardID, h.InstanceID) {
			options = append(options, h.InstanceID)
		}
	}
	if len(options) == 0 {
		return
	}
	g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser:  c.Controller,
		Source:   cardID,
		Question: EffectiveOf(c).Name + " — attach it to a creature as it is turned face up?",
		Cards:    options,
		Min:      0,
		Max:      1,
		LiveZone: ZoneBattlefield,
		ThenKey:  faceUpAttachPick,
	})
}

// faceUpAttachPick attaches the Aura to the creature picked, if any. An
// on-disk key: never renamed, never reused.
var faceUpAttachPick = RegisterChooseCardsThen("choose-cards/engine-attach-as-turned-face-up",
	func(g *Game, r CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		if g.AttachLegalForEffect(r.Source, r.Picked[0]) {
			return g.AttachForEffect(r.Source, TargetRef{Kind: TargetCard, ID: r.Picked[0]})
		}
		return nil
	})
