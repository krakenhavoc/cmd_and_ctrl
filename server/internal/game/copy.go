package game

import (
	"slices"
	"strings"
)

// copy.go — CR 707 copy effects (Clone, Phyrexian Metamorph, Spark
// Double, Sakashima the Impostor). The S16.5 half of #159 that a
// real card finally asked for, and the fix for #335.
//
// # What a copy effect actually changes
//
// CR 613.1a puts copy effects in LAYER 1, before everything else,
// and CR 707.2 says what they copy: the COPIABLE VALUES — the
// printed characteristics, as already modified by other copy
// effects, plus the values set by "as this enters" and face-down
// effects. NOT counters, NOT other layers' continuous effects, NOT
// status (tapped, attacking, damage). A Clone of a creature wearing
// a Glorious Anthem is the printed 2/2, not the 3/3.
//
// # Where it lives in this engine
//
// The layer engine (layers.go) recomputes a `Characteristic` from
// the printed baseline on every relevant event. It would have been
// possible to express the copy as a Layer-1 `ContinuousEffect` that
// overwrites that Characteristic — and it would have been WRONG in
// a way that is invisible until you play the card, because a
// Characteristic carries Name / types / colours / P/T / abilities
// and nothing else. A copy has to bring:
//
//   - the oracle ID, or `CatalogKey` keeps resolving the Clone's own
//     (empty) catalog entry and the copy of Blood Artist has no
//     trigger, the copy of Lord of Atlantis grants nothing, and the
//     copy of Sol Ring taps for nothing;
//   - the printed P/T as PRINTED data, or the 0/0 Clone dies to the
//     CR 704.5f state-based action in the window between entering
//     and the next layer recompute (the recompute deliberately does
//     not run inside the SBA loop — ADR 0012 §1);
//   - the mana cost, colour identity, keywords, starting loyalty,
//     layout and faces, which no Characteristic field carries.
//
// So a copy effect here MATERIALISES one card's printed values onto
// another card, exactly the way ADR 0034's `SetFace` materialises
// one face's printed values onto a multi-face card. That is the
// same operation with a different source, and it is deliberately
// written to look like it. The copy becomes the layer engine's
// printed baseline, which is what CR 613.1a asks for: layer 1 is
// applied, and layers 2-7 then run on its result.
//
// A copy effect with a DURATION and a timestamp of its own (Mirage
// Mirror's "becomes a copy until end of turn", Cytoshape) is the
// other half of layer 1, and it is materialised the same way — onto
// the same flat fields, before the layer pass — but re-derived on
// every recompute from a data record and ordered by timestamp. See
// duration_copy.go (#1593). An entry copy never needs that, because
// it is settled once, as the permanent enters, and never changes
// again while the permanent is on the battlefield. `Layer1Copy` stays
// in `layerOrder` as the name of the layer; no layer-pass effect is
// filed in it.
//
// # Why the original values are kept
//
// CR 400.7: a permanent that changes zones becomes a new object.
// The copy effect applied to the PERMANENT, not to the card, so a
// Clone that dies is a card named Clone in its owner's graveyard —
// not a second Llanowar Elves. `Card.PrintedSelf` holds what the
// card reverts to, and the layer listener restores it on the
// battlefield-leave path (layer_listener.go), the same place it
// clears the effective-characteristic cache.

