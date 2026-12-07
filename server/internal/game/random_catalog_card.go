package game

import (
	"strings"

	"github.com/google/uuid"
)

// random_catalog_card.go — "conjure a random creature card with mana value
// X", "conjure a random artifact card with that mana value" (S82 GAP7 seam
// S7-17, #6479; ADR 0099's amendments of 2026-11-24 and 2026-11-30).
//
// Arena draws such a card from its own card pool. C2 has no Arena pool, and
// the owner's answer to the plan's question Q2 (2026-12-02) is the one already
// made for Discord, Lord of Disharmony (random_card_name.go): the pool is the
// C2 catalog, every card the engine implements, so whatever is conjured can be
// played. Conjure itself is unchanged (conjure.go): the card is a new card,
// owned by the player who conjured it, landed through the same doors and
// announced by the same EventConjured. What is new is only where its printed
// template comes from: the card database's record of the chosen catalog card
// (deck.ToGameCard's shape, as a wish or a planar card is), instead of the
// conjurable registry, which holds only the names some card conjures by name.
//
// THE POOL is a package hook the server wires at boot from the card database
// (CatalogCardPool, deck.Collection), as it wires OutsideCollection and
// CatalogNonlandCardNames; nil in a bare engine, where the pool is empty and a
// random conjure conjures nothing. Nothing here is a field of Game, and the
// filter is data, so the closure census does not move.
//
// THE PICK is drawn from the keyed pick stream (ADR 0054) over the matching
// facts in oracle-ID order, so an undo or a restore replays the same card; the
// conjured card is ordinary Card data from then on, so the snapshot is
// unchanged.

// CatalogCardFilter is the quality a random catalog card has ("a random
// creature card with mana value 3", "a random artifact card"). Every set field
// must hold.
type CatalogCardFilter struct {
	// CardType is a card type the card has ("creature", "artifact"), read
	// whole-word and case-insensitively; empty is any.
	CardType string
	// Subtype is a subtype the card has ("Shrine"); empty is any.
	Subtype string
	// NotSubtype excludes a card that has this subtype ("a random
	// non-Shapeshifter Sliver creature card", Sliver Queen Avatar).
	NotSubtype string
	// NonLand excludes land cards ("a random nonland card").
	NonLand bool
	// ManaValue, with HasManaValue, is the exact mana value ("with mana
	// value X"). A card whose cost the engine cannot read never matches it.
	ManaValue    int
	HasManaValue bool
	// LessThanManaValue, with HasLessThanManaValue, is "with mana value less
	// than N" (Stonehewer Giant Avatar). A card whose cost the engine cannot
	// read never matches it.
	LessThanManaValue    int
	HasLessThanManaValue bool
}

// CatalogCardFacts are the characteristics a CatalogCardFilter reads of one
// catalog card as it sits outside the game: its front face (a split card
// whole), as a card in a library is (CR 709.4, CR 712.8a).
type CatalogCardFacts struct {
	// OracleID is the card's catalog key.
	OracleID string
	// TypeLine is the printed type line.
	TypeLine string
	// ManaValue is the printed mana value; ManaValueKnown is false when the
	// cost could not be read.
	ManaValue      int
	ManaValueKnown bool
}

// FactsOfCatalogCard reads a template's CatalogCardFacts.
func FactsOfCatalogCard(c Card) CatalogCardFacts {
	mv, ok := c.ParsedManaValue()
	return CatalogCardFacts{OracleID: c.OracleID, TypeLine: c.TypeLine, ManaValue: mv, ManaValueKnown: ok}
}

// Matches reports whether a card with these facts has the filter's quality.
func (f CatalogCardFilter) Matches(c CatalogCardFacts) bool {
	if c.TypeLine == "" {
		return false
	}
	if f.CardType != "" && !typeLineHas(c.TypeLine, f.CardType) {
		return false
	}
	if f.Subtype != "" && !catalogSubtypeHas(c.TypeLine, f.Subtype) {
		return false
	}
	if f.NotSubtype != "" && catalogSubtypeHas(c.TypeLine, f.NotSubtype) {
		return false
	}
	if f.NonLand && typeLineHas(c.TypeLine, "land") {
		return false
	}
	if f.HasManaValue && (!c.ManaValueKnown || c.ManaValue != f.ManaValue) {
		return false
	}
	if f.HasLessThanManaValue && (!c.ManaValueKnown || c.ManaValue >= f.LessThanManaValue) {
		return false
	}
	return true
}

