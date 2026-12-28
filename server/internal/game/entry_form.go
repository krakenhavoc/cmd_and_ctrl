package game

import "github.com/google/uuid"

// entry_form.go — "As this creature enters, it becomes your choice of a 3/3
// creature, a 2/2 creature with flying, or a 1/6 creature with defender"
// (Primal Plasma; #9427).
//
//	CR 208.2b "... The characteristics chosen or determined with these
//	          effects affect the creature's copiable values."
//	CR 613.2a "... 'As . . . enters' and 'as . . . is turned face up'
//	          abilities generate copiable effects if they set power and
//	          toughness, even if they also define other characteristics."
//
// So the form is layer 1, not a layer 7b static or record: it is written onto
// the permanent's copiable values (Card's flat printed fields), exactly as an
// entry copy is (ADR 0043 Decision 1), with the card's own values stashed in
// PrintedSelf. Everything that copies then takes it with no code of its own: a
// Mirage Mirror that becomes a copy of a 3/3 Primal Clay is a 3/3. A Clone that
// ENTERS as a copy of one has those values too and then makes the choice for
// itself (CR 707.5, 707.6), so its power and toughness are its own form's and
// it has the abilities of both, as the cards' rulings say. An effect that takes
// the abilities away leaves the size, which is no ability.
//
// Nothing new is persisted: PrintedSelf and the printed fields are in every
// snapshot. A permanent saved before this change keeps its chosen word
// (Card.ChosenOption, or a note), or its layer 7b record, and the card's gated
// rows still answer to it.

// EntryForm is what one "as this enters" (or "as this is turned face up")
// clause that sets power and toughness makes the permanent. Data only.
type EntryForm struct {
	// Word is the answer that chooses this form, as the prompt prints it;
	// empty for a form nobody chooses (a coin flip, a roll).
	Word string
	// SetsPT says the form sets Power and Toughness. It is false only for
	// one of several answers of a clause whose other answer sets them
	// (Catch of the Day's keyword and attack trigger).
	SetsPT           bool
	Power, Toughness int
	// Keywords are the keywords it is "a creature with".
	Keywords []string
	// Subtypes are the subtypes it has in addition to its others (CR
	// 205.1b).
	Subtypes []string
	// Grants are the ability bundles (effects.Spec.Grants) it has.
	Grants []string
}

// apply writes the form onto a set of copiable values.
func (f EntryForm) apply(v *PrintedValues) {
	if f.SetsPT {
		v.SetPowerToughness(f.Power, f.Toughness)
	}
	for _, kw := range f.Keywords {
		v.AddKeyword(kw)
	}
	for _, s := range f.Subtypes {
		v.AddSubtype(s)
	}
	for _, key := range f.Grants {
		v.GrantAbility(key)
	}
}

// entryFormChosenLocked is the form the permanent `source`'s card gives for the
// answer `word` (CardDef.EntryForms), read off the card it is now, so a Clone
// that entered as Primal Clay answers with Primal Clay's.
//
// Caller must hold g.mu.
func (g *Game) entryFormChosenLocked(source uuid.UUID, word string) (EntryForm, bool) {
	c, ok := g.battlefieldCardLocked(source)
	if !ok || word == "" {
		return EntryForm{}, false
	}
	d := catalogDef(CatalogKey(*c))
	if d == nil {
		return EntryForm{}, false
	}
	for _, f := range d.EntryForms {
		if f.Word == word {
			return f, true
		}
	}
	return EntryForm{}, false
}

// BecomeEntryFormForEffect makes the permanent `cardID` the form its own "as
// this enters" or "as this is turned face up" clause determined, for as long as
// it is this object. A permanent that has left the battlefield is left alone.
//
// Caller must hold g.mu (write).
func (g *Game) BecomeEntryFormForEffect(cardID uuid.UUID, f EntryForm) {
	c, ok := g.battlefieldCardLocked(cardID)
	if !ok {
		return
	}
	// A copy with an end (Cursed Mirror as Primal Clay, Vesuvan Shapeshifter
	// turned up as Aquamorph Entity) is a record over the baseline: the form
	// belongs to the copy, so it is a later record with the same end.
	if rec, values, ok := g.durationCopyRecordLocked(c); ok {
		values = values.Clone()
		f.apply(&values)
		d := rec.Duration
		if d.Pinned == uuid.Nil {
			d = g.PinnedTo(d, cardID)
		}
		label, ts := rec.Label, timeNowUnixNano()
		if ts < rec.Timestamp {
			ts = rec.Timestamp
		}
		g.appendScopedEffectLocked(cardID, g.PinnedObjectsLocked(cardID), ScopeNone, uuid.Nil,
			[]Mod{BecomeCopyMod(values)}, d, label, ts)
		g.materialiseDurationCopiesLocked()
		return
	}
	// #6233: a full-text overlay sits over the copiable values.
	prev := c.liftFullTextLocked()
	values := printedValuesOf(*c).Clone()
	if c.PrintedSelf == nil {
		own := values.Clone()
		c.PrintedSelf = &own
	}
	f.apply(&values)
	c.setPrintedValues(values)
	g.materialiseFullTextLocked(c, prev)
	g.layerVersion.Add(1)
}

// durationCopyRecordLocked is the duration copy that says what `c` is now (the
// latest, CR 613.7) and the values it carries.
//
// Caller must hold g.mu.
func (g *Game) durationCopyRecordLocked(c *Card) (ScopedEffect, PrintedValues, bool) {
	var best *ScopedEffect
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if !scopedEffectHasMod(e, ModBecomeCopy) || !affectedPredicate(e.Affected)(c, g, nil) {
			continue
		}
		if best == nil || e.Timestamp >= best.Timestamp {
			best = e
		}
	}
	if best == nil {
		return ScopedEffect{}, PrintedValues{}, false
	}
	values, ok := durationCopyFor(c, g, []*ScopedEffect{best})
	return *best, values, ok
}