// PrintedValues is a portable snapshot of one card's printed
// characteristics — everything a copy effect brings across
// (CR 707.2). Pure data: no closures, no pointers, so it
// serialises into the game snapshot and deep-copies for undo.
//
// It deliberately does NOT carry `ManaAbilities` /
// `ActivatedAbilities`. Those hold closures, which cannot be
// serialised, and they do not need to be: for an ordinary card they
// are looked up from the catalog by oracle ID, which this snapshot
// does carry, so they follow the copy for free. `applyCopy` copies
// the card-carried slices separately for the one case where they
// are the only source of truth — copying a TOKEN, which has no
// oracle ID for the catalog to key on.
type PrintedValues struct {
	// OracleID is the copied card's catalog identity. This is the
	// single most load-bearing field in the struct: every catalog
	// hook (ETB triggers, static abilities, replacements, activated
	// and mana abilities, printed keywords) keys on it through
	// CatalogKey, so copying it is what makes the copy behave like
	// the thing it copied rather than looking like it.
	OracleID string

	// TokenKey is the OTHER catalog identity — a token template's
	// synthetic key (#521, game/token_key.go). Copied for exactly the
	// reason OracleID is: it is what the ability hooks key on, so a
	// copy of a Treasure token is a Treasure that still sacrifices
	// for mana.
	//
	// Empty for every printed card, which is what makes CR 707.2's
	// ordinary direction fall out: a token copying a card takes that
	// card's oracle ID and this blank, and CatalogKey prefers the
	// oracle ID. The two are never both set on one object.
	TokenKey string

	// ScryfallID is the printing identity, which is what the client
	// resolves card art from. Copied so a Clone of Llanowar Elves
	// shows Llanowar Elves.
	ScryfallID string

	Name     string
	TypeLine string
	ManaCost string

	Colors        []string
	ColorIdentity []string
	ProducedMana  []string
	Keywords      []string

	// GrantedAbilities are the catalog keys of ability bundles a copy
	// effect's "except" clause GRANTED to this object (CR 707.9a).
	// Names, not closures: the abilities themselves are static
	// catalog data, registered by the card that grants them and
	// looked up through the composite catalog key (copy_grants.go).
	//
	// It sits in the copiable values rather than on the replacement
	// that made the copy because CR 707.9a's second sentence makes a
	// granted ability copiable in its own right: a Clone copying a
	// Phantasmal Image gets the Image's sacrifice trigger, and it
	// gets it by copying this slice like any other printed value.
	GrantedAbilities []string

	// ColorCDADropped is Card.ColorCDADropped: a colour-setting
	// exception dropped the copied colour-defining ability (CR 707.9d).
	ColorCDADropped bool

	// PTCDADropped is Card.PTCDADropped: a size-setting exception dropped
	// the copied ability that defines power and toughness (CR 707.9d).
	PTCDADropped bool `json:",omitempty"`

	// LostKeywords is Card.LostKeywords: the printed keywords a copy
	// exception took away (CR 707.9b, #5675).
	LostKeywords []string `json:",omitempty"`

	// CopyLostAbilities is Card.CopyLostAbilities: own ability rows a copy
	// exception left out (CR 707.9b, S8-23). Additive.
	CopyLostAbilities []OwnAbilityRemoval `json:",omitempty"`

	// PrintsTapAbility is Card.PrintsTapAbility (#3860): whether the
	// printed text has an activated ability with {T} in its cost. A copy
	// takes the copied card's text (CR 707.2), so a copy of an
	// uncatalogued Llanowar-alike is still a creature Magewright's
	// Stone can untap.
	PrintsTapAbility bool

	// ManaAbilityText is Card.ManaAbilityText (#3943): whether the
	// printed text has a mana ability (CR 605.1). A copy takes the copied
	// card's text (CR 707.2).
	ManaAbilityText PrintedFact

	// NoAbilitiesText is Card.NoAbilitiesText (#4464): whether the printed
	// text is empty. A copy takes the copied card's text (CR 707.2).
	NoAbilitiesText PrintedFact

	// KeywordsOnlyText is Card.KeywordsOnlyText (S82 GAP6): whether the
	// printed text prints only keyword abilities. A copy takes the copied
	// card's text (CR 707.2).
	KeywordsOnlyText PrintedFact

	Power           int
	Toughness       int
	StartingLoyalty int

	// StartingLoyaltyKnown is Card.StartingLoyaltyKnown: an exception set
	// the starting loyalty (SetStartingLoyalty), so a 0 is real. Copiable
	// with the number it describes (CR 707.9b).
	StartingLoyaltyKnown bool `json:",omitempty"`

	// Combined is Card.Combined: the values are several cards' combined
	// (S8-18), and Name joins each of their names.
	Combined bool `json:",omitempty"`

	// VariableToughness travels with Toughness: a Clone of a `*`
	// creature copies the 0 stand-in, so it copies the bit that says
	// the 0 is a stand-in too.
	VariableToughness bool

	// PrintedPTKnown travels for the same reason VariableToughness
	// does, one sign the other way: a token copy of a living weapon
	// Germ copies a real printed 0/0, so it copies the bit that says
	// the 0 is real and dies to CR 704.5f like the original.
	PrintedPTKnown bool

	// Layout / Faces / ActiveFace are ADR 0034's multi-face data.
	// Copied wholesale for a token or a spell copy, which has both faces
	// (CR 707.8a). A permanent that becomes or enters as a copy takes the
	// face that is up alone (singleFaced), so copying a modal DFC's land
	// back gives a land and a Clone of a werewolf can't transform.
	Layout     string
	Faces      []Face
	ActiveFace int
}

// CopiableValuesOf returns the values a copy effect would take from
// `src` right now (CR 707.2).
//
// It reads the card's CURRENT printed fields, not `PrintedSelf`,
// and that is the rule rather than an accident: copiable values are
// "the printed values, as modified by other copy effects", so a
// Clone copying a Clone copies what that Clone became, not the word
// "Clone". Because `applyCopy` writes the copied values into the
// flat printed fields, reading them back here is that rule.
//
// Nothing from any other layer is read: no counters, no anthem, no
// type-change, no status. That is why this reads `src.Power` and
// not `src.Effective().Power`.
//
// A FACE-DOWN permanent or spell is the one exception, and it is
// CR 708.2's second sentence: "any listed characteristics are the
// copiable values of that object's characteristics". A Clone copying
// a morph becomes a nameless 2/2 with no text, and one copying a
// Cyber Conversion'd creature becomes a 2/2 Cyberman artifact
// creature — never the card underneath, which the copier's controller
// may not even be allowed to look at (CR 708.5). #1270.
func CopiableValuesOf(src Card) PrintedValues {
	// #6233, CR 707.2: a text-changing effect is not copiable, so the
	// copiable values of a permanent with another card's full text
	// (CR 612.6) are the ones under it.
	if src.FullTextBase != nil {
		under := src
		under.setPrintedValues(*src.FullTextBase)
		under.FullTextBase = nil
		return CopiableValuesOf(under)
	}
	if src.FaceDownIsPermanent() {
		return faceDownCopiableValues(src)
	}
	// ADR 0103, CR 709.5 / 709.5b: a Room's halves, and the two static
	// abilities that lock them, are copiable; its unlocked designations
	// are not. So the copy takes the WHOLE card — both halves — and then
	// has whatever doors it has itself: none, on a permanent that
	// enters as a copy (the landing materialises it fully locked).
	if HasSharedTypeLine(src) {
		whole := src
		whole.materialiseSplitWhole()
		return printedValuesOf(whole)
	}
	// CR 707.2 / 707.3 (ADR 0151 decision 4): flipped is a status, and
	// status is not copied. A flip card's copiable values are always its
	// top half, with both halves in Faces; which half the COPY shows is
	// the copier's own status (setPrintedValues). A Clone of Tok-Tok is
	// an unflipped Akki Lavarunner that can flip itself later.
	if IsFlipCard(src) && src.ActiveFace != 0 {
		whole := src
		whole.SetFace(0)
		return printedValuesOf(whole)
	}
	return printedValuesOf(src)
}

