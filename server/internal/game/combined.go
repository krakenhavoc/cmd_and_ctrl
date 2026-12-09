package game

import (
	"strings"

	"github.com/google/uuid"
)

// combined.go — seam S8-18 (#6479): objects made of unrelated cards,
// "combined into one creature", on ADR 0223's merged permanents.
//
// No edition of the Comprehensive Rules C2 pins has a rule for it
// (MagicCompRules 20260925.txt has meld, CR 701.42 and 712, and merging,
// CR 730, but no "combined" object of unrelated cards). What this file
// does is what the cards' own reminder text says:
//
//	Monster Mash-Up: "Put two target creature cards from graveyards onto
//	the battlefield combined into one creature under your control. (The
//	creature has the combined power and toughness of its cards. It has
//	their names, types, text boxes, etc. They separate again if the
//	creature leaves the battlefield.)"
//	Grusilda, Monster Masher: "(Its power is equal to their total power,
//	its toughness is equal to their total toughness, and it has their
//	names, mana costs, types, text boxes, etc.)"
//
// # The shape
//
// The combined object is ADR 0223's merged permanent with one difference
// in how its characteristics are derived: every component counts, not the
// topmost one (combinedValues). Its power and toughness are the totals, its
// mana cost every component's cost (so its colours and mana value are the
// combined ones, as for a split card, CR 709.4b), its type line every
// supertype, card type and subtype of any component, and its text every
// component's: the first component's catalog entry, with each other
// component lending all of its abilities through mutate's own composite
// part (MergedPartKey). Its name is each component's name
// (Card.Combined, a copiable value; Name joins them with
// CombinedNameSeparator, and NamesOf, HasName, PermanentHasName,
// CardNameMatches and the legend rule read each one).
//
// The first component is the carrier: the object keeps its InstanceID,
// and Card.MergedFrom holds every component, the carrier's own entry first
// recording the combined values (as augment records the host's), so a
// creature that later mutates over or under it still has the combination
// underneath, and the other components lend nothing twice
// (combinedPassengerLocked). Leaving the battlefield is mutate's split
// (splitMergedForMove): the components separate, each card on its own.
//
// Putting the cards onto the battlefield combined (CombineFromGraveyards
// ToBattlefieldForEffect) builds the object in its first card's graveyard
// slot, the others lifted out of theirs, and returns it through the
// ordinary graveyard entry, so it is one creature entering: every
// component's "when this enters" triggers, and the CR 614 entry pipeline
// sees the combined characteristics. An entry that does not happen splits
// it again where it is (combinedEnteredTail).
//
// Everything here is data: a flag on the printed values and the merged
// components ADR 0223 already carries. No route from Game to a func.

// CombinedNameSeparator joins a combined object's names in Card.Name. It
// is the separator a split card's two names use, so a "spell with the
// chosen name" gate (SpellOrLandHasName) already reads each one.
const CombinedNameSeparator = " // "

// combinedNames is a combined object's names, one per component.
func combinedNames(c *Card) []string {
	if c.Name == "" {
		return nil
	}
	return strings.Split(c.Name, CombinedNameSeparator)
}

// combinedNameMatches reports whether one of a combined object's names is
// `want` (case-insensitive, trimmed, as CardNameMatches compares).
func combinedNameMatches(c *Card, want string) bool {
	if !c.Combined || c.FaceDown {
		return false
	}
	for _, n := range combinedNames(c) {
		if strings.EqualFold(strings.TrimSpace(n), want) {
			return true
		}
	}
	return false
}

// IsCombinedPtr reports whether a permanent is a combined creature: one
// made of several cards combined (S8-18), or a host an augment card was
// combined with (S7-09, Unstable's "combine it with target host"). Read
// by "combined creatures you control" (Grusilda, Monster Masher). A
// mutated permanent is merged, not combined.
func IsCombinedPtr(c *Card) bool {
	if c == nil {
		return false
	}
	if c.Combined {
		return true
	}
	for i := range c.MergedFrom {
		part := &c.MergedFrom[i]
		if part.InstanceID != c.InstanceID && IsAugmentDef(CatalogLookup(BaseCatalogKey(catalogKeyOf(part)))) {
			return true
		}
	}
	return false
}

