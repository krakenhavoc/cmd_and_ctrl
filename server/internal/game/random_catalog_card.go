package game

import (
	"slices"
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
	// AnyCardType is "an instant or sorcery card": the card has at least one
	// of these card types, read as CardType is (S82 GAP8 g012, Limitless
	// Rekindling); empty is any.
	AnyCardType []string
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

	// The pool filters of S82 GAP8 seam S8-03 (#6479), each read from the
	// card index's own record of the card (CatalogCardFacts):

	// NameContains is "with the word <w> in its name" (The Urza Finder),
	// case-insensitive; empty is any.
	NameContains string
	// Colors, with HasColors, is "exactly these colours" as WUBRG letters
	// ("a Grixis card": U, B and R; none is a colourless card). The order
	// does not matter.
	Colors    []string
	HasColors bool
	// LegalIn is "legal in <format>" ("Vintage-legal": vintage): the card is
	// legal or restricted in at least one of the named formats (Scryfall's
	// legality keys). Empty is any.
	LegalIn []string
	// OriginalSet is "from the <set> expansion" read as the set the card was
	// first printed in (Scryfall set code, "leg"); empty is any.
	OriginalSet string
	// InSet is "from the <set> expansion" read as printed in that set, a
	// reprint included (Scryfall set code, "ecl"; S82 GAP8 g012, Limitless
	// Rekindling); empty is any.
	InSet string
	// GameChanger is "a game changer": Scryfall's game_changer flag, the
	// Commander format's list.
	GameChanger bool
	// Supertype is a supertype the card has ("legendary"), read as CardType
	// is; empty is any.
	Supertype string
	// ManaCost is "with an identical mana cost" (Killer Cosplay) or "with
	// the same mana cost" (Maelstrom Archangel Avatar): the printed mana
	// cost, symbol for symbol in any order (CR 202.1). With HasManaCost an
	// empty ManaCost is "no mana cost" (CR 202.1b).
	ManaCost    string
	HasManaCost bool

	// CreatesTokenOtherThanCopy is "one that creates a token other than a
	// copy" (The Traveling Postman, S82 GAP10 seam S10-11): Scryfall's
	// all_parts links the card to a printed token that is no copy
	// (CatalogCardFacts.Tokens).
	CreatesTokenOtherThanCopy bool
	// NotOracleIDs excludes these cards: "choose cards at random until you
	// find one that ..." draws again without the cards already drawn.
	NotOracleIDs []string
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
	// Name and Colors are the printed name and colour letters (S8-03).
	Name   string
	Colors []string
	// Legal lists the formats the card is legal or restricted in, from the
	// card index; OriginalSet is the code of the set it was first printed
	// in; GameChanger is Scryfall's game_changer flag. A template alone does
	// not carry them (FactsOfCatalogCard leaves them empty); the server's
	// pool fills them (deck.Collection).
	Legal       []string
	OriginalSet string
	GameChanger bool
	// Sets lists the codes of the sets the card was printed in (InSet).
	Sets []string
	// ManaCost is the printed mana cost, as the template carries it.
	ManaCost string
	// Tokens are the printed tokens the card can create (OracleFacts.Tokens),
	// filled by the server's pool; a template alone does not carry them.
	Tokens []PrintedToken
}

// FactsOfCatalogCard reads a template's CatalogCardFacts.
func FactsOfCatalogCard(c Card) CatalogCardFacts {
	mv, ok := c.ParsedManaValue()
	return CatalogCardFacts{OracleID: c.OracleID, TypeLine: c.TypeLine, ManaValue: mv, ManaValueKnown: ok, Name: c.Name, Colors: c.Colors, ManaCost: c.ManaCost}
}