// SingleFacedCopiableValuesOf is CopiableValuesOf for a permanent that
// BECOMES a copy of `src` (Clone, Mirage Mirror, "enters as a copy"), as
// opposed to a spell copy or a token copy. CR 707.8: a copy that is not
// itself a double-faced card takes the characteristics of the face that
// is up and no other, so it is single-faced and cannot transform (CR
// 712.9): a Clone of a werewolf stays a Human Werewolf, and a Clone of a
// modal double-faced land is a land.
//
// The face-up values are already the flat printed fields, so this drops
// Layout, Faces and ActiveFace. The one thing that would be lost with
// them is WHICH catalog entry the copy reads its abilities from: a back
// face keys as "<oracle id>#1" and CatalogKey derives that suffix from
// ActiveFace. A copy of a back face keeps the key by carrying it in the
// OracleID (or TokenKey) itself, which every consumer reads as a catalog
// identity.
//
// The question is about the values ON SHOW, never the card under them: a
// double-faced card that is a copy of Elite Vanguard is copied as Elite
// Vanguard, though the card itself can still transform (own_face.go).
func SingleFacedCopiableValuesOf(src Card) PrintedValues {
	return CopiableValuesOf(src).singleFaced()
}

// singleFaced is SingleFacedCopiableValuesOf for values already read — a
// permanent's last-known copiable values (PermanentInfo.Copiable), a card's
// own (OwnPrintedValues) — which keep both faces because a token copy needs
// them (CR 707.8a). Values with one face, a flip card's halves and a split
// card's come back unchanged.
func (v PrintedValues) singleFaced() PrintedValues {
	if !isDoubleFaced(v.Layout, v.Faces) {
		return v
	}
	shown := Card{Faces: v.Faces, ActiveFace: v.ActiveFace}
	if key := borrowedFaceKey(&shown); key != "" {
		// S82 GAP12 (borrowed_face.go): a borrowed back face is another
		// card's face. The copy reads that card's row and shows that card's
		// art; CR 712.8e makes its mana value 0, which its mana cost would
		// not, so it has none.
		v.OracleID, v.TokenKey = key, ""
		v.ScryfallID = BorrowedFaceArt(&shown, v.ActiveFace)
		v.ManaCost = ""
	} else if v.ActiveFace != 0 {
		// A key is on exactly one of the two fields (see TokenKey);
		// CatalogKeyForFace leaves an empty one empty.
		if v.TokenKey != "" {
			v.TokenKey = CatalogKeyForFace(v.TokenKey, v.ActiveFace)
		} else {
			v.OracleID = CatalogKeyForFace(v.OracleID, v.ActiveFace)
		}
	}
	v.Layout = ""
	v.Faces = nil
	v.ActiveFace = 0
	return v
}

// faceDownCopiableValues is CR 708.2's copiable values for a CR 708.2
// object: its body — listed or CR 708.2a's default — and nothing else.
// No name, no mana cost, no colour, no oracle ID (so no catalog
// entry, which is "no text"), no art. A disguised or cloaked body lists
// ward {2} as well (CR 702.168a, 701.58a), which the copy has as an
// ability of its own: it is not face down, so faceDownWardLocked never
// answers for it.
func faceDownCopiableValues(src Card) PrintedValues {
	body := faceDownCharacteristic(src)
	v := PrintedValues{
		TypeLine:       composeTypeLine(body.Supertypes, body.Types, body.Subtypes),
		Power:          body.Power,
		Toughness:      body.Toughness,
		PrintedPTKnown: typeListHas(body.Types, "creature"),
	}
	if src.FaceDownKind.HasWard() {
		v.GrantAbility(FaceDownWardGrantKey)
	}
	return v
}

// printedValuesOf is the card's flat printed fields as PrintedValues,
// with no face-down reading — what applyCopy stashes as the card's OWN
// values, which are the card's whatever state the object is in.
func printedValuesOf(src Card) PrintedValues {
	return PrintedValues{
		OracleID:             src.OracleID,
		TokenKey:             src.TokenKey,
		ScryfallID:           src.ScryfallID,
		Name:                 src.Name,
		TypeLine:             src.TypeLine,
		ManaCost:             src.ManaCost,
		Colors:               copyStringSlice(src.Colors),
		ColorIdentity:        copyStringSlice(src.ColorIdentity),
		ProducedMana:         copyStringSlice(src.ProducedMana),
		Keywords:             copyStringSlice(src.Keywords),
		GrantedAbilities:     copyStringSlice(src.GrantedAbilities),
		ColorCDADropped:      src.ColorCDADropped,
		PTCDADropped:         src.PTCDADropped,
		LostKeywords:         copyStringSlice(src.LostKeywords),
		CopyLostAbilities:    copyLostAbilities(src.CopyLostAbilities),
		PrintsTapAbility:     src.PrintsTapAbility,
		ManaAbilityText:      src.ManaAbilityText,
		NoAbilitiesText:      src.NoAbilitiesText,
		KeywordsOnlyText:     src.KeywordsOnlyText,
		Power:                src.Power,
		Toughness:            src.Toughness,
		VariableToughness:    src.VariableToughness,
		PrintedPTKnown:       src.PrintedPTKnown,
		StartingLoyalty:      src.StartingLoyalty,
		StartingLoyaltyKnown: src.StartingLoyaltyKnown,
		Combined:             src.Combined,
		Layout:               src.Layout,
		Faces:                copyFaceSlice(src.Faces),
		ActiveFace:           src.ActiveFace,
	}
}