// catalogSubtypeHas is whether the type line prints `subtype` after a dash on
// any face.
func catalogSubtypeHas(typeLine, subtype string) bool {
	for _, face := range strings.Split(typeLine, "//") {
		if _, _, subs := ParseTypeLine(strings.TrimSpace(face)); len(subs) > 0 {
			for _, s := range subs {
				if strings.EqualFold(s, subtype) {
					return true
				}
			}
		}
	}
	return false
}

// CatalogCardPoolSource is the catalog seen as a card pool. internal/game
// cannot import internal/cards or internal/deck, so main.go installs one
// built on the loaded index (deck.Collection).
type CatalogCardPoolSource interface {
	// CatalogCardFacts lists every card the catalog implements that a
	// player could own and play, sorted by oracle ID.
	CatalogCardFacts() []CatalogCardFacts
	// CatalogCardTemplate is the printed template of the catalog card with
	// this oracle ID, in deck.ToGameCard's shape with no owner, or false.
	CatalogCardTemplate(oracleID string) (Card, bool)
}

// CatalogCardPool is the installed pool, or nil when the server runs with no
// card index. A package hook, never a field of Game.
var CatalogCardPool CatalogCardPoolSource

// RandomCatalogCardForEffect chooses one catalog card with the filter's
// quality at random from d's keyed pick stream and returns its printed
// template. False when the pool is not installed or nothing matches.
//
// Caller must hold g.mu (write).
func (g *Game) RandomCatalogCardForEffect(d RandomDraw, f CatalogCardFilter) (Card, bool) {
	if CatalogCardPool == nil {
		return Card{}, false
	}
	var pool []string
	for _, c := range CatalogCardPool.CatalogCardFacts() {
		if f.Matches(c) {
			pool = append(pool, c.OracleID)
		}
	}
	if len(pool) == 0 {
		return Card{}, false
	}
	pick := pool[g.randForLocked(rngStream{kind: rngStreamPick, player: d.Player, source: d.Source}).IntN(len(pool))]
	return CatalogCardPool.CatalogCardTemplate(pick)
}

// ConjureRandomCatalogCardForEffect is "conjure a random <quality> card into
// <spec.Zone>" for spec.Player: one card per filter, each chosen by
// RandomCatalogCardForEffect (spec.Names is ignored), landed together exactly
// as ConjureForEffect lands cards conjured by name ("for each number between
// 1 and X, conjure a random artifact card with that mana value" is X filters).
// A filter no catalog card has conjures nothing (CR 608.2b's "as much as
// possible"); with none conjured, spec.Then runs with no cards.
//
// Caller must hold g.mu (write).
func (g *Game) ConjureRandomCatalogCardForEffect(spec ConjureSpec, filters ...CatalogCardFilter) ([]uuid.UUID, error) {
	p := g.playerByIDLocked(spec.Player)
	if p == nil {
		return nil, ErrPlayerNotFound
	}
	var templates []Card
	for _, f := range filters {
		if t, ok := g.RandomCatalogCardForEffect(RandomDraw{Player: spec.Player, Source: spec.Source}, f); ok {
			templates = append(templates, t)
		}
	}
	if len(templates) == 0 {
		return nil, g.runKeyedTailLocked(spec.Then, nil, 0)
	}
	switch spec.Zone {
	case ZoneHand, ZoneLibrary, ZoneGraveyard:
		return g.conjureIntoOwnedZoneLocked(p, spec, templates)
	case ZoneExile:
		// S9-15 (#6479): "conjure a random Dinosaur card into exile"
		// (Etali, Primal Garden), the shared exile zone face up, as
		// ConjureForEffect lands a named card there.
		if spec.TokenCard {
			return nil, ErrInvalidParam
		}
		return g.conjureIntoOwnedZoneLocked(p, spec, templates)
	case ZoneBattlefield:
		return g.conjureOntoBattlefieldLocked(p, spec, templates)
	}
	return nil, ErrInvalidParam
}
