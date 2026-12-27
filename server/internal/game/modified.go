package game

import "slices"

// modified.go — "Protection from modified creatures (Modified creatures
// have a power, toughness, or ability different than their printed
// versions.)" (Louvaq, the Aberrant, S82 S9-20, #6479).
//
// The reminder text is the definition, and it is not CR 700.9's "modified"
// (counters, Equipment, Auras): a creature is modified when its power, its
// toughness or its abilities differ from the card's printed ones.
//
//   - The printed version is the card's printed characteristics with the
//     card's OWN text applied to it: its characteristic-defining abilities
//     (CR 604.3, so a */* creature is what its text says) and its own
//     layer-6 statics (a "has flying as long as …" of its own is printed
//     text, not a change). For a token, the characteristics the effect
//     that made it gave it (CR 111.4).
//   - Its power and toughness now, counters included, against those.
//   - Its abilities now: the keyword list against the printed one, an
//     ability another effect granted or lent it (GrantedAbilities,
//     BorrowedAbilities), and a removal that took away abilities its card
//     prints (CR 613.1f).
//   - A copy of a card with other rules text (Card.PrintedSelf, CR 707.2),
//     and a face-down creature whose card is not a vanilla 2/2 (CR 708.2),
//     have abilities or a power different than their printed versions.
//
// The layered half is a derived cache on the card (Card.modified), written
// at the end of each layer pass while some permanent has the quality: the
// printed power and toughness, and whether the abilities differ. The power
// and toughness now are read live (counters change without a layer pass),
// by IsModified, which the protection source snapshot
// (Characteristic.SourceModified) and the departure record
// (PermanentInfo.Modified) read. No func is stored.

// modifiedFacts is Card.modified. All words, so Card keeps no interior
// padding (card_layout_test.go).
type modifiedFacts struct {
	// power and toughness are the printed version's.
	power, toughness int
	// flags: modifiedReady says the last layer pass computed the rest;
	// modifiedOther is a difference that is not power or toughness
	// (abilities, a copy of another card, a face-down card).
	flags int
}

const (
	modifiedReady = 1 << iota
	modifiedOther
)

// IsModified reports whether the permanent is modified (see the file
// comment), as the last layer pass and its counters now leave it. False
// for anything the pass did not judge: a card off the battlefield, a
// noncreature, or any permanent while nothing has protection from modified
// creatures.
func (c *Card) IsModified() bool {
	if c == nil || c.modified.flags&modifiedReady == 0 {
		return false
	}
	return c.modified.flags&modifiedOther != 0 || c.PowerForComparison() != c.modified.power || c.CurrentToughness() != c.modified.toughness
}

// foldModifiedLocked writes Card.modified for every permanent. It asks the
// question only while a permanent has protection from modified creatures,
// so a table without Louvaq pays one scan of ability lists.
//
// Caller holds g.mu in write mode (the layer pass).
func (g *Game) foldModifiedLocked() {
	if g.Battlefield == nil {
		return
	}
	reader := false
	for i := range g.Battlefield.Cards {
		if e := g.Battlefield.Cards[i].effective; e != nil && slices.Contains(e.Abilities, ProtectionFromModifiedCreatures) {
			reader = true
			break
		}
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		c.modified = modifiedFacts{}
		if reader {
			c.modified = g.modifiedFactsLocked(c)
		}
	}
}

// modifiedFactsLocked judges the creature `c` against its printed version
// (see the file comment). Zero for anything that is not a creature on the
// battlefield.
//
// Caller holds g.mu with fresh layers.
func (g *Game) modifiedFactsLocked(c *Card) modifiedFacts {
	if c == nil || c.effective == nil || !c.IsCreature() {
		return modifiedFacts{}
	}
	ch := c.effective
	base := g.printedVersionLocked(c)
	f := modifiedFacts{flags: modifiedReady, power: base.Power, toughness: base.Toughness}
	other := false
	switch {
	case c.PrintedSelf != nil && c.PrintedSelf.OracleID != c.OracleID:
		other = true
	case c.faceDownPermanent() && (c.Power != 2 || c.Toughness != 2 || c.NoAbilitiesText != PrintedYes):
		other = true
	case len(ch.GrantedAbilities) > 0 || len(ch.BorrowedAbilities) > 0:
		other = true
	case (ch.AbilitiesRemoved || len(ch.RemovedOwnAbilities) > 0) && c.NoAbilitiesText != PrintedYes:
		other = true
	default:
		now := slices.Clone(ch.Abilities)
		printed := slices.Clone(base.Abilities)
		slices.Sort(now)
		slices.Sort(printed)
		other = !slices.Equal(now, printed)
	}
	if other {
		f.flags |= modifiedOther
	}
	return f
}

// printedVersionLocked is `c`'s printed characteristics with its own
// characteristic-defining abilities and its own layer-6 statics applied to
// it, the way cdaAnywhereLocked runs a card's own layer-7a abilities where
// no layer pass runs.
//
// Caller holds g.mu.
func (g *Game) printedVersionLocked(c *Card) Characteristic {
	base := printedFresh(c)
	if CatalogStaticAbilities == nil || c.faceDownPermanent() {
		return base
	}
	for _, s := range c.withoutPTCDA(CatalogStaticAbilities(catalogKeyOf(c))) {
		if s.Apply == nil {
			continue
		}
		if s.Layer != Layer6Ability && (s.Layer != Layer7PT || s.SubLayer != SubLayer7A_CDA) {
			continue
		}
		if s.AppliesTo != nil && !s.AppliesTo(c, g, c) {
			continue
		}
		s.Apply(&base, c, g, c)
	}
	return base
}
