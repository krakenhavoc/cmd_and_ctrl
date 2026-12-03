package game

import (
	"slices"
	"sort"
	"sync"

	"github.com/google/uuid"
)

// specialize.go — specialize and unspecialize (S82 GAP7 seam S7-07,
// #6479; ADR 0099 amendment 2026-11-24 for the Alchemy actions).
//
// Specialize is an MTG Arena keyword (Alchemy Horizons: Baldur's Gate).
// The Comprehensive Rules do not define it; the cards and Arena's rules
// do. "Specialize {N}" is an activated ability: "{N}, Discard a card:
// this card perpetually specializes into the specialized card of the
// discarded card's color. Activate only as a sorcery." Each specialize
// card has five specialized versions, one per color, each its own card
// (its own oracle ID; Scryfall lists all six in every one's all_parts).
// A land card is read by its color identity, a multicolored card lets
// the activator choose one of its colors, and a colorless nonland card
// specializes into nothing (the cost is still paid).
//
// # What specializing does
//
// The card BECOMES the specialized card: its name, mana cost, colors,
// type line, rules text (its oracle ID, which is what every catalog hook
// keys on), power and toughness are the specialized card's from now on.
// It is perpetual, as every Alchemy change is (perpetual.go): the card is
// the specialized card in every zone afterwards, and nothing undoes it
// but an "unspecializes" instruction. It is the same object: counters,
// damage, tapped, attacking, auras, summoning sickness, its perpetual
// changes and every "exiled with this creature" link stay (Gut, Bestial
// Fanatic's "a creature card exiled with this creature" reads what Gut,
// Fanatical Priestess exiled before it specialized).
//
// "When this creature specializes" is a trigger of the specialized card
// watching EventSpecialize, emitted once the card has changed, so the
// new card's abilities see it (effects.WhenThisSpecializes).
//
// # The data
//
// Card.SpecializedFrom holds the card's own printed values from before
// it specialized (nil on every card that has not), which is the whole
// of "unspecialize" and the reason a specialized card cannot specialize
// again. The specialized card's printed values come from a template the
// catalog files per family (RegisterSpecializeFamily, called from the
// specialize card's init), built through the deck importer from the
// dump's own record, as a conjured card is (conjure.go). The registry is
// package-level, not a field of Game, so nothing here is reachable from
// a game (the closure ratchet), and a specialized card is ordinary Card
// data: a snapshot carries its printed fields and SpecializedFrom as it
// carries any card's.
//
// A copy effect is applied to the PERMANENT (CR 707), and a card that is
// a copy of something has no printed self here to change, so a
// permanent that is a copy (Card.PrintedSelf) or face down does not
// specialize: the instruction does nothing.

// EventSpecialize — a card specialized. CardID is the card, Label the
// name it had before, PublicNames[CardID] the name it has now, Colors
// the one color it specialized by, OldZone the zone it was in.
// "When this creature specializes" watches it.
const EventSpecialize EventKind = "specialize"

// EventUnspecialize — a card unspecialized. CardID is the card, Label
// the specialized name it had, PublicNames[CardID] the name it has now,
// OldZone the zone it was in.
const EventUnspecialize EventKind = "unspecialize"

var (
	specializeMu       sync.RWMutex
	specializeFamilies = map[string]map[string]Card{}
)

// RegisterSpecializeFamily files the five specialized cards of the
// specialize card `parentOracleID`, one printed template per color
// letter ("W", "U", "B", "R", "G"). Called from the catalog's init; a
// second family under one oracle ID or a missing color panics, as a duplicate catalog registration does.
func RegisterSpecializeFamily(parentOracleID string, forms map[string]Card) {
	if parentOracleID == "" {
		panic("game: RegisterSpecializeFamily needs the specialize card's oracle ID")
	}
	for _, color := range []string{"W", "U", "B", "R", "G"} {
		if _, ok := forms[color]; !ok {
			panic("game: specialize family " + parentOracleID + " has no " + color + " card")
		}
	}
	if len(forms) != 5 {
		panic("game: specialize family " + parentOracleID + " names a key that is not a color")
	}
	specializeMu.Lock()
	defer specializeMu.Unlock()
	if _, dup := specializeFamilies[parentOracleID]; dup {
		panic("game: specialize family " + parentOracleID + " registered twice")
	}
	own := make(map[string]Card, len(forms))
	for color, c := range forms {
		own[color] = c
	}
	specializeFamilies[parentOracleID] = own
}

