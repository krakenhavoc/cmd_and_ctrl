package game

import (
	"slices"

	"github.com/google/uuid"
)

// conjure_duplicate.go — "conjure a duplicate of <object> into <zone>"
// (S82 GAP7 seam S7-13, #6479; ADR 0099 amendment 2026-11-24).
//
// Like conjure itself (conjure.go), a duplicate is an Alchemy action the
// Comprehensive Rules do not define. The cards' rule is that a duplicate
// is a new CARD — not a token, not a copy (CR 707 does not apply) — with
// the original card's own printed characteristics and its perpetual
// changes (Card.PerpetualKeywords, Card.Perpetual: S7-04), and nothing
// else of the object it duplicates: no counters, no damage, no status, no
// attachment, no copy or text-changing effect applied to it, no
// continuous effect of any layer. It is owned by the player who conjured
// it and goes into the named zone exactly as a conjure by name does.
//
// # Where the template comes from
//
// A conjure by name builds its card from the catalog's registered
// template (ConjurableTemplate). A duplicate builds it from the OBJECT:
// its own printed values, as the CR 400.7 battlefield-leave path would
// put them back (restorePrintedSelf: a Clone's duplicate is a Clone, a
// transformed werewolf's is its front face, a Room's is the whole card),
// settled the way a deck import settles a card (SettleImported). The
// oracle ID comes with them, so every catalog hook keys on the duplicate
// as it does on the original, and no conjurable record is needed.
//
// The object may be in any zone the card index reaches (a hand, a
// library, a graveyard, exile, the battlefield, the command zone). An ID
// that is in no zone any more duplicates nothing; that is not an error,
// as the instruction has nothing to duplicate (CR 608.2b's "as much as
// possible"). A token, or a copy of a card that is not a card (CR 707.12,
// Card.CardCopy; a prepare copy), has no printed card to duplicate and
// duplicates nothing either: no printed duplicate instruction can reach
// one but Double team's, which says "if it's not a token".
//
// # What is not new
//
// The landing is conjure's own (conjureIntoOwnedZoneLocked,
// conjureOntoBattlefieldLocked): the same EventConjured per card, the
// same hidden-zone projection, the same entry pipeline. Nothing here is
// reachable from Game, and the duplicate is ordinary Card data, so the
// snapshot and the wire are unchanged.

// DuplicateTemplateOf is the printed template a duplicate of `src` is
// built from: src's own printed characteristics and its perpetual
// changes, and none of its game state. ok is false for an object that
// is not a card (a token, a copy of a card).
func DuplicateTemplateOf(src Card) (Card, bool) {
	if IsTokenPtr(&src) || src.TokenKey != "" || src.CardCopy || src.PrepareCopy {
		return Card{}, false
	}
	own := src
	// The copy and full-text effects applied to the object, not to the
	// card: the object's own values are the ones under them.
	own.restorePrintedSelf()
	t := Card{
		AstrotoriumBack:   own.AstrotoriumBack,
		AttractionLights:  slices.Clone(own.AttractionLights),
		StartingDefense:   own.StartingDefense,
		NeedsEffect:       own.NeedsEffect,
		PrintsManaAbility: own.PrintsManaAbility,
		WarpText:          own.WarpText,
		FlashbackText:     own.FlashbackText,
		ArtifactTextRef:   own.ArtifactTextRef,
	}
	if own.Meld != nil {
		m := *own.Meld
		t.Meld = &m
	}
	t.setPrintedValues(printedValuesOf(own))
	// The card as it sits outside the battlefield and the stack: front
	// face up, a split card or Room whole (CR 709.4).
	t.SettleImported()
	t.PerpetualKeywords = slices.Clone(src.PerpetualKeywords)
	if len(src.Perpetual) > 0 {
		t.Perpetual = make([]PerpetualMod, len(src.Perpetual))
		for i, m := range src.Perpetual {
			m.Mod = cloneMod(m.Mod)
			t.Perpetual[i] = m
		}
	}
	return t, true
}

// ConjureDuplicateForEffect is "conjure a duplicate of <each of `of`>
// into <spec.Zone>": one new card per object, in the order given, built
// by DuplicateTemplateOf and landed exactly as ConjureForEffect lands a
// card conjured by name (spec.Names is ignored). An object that is gone,
// or is not a card, is skipped. It returns the IDs of the duplicates
// that landed by the time it returned; a battlefield entry that paused
// reaches spec.Then instead.
//
// Caller must hold g.mu in write mode.
func (g *Game) ConjureDuplicateForEffect(spec ConjureSpec, of ...uuid.UUID) ([]uuid.UUID, error) {
	cardsOf := make([]Card, 0, len(of))
	for _, id := range of {
		if c := g.findCardByIDLocked(id); c != nil {
			cardsOf = append(cardsOf, *c)
		}
	}
	return g.ConjureDuplicateOfCardsForEffect(spec, cardsOf...)
}

// ConjureDuplicateOfCardsForEffect is ConjureDuplicateForEffect from
// the objects' values rather than their IDs: last-known information
// (CR 608.2h), for an instruction whose object has ceased to exist or
// gone where the card index cannot see it by the time the duplicate is
// made. A perpetual change follows the card, so the values a caller
// kept carry the ones it had then.
//
// Caller must hold g.mu in write mode.
func (g *Game) ConjureDuplicateOfCardsForEffect(spec ConjureSpec, of ...Card) ([]uuid.UUID, error) {
	p := g.playerByIDLocked(spec.Player)
	if p == nil {
		return nil, ErrPlayerNotFound
	}
	templates := make([]Card, 0, len(of))
	for _, c := range of {
		if t, ok := DuplicateTemplateOf(c); ok {
			templates = append(templates, t)
		}
	}
	if len(templates) == 0 {
		return nil, g.runKeyedTailLocked(spec.Then, nil, 0)
	}
	switch spec.Zone {
	case ZoneHand, ZoneLibrary, ZoneGraveyard, ZoneExile:
		return g.conjureIntoOwnedZoneLocked(p, spec, templates)
	case ZoneBattlefield:
		return g.conjureOntoBattlefieldLocked(p, spec, templates)
	}
	return nil, ErrInvalidParam
}
