package game

import (
	"sort"
	"strings"

	"github.com/google/uuid"
)

// printing_override.go is S82 seam S11-04 (#6479): printing facts that an
// effect changes for a while.
//
//	Brushstroke Paintermage "{T}: Target permanent's artist becomes the
//	                         artist of your choice until end of turn."
//	Greater Morphling       "{2}: This creature's expansion symbol becomes
//	                         the symbol of your choice until end of turn."
//	                        "{2}: This creature's art becomes by the artist
//	                         of your choice until end of turn."
//
// The illustration credit and the expansion symbol are parts of a card
// (CR 200.1) but not characteristics (CR 109.3) and not copiable values
// (CR 707.2), so no layer applies them. The change is plain data on the
// permanent, Card.PrintingOverride, laid over the printing's facts by
// Card.Facts: every reader of the artist (ArtistsOf, ArtBy, "protection
// from <artist>", the f157-f163 Un cards) and of the set (PrintedInSet,
// the World-Bottling Kit pick, PrintedSecretLair) sees the new credit or
// symbol, and nothing else about the printing moves. The expansion symbol
// "indicates which Magic set a card is from" (CR 206.1), so a new symbol
// is a new set for every "card from <set>" reader; what the card was
// ORIGINALLY printed in (PrintedOriginallyInSet) and its rarity (the
// symbol's colour, CR 206.2) are history and stay.
//
// A later change replaces an earlier one field by field (the artist and
// the symbol are independent), each "until end of turn": the turn-end
// sweep drops every override (CR 514.2), and a permanent that leaves the
// battlefield is a new object without one (CR 400.7).

// PrintingOverride is what an effect has made a permanent's printing show
// until end of turn. An empty field leaves that fact as printed.
type PrintingOverride struct {
	// Artist is the illustrator the art is now credited to, in the card
	// database's spelling (the S8-35 artist vocabulary).
	Artist string `json:"artist,omitempty"`
	// SetCode and SetName are the set whose expansion symbol the permanent
	// now shows: Scryfall's code ("war") and name ("War of the Spark").
	SetCode string `json:"set,omitempty"`
	SetName string `json:"setName,omitempty"`
}

// Clone returns a copy; nil stays nil.
func (o *PrintingOverride) Clone() *PrintingOverride {
	if o == nil {
		return nil
	}
	out := *o
	return &out
}

// empty reports whether o changes nothing.
func (o *PrintingOverride) empty() bool {
	return o == nil || (o.Artist == "" && o.SetCode == "" && o.SetName == "")
}

// overlay returns p with o laid over it, as a fresh value: p itself is
// shared and never written (Card.Printed). A permanent with no printing
// (a token, a copy) gains facts from nothing but the override.
func (o *PrintingOverride) overlay(p *PrintedFacts) *PrintedFacts {
	out := p.Clone()
	if out == nil {
		out = &PrintedFacts{}
	}
	if o.Artist != "" {
		out.Artist = o.Artist
	}
	if o.SetCode != "" {
		out.SetCode, out.SetName = o.SetCode, o.SetName
	}
	return out
}

// SetPrintingOverrideForEffect lays `change` over the permanent `cardID`'s
// printing until end of turn: each non-empty field replaces what the
// printing (or an earlier override) shows. A permanent that is not on the
// battlefield is not changed and false is returned.
//
// Caller must hold g.mu.
func (g *Game) SetPrintingOverrideForEffect(cardID uuid.UUID, change PrintingOverride) bool {
	c := g.findBattlefieldCardLocked(cardID)
	if c == nil || change.empty() {
		return false
	}
	next := c.PrintingOverride.Clone()
	if next == nil {
		next = &PrintingOverride{}
	}
	if change.Artist != "" {
		next.Artist = change.Artist
	}
	if change.SetCode != "" {
		next.SetCode, next.SetName = change.SetCode, change.SetName
	}
	c.PrintingOverride = next
	// A static ability that reads the artist or the set ("creatures with
	// art by the chosen artist") may now apply to a different object.
	g.layerVersion.Add(1)
	return true
}

