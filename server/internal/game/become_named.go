package game

import "fmt"

// become_named.go is "<it> becomes a <type line> named <name>" from a
// resolved effect (#2562, ADR 0093 amendment 2026-10-10): The Irencrag's
// "you may have The Irencrag become a legendary Equipment artifact named
// Everflame, Heroes' Legacy". Two ScopedEffect mods, each in the layer
// the rules put it in, both in one record so they share one timestamp
// and are one effect (CR 613.7):
//
//   - ModSetName, layer 3. CR 612.8: an effect that sets an object's
//     name is a text-changing effect, and the object "loses any names it
//     had and has only the specified name". The legend rule reads the
//     effective name (legendRuleChoicesLocked), and so does every
//     "named" check and the wire, so the new name is the one they see.
//   - ModSetTypes, layer 4. "Becomes a [supertype] [subtype] [card
//     type]" with no "in addition to its other types": CR 205.1a's set,
//     not CR 205.1b's add.
//
// Neither is copiable (CR 707.2): a copy reads PrintedValues, so a
// Clone of Everflame is a Clone of The Irencrag.

// ModSetName is "named <Text>" (layer 3, CR 612.8). Reads Text, which
// must not be empty.
const ModSetName ModKind = "setName"

// ModSetTypes is "becomes a <Supertypes> <Subtypes> <Types>" (layer 4)
// with CR 205.1a's meaning:
//
//   - The card types become Types. An instant or a sorcery keeps that
//     type (CR 205.1a's one exception).
//   - Each subtype in Subtypes replaces the object's subtypes of the
//     same set (artifact types, creature types, …); subtypes of the other
//     sets stay, unless their card type is gone, in which case they go
//     with it (CR 205.1a, "the subtypes correlated with that card type
//     … are also removed").
//   - Supertypes are GAINED: CR 205.4b, "when an object gains or loses a
//     supertype, it retains any other supertypes it had".
//
// Reads Types (at least one), Subtypes (each one for one of Types, CR
// 205.3d) and Supertypes. Not a CR 613.1f removal: what the object loses
// with its old types is the same effect's ModLoseAllAbilities, in layer
// 6, when the card says so.
const ModSetTypes ModKind = "setTypes"

// ModAddSupertypes is "is a legendary … in addition to its other types"
// (layer 4) with CR 205.1b's meaning: the Supertypes are gained and every
// card type, subtype and other supertype stays (CR 205.4b). Origin of
// Spider-Man's "It becomes a legendary Spider Hero in addition to its
// other types" is this beside an AddSubtypesMod in the same record. Reads
// Supertypes (at least one, each one of CR 205.4a's).
const ModAddSupertypes ModKind = "addSupertypes"

// AddSupertypesMod is "a <supertype> … in addition to its other types"
// (layer 4, CR 205.4b).
func AddSupertypesMod(supertypes ...string) Mod {
	return Mod{Kind: ModAddSupertypes, Supertypes: copyStrings(supertypes)}
}

// ModRemoveSupertypes is "<it> is no longer <supertype>" (layer 4, CR
// 613.1d; #6199): the Supertypes are removed and every card type, subtype
// and other supertype stays. Melting's "All lands are no longer snow" and
// Arcum's Weathervane's "Target snow land is no longer snow". Applied in
// layer 4 in timestamp order with every other type-changing effect
// (CR 613.7), so a later "becomes snow" (ModAddSupertypes) puts it back
// and an earlier one does not. Reads Supertypes (at least one, each one of
// CR 205.4a's). An on-disk identity: never renamed, never reused.
const ModRemoveSupertypes ModKind = "removeSupertypes"

// RemoveSupertypesMod is "is no longer <supertype>" (layer 4).
func RemoveSupertypesMod(supertypes ...string) Mod {
	return Mod{Kind: ModRemoveSupertypes, Supertypes: copyStrings(supertypes)}
}

// RemoveSupertypes is ModRemoveSupertypes' Apply on one characteristic,
// exported for a printed static that removes a supertype in layer 4
// (effects.LandsAreNoLongerSupertype). The match ignores case.
func (c *Characteristic) RemoveSupertypes(supertypes []string) {
	kept := make([]string, 0, len(c.Supertypes))
	for _, s := range c.Supertypes {
		if !typeListHas(supertypes, s) {
			kept = append(kept, s)
		}
	}
	c.Supertypes = kept
}

// addSupertypes is ModAddSupertypes' Apply on one characteristic.
func (c *Characteristic) addSupertypes(supertypes []string) {
	super := append([]string(nil), c.Supertypes...)
	for _, s := range supertypes {
		if !typeListHas(super, s) {
			super = append(super, s)
		}
	}
	c.Supertypes = super
}

// ModLoseName is "loses its name" (layer 3, CR 612.8: a name-changing effect
// works in the text-changing layer): the object has no name. Fear of Forgetting
// Names (Unknown Event). The object's abilities are keyed by its catalog row
// and are untouched.
const ModLoseName ModKind = "loseName"

