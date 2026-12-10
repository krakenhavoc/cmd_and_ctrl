package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// permanent_query.go — ADR 0107's shared PermanentQuery: a closed, plain-
// data description of "a permanent with certain properties". §2 (#1879)
// is its first reader: "This creature can't attack unless defending player
// controls an Island" names the defending player's permanents with one.
//
// It is data and not a func because it lives inside a Characteristic
// (AttackTargetRestriction), and the snapshot's lastKnownBattlefield
// round-trips every Characteristic. A func there would be a closure route
// the ADR 0041 ratchet refuses.
//
// Every printed "defending player controls …" condition is one of these:
//
//	an Island, a Swamp, a Forest, a Mountain   Subtypes: {"Island"}
//	a snow land                                Supertypes: {"snow"}, Types: {"land"}
//	a blue permanent                           Colors: {"U"}
//	a creature with flying                     Types: {"creature"}, Keyword: "flying"
//	an enchantment or an enchanted permanent   two queries: {Types: {"enchantment"}}, {Enchanted: true}
//
// "Or" across whole queries is the caller's list (any of them); inside one
// query every set field must hold, and a list field is any of its entries.

// PermanentQuery is a closed filter over one permanent's EFFECTIVE
// characteristics. The zero value matches every permanent.
type PermanentQuery struct {
	// Types are lowercase card types ("land", "creature",
	// "enchantment"); the permanent must have at least one.
	Types []string `json:",omitempty"`
	// Subtypes are subtypes in their printed case ("Island"); the
	// permanent must have at least one.
	Subtypes []string `json:",omitempty"`
	// Supertypes are lowercase supertypes ("snow"); the permanent must
	// have every one.
	Supertypes []string `json:",omitempty"`
	// Colors are wire colours ("U"); the permanent must be at least one
	// of them.
	Colors []string `json:",omitempty"`
	// Keyword is a canonical keyword token ("flying") the permanent must
	// have.
	Keyword string `json:",omitempty"`
	// Enchanted asks for a permanent with an Aura attached to it.
	Enchanted bool `json:",omitempty"`
	// HasPowerAtMost asks for a permanent whose power is PowerAtMost or
	// less: "creatures with power 2 or less" (Queen Mother Ramonda,
	// #4659). A flag beside the number because zero is a real bound and a
	// ScopedEffect holds no pointers. Read live off the permanent's power
	// after the layers and its counters (CR 208.1, 613.4), not clamped, so
	// a -1/1 has power -1. Only a battlefield permanent has a power the
	// query can read: matchesCharacteristic never matches a bounded query.
	// Set the pair with WithPowerAtMost.
	HasPowerAtMost bool `json:",omitempty"`
	PowerAtMost    int  `json:",omitempty"`
	// HasPowerAtLeast is the other direction: "power 3 or greater".
	HasPowerAtLeast bool `json:",omitempty"`
	PowerAtLeast    int  `json:",omitempty"`
	// Names asks for a permanent with one of these names ("creatures named
	// Lightning Rager", Rite of the Raging Storm), compared case-folded
	// against its effective name (CR 201.2).
	Names []string `json:",omitempty"`
	// HasExactPT asks for a permanent whose power is ExactPower and whose
	// toughness is ExactToughness, both read live after the layers and its
	// counters: "a 1/1 creature" (Lovestruck Beast, #5948). A flag beside
	// the pair because zero is a real size. Like the power bounds it needs a
	// battlefield permanent. Set it with WithExactPT.
	HasExactPT     bool `json:",omitempty"`
	ExactPower     int  `json:",omitempty"`
	ExactToughness int  `json:",omitempty"`
	// Untapped asks for an untapped permanent: "an untapped creature with
	// power 2 or less" (Mogg Jailer, #6197). Read live off the
	// battlefield permanent.
	Untapped bool `json:",omitempty"`
	// WithoutKeyword is a canonical keyword token the permanent must NOT
	// have: "creatures without flying your opponents control can't block"
	// (Stoneshock Giant, S82 older sets batch 271). Read through
	// HasKeyword like Keyword, so a granted flying counts. Additive within
	// the snapshot schema (omitted when empty).
	WithoutKeyword string `json:",omitempty"`
	// ToughnessOverPower asks for a permanent whose toughness is greater
	// than its power, both read live after the layers and its counters:
	// "each creature with toughness greater than its power" (Immobilizer
	// Eldrazi, S82 OLD b295). Needs a battlefield permanent.
	ToughnessOverPower bool `json:",omitempty"`
	// Monocolored asks for a permanent of exactly one colour: "monocolored
	// creatures can't block this turn" (Awe for the Guilds, S82 OLD b403,
	// CR 105.2b). Read through the layers (the permanent's effective colours),
	// so a colourless permanent and a multicoloured one are both out. Additive
	// within the snapshot schema (omitted when false).
	Monocolored bool `json:",omitempty"`
	// WithoutTypes are lowercase card types the permanent must NOT have:
	// "nonartifact creatures can't block this turn" (Ruthless Invasion, S82
	// OLD b459) is Types {"creature"}, WithoutTypes {"artifact"}. Read
	// through the layers like Types, so an animated artifact is out. Additive
	// within the snapshot schema (omitted when empty).
	WithoutTypes []string `json:",omitempty"`
	// HasManaValue asks for a permanent whose mana value is ManaValue:
	// "each creature with mana value X can't attack or block this turn"
	// (Droning Bureaucrats, S82 OLD b571). A flag beside the number because
	// zero is a real mana value. Read live off the permanent (CR 202.3), a
	// token's being 0. Additive within the snapshot schema (omitted when
	// false). Set it with WithManaValue.
	HasManaValue bool `json:",omitempty"`
	ManaValue    int  `json:",omitempty"`
	// Nontoken asks for a permanent that is not a token: "any opponent may
	// sacrifice a nontoken creature" (Gitrog, Horror of Zhava, S82 gap8
	// g004). A fact about the battlefield object, so a snapshot of a
	// Characteristic never matches it. Additive within the snapshot schema
	// (omitted when false).
	Nontoken bool `json:",omitempty"`
	// Artist asks for an object whose printing credits this artist ("a
	// source of your choice with art by the chosen artist", Circle of
	// Protection: Art, S82 seam S8-35): ArtBy on a permanent, the source's
	// printing (Characteristic.SourcePrinted) on a snapshot. A token or a
	// copy has no printing and never matches. Additive within the snapshot
	// schema (omitted when empty).
	Artist string `json:",omitempty"`
}

