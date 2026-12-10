package game

import "strings"

// all_card_names.go — S82 GAP11 seam S11-14 (#6479): an object that "has
// all card names" (Omnipresent Impostor), and the one pair of readers every
// name comparison between two objects goes through.
//
// CR 201.2a: "Two or more objects have the same name if they have at least
// one name in common, even if one or more of those objects have additional
// names. An object with no name doesn't have the same name as any other
// object, including another object with no name." CR 201.2b and 201.2c are
// the "different names" halves. CR 612.7 is the precedent for an object
// with a set of names too large to spell (Spy Kit's "all names of
// nonlegendary creature cards", all_names.go); "all card names" is the same
// fact over every card in the Oracle card reference (CR 108.1).
//
// # The shape
//
// A layer 3 flag, Characteristic.AllCardNames, kept beside
// AllNonlegendaryCreatureNames for the same reason: every card's name does
// not fit in Name, which stays the object's own. A name SET clears it (CR
// 612.8). The card database answers which strings are card names
// (CardNameInReference, wired by the server at boot); a bare engine with
// nothing wired treats every name as one, so a test needs no database.
//
// Readers:
//
//   - one object against a name: CardNameMatches, PermanentHasName,
//     SpellOrLandHasName and HasName (an object with all card names has
//     every card name);
//   - two objects: NamesShared (CR 201.2a);
//   - a group: NamesAllDiffer (CR 201.2b) and DifferentNameCount, the size
//     of the largest subgroup whose names all differ ("seven or more lands
//     with different names", "for each different name").
//
// The legend rule and the library search read the same flag (legend_rule.go,
// effect_api.go).

// CardNameInReference reports whether `name` is the name of a card in the
// Oracle card reference (a face of one counts, CR 201.4b-d). Wired by the
// server from the Scryfall index; nil in a bare engine, where every
// non-empty name answers yes. A package hook, never a field of Game.
var CardNameInReference func(name string) bool

// isCardNameInReference is CardNameInReference with the nil rule.
func isCardNameInReference(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" {
		return false
	}
	if CardNameInReference == nil {
		return true
	}
	return CardNameInReference(name)
}

// HasAllCardNames reports whether the object has every card name (layer 3,
// Characteristic.AllCardNames). A face-down object has no name at all (CR
// 708.2a).
func HasAllCardNames(c Card) bool {
	return !c.FaceDown && c.Effective().AllCardNames
}

// hasNameBySet is the CR 201.2a half the single-name readers add for an
// object with a set of names too large to spell: all card names, or all
// names of nonlegendary creature cards (Spy Kit).
func hasNameBySet(c Card, named string) bool {
	if strings.TrimSpace(named) == "" {
		return false
	}
	if HasAllCardNames(c) && isCardNameInReference(named) {
		return true
	}
	return hasNameOfNonlegendaryCreatureCard(c, named)
}