// clearPrintingOverridesLocked is the turn-end half of the override's
// "until end of turn" (CR 514.2).
//
// Caller must hold g.mu.
func (g *Game) clearPrintingOverridesLocked() {
	cleared := false
	for _, z := range []*Zone{g.Battlefield, g.PhasedOut} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].PrintingOverride != nil {
				z.Cards[i].PrintingOverride = nil
				cleared = true
			}
		}
	}
	if cleared {
		g.layerVersion.Add(1)
	}
}

// WordVocabularySet is "the symbol of your choice" (Greater Morphling): a
// Magic set, by its expansion symbol. CLOSED like the artist vocabulary:
// the sets the card database knows (Sets), answered and stored as the
// set's label, SetChoiceLabel ("War of the Spark (WAR)"). A bare engine
// with no database installed takes any label of that shape.
const WordVocabularySet = "set"

// SetSource is the card database's list of Magic sets. Installed by the
// server (deck.Collection); nil in a bare engine.
type SetSource interface {
	// CanonicalSet returns the set `q` names, compared case-insensitively
	// on trimmed text with its code, its name or its label.
	CanonicalSet(q string) (code, name string, ok bool)
	// SearchSets returns up to `limit` set labels whose name or code
	// contains `q`, best match first (exact, then prefix, then contains).
	SearchSets(q string, limit int) []string
}

// Sets is the installed source, or nil when the server runs with no card
// index. A package hook, never a field of Game.
var Sets SetSource

// SetChoiceLabel is the label a set prompt offers and answers with: the
// set's name and its code in capitals, "War of the Spark (WAR)". A set
// with no name is labelled by its code.
func SetChoiceLabel(code, name string) string {
	if name == "" {
		name = code
	}
	return name + " (" + strings.ToUpper(code) + ")"
}

// ParseSetChoice splits a set prompt's answer (SetChoiceLabel) into the
// set's code, lower case as Scryfall spells it, and its name. ok is false
// for text that is not a label.
func ParseSetChoice(label string) (code, name string, ok bool) {
	label = strings.TrimSpace(label)
	open := strings.LastIndex(label, " (")
	if open <= 0 || !strings.HasSuffix(label, ")") {
		return "", "", false
	}
	code = strings.TrimSpace(label[open+2 : len(label)-1])
	name = strings.TrimSpace(label[:open])
	if code == "" || strings.ContainsAny(code, " ()") {
		return "", "", false
	}
	return strings.ToLower(code), name, true
}

// setChoiceAccepts is WordChoiceAccepts for the set vocabulary: the
// database's label for the set `typed` names, or, with no database, the
// typed label itself.
func setChoiceAccepts(typed string) (string, bool) {
	if Sets != nil {
		code, name, ok := Sets.CanonicalSet(typed)
		if !ok {
			return "", false
		}
		return SetChoiceLabel(code, name), true
	}
	code, name, ok := ParseSetChoice(typed)
	if !ok {
		return "", false
	}
	return SetChoiceLabel(code, name), true
}

// PublicSetsLocked is the suggestion list of a set prompt: the expansion
// symbols shown by the cards in PUBLIC zones (the battlefield, the stack,
// every graveyard), as labels, sorted, so the list cannot leak a hidden
// card.
//
// Caller must hold either lock.
func (g *Game) PublicSetsLocked() []string {
	seen := map[string]bool{}
	add := func(c *Card) {
		if c.FaceDown {
			return
		}
		if p := c.Facts(); p != nil && p.SetCode != "" {
			seen[SetChoiceLabel(p.SetCode, p.SetName)] = true
		}
	}
	for _, z := range []*Zone{g.Battlefield, g.Stack} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			add(&z.Cards[i])
		}
	}
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for i := range p.Graveyard.Cards {
			add(&p.Graveyard.Cards[i])
		}
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