// WithManaValue is q that also asks for exactly mana value n.
func (q PermanentQuery) WithManaValue(n int) PermanentQuery {
	q.HasManaValue, q.ManaValue = true, n
	return q
}

// WithExactPT is q that also asks for exactly power p and toughness t.
func (q PermanentQuery) WithExactPT(p, t int) PermanentQuery {
	q.HasExactPT, q.ExactPower, q.ExactToughness = true, p, t
	return q
}

// WithPowerAtMost is q that also asks for power n or less.
func (q PermanentQuery) WithPowerAtMost(n int) PermanentQuery {
	q.HasPowerAtMost, q.PowerAtMost = true, n
	return q
}

// WithPowerAtLeast is q that also asks for power n or greater.
func (q PermanentQuery) WithPowerAtLeast(n int) PermanentQuery {
	q.HasPowerAtLeast, q.PowerAtLeast = true, n
	return q
}

// boundsPower reports whether q asks anything about power.
func (q PermanentQuery) boundsPower() bool {
	return q.HasPowerAtMost || q.HasPowerAtLeast || q.HasExactPT
}

// Equal reports whether q and o ask the same thing, field by field.
func (q PermanentQuery) Equal(o PermanentQuery) bool {
	return slices.Equal(q.Types, o.Types) &&
		slices.Equal(q.Subtypes, o.Subtypes) &&
		slices.Equal(q.Supertypes, o.Supertypes) &&
		slices.Equal(q.Colors, o.Colors) &&
		slices.Equal(q.Names, o.Names) &&
		q.Keyword == o.Keyword &&
		q.Enchanted == o.Enchanted &&
		q.HasPowerAtMost == o.HasPowerAtMost && q.PowerAtMost == o.PowerAtMost &&
		q.HasPowerAtLeast == o.HasPowerAtLeast && q.PowerAtLeast == o.PowerAtLeast &&
		q.HasExactPT == o.HasExactPT && q.ExactPower == o.ExactPower && q.ExactToughness == o.ExactToughness &&
		q.Untapped == o.Untapped && q.ToughnessOverPower == o.ToughnessOverPower &&
		q.Monocolored == o.Monocolored &&
		slices.Equal(q.WithoutTypes, o.WithoutTypes) &&
		q.HasManaValue == o.HasManaValue && q.ManaValue == o.ManaValue &&
		q.WithoutKeyword == o.WithoutKeyword &&
		q.Nontoken == o.Nontoken &&
		q.Artist == o.Artist
}