// ObjectNames is every name the object has that can be spelled: its
// current name (the face that is up, after copy and name-setting effects),
// a split card's or fused spell's halves, a combined object's cards' names.
// Nil for a face-down or nameless object. The name SETS an object may also
// have (all card names, all names of nonlegendary creature cards) are not
// in it; NamesShared reads those.
func ObjectNames(c Card) []string {
	if c.FaceDown {
		return nil
	}
	eff := strings.TrimSpace(c.Effective().Name)
	if eff != "" && !strings.EqualFold(eff, strings.TrimSpace(c.Name)) {
		// A name an effect set (CR 612.8): only that name.
		return []string{eff}
	}
	var out []string
	for _, n := range NamesOf(c) {
		if n = strings.TrimSpace(n); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// nameSets is the object's sets of names too large to spell.
type nameSets struct{ allCards, allNonlegendaryCreatures bool }

func nameSetsOf(c Card) nameSets {
	if c.FaceDown {
		return nameSets{}
	}
	ch := c.Effective()
	return nameSets{allCards: ch.AllCardNames, allNonlegendaryCreatures: ch.AllNonlegendaryCreatureNames}
}

func (s nameSets) any() bool { return s.allCards || s.allNonlegendaryCreatures }

// has reports whether the set holds the spelled name `n`.
func (s nameSets) has(n string) bool {
	if s.allCards && isCardNameInReference(n) {
		return true
	}
	return s.allNonlegendaryCreatures && NonlegendaryCreatureCardName != nil && NonlegendaryCreatureCardName(strings.TrimSpace(n))
}

// meets reports whether two name sets have a name in common. Every
// nonlegendary creature card's name is a card name, so the two sets meet
// whenever both are non-empty (with a database wired that has one).
func (s nameSets) meets(o nameSets) bool {
	if !s.any() || !o.any() {
		return false
	}
	if s.allCards && o.allCards {
		return true
	}
	// At least one side is the nonlegendary-creature set only.
	return NonlegendaryCreatureCardName != nil
}

// nameFacts is what an object's names are for a comparison: the names it
// has that can be spelled, and its name sets.
type nameFacts struct {
	names []string
	sets  nameSets
}

func nameFactsOf(c Card) nameFacts {
	return nameFacts{names: ObjectNames(c), sets: nameSetsOf(c)}
}

// NameFactsOfCharacteristic is nameFacts for a snapshot of an object (a
// last-known or source characteristic): its Name and its name-set flags.
func nameFactsOfCharacteristic(ch Characteristic) nameFacts {
	f := nameFacts{sets: nameSets{allCards: ch.AllCardNames, allNonlegendaryCreatures: ch.AllNonlegendaryCreatureNames}}
	if n := strings.TrimSpace(ch.Name); n != "" {
		f.names = []string{n}
	}
	return f
}

// hasName reports whether the object has the name `named`.
func (f nameFacts) hasName(named string) bool {
	want := strings.TrimSpace(named)
	if want == "" {
		return false
	}
	for _, n := range f.names {
		if strings.EqualFold(n, want) {
			return true
		}
	}
	return f.sets.has(want)
}

// shares reports whether two objects have a name in common (CR 201.2a).
func (f nameFacts) shares(o nameFacts) bool {
	for _, x := range f.names {
		if o.hasName(x) {
			return true
		}
	}
	for _, y := range o.names {
		if f.sets.has(y) {
			return true
		}
	}
	return f.sets.meets(o.sets)
}

// NamesShared reports whether two objects have the same name (CR 201.2a):
// at least one name in common, counting the names each has through a name
// set. An object with no name shares a name with nothing.
func NamesShared(a, b Card) bool {
	return nameFactsOf(a).shares(nameFactsOf(b))
}

// CharacteristicSharesName is NamesShared for a snapshot of one object
// (a last-known or source characteristic) and a live one.
func CharacteristicSharesName(ch Characteristic, c Card) bool {
	return nameFactsOfCharacteristic(ch).shares(nameFactsOf(c))
}

// CharacteristicHasName reports whether a snapshot of an object has the
// name `named`, a name set included (CR 201.2a).
func CharacteristicHasName(ch Characteristic, named string) bool {
	return nameFactsOfCharacteristic(ch).hasName(named)
}

// HasAName reports whether the object has at least one name: a spelled one
// or a name set.
func HasAName(c Card) bool {
	return len(ObjectNames(c)) > 0 || nameSetsOf(c).any()
}

// NamesAllDiffer is "with different names" over a group (CR 201.2b): every
// object has at least one name and no two have a name in common.
func NamesAllDiffer(cards []Card) bool {
	for i := range cards {
		if !HasAName(cards[i]) {
			return false
		}
		for j := i + 1; j < len(cards); j++ {
			if NamesShared(cards[i], cards[j]) {
				return false
			}
		}
	}
	return true
}

// DifferentNameCount is the number of different names among a group: the
// size of a largest subgroup whose names all differ (CR 201.2b), which is
// the count of distinct spelled names when no object has a name set. The
// objects with spelled names are taken first, each that shares a name with
// none taken so far; then each object with a name set, on the same rule.
// An object with all card names shares a name with every object whose name
// is a card name, so it adds one only beside objects whose names are not
// (tokens' names), or to a group with no other name. An object with no
// name adds nothing.
func DifferentNameCount(cards []Card) int {
	var taken []Card
	take := func(c Card) {
		for _, t := range taken {
			if NamesShared(t, c) {
				return
			}
		}
		taken = append(taken, c)
	}
	for _, c := range cards {
		if !nameSetsOf(c).any() && len(ObjectNames(c)) > 0 {
			take(c)
		}
	}
	for _, c := range cards {
		if nameSetsOf(c).any() {
			take(c)
		}
	}
	return len(taken)
}

// CatalogSearchAdmitsSelf reports whether a catalog entry prints "As you
// search your library for one or more cards, you may choose <this card> as
// one of those cards" (Omnipresent Impostor, S11-14). Wired in carddef.go
// from effects.Spec.SearchAdmitsSelf; nil in a test that builds cards by
// hand. CR 113.6b: the ability says where it works, the searcher's own
// library, so the library search reads it there and nowhere else.
var CatalogSearchAdmitsSelf func(key string) bool

// searchAdmitsSelf reports whether `c` may be found by any search of its
// owner's library for one or more cards, whatever the stated quality.
func searchAdmitsSelf(c Card) bool {
	if CatalogSearchAdmitsSelf == nil || c.FaceDown {
		return false
	}
	key := CatalogKey(c)
	return key != "" && CatalogSearchAdmitsSelf(key)
}