// LoseNameMod is "loses its name" (layer 3).
func LoseNameMod() Mod { return Mod{Kind: ModLoseName} }

// SetNameMod is "named <name>" (layer 3, CR 612.8).
func SetNameMod(name string) Mod { return Mod{Kind: ModSetName, Text: name} }

// SetTypesMod is "becomes a <supertypes> <subtypes> <types>" (layer 4,
// CR 205.1a): The Irencrag's "a legendary Equipment artifact" is
// SetTypesMod([]string{"Artifact"}, []string{"Equipment"}, "Legendary").
func SetTypesMod(types, subtypes []string, supertypes ...string) Mod {
	return Mod{Kind: ModSetTypes, Types: copyStrings(types), Subtypes: copyStrings(subtypes), Supertypes: copyStrings(supertypes)}
}

// knownSupertypes is CR 205.4a's list.
var knownSupertypes = []string{"Basic", "Legendary", "Ongoing", "Snow", "World"}

// becomeNamedModProblem is the registration and restore check for the
// two kinds, and for the one field only ModSetTypes reads. "" when the
// mod is sound.
func becomeNamedModProblem(m Mod) string {
	if m.Kind != ModSetTypes && m.Kind != ModAddSupertypes && m.Kind != ModRemoveSupertypes && m.Kind != ModCantBeBlockedExceptBy && len(m.Supertypes) > 0 {
		return fmt.Sprintf("mod %q names supertypes, which only a setTypes, addSupertypes or removeSupertypes mod reads", m.Kind)
	}
	switch m.Kind {
	case ModAddSupertypes, ModRemoveSupertypes:
		if len(m.Supertypes) == 0 {
			return fmt.Sprintf("an %s mod names no supertype", m.Kind)
		}
		for _, s := range m.Supertypes {
			if !typeIn(s, knownSupertypes) {
				return fmt.Sprintf("an %s mod names %q, which is not a supertype", m.Kind, s)
			}
		}
	case ModCantBeBlockedExceptBy:
		for _, s := range m.Supertypes {
			if !typeIn(s, knownSupertypes) {
				return fmt.Sprintf("a %s mod names %q, which is not a supertype", m.Kind, s)
			}
		}
	case ModSetName:
		if m.Text == "" {
			return "a setName mod names no name"
		}
	case ModSetTypes:
		if len(m.Types) == 0 {
			return "a setTypes mod names no card type"
		}
		for _, s := range m.Subtypes {
			if !typeSetCorrelatesWith(subtypeSetOf(s), m.Types) {
				return fmt.Sprintf("a setTypes mod names the subtype %q, which is not one of its card types' (CR 205.3d)", s)
			}
		}
		for _, s := range m.Supertypes {
			if !typeIn(s, knownSupertypes) {
				return fmt.Sprintf("a setTypes mod names %q, which is not a supertype", s)
			}
		}
	}
	return ""
}

// SetTypes is ModSetTypes' Apply on one characteristic, exported for a
// printed static that sets types in layer 4 (Stroopwafel Cafe's "The top
// card of each player's library is a Food artifact", S82 GAP12): CR
// 205.1a's set, with an instant or sorcery keeping that type.
func (c *Characteristic) SetTypes(types, subtypes []string, supertypes ...string) {
	c.setTypes(types, subtypes, supertypes)
}

// setTypes is ModSetTypes' Apply on one characteristic. Every slice it
// writes is a new one, so a cached baseline is never written through.
func (c *Characteristic) setTypes(types, subtypes, supertypes []string) {
	next := make([]string, 0, len(types))
	for _, t := range c.Types {
		if equalFoldASCII(t, "Instant") || equalFoldASCII(t, "Sorcery") {
			next = append(next, t)
		}
	}
	for _, t := range types {
		if !typeListHas(next, t) {
			next = append(next, t)
		}
	}
	c.Types = next

	replaced := map[subtypeSet]bool{}
	for _, s := range subtypes {
		replaced[subtypeSetOf(s)] = true
	}
	kept := make([]string, 0, len(c.Subtypes))
	for _, s := range c.Subtypes {
		set := subtypeSetOf(s)
		if replaced[set] || !typeSetCorrelatesWith(set, c.Types) {
			continue
		}
		kept = append(kept, s)
	}
	for _, s := range subtypes {
		if !typeListHas(kept, s) {
			kept = append(kept, s)
		}
	}
	c.Subtypes = kept
	// "Is every creature type" is a creature-type fact (CR 205.3m): a
	// new creature type replaces it, and so does losing every type that
	// has creature types.
	if replaced[subtypeSetCreature] || !typeSetCorrelatesWith(subtypeSetCreature, c.Types) {
		c.AllCreatureTypes = false
	}

	if len(supertypes) > 0 {
		super := append([]string(nil), c.Supertypes...)
		for _, s := range supertypes {
			if !typeListHas(super, s) {
				super = append(super, s)
			}
		}
		c.Supertypes = super
	}
}