// samePermanentQueries compares two any-of lists in order.
func samePermanentQueries(a, b []PermanentQuery) bool {
	return slices.EqualFunc(a, b, PermanentQuery.Equal)
}

// matchesLocked reports whether the battlefield permanent c matches q, by
// its effective characteristics: a land an effect made an Island is an
// Island (CR 305.7), and a granted flying is flying.
//
// Caller must hold g.mu with fresh layers.
func (q PermanentQuery) matchesLocked(g *Game, c *Card) bool {
	if c == nil {
		return false
	}
	if len(q.Types) > 0 && !slices.ContainsFunc(q.Types, c.HasCardType) {
		return false
	}
	if len(q.Subtypes) > 0 && !slices.ContainsFunc(q.Subtypes, c.HasSubtype) {
		return false
	}
	for _, s := range q.Supertypes {
		if !c.HasSupertype(s) {
			return false
		}
	}
	if len(q.Colors) > 0 && !slices.ContainsFunc(q.Colors, c.HasColor) {
		return false
	}
	if q.Keyword != "" && !HasKeyword(c, q.Keyword) {
		return false
	}
	if q.WithoutKeyword != "" && HasKeyword(c, q.WithoutKeyword) {
		return false
	}
	if q.Artist != "" && !ArtBy(c, q.Artist) {
		return false
	}
	if len(q.Names) > 0 && !slices.ContainsFunc(q.Names, func(n string) bool { return PermanentHasName(*c, n) }) {
		return false
	}
	if q.Enchanted && !g.isEnchantedLocked(c.InstanceID) {
		return false
	}
	if q.Untapped && c.Tapped {
		return false
	}
	if q.ToughnessOverPower && c.CurrentToughness() <= c.PowerForComparison() {
		return false
	}
	if q.Monocolored && len(c.EffectiveColors()) != 1 {
		return false
	}
	if len(q.WithoutTypes) > 0 && slices.ContainsFunc(q.WithoutTypes, c.HasCardType) {
		return false
	}
	if q.HasManaValue && c.ManaValue() != q.ManaValue {
		return false
	}
	if q.Nontoken && c.IsToken() {
		return false
	}
	if q.boundsPower() {
		p := c.PowerForComparison()
		if (q.HasPowerAtMost && p > q.PowerAtMost) || (q.HasPowerAtLeast && p < q.PowerAtLeast) {
			return false
		}
		if q.HasExactPT && (p != q.ExactPower || c.CurrentToughness() != q.ExactToughness) {
			return false
		}
	}
	return true
}

// isEnchantedLocked reports whether an Aura is attached to the permanent
// `id`. An Equipment does not enchant.
//
// Caller must hold g.mu.
func (g *Game) isEnchantedLocked(id uuid.UUID) bool {
	for i := range g.Battlefield.Cards {
		a := &g.Battlefield.Cards[i]
		if a.IsAttachedTo(id) && a.IsAura() {
			return true
		}
	}
	return false
}

// controlsMatchingLocked reports whether `player` controls a permanent on
// the battlefield that matches any of `qs`. Phased-out permanents are not
// on the battlefield (CR 702.26b), so they never count.
//
// Caller must hold g.mu with fresh layers.
func (g *Game) controlsMatchingLocked(player uuid.UUID, qs []PermanentQuery) bool {
	if player == uuid.Nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != player {
			continue
		}
		for _, q := range qs {
			if q.matchesForLocked(g, player, c) {
				return true
			}
		}
	}
	return false
}

// controlsMatchingOtherThanLocked is controlsMatchingLocked without the
// permanent `self`: "another" (CR 109.1) is a different object, not a different
// name.
//
// Caller must hold g.mu with fresh layers.
func (g *Game) controlsMatchingOtherThanLocked(player, self uuid.UUID, qs []PermanentQuery) bool {
	if player == uuid.Nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != player || c.InstanceID == self {
			continue
		}
		for _, q := range qs {
			if q.matchesForLocked(g, player, c) {
				return true
			}
		}
	}
	return false
}