// SpecializedCardTemplate is the printed template of the card the
// specialize card `parentOracleID` specializes into for `color`.
func SpecializedCardTemplate(parentOracleID, color string) (Card, bool) {
	specializeMu.RLock()
	defer specializeMu.RUnlock()
	c, ok := specializeFamilies[parentOracleID][color]
	return c, ok
}

// SpecializeParents lists the oracle IDs of every registered specialize
// card, sorted, for the audits.
func SpecializeParents() []string {
	specializeMu.RLock()
	defer specializeMu.RUnlock()
	out := make([]string, 0, len(specializeFamilies))
	for id := range specializeFamilies {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// SpecializeColorsOf is the colors a discarded card lets its specialize
// card specialize into: its colors as it is now, or, for a colorless
// land card, its color identity (a Forest specializes into green). A
// colorless nonland card has none. In WUBRG order.
func SpecializeColorsOf(discarded Card) []string {
	colors := discarded.Effective().Colors
	if len(colors) == 0 && discarded.IsLand() {
		colors = discarded.ColorIdentity
	}
	var out []string
	for _, c := range []string{"W", "U", "B", "R", "G"} {
		if slices.Contains(colors, c) {
			out = append(out, c)
		}
	}
	return out
}

// Specialized reports whether the card has specialized (and not
// unspecialized since).
func (c Card) Specialized() bool { return c.SpecializedFrom != nil }

// CanSpecialize reports whether the card `cardID` would specialize now:
// it exists, is its own card (not a copy, not face down), has not
// specialized, and is a specialize card with a registered family.
//
// Caller must hold g.mu.
func (g *Game) CanSpecialize(cardID uuid.UUID) bool {
	z, pos := g.locateCardLocked(cardID)
	if z == nil {
		return false
	}
	c := &z.Cards[pos]
	if c.SpecializedFrom != nil || c.PrintedSelf != nil || c.FullTextBase != nil || c.FaceDown {
		return false
	}
	_, ok := SpecializedCardTemplate(c.OracleID, "W")
	return ok
}

// SpecializeForEffect is "<card> perpetually specializes" into the
// specialized card of `color`. It reports whether the card specialized:
// false, changing nothing, when CanSpecialize says no or `color` is not
// one of the five.
//
// Caller must hold g.mu in write mode.
func (g *Game) SpecializeForEffect(cardID uuid.UUID, color string) bool {
	if !g.CanSpecialize(cardID) {
		return false
	}
	z, pos := g.locateCardLocked(cardID)
	c := &z.Cards[pos]
	form, ok := SpecializedCardTemplate(c.OracleID, color)
	if !ok {
		return false
	}
	before := printedValuesOf(*c)
	oldName := c.Name
	c.SpecializedFrom = &before
	c.setPrintedValues(printedValuesOf(form).withTokenStatus(IsTokenPtr(c)))
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	g.EmitEvent(Event{
		Kind: EventSpecialize, Actor: c.Controller, CardID: cardID, Label: oldName,
		Colors: []string{color}, OldZone: z.Kind,
		PublicNames: map[uuid.UUID]string{cardID: c.Name},
	})
	return true
}

// UnspecializeForEffect is "<card> unspecializes": it is the card it was
// before it specialized again, in every zone, and may specialize again.
// It reports whether the card unspecialized: false for a card that has
// not specialized.
//
// Caller must hold g.mu in write mode.
func (g *Game) UnspecializeForEffect(cardID uuid.UUID) bool {
	z, pos := g.locateCardLocked(cardID)
	if z == nil {
		return false
	}
	c := &z.Cards[pos]
	if c.SpecializedFrom == nil {
		return false
	}
	own := *c.SpecializedFrom
	oldName := c.Name
	c.SpecializedFrom = nil
	c.setPrintedValues(own.withTokenStatus(IsTokenPtr(c)))
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	g.EmitEvent(Event{
		Kind: EventUnspecialize, Actor: c.Controller, CardID: cardID, Label: oldName,
		OldZone: z.Kind, PublicNames: map[uuid.UUID]string{cardID: c.Name},
	})
	return true
}