// combinedValues is the copiable values of `parts` combined into one
// object, per the file comment. The first part supplies the catalog
// identity and the art; every other part lends its abilities (a
// MergedPartKey part and its own copy grants) and its printed keywords.
// A single part is returned as it is.
func combinedValues(parts []PrintedValues) PrintedValues {
	if len(parts) == 0 {
		return PrintedValues{}
	}
	v := parts[0].Clone()
	if len(parts) == 1 {
		return v
	}
	names := []string{parts[0].Name}
	var cost strings.Builder
	cost.WriteString(parts[0].ManaCost)
	super, types, subs := ParseTypeLine(parts[0].TypeLine)
	for _, p := range parts[1:] {
		names = append(names, p.Name)
		cost.WriteString(p.ManaCost)
		ps, pt, pu := ParseTypeLine(p.TypeLine)
		super, types, subs = unionStrings(super, ps), unionStrings(types, pt), unionStrings(subs, pu)
		v.Colors = unionStrings(v.Colors, p.Colors)
		v.ColorIdentity = unionStrings(v.ColorIdentity, p.ColorIdentity)
		v.ProducedMana = unionStrings(v.ProducedMana, p.ProducedMana)
		v.Power += p.Power
		v.Toughness += p.Toughness
		v.VariableToughness = v.VariableToughness || p.VariableToughness
		v.PrintsTapAbility = v.PrintsTapAbility || p.PrintsTapAbility
		if p.ManaAbilityText == PrintedYes {
			v.ManaAbilityText = PrintedYes
		}
		if p.NoAbilitiesText == PrintedNo {
			v.NoAbilitiesText = PrintedNo
		}
		for _, kw := range p.Keywords {
			if !containsFold(v.Keywords, kw) {
				v.Keywords = append(v.Keywords, kw)
			}
		}
		lender := Card{}
		lender.setPrintedValues(p)
		if part := MergedPartKey(underlyingTextKeyOf(&lender)); part != "" {
			v.GrantedAbilities = append(v.GrantedAbilities, part)
		}
		v.GrantedAbilities = append(v.GrantedAbilities, p.GrantedAbilities...)
	}
	v.Name = strings.Join(names, CombinedNameSeparator)
	v.ManaCost = cost.String()
	v.TypeLine = composeTypeLine(super, types, subs)
	v.PrintedPTKnown = true
	// One object of several unrelated cards has no faces of its own to
	// turn to: it is the combination, whatever the first card was.
	v.Layout, v.Faces, v.ActiveFace = "", nil, 0
	v.Combined = true
	return v
}

// combinedPassenger reports whether a merged permanent's component
// `part` was combined into it (S8-18) rather than merged by mutate: its
// abilities are already a part on the permanent's own entry, so
// applyMergedValues lends them no second time.
func combinedPassenger(c *Card, part *Card) bool {
	if part.InstanceID == c.InstanceID {
		return false
	}
	var self *Card
	for i := range c.MergedFrom {
		if c.MergedFrom[i].InstanceID == c.InstanceID {
			self = &c.MergedFrom[i]
		}
	}
	if self == nil || !self.Combined {
		return false
	}
	key := MergedPartKey(catalogKeyOf(part))
	return key != "" && containsString(self.GrantedAbilities, key)
}