// subtypeSet is which of CR 205.3's subtype lists a subtype is on.
type subtypeSet uint8

const (
	// subtypeSetOther is a subtype on none of the lists below (a
	// planar type, or a word newer than the engine's lists). It is never
	// dropped with a card type, which is the conservative reading for a
	// list this file cannot check.
	subtypeSetOther subtypeSet = iota
	subtypeSetCreature
	subtypeSetLand
	subtypeSetArtifact
	subtypeSetEnchantment
	subtypeSetSpell
	subtypeSetBattle
	subtypeSetPlaneswalker
)

// artifactTypes is CR 205.3g's list.
var artifactTypes = []string{
	"Attraction", "Blood", "Bobblehead", "Book", "Clue", "Contraption", "Equipment", "Food",
	"Fortification", "Gold", "Heartwood", "Incubator", "Infinity", "Junk", "Lander", "Map",
	"Mutagen", "Powerstone", "Spacecraft", "Stone", "Treasure", "Vehicle", "Vibranium",
}

// enchantmentTypes is CR 205.3h's list.
var enchantmentTypes = []string{
	"Aura", "Background", "Cartouche", "Case", "Class", "Curse", "Plan", "Role", "Room", "Rune",
	"Saga", "Shard", "Shrine",
}

// planeswalkerTypes is CR 205.3j's list.
var planeswalkerTypes = []string{
	"Ajani", "Aminatou", "Angrath", "Arlinn", "Ashiok", "Bahamut", "Basri", "Bolas", "Calix",
	"Chandra", "Comet", "Dack", "Dakkon", "Daretti", "Davriel", "Dellian", "Dihada", "Domri",
	"Dovin", "Ellywick", "Elminster", "Elspeth", "Estrid", "Freyalise", "Garruk", "Gideon",
	"Grist", "Guff", "Huatli", "Jace", "Jared", "Jaya", "Jeska", "Kaito", "Karn", "Kasmina",
	"Kaya", "Kiora", "Koth", "Liliana", "Lolth", "Lukka", "Minsc", "Mordenkainen", "Nahiri",
	"Narset", "Niko", "Nissa", "Nixilis", "Oko", "Quintorius", "Ral", "Rowan", "Saheeli", "Samut",
	"Sarkhan", "Serra", "Sivitri", "Sorin", "Szat", "Tamiyo", "Tasha", "Teferi", "Teyo",
	"Tezzeret", "Tibalt", "Tyvar", "Ugin", "Urza", "Venser", "Vivien", "Vraska", "Vronos", "Will",
	"Windgrace", "Wrenn", "Xenagos", "Yanggu", "Yanling", "Zariel",
}

// PlaneswalkerTypes is CR 205.3j's list, a copy the caller may keep:
// the options of "choose a planeswalker type" (Leori, Sparktouched
// Hunter).
func PlaneswalkerTypes() []string { return append([]string(nil), planeswalkerTypes...) }

// spellTypes is CR 205.3k's list.
var spellTypes = []string{"Adventure", "Arcane", "Lesson", "Omen", "Trap"}

func subtypeSetOf(s string) subtypeSet {
	switch {
	case IsCreatureType(s):
		return subtypeSetCreature
	case IsLandType(s):
		return subtypeSetLand
	case typeIn(s, artifactTypes):
		return subtypeSetArtifact
	case typeIn(s, enchantmentTypes):
		return subtypeSetEnchantment
	case typeIn(s, spellTypes):
		return subtypeSetSpell
	case equalFoldASCII(s, "Siege"):
		return subtypeSetBattle
	case typeIn(s, planeswalkerTypes):
		return subtypeSetPlaneswalker
	}
	return subtypeSetOther
}

// typeSetCorrelatesWith reports whether an object with card types
// `types` can have a subtype of `set` (CR 205.3c, 205.3d). Kindred
// shares creature types (CR 205.3m), and "Tribal" is its old name (CR
// 308.3).
func typeSetCorrelatesWith(set subtypeSet, types []string) bool {
	has := func(names ...string) bool {
		for _, n := range names {
			if typeListHas(types, n) {
				return true
			}
		}
		return false
	}
	switch set {
	case subtypeSetCreature:
		return has("Creature", "Kindred", "Tribal")
	case subtypeSetLand:
		return has("Land")
	case subtypeSetArtifact:
		return has("Artifact")
	case subtypeSetEnchantment:
		return has("Enchantment")
	case subtypeSetSpell:
		return has("Instant", "Sorcery")
	case subtypeSetBattle:
		return has("Battle")
	case subtypeSetPlaneswalker:
		return has("Planeswalker")
	}
	return true
}