// battlefieldHasMatchingOtherThanLocked reports whether any permanent other
// than `self`, whoever controls it, matches any of `qs`: "if there's another
// creature on the battlefield" (Shauku, Endbringer).
//
// Caller must hold g.mu with fresh layers.
func (g *Game) battlefieldHasMatchingOtherThanLocked(self uuid.UUID, qs []PermanentQuery) bool {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == self {
			continue
		}
		for _, q := range qs {
			if q.matchesLocked(g, c) {
				return true
			}
		}
	}
	return false
}

// countMatchingLocked counts the permanents `player` controls on the
// battlefield that match any of `qs`, each once: "you control more
// creatures than defending player".
//
// Caller must hold g.mu with fresh layers.
func (g *Game) countMatchingLocked(player uuid.UUID, qs []PermanentQuery) int {
	if player == uuid.Nil {
		return 0
	}
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != player {
			continue
		}
		for _, q := range qs {
			if q.matchesForLocked(g, player, c) {
				n++
				break
			}
		}
	}
	return n
}

// CountMatchingForEffect is countMatchingLocked for card code: the
// permanents `player` controls that match any of `qs`. Read-only.
//
// Caller must hold g.mu with fresh layers (a block rule's Pair does).
func (g *Game) CountMatchingForEffect(player uuid.UUID, qs []PermanentQuery) int {
	return g.countMatchingLocked(player, qs)
}

// permanentQueriesPlural is PermanentQueriesNoun in the plural, for
// "more creatures than Bob": each query's head noun takes the "s".
func permanentQueriesPlural(qs []PermanentQuery) string {
	parts := make([]string, 0, len(qs))
	for _, q := range qs {
		n := q.Noun()
		if head, tail, ok := strings.Cut(n, " with "); ok {
			parts = append(parts, head+"s with "+tail)
		} else {
			parts = append(parts, n+"s")
		}
	}
	return strings.Join(parts, " or ")
}

// Noun is the query as a player reads it, without an article: "Island",
// "snow land", "blue permanent", "creature with flying", "enchanted
// permanent". It is the chip's and the refusal's wording ("Bob controls no
// Island").
func (q PermanentQuery) Noun() string {
	var words []string
	if q.Nontoken {
		words = append(words, "nontoken")
	}
	if q.Untapped {
		words = append(words, "untapped")
	}
	if q.Enchanted {
		words = append(words, "enchanted")
	}
	if q.Monocolored {
		words = append(words, "monocolored")
	}
	for _, t := range q.WithoutTypes {
		words = append(words, "non"+t)
	}
	for _, c := range q.Colors {
		words = append(words, ColorName(c))
	}
	words = append(words, q.Supertypes...)
	switch {
	case len(q.Subtypes) > 0:
		words = append(words, strings.Join(q.Subtypes, " or "))
	case len(q.Types) > 0:
		words = append(words, strings.Join(q.Types, " or "))
	default:
		words = append(words, "permanent")
	}
	s := strings.Join(words, " ")
	if len(q.Names) > 0 {
		s += " named " + strings.Join(q.Names, " or ")
	}
	if q.Artist != "" {
		s += " with art by " + q.Artist
	}
	if q.HasExactPT {
		s = fmt.Sprintf("%d/%d %s", q.ExactPower, q.ExactToughness, s)
	}
	var with []string
	if q.Keyword != "" {
		with = append(with, q.Keyword)
	}
	switch {
	case q.HasPowerAtMost && q.HasPowerAtLeast:
		with = append(with, fmt.Sprintf("power %d to %d", q.PowerAtLeast, q.PowerAtMost))
	case q.HasPowerAtMost:
		with = append(with, fmt.Sprintf("power %d or less", q.PowerAtMost))
	case q.HasPowerAtLeast:
		with = append(with, fmt.Sprintf("power %d or greater", q.PowerAtLeast))
	}
	if q.ToughnessOverPower {
		with = append(with, "toughness greater than its power")
	}
	if q.HasManaValue {
		with = append(with, fmt.Sprintf("mana value %d", q.ManaValue))
	}
	if len(with) > 0 {
		s += " with " + strings.Join(with, " and ")
	}
	if q.WithoutKeyword != "" {
		s += " without " + q.WithoutKeyword
	}
	return s
}

// PermanentQueriesNoun joins an any-of list the way a card prints it:
// "enchantment or enchanted permanent".
func PermanentQueriesNoun(qs []PermanentQuery) string {
	parts := make([]string, 0, len(qs))
	for _, q := range qs {
		parts = append(parts, q.Noun())
	}
	return strings.Join(parts, " or ")
}