// Clone returns an independent deep copy. The engine hands
// PrintedValues to card files so they can edit the "except" clause
// into them; every such edit works on a copy of the source's
// values, never on the source card itself.
func (v PrintedValues) Clone() PrintedValues {
	out := v
	out.Colors = copyStringSlice(v.Colors)
	out.ColorIdentity = copyStringSlice(v.ColorIdentity)
	out.ProducedMana = copyStringSlice(v.ProducedMana)
	out.Keywords = copyStringSlice(v.Keywords)
	out.GrantedAbilities = copyStringSlice(v.GrantedAbilities)
	out.LostKeywords = copyStringSlice(v.LostKeywords)
	out.CopyLostAbilities = copyLostAbilities(v.CopyLostAbilities)
	out.Faces = copyFaceSlice(v.Faces)
	return out
}

// copyLostAbilities is a fresh copy of a CopyLostAbilities list; nil
// stays nil.
func copyLostAbilities(in []OwnAbilityRemoval) []OwnAbilityRemoval {
	if len(in) == 0 {
		return nil
	}
	return append([]OwnAbilityRemoval(nil), in...)
}

// LoseOwnAbility is "except it doesn't have this ability" / "except it
// lacks this ability" (CR 707.9b, S8-23): the copy has no row `row` of
// the copied definition's `slot` (AbilitySlotTriggered,
// AbilitySlotReplacement, AbilitySlotActivated or AbilitySlotAsEnters),
// and neither does a copy of it. Only the object's own row goes: a grant
// of the same text is a different row.
func (v *PrintedValues) LoseOwnAbility(slot string, row int) {
	r := OwnAbilityRemoval{Slot: slot, Row: row}
	if !slices.Contains(v.CopyLostAbilities, r) {
		v.CopyLostAbilities = append(v.CopyLostAbilities, r)
	}
}

// --- the "except" clause helpers ------------------------------
//
// Every ETB copy effect in print has an "except" tail — "except
// it's an artifact in addition to its other types", "except its
// name is Sakashima the Impostor", "except it isn't legendary".
// They are all edits to the copiable values before those values
// land, so they are all methods here rather than knobs on the
// engine.

// SetName overrides the copied name (Sakashima the Impostor keeps
// its own). Also rewrites the active face's name so the multi-face
// invariant — flat printed fields equal Faces[ActiveFace] — still
// holds after the copy lands.
func (v *PrintedValues) SetName(name string) {
	v.Name = name
	if v.ActiveFace >= 0 && v.ActiveFace < len(v.Faces) {
		v.Faces[v.ActiveFace].Name = name
	}
}

// SetStartingLoyalty overrides the copied starting loyalty: "The copy
// ... has starting loyalty X" (Ob Nixilis, the Adversary, #5668; CR
// 707.9b). Marks the number as known, so a starting loyalty of 0 enters
// with no loyalty counters (CR 306.5b) and is put into the graveyard by
// CR 704.5i, instead of reading as "nothing stamped" and falling back to
// the printed number. Also rewrites the active face's loyalty, so the
// flat printed fields still equal Faces[ActiveFace].
func (v *PrintedValues) SetStartingLoyalty(n int) {
	if n < 0 {
		n = 0
	}
	v.StartingLoyalty = n
	v.StartingLoyaltyKnown = true
	if v.ActiveFace >= 0 && v.ActiveFace < len(v.Faces) {
		v.Faces[v.ActiveFace].StartingLoyalty = n
	}
}

// SetPowerToughness overrides the copied power and toughness: "except it's
// 0/0" (Mimeoplasm, Revered One, #4464). Also rewrites the active face's
// stats and drops the variable-toughness stand-in, so the flat printed
// fields still equal Faces[ActiveFace] and a copy of a `*/*` creature is a
// plain 0/0 rather than a characteristic-defined one. The copied object's
// own power- and toughness-defining ability is not copied (CR 707.9d).
func (v *PrintedValues) SetPowerToughness(power, toughness int) {
	v.Power, v.Toughness = power, toughness
	v.VariableToughness = false
	v.PrintedPTKnown = true
	v.PTCDADropped = true
	if v.ActiveFace >= 0 && v.ActiveFace < len(v.Faces) {
		v.Faces[v.ActiveFace].setExceptionPT(power, toughness)
	}
}

// SetCopyExceptionPT is SetPowerToughness for a token copy's template: the
// one helper every "except it's 1/1" clause calls. Writing t.Power directly
// in an exception is the bug: the copied `*` ability would then overwrite it.
func (c *Card) SetCopyExceptionPT(power, toughness int) {
	c.Power, c.Toughness = power, toughness
	c.VariableToughness = false
	c.PrintedPTKnown = true
	c.PTCDADropped = true
	if c.ActiveFace >= 0 && c.ActiveFace < len(c.Faces) {
		c.Faces = copyFaceSlice(c.Faces)
		c.Faces[c.ActiveFace].setExceptionPT(power, toughness)
	}
	c.effective = nil
}

// setExceptionPT writes a copy exception's size onto the face it changes, so
// a transforming copy still has it when that face comes back up.
func (f *Face) setExceptionPT(power, toughness int) {
	f.Power, f.Toughness, f.VariableToughness = power, toughness, false
	f.PTCDADropped = true
}

