package game

import "github.com/google/uuid"

// trigger_defender_count.go — the read of a token step counted off its
// controller's creatures with defender (FootprintStep.
// AmountFromDefendersYouControl: Wingmantle Chaplain's "create a 1/1
// white Bird creature token with flying for each creature with defender
// you control", #8990).

// keywordsInclude reports whether keywords holds kw, case folded.
func keywordsInclude(keywords []string, kw string) bool {
	for _, k := range keywords {
		if equalFoldASCII(k, kw) {
			return true
		}
	}
	return false
}

// defenderSetMayChangeLocked reports whether a can change which
// creatures with defender player p controls before or after another
// item counts them (#8990). Each permanent of p's with defender is
// already read, so a write to one of them ties as an object; this is
// the rest:
//
//   - a puts a permanent onto the battlefield under p that might be a
//     creature with defender: a card, whose keywords the footprint
//     doesn't know; a token whose template has defender or whose text
//     the engine leaves to the table; any token while a static on the
//     board could give it defender (keywordStaticInPlayLocked); or an
//     entry it emits without recording;
//   - a takes a permanent off the battlefield or changes who controls
//     one;
//   - a gives a permanent keywords, subtypes or abilities
//     (FootprintKeywordOnSubject, FootprintGrantTargets), which could be
//     defender or a creature type;
//   - a changes anything at all while a static on the board could grant
//     or remove defender, or change what is a creature, by a rule the
//     check can't read.
//
// Caller must hold g.mu.
func (g *Game) defenderSetMayChangeLocked(a *triggerAccess, p uuid.UUID) bool {
	if a.emits[EventLTB] || a.emits[EventControlChanged] {
		return true
	}
	if a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	for _, s := range a.steps {
		if s.Kind == FootprintKeywordOnSubject || s.Kind == FootprintGrantTargets {
			return true
		}
	}
	// A token's entry is a write, so a static that could give it
	// defender is caught here too.
	if a.writesAnything() {
		if g.keywordStaticInPlayLocked("defender") {
			return true
		}
	}
	for _, e := range a.entries {
		if e.controller != p {
			continue
		}
		if !e.token || !e.keywordsKnown || keywordsInclude(e.keywords, "defender") {
			return true
		}
	}
	return false
}

// keywordStaticInPlayLocked reports a permanent or emblem with a static
// ability that could give or take away keyword kw, or change what is a
// creature (#8990): every static but a layer-7 P/T change that removes
// no abilities, an attack permission for its own source, and a keyword
// grant that declares its keywords and kw isn't one of them
// (StaticAbility.GrantsKeywords).
//
// Caller must hold g.mu.
func (g *Game) keywordStaticInPlayLocked(kw string) bool {
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			d := catalogDef(catalogAbilityKeyOf(&z.Cards[i]))
			if d == nil {
				continue
			}
			for _, st := range d.Static {
				if st.OwnAttackPermission || (st.Layer == Layer7PT && !st.RemovesAbilities) {
					continue
				}
				if st.Layer == Layer6Ability && !st.RemovesAbilities && len(st.GrantsKeywords) > 0 && !keywordsInclude(st.GrantsKeywords, kw) {
					continue
				}
				return true
			}
		}
	}
	return false
}