// Matches reports whether a card with these facts has the filter's quality.
func (f CatalogCardFilter) Matches(c CatalogCardFacts) bool {
	if c.TypeLine == "" {
		return false
	}
	if f.CardType != "" && !typeLineHas(c.TypeLine, f.CardType) {
		return false
	}
	if len(f.AnyCardType) > 0 && !slices.ContainsFunc(f.AnyCardType, func(t string) bool { return typeLineHas(c.TypeLine, t) }) {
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
	if f.NameContains != "" && !strings.Contains(strings.ToLower(c.Name), strings.ToLower(f.NameContains)) {
		return false
	}
	if f.HasColors && !sameColorLetters(c.Colors, f.Colors) {
		return false
	}
	if len(f.LegalIn) > 0 && !anyFoldIn(f.LegalIn, c.Legal) {
		return false
	}
	if f.OriginalSet != "" && !strings.EqualFold(f.OriginalSet, c.OriginalSet) {
		return false
	}
	if f.InSet != "" && !anyFoldIn([]string{f.InSet}, c.Sets) {
		return false
	}
	if f.GameChanger && !c.GameChanger {
		return false
	}
	if f.Supertype != "" && !typeLineHas(c.TypeLine, f.Supertype) {
		return false
	}
	if f.HasManaCost && !SameManaCost(c.ManaCost, f.ManaCost) {
		return false
	}
	if f.CreatesTokenOtherThanCopy && !slices.ContainsFunc(c.Tokens, func(p PrintedToken) bool { return !p.IsCopyToken() }) {
		return false
	}
	if slices.Contains(f.NotOracleIDs, c.OracleID) {
		return false
	}
	return true
}

// SameManaCost is whether two printed mana costs are identical: the same
// symbols, each as many times, in any order and case (CR 202.1). "{2}{G}"
// and "{G}{2}" are the same cost; "{1}{1}{G}" is read symbol by symbol and so
// is not "{2}{G}". An empty cost is the same only as another empty one
// (CR 202.1b: a card with no mana cost).
func SameManaCost(a, b string) bool {
	count := func(s string) map[string]int {
		m := map[string]int{}
		for _, sym := range strings.SplitAfter(strings.ToUpper(strings.ReplaceAll(s, " ", "")), "}") {
			if sym != "" {
				m[sym]++
			}
		}
		return m
	}
	ca, cb := count(a), count(b)
	if len(ca) != len(cb) {
		return false
	}
	for k, n := range ca {
		if cb[k] != n {
			return false
		}
	}
	return true
}

// sameColorLetters is whether two colour-letter lists name the same set of
// colours, in any order and case.
func sameColorLetters(a, b []string) bool {
	set := func(l []string) map[string]bool {
		m := map[string]bool{}
		for _, x := range l {
			m[strings.ToUpper(strings.TrimSpace(x))] = true
		}
		return m
	}
	sa, sb := set(a), set(b)
	if len(sa) != len(sb) {
		return false
	}
	for k := range sa {
		if !sb[k] {
			return false
		}
	}
	return true
}

// anyFoldIn is whether any of `want` is in `have`, case-insensitively.
func anyFoldIn(want, have []string) bool {
	for _, w := range want {
		for _, h := range have {
			if strings.EqualFold(w, h) {
				return true
			}
		}
	}
	return false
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
	return g.ConjureCatalogCardsForEffect(spec, templates)
}

// ConjureCatalogCardsForEffect conjures one card from each catalog template
// (CatalogTemplateForEffect, RandomCatalogCardsForEffect) into spec.Zone for
// spec.Player, exactly as ConjureRandomCatalogCardForEffect lands its picks:
// "choose four Vintage-legal cards at random. Add those cards to your hand"
// (S82 GAP8 g012, The Wheeling Runner) draws four different cards first.
// With no templates nothing is conjured and spec.Then runs with no cards.
//
// Caller must hold g.mu (write).
func (g *Game) ConjureCatalogCardsForEffect(spec ConjureSpec, templates []Card) ([]uuid.UUID, error) {
	p := g.playerByIDLocked(spec.Player)
	if p == nil {
		return nil, ErrPlayerNotFound
	}
	if len(templates) == 0 {
		return nil, g.runKeyedTailLocked(spec.Then, nil, 0)
	}
	switch spec.Zone {
	case ZoneHand, ZoneLibrary, ZoneGraveyard:
		return g.conjureIntoOwnedZoneLocked(p, spec, templates)
	case ZoneExile:
		// "Conjure a random <quality> card into exile" (S82 GAP8 g012:
		// Limitless Rekindling, Oko, Lord of the Fae's emblem; S9-15,
		// Etali, Primal Garden): the shared exile zone, face up, as
		// ConjureForEffect does for a named card.
		if spec.TokenCard {
			return nil, ErrInvalidParam
		}
		return g.conjureIntoOwnedZoneLocked(p, spec, templates)
	case ZoneBattlefield:
		return g.conjureOntoBattlefieldLocked(p, spec, templates)
	}
	return nil, ErrInvalidParam
}