// withoutPTCDA is the object's statics less the ones that define its own
// power and toughness, when a copy exception supplied those (CR 707.9d).
func (c *Card) withoutPTCDA(all []StaticAbility) []StaticAbility {
	if !c.PTCDADropped {
		return all
	}
	out := make([]StaticAbility, 0, len(all))
	for i := range all {
		if all[i].Layer == Layer7PT && all[i].SubLayer == SubLayer7A_CDA {
			continue
		}
		out = append(out, all[i])
	}
	return out
}

// AddCardType adds a card type the copy has "in addition to its
// other types" (Phyrexian Metamorph's artifact). Idempotent, and
// inserted in CR 205.1 printed order, so a copied creature reads
// "Artifact Creature — Wurm" the way the real card does rather than
// "Creature Artifact".
func (v *PrintedValues) AddCardType(t string) {
	supers, types, subs := ParseTypeLine(v.TypeLine)
	for _, existing := range types {
		if existing == t {
			return
		}
	}
	at := len(types)
	for i, existing := range types {
		if cardTypeRank(t) < cardTypeRank(existing) {
			at = i
			break
		}
	}
	types = append(types, "")
	copy(types[at+1:], types[at:])
	types[at] = t
	v.setTypeLine(supers, types, subs)
}

// cardTypeRank orders card types the way they are printed (CR
// 205.1a). An unrecognised type sorts last, which keeps a future
// type the engine has not heard of from jumping the queue.
func cardTypeRank(t string) int {
	for i, known := range []string{
		"Artifact", "Battle", "Conspiracy", "Creature", "Enchantment",
		"Instant", "Kindred", "Land", "Phenomenon", "Plane",
		"Planeswalker", "Scheme", "Sorcery", "Tribal", "Vanguard",
	} {
		if known == t {
			return i
		}
	}
	return 99
}

// AddSupertype adds a supertype the copy has in addition to its own
// (Sakashima is "legendary in addition to its other types").
// Idempotent.
func (v *PrintedValues) AddSupertype(s string) {
	supers, types, subs := ParseTypeLine(v.TypeLine)
	for _, existing := range supers {
		if existing == s {
			return
		}
	}
	supers = append(supers, s)
	v.setTypeLine(supers, types, subs)
}

// RemoveSupertype drops a supertype the copy explicitly does not
// have (Spark Double "isn't legendary" — which is the whole reason
// the card is playable in Commander). No-op when absent.
func (v *PrintedValues) RemoveSupertype(s string) {
	supers, types, subs := ParseTypeLine(v.TypeLine)
	kept := make([]string, 0, len(supers))
	for _, existing := range supers {
		if existing != s {
			kept = append(kept, existing)
		}
	}
	if len(kept) == len(supers) {
		return
	}
	v.setTypeLine(kept, types, subs)
}

// SetCardTypes is "except it's an artifact" with no "in addition to its
// other types" (Machine God's Effigy, CR 707.9b): the copy's card types
// become exactly `types`, supertypes are kept, and a subtype goes only
// with the types it belonged to (CR 205.1a, #9431): a Gingerbrute copied
// as an artifact is still a Food and no longer a Golem. The mirror of
// AddCardType, which keeps the old types. An exception that names the
// subtypes too is SetTypesAndSubtypes.
func (v *PrintedValues) SetCardTypes(types ...string) {
	supers, old, subs := ParseTypeLine(v.TypeLine)
	c := Characteristic{Types: append([]string(nil), types...), Subtypes: subs}
	c.dropSubtypesOfLostTypes(correlatedSubtypeSets(old))
	v.setTypeLine(supers, c.Types, c.Subtypes)
}

// SetTypesAndSubtypes is "except it's a Vehicle artifact and it loses all
// other card types" (Imposter Mech) and "he's a legendary Human Mercenary
// Villain creature" (Taskmaster): the exception names the subtypes beside
// the card types, so both are exactly what it says (CR 205.1a: a new
// subtype replaces the existing ones of its set). Supertypes are kept.
func (v *PrintedValues) SetTypesAndSubtypes(types []string, subtypes ...string) {
	supers, _, _ := ParseTypeLine(v.TypeLine)
	v.setTypeLine(supers, append([]string(nil), types...), append([]string(nil), subtypes...))
}

// AddSubtype adds a subtype the copy has "in addition to its other
// types" — Phantasmal Image's "it's an Illusion in addition to its
// other types" (CR 707.9b). Idempotent, and appended rather than
// inserted: subtypes have no printed order within their class the
// way card types do (CR 205.3), and the added one is the exception
// the card names, so it reads last where a player expects it.
//
// The ADD is deliberately not a SET. "Except it's a 4/4 black
// Zombie" REPLACES the creature types, which is a different clause
// and belongs in the token-copy template rather than here — see
// retypedTypeLine in the catalog's token_copy.go.
func (v *PrintedValues) AddSubtype(s string) {
	supers, types, subs := ParseTypeLine(v.TypeLine)
	for _, existing := range subs {
		if existing == s {
			return
		}
	}
	subs = append(subs, s)
	v.setTypeLine(supers, types, subs)
}

// RemoveSubtype drops a subtype the copy explicitly does not have.
// The mirror of RemoveSupertype, and a no-op when absent.
func (v *PrintedValues) RemoveSubtype(s string) {
	supers, types, subs := ParseTypeLine(v.TypeLine)
	kept := make([]string, 0, len(subs))
	for _, existing := range subs {
		if existing != s {
			kept = append(kept, existing)
		}
	}
	if len(kept) == len(subs) {
		return
	}
	v.setTypeLine(supers, types, kept)
}

