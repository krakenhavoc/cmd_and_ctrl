package game

import "github.com/google/uuid"

// entry_base_pt.go — "this creature's power becomes … and its toughness
// becomes …" as it enters (Dracoplasm, S82 OLD batch 768).

// grantEntryBasePTLocked writes the base size an entering permanent was given
// (ReplacementEvent.EntersWithBasePT) once its entry has been stamped, onto its
// copiable values: an "as this enters" ability that sets power and toughness is
// a copiable effect of layer 1 (CR 613.2a, 707.2, entry_form.go), so a later set
// effect or a +1/+1 counter lands on top of it, and a permanent that becomes a
// copy of this one is that size. A table saved before #9427 has it as a layer 7b
// record, which goes on applying.
//
// Called from announceEntryLocked once the zone move has stamped the
// permanent, and before EventETB.
//
// Caller must hold g.mu (write).
func (g *Game) grantEntryBasePTLocked(ev *ReplacementEvent, entered uuid.UUID) {
	if ev == nil || !ev.EntersWithBasePT {
		return
	}
	g.BecomeEntryFormForEffect(entered, EntryForm{SetsPT: true, Power: ev.EntersBasePower, Toughness: ev.EntersBaseToughness})
}
