package game

import (
	"strconv"

	"github.com/google/uuid"
)

// face_up_becomes.go — S82 GAP11 seam S11-10 (#6479): The Good Time Sleuth's
// "Secretly choose one of them. As that creature is turned face up, reveal
// the choice and it becomes a 5/5 black Demon."
//
// The secret is data on the one face-down object it names
// (FaceDownListing.TurnedUpBecomes): it does not change the face-down body,
// nothing projects it to the wire, and it is cleared with the rest of the
// face-down state. finishTurnFaceUpLocked, the one finisher every route up
// goes through (the special action, a granted ability's effect, any other
// effect), reads it before the state is cleared and hands it here, where the
// choice is revealed to the table and the change applies as an indefinite
// effect pinned to the object (CR 708.11: applied while it is being turned
// face up, so a "when turned face up" trigger already sees a 5/5 Demon).
// No func reachable from Game.

// faceUpBecomesLocked applies `b` to the permanent `cardID` that has just
// been turned face up. A nil `b` does nothing.
//
// Caller must hold g.mu (write).
func (g *Game) faceUpBecomesLocked(cardID uuid.UUID, b *FaceUpBecomes) {
	if b == nil {
		return
	}
	var mods []Mod
	if len(b.CreatureTypes) > 0 {
		mods = append(mods, SetCreatureTypesMod(b.CreatureTypes...))
	}
	if len(b.Colors) > 0 {
		mods = append(mods, SetColorsMod(b.Colors...))
	}
	mods = append(mods, SetBasePowerMod(b.Power), SetBaseToughnessMod(b.Toughness))
	label := b.SourceName + " — the secret choice: it becomes a " + faceUpBecomesText(b)
	g.RevealForEffect(RevealSpec{Player: b.Controller, Source: b.Source, Reason: label, Cards: []uuid.UUID{cardID}})
	g.appendScopedEffectLocked(b.Source, g.PinnedObjectsLocked(cardID), ScopeNone, b.Controller,
		mods, g.PinnedTo(IndefiniteDuration(), cardID), label, timeNowUnixNano())
}

// faceUpBecomesText is "5/5 black Demon" for the log.
func faceUpBecomesText(b *FaceUpBecomes) string {
	out := strconv.Itoa(b.Power) + "/" + strconv.Itoa(b.Toughness)
	for _, c := range b.Colors {
		out += " " + manaColorWords[c]
	}
	for _, t := range b.CreatureTypes {
		out += " " + t
	}
	return out
}

// SecretlyBecomesAsTurnedFaceUpForEffect pins `b` to the face-down
// permanent `cardID` as its secret (FaceDownListing.TurnedUpBecomes). A
// permanent with no listing gets the default body listed (CR 708.2a's 2/2,
// FaceDownBody), so its characteristics do not change; one with a listing
// keeps it. False, with nothing pinned, for a permanent that is not face
// down on the battlefield.
//
// Caller must hold g.mu (write).
func (g *Game) SecretlyBecomesAsTurnedFaceUpForEffect(cardID uuid.UUID, b FaceUpBecomes) bool {
	idx := findCardOnBattlefield(g, cardID)
	if idx < 0 {
		return false
	}
	c := &g.Battlefield.Cards[idx]
	if !c.faceDownPermanent() {
		return false
	}
	listed := c.FaceDownListed.clone()
	if listed == nil {
		body, _ := FaceDownBody(c.FaceDownKind)
		listed = &FaceDownListing{Types: body.Types, Power: body.Power, Toughness: body.Toughness}
	}
	cp := b
	cp.Colors = append([]string(nil), b.Colors...)
	cp.CreatureTypes = append([]string(nil), b.CreatureTypes...)
	listed.TurnedUpBecomes = &cp
	c.FaceDownListed = listed
	return true
}