// HasSubtype reports whether the copied values carry subtype `s`
// (case-sensitive, Scryfall capitalisation). The subtype twin of
// HasCardType, for an except clause that branches on what was
// copied.
func (v PrintedValues) HasSubtype(s string) bool {
	_, _, subs := ParseTypeLine(v.TypeLine)
	for _, existing := range subs {
		if existing == s {
			return true
		}
	}
	return false
}

// GrantAbility is "except it has '<ability>'" (CR 707.9a) — the
// clause that gives the copy a triggered, static or activated
// ability the copied card never had.
//
// `name` names an ability bundle the catalog registered
// (`effects.Spec.Grants`); only the NAME is stored, which is what
// lets the grant be copied again and survive a snapshot. See
// copy_grants.go for how the name becomes abilities.
//
// Idempotent, and order-preserving: granting the same bundle twice
// is one grant, and two different bundles keep the order the clause
// applied them in, which is the order their abilities are read in.
func (v *PrintedValues) GrantAbility(name string) {
	key := GrantKey(name)
	if key == "" {
		return
	}
	for _, existing := range v.GrantedAbilities {
		if existing == key {
			return
		}
	}
	v.GrantedAbilities = append(v.GrantedAbilities, key)
}

// AddKeyword is "except it has <keyword>" for a KEYWORD ability —
// Cursed Mirror's haste, Lazav's hexproof (CR 707.9a). A keyword is a
// printed value here like any other (Card.Keywords, merged into the
// printed abilities by printedCharacteristic), so a later copy copies
// it too, as the rule says. Idempotent case-insensitively, because the
// importer stamps Scryfall's "Haste" and the catalog writes "haste".
func (v *PrintedValues) AddKeyword(kw string) {
	for _, existing := range v.Keywords {
		if strings.EqualFold(existing, kw) {
			return
		}
	}
	v.Keywords = append(v.Keywords, kw)
}

// LoseKeyword is "except it loses <keyword>" (CR 707.9b, #5675): the
// copy does not have that printed keyword, and neither does a copy of
// it. See Card.LoseCopiedKeyword.
func (v *PrintedValues) LoseKeyword(kw string) {
	v.Keywords, v.LostKeywords = loseCopiedKeyword(v.Keywords, v.LostKeywords, kw)
}

// MakeToken stamps the "Token" supertype on the copiable values —
// what CR 111.13 and CR 608.3f ask for when a copy of a permanent
// spell becomes a token as it resolves.
//
// "Token" is a supertype in this engine's parser (`isSupertype`) and
// `Card.IsToken` is the printed type line, so this one edit is what
// makes the object a token to the CR 704.5d existence check, the
// bounce path and the client. It is PREPENDED rather than appended,
// because that is how a token's type line is printed and how the
// catalog's own `tokenTypeLine` builds one: "Token Legendary
// Creature — Human Advisor". Idempotent, so a copy of a token stays
// one Token.
//
// Every face is stamped (withTokenStatus; CR 707.10g — a copy of a
// double-faced permanent spell is double-faced too): a token that
// transformed would otherwise stop being one, and a Room whose halves had
// different type lines would have no doors (HasSharedTypeLine, CR 709.5).
func (v *PrintedValues) MakeToken() {
	*v = v.withTokenStatus(true)
}

// withTokenStatus is v with the "Token" supertype present exactly when
// `token` says the object wearing the values is a token.
//
// Being a token is what an object IS (CR 111.1: a marker for a
// permanent that isn't represented by a card; CR 111.6: a token isn't a
// card), not a characteristic: CR 707.2 lists name, mana cost, color
// indicator, card type, subtype, supertype, rules text, power,
// toughness and loyalty as the copiable values and leaves status out.
// This engine reads token status off the printed type line
// (Card.IsToken), so a copy effect that writes the copied object's type
// line over the copier's has to put the copier's status back on it:
//
//   - a token that becomes a copy of a nontoken (a token copy of Clone
//     entering as a copy of a creature) stays a token, or CR 704.5d would
//     never clear it from a graveyard and every "nontoken" filter would
//     read it as a card;
//   - a nontoken that becomes a copy of a token (Clone copying a Treasure)
//     stays a card, or it would cease to exist the first time it left
//     the battlefield.
//
// Every face carries the same status, so a transform cannot turn a
// token into a card or the reverse. A line that already agrees is left
// byte for byte as it was.
func (v PrintedValues) withTokenStatus(token bool) PrintedValues {
	agrees := typeLineHas(v.TypeLine, "token") == token
	for _, f := range v.Faces {
		agrees = agrees && typeLineHas(f.TypeLine, "token") == token
	}
	if agrees {
		return v
	}
	v = v.Clone()
	v.TypeLine = typeLineWithToken(v.TypeLine, token)
	for i := range v.Faces {
		v.Faces[i].TypeLine = typeLineWithToken(v.Faces[i].TypeLine, token)
	}
	return v
}

// typeLineWithToken is `line` with the "Token" supertype added in front
// (how a token's type line is printed) or taken off.
func typeLineWithToken(line string, token bool) string {
	if typeLineHas(line, "token") == token {
		return line
	}
	supers, types, subs := ParseTypeLine(line)
	kept := make([]string, 0, len(supers))
	if token {
		kept = append(kept, "Token")
	}
	for _, s := range supers {
		if s != "Token" {
			kept = append(kept, s)
		}
	}
	return composeTypeLine(kept, types, subs)
}