// CombineFromGraveyardsToBattlefieldForEffect puts the cards `ids`, each
// in a graveyard, onto the battlefield combined into one creature under
// `controller`'s control (Monster Mash-Up, Grusilda, Monster Masher). The
// first card is the carrier, under whose owner the object is owned.
// Nothing happens unless every card is still in a graveyard and there are
// at least two different cards.
//
// Caller must hold g.mu, inside a resolution.
func (g *Game) CombineFromGraveyardsToBattlefieldForEffect(controller uuid.UUID, ids []uuid.UUID) error {
	if len(ids) < 2 {
		return nil
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range ids {
		z := g.findCardZoneLocked(id)
		if id == uuid.Nil || seen[id] || z == nil || z.Kind != ZoneGraveyard {
			return nil
		}
		seen[id] = true
	}
	carrierID := ids[0]
	var parts []Card
	for _, id := range ids[1:] {
		z := g.findCardZoneLocked(id)
		scratch := &Zone{Kind: ZoneExile}
		if _, err := MoveCard(z, scratch, id); err != nil {
			return err
		}
		comp := scratch.Cards[0]
		comp.Controller = comp.Owner
		comp.ManaAbilities, comp.ActivatedAbilities = nil, nil
		comp.CommanderReturnDue = false
		parts = append(parts, comp)
	}
	z := g.findCardZoneLocked(carrierID)
	var carrier *Card
	for i := range z.Cards {
		if z.Cards[i].InstanceID == carrierID {
			carrier = &z.Cards[i]
		}
	}
	vals := []PrintedValues{CopiableValuesOf(*carrier)}
	for i := range parts {
		vals = append(vals, CopiableValuesOf(parts[i]))
	}
	v := combinedValues(vals)
	self := Card{
		InstanceID:  carrier.InstanceID,
		ObjectEpoch: carrier.ObjectEpoch,
		Owner:       carrier.Owner,
		Controller:  carrier.Owner,
		IsCommander: carrier.IsCommander,
		NeedsEffect: carrier.NeedsEffect,
	}
	self.setPrintedValues(v)
	needs, commander := carrier.NeedsEffect, carrier.IsCommander
	for i := range parts {
		needs = needs || parts[i].NeedsEffect
		commander = commander || parts[i].IsCommander
	}
	if carrier.PrintedSelf == nil {
		own := printedValuesOf(*carrier)
		carrier.PrintedSelf = &own
	}
	carrier.MergedFrom = append([]Card{self}, parts...)
	carrier.setPrintedValues(v)
	carrier.NeedsEffect = needs
	carrier.IsCommander = commander
	g.layerVersion.Add(1)
	return g.ReturnFromGraveyardToBattlefieldKeyedForEffect(carrierID, controller, false,
		KeyedTail{Ref: combinedEnteredTail, Carry: []uuid.UUID{carrierID}})
}

// combinedEnteredTail is the combined object's entry tail: an entry that
// did not happen (cancelled, redirected, the prompt taken away) separates
// the cards again wherever the carrier is, each a card of its own in its
// owner's graveyard when it never left, or beside the carrier when a
// replacement sent it elsewhere. Carry is the carrier's ID. An on-disk
// key: never renamed, never reused.
var combinedEnteredTail = RegisterTail("engine/combined-entered", func(g *Game, o TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	id := o.Tail.Carry[0]
	if len(o.IDs) > 0 && findBattlefieldCard(g, o.IDs[0]) != nil {
		return nil
	}
	z := g.findCardZoneLocked(id)
	if z == nil || z.Kind == ZoneBattlefield {
		return nil
	}
	for i := range z.Cards {
		c := &z.Cards[i]
		if c.InstanceID != id {
			continue
		}
		// A move the replacement redirected has already split the
		// object into its cards; only the carrier's own values are owed.
		parts := c.MergedFrom
		c.MergedFrom = nil
		c.restorePrintedSelf()
		var rest []Card
		for _, part := range parts {
			if part.InstanceID == id {
				c.IsCommander = part.IsCommander
				c.NeedsEffect = part.NeedsEffect
				continue
			}
			part.MergedFrom = nil
			rest = append(rest, part)
		}
		for _, part := range rest {
			dst := z
			if z.Kind == ZoneGraveyard {
				if p := g.playerByIDLocked(part.Owner); p != nil && p.Graveyard != nil {
					dst = p.Graveyard
				}
			}
			dst.PushTop(part)
		}
		g.layerVersion.Add(1)
		return nil
	}
	return nil
})

// CombineIntoSpellForEffect combines the card `cardID`, in exile, into the
// creature spell `spellID` on the stack (The Meld Hound's "It melds with
// that spell"): the spell becomes one combined creature spell with both
// cards' characteristics (combinedValues), and resolves into one combined
// permanent; countered or otherwise put anywhere but the battlefield, its
// cards separate (splitMergedForMove). A spell that is already combined
// takes the card in beside the others. Reports whether it combined: false,
// and nothing changes, when the spell is gone, is a copy, or is not a
// creature spell, or the card is no longer in exile.
//
// Caller must hold g.mu, inside a resolution.
func (g *Game) CombineIntoSpellForEffect(spellID, cardID uuid.UUID) bool {
	if g.Stack == nil || g.Exile == nil || !g.Stack.Contains(spellID) {
		return false
	}
	item := g.StackItemForEffect(spellID)
	if item == nil || item.Kind != StackItemSpell || item.IsCopy {
		return false
	}
	return g.combineIntoStackCardLocked(spellID, g.Exile, cardID)
}

// combineIntoStackCardLocked is CombineIntoSpellForEffect's move: the
// card `cardID`, in zone `from`, combined into the creature card
// `spellID` on the stack. Reports whether it combined. It does not ask
// for a stack item, so a spell being cast (S11-15's two-card cast, before
// its item is recorded) can take its other card in.
//
// Caller must hold g.mu.
func (g *Game) combineIntoStackCardLocked(spellID uuid.UUID, from *Zone, cardID uuid.UUID) bool {
	if g.Stack == nil || from == nil || !g.Stack.Contains(spellID) || !from.Contains(cardID) || spellID == cardID {
		return false
	}
	spell, ok := g.stackCardLocked(spellID)
	if !ok || !spell.IsCreature() {
		return false
	}
	scratch := &Zone{Kind: from.Kind}
	if _, err := MoveCard(from, scratch, cardID); err != nil {
		return false
	}
	comp := scratch.Cards[0]
	comp.Controller = comp.Owner
	comp.ManaAbilities, comp.ActivatedAbilities = nil, nil
	comp.CommanderReturnDue = false
	spell, ok = g.stackCardLocked(spellID)
	if !ok {
		return false
	}
	v := combinedValues([]PrintedValues{CopiableValuesOf(*spell), CopiableValuesOf(comp)})
	if spell.PrintedSelf == nil {
		own := printedValuesOf(*spell)
		spell.PrintedSelf = &own
	}
	self := Card{
		InstanceID:  spell.InstanceID,
		ObjectEpoch: spell.ObjectEpoch,
		Owner:       spell.Owner,
		Controller:  spell.Owner,
		IsCommander: spell.IsCommander,
		NeedsEffect: spell.NeedsEffect,
	}
	self.setPrintedValues(v)
	if len(spell.MergedFrom) == 0 {
		spell.MergedFrom = []Card{self}
	} else {
		for i := range spell.MergedFrom {
			if spell.MergedFrom[i].InstanceID == spellID {
				spell.MergedFrom[i].setPrintedValues(v)
			}
		}
	}
	spell.MergedFrom = append(spell.MergedFrom, comp)
	spell.setPrintedValues(v)
	spell.NeedsEffect = spell.NeedsEffect || comp.NeedsEffect
	spell.IsCommander = spell.IsCommander || comp.IsCommander
	g.layerVersion.Add(1)
	return true
}

// RenameCombinedSpellForEffect gives the combined creature spell `spellID`
// a new name (The Meld Hound's "You may give the combined creature spell a
// new name"): its only name from now on, carried onto the permanent it
// becomes. Reports whether it renamed: false for a spell that is gone or
// not combined, or an empty name.
//
// Caller must hold g.mu.
func (g *Game) RenameCombinedSpellForEffect(spellID uuid.UUID, name string) bool {
	name = strings.TrimSpace(name)
	spell, ok := g.stackCardLocked(spellID)
	if !ok || !spell.Combined || name == "" {
		return false
	}
	// The new name is one name, never split back into several.
	name = strings.ReplaceAll(name, CombinedNameSeparator, " ")
	spell.Name = name
	for i := range spell.MergedFrom {
		if spell.MergedFrom[i].InstanceID == spellID {
			spell.MergedFrom[i].Name = name
		}
	}
	g.layerVersion.Add(1)
	return true
}