// HasCardType reports whether the copied values carry card type `t`
// (case-sensitive, Scryfall capitalisation). Card files branch on
// it for the "if it's a creature / if it's a planeswalker" halves of
// Spark Double's except clause.
func (v PrintedValues) HasCardType(t string) bool {
	_, types, _ := ParseTypeLine(v.TypeLine)
	for _, existing := range types {
		if existing == t {
			return true
		}
	}
	return false
}

// setTypeLine rewrites TypeLine — and the active face's, so ADR
// 0034's invariant survives — from a parsed triple. The other face of a
// transforming object takes the same change (token_copy_faces.go), and a
// Room's halves share one type line (CR 709.5a), so there it is written on
// both.
func (v *PrintedValues) setTypeLine(supers, types, subs []string) {
	line := composeTypeLine(supers, types, subs)
	if v.Layout == LayoutTransform && len(v.Faces) == 2 {
		if other := 1 - v.ActiveFace; other == 0 || other == 1 {
			v.Faces[other].TypeLine = typeLineWithException(v.Faces[other].TypeLine, v.TypeLine, line)
		}
	}
	v.TypeLine = line
	if hasSharedTypeLine(&Card{Layout: v.Layout, Faces: v.Faces}) {
		for i := range v.Faces {
			v.Faces[i].TypeLine = line
		}
		return
	}
	if v.ActiveFace >= 0 && v.ActiveFace < len(v.Faces) {
		v.Faces[v.ActiveFace].TypeLine = line
	}
}

// composeTypeLine rebuilds a Scryfall-style type line from parsed
// parts: "Legendary Artifact Creature — Human Rogue". The em-dash
// and its surrounding spaces appear only when there are subtypes,
// which is what ParseTypeLine expects to read back.
func composeTypeLine(supertypes, types, subtypes []string) string {
	left := ""
	for _, s := range supertypes {
		if left != "" {
			left += " "
		}
		left += s
	}
	for _, t := range types {
		if left != "" {
			left += " "
		}
		left += t
	}
	if len(subtypes) == 0 {
		return left
	}
	right := ""
	for _, s := range subtypes {
		if right != "" {
			right += " "
		}
		right += s
	}
	if left == "" {
		return right
	}
	return left + " — " + right
}

// --- applying and undoing a copy ------------------------------

// IsCopy reports whether a copy effect is currently applied to this
// permanent.
func (c Card) IsCopy() bool { return c.PrintedSelf != nil }

// applyCopy materialises `v` onto the card, stashing what the card
// was so the battlefield-leave path can put it back (CR 400.7).
//
// `src` is the card the values came from, and is read for the two
// things PrintedValues deliberately cannot carry: the card-carried
// mana and activated abilities, which exist only on TOKENS (a token
// has no oracle ID for the catalog to key on, so copying a Treasure
// token means copying its ability slice or copying nothing).
//
// Structurally the twin of SetFace (face.go): both take a set of
// printed values and write them into the flat printed fields, and
// both leave every downstream reader — Is*() predicates, the layer
// engine's printed baseline, CatalogKey, the wire projection —
// correct without knowing anything happened.
//
// Idempotent in the sense that matters: a permanent that is already
// a copy and becomes a copy of something else keeps its ORIGINAL
// PrintedSelf, so it still reverts to the right card on death.
func (c *Card) applyCopy(v PrintedValues, src Card) {
	if c.PrintedSelf == nil {
		own := printedValuesOf(*c)
		c.PrintedSelf = &own
	}
	// Token status is the copier's own, never the copied object's (#4296).
	c.setPrintedValues(v.withTokenStatus(IsTokenPtr(c)))
	c.ManaAbilities = append([]ManaAbilityShape(nil), src.ManaAbilities...)
	c.ActivatedAbilities = append([]ActivatedAbilityShape(nil), src.ActivatedAbilities...)
}

// setPrintedValues writes `v` into the flat printed fields and
// nothing else — no PrintedSelf stash, no card-carried ability
// slices. applyCopy is this plus the two things a PERMANENT copy
// needs; the spell-copy path (spell_copy.go) uses it bare, because a
// copy of a spell has no printed self to revert to (it is not a card
// and never leaves the stack for a zone), and so does the token a
// resolving copy of a permanent spell becomes (CR 608.3f).
func (c *Card) setPrintedValues(v PrintedValues) {
	v = v.Clone()
	c.OracleID = v.OracleID
	c.TokenKey = v.TokenKey
	c.ScryfallID = v.ScryfallID
	c.Name = v.Name
	c.TypeLine = v.TypeLine
	c.ManaCost = v.ManaCost
	c.Colors = v.Colors
	c.ColorIdentity = v.ColorIdentity
	c.ProducedMana = v.ProducedMana
	c.Keywords = v.Keywords
	c.GrantedAbilities = v.GrantedAbilities
	c.ColorCDADropped = v.ColorCDADropped
	c.PTCDADropped = v.PTCDADropped
	c.LostKeywords = v.LostKeywords
	c.CopyLostAbilities = v.CopyLostAbilities
	c.PrintsTapAbility = v.PrintsTapAbility
	c.ManaAbilityText = v.ManaAbilityText
	c.NoAbilitiesText = v.NoAbilitiesText
	c.KeywordsOnlyText = v.KeywordsOnlyText
	c.Power = v.Power
	c.Toughness = v.Toughness
	c.VariableToughness = v.VariableToughness
	c.PrintedPTKnown = v.PrintedPTKnown
	c.StartingLoyalty = v.StartingLoyalty
	c.StartingLoyaltyKnown = v.StartingLoyaltyKnown
	c.Combined = v.Combined
	c.Layout = v.Layout
	c.Faces = v.Faces
	c.ActiveFace = v.ActiveFace
	c.settleFlipFace()
	// The printed baseline just changed underneath the layer
	// engine's cache. Callers are on a battlefield-entry path that
	// bumps layerVersion via the zone-move listener, but clearing
	// here means the card is never observable as "copied values with
	// a pre-copy effective cache" even for one read.
	c.effective = nil
}

// restorePrintedSelf undoes a copy effect, putting the card's own
// printed values back. Called from the battlefield-leave path; a
// no-op for the ~everything that never was a copy.
//
// The card-carried ability slices are cleared rather than restored:
// they are catalog-rebuildable data (see the drift plan's `rebuilt`
// disposition for them), the restored oracle ID is what rebuilds
// them, and off the battlefield nothing reads them at all.
func (c *Card) restorePrintedSelf() {
	// #6233: a full-text overlay ends with the object too. Its baseline
	// goes back first, so a Clone of the Shapeshifter is then undone by
	// PrintedSelf below like any other Clone.
	if c.FullTextBase != nil {
		c.setPrintedValues(*c.FullTextBase)
		c.clearCarriedAbilitySlices()
		c.FullTextBase = nil
	}
	// #1593: a duration copy ends with the object it applied to, and
	// its baseline goes with it. PrintedSelf is always set alongside
	// it, so the restore below puts the card's own values back.
	c.DurationCopyBase = nil
	if c.PrintedSelf == nil {
		return
	}
	v := c.PrintedSelf.Clone()
	c.OracleID = v.OracleID
	c.TokenKey = v.TokenKey
	c.ScryfallID = v.ScryfallID
	c.Name = v.Name
	c.TypeLine = v.TypeLine
	c.ManaCost = v.ManaCost
	c.Colors = v.Colors
	c.ColorIdentity = v.ColorIdentity
	c.ProducedMana = v.ProducedMana
	c.Keywords = v.Keywords
	// CR 400.7 again: the grant applied to the PERMANENT, so the card
	// that goes to the graveyard is not an Illusion and has no
	// sacrifice trigger. PrintedSelf carries the card's own (almost
	// always empty) grant list, so this restores rather than clears.
	c.GrantedAbilities = v.GrantedAbilities
	c.ColorCDADropped = v.ColorCDADropped
	c.PTCDADropped = v.PTCDADropped
	c.LostKeywords = v.LostKeywords
	c.CopyLostAbilities = v.CopyLostAbilities
	c.PrintsTapAbility = v.PrintsTapAbility
	c.ManaAbilityText = v.ManaAbilityText
	c.NoAbilitiesText = v.NoAbilitiesText
	c.KeywordsOnlyText = v.KeywordsOnlyText
	c.Power = v.Power
	c.Toughness = v.Toughness
	c.VariableToughness = v.VariableToughness
	c.PrintedPTKnown = v.PrintedPTKnown
	c.StartingLoyalty = v.StartingLoyalty
	c.StartingLoyaltyKnown = v.StartingLoyaltyKnown
	c.Combined = v.Combined
	c.Layout = v.Layout
	c.Faces = v.Faces
	c.ActiveFace = v.ActiveFace
	c.settleFlipFace()
	c.ManaAbilities = nil
	c.ActivatedAbilities = nil
	c.PrintedSelf = nil
	c.effective = nil
}

// settleFlipFace holds ADR 0151's one invariant after printed values
// were written wholesale: a flip card shows its flipped half exactly
// when the object is Flipped. Status is not copied (CR 707.2), so the
// copied values arrive on the top half and the copier's own status
// picks the half (CR 707.3, 110.5c): a flipped permanent that becomes a
// copy of Nezumi Shortfang is Stabwhisker the Odious, and a flipped
// Tok-Tok whose copy effect ends is Tok-Tok again. A no-op for every
// card that is not a flip card.
func (c *Card) settleFlipFace() {
	if !IsFlipCard(*c) {
		return
	}
	want := 0
	if c.Flipped {
		want = 1
	}
	if c.ActiveFace != want {
		c.SetFace(want)
	}
}

// withFlipStatus is v as an object with the given flipped status would
// show it once settleFlipFace has run: the values a setPrintedValues of
// v would leave on the card. The duration-copy pass compares against
// this, so a flipped copier is not rewritten on every recompute.
func (v PrintedValues) withFlipStatus(flipped bool) PrintedValues {
	if v.Layout != LayoutFlip || len(v.Faces) != 2 {
		return v
	}
	c := Card{}
	c.setPrintedValues(v)
	c.Flipped = flipped
	c.settleFlipFace()
	return printedValuesOf(c)
}

// copyStringSlice deep-copies a string slice, preserving nil.
func copyStringSlice(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	return append([]string(nil), in...)
}

// copyFaceSlice deep-copies a face list including each face's own
// Colors slice. `copyFaces` in snapshot.go does the same job for the
// snapshot mirror; this one is the domain-side twin, kept here so
// copy.go reads without a jump into the persistence file.
func copyFaceSlice(in []Face) []Face {
	if len(in) == 0 {
		return nil
	}
	out := make([]Face, len(in))
	copy(out, in)
	for i := range out {
		out[i].Colors = copyStringSlice(in[i].Colors)
		out[i].Keywords = copyStringSlice(in[i].Keywords)
	}
	return out
}
