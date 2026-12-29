package game

// autotap_trigger_source_only.go — #9793 (bot284): triggered mana under a
// spell's own source restriction.
//
// "Spend only mana produced by basic lands to cast this spell"
// (Imperiosaur, ManaSpendContext.SourceOnly, #2556) is about the mana's
// source, and the source of triggered mana is the permanent whose
// triggered mana ability made it (CR 106.4, CR 605.1b): Wild Growth's or
// Utopia Sprawl's extra {G} is produced by the Aura, not by the Forest it
// enchants, and the token it mints says so (TriggerFrom). The pool already
// refuses that token for such a spell. The planner counted it, so three
// Forests and a Wild Growth offered Imperiosaur and the payment refused
// it, and a bot seat re-picked the cast until it was forced to pass.
//
// So a gather for a cast with a SourceOnly keeps a candidate's trigger
// slots only when the trigger's permanent is itself such a source (a
// Crypt Ghast's {B} is a creature's mana, which Myr Superion's
// "produced by creatures" may spend). The cost's own restriction
// (costSourceOnly) already plans no trigger mana at all.

// dropUnqualifiedTriggerSlotsLocked removes from each of `srcs` the
// trigger slots whose permanent is not a source of a kind in `only`.
// Nothing changes for a zero `only`.
//
// Caller must hold g.mu (a read lock is enough).
func (g *Game) dropUnqualifiedTriggerSlotsLocked(srcs []tapSource, only ManaSourceKinds) {
	if only == 0 {
		return
	}
	for i := range srcs {
		s := &srcs[i]
		if s.TriggerSlots == 0 || len(s.TriggerFrom) != s.TriggerSlots {
			continue
		}
		own := len(s.Slots) - s.TriggerSlots
		var kept []int
		for k, id := range s.TriggerFrom {
			if c := g.findBattlefieldCardLocked(id); c != nil && manaSourceKindsOf(*c).HasAny(only) {
				kept = append(kept, k)
			}
		}
		if len(kept) == s.TriggerSlots {
			continue
		}
		slots := append(make([]ProducedManaEntry, 0, own+len(kept)), s.Slots[:own]...)
		from := s.TriggerFrom[:0:0]
		for _, k := range kept {
			slots = append(slots, s.Slots[own+k])
			from = append(from, s.TriggerFrom[k])
		}
		s.Slots, s.TriggerFrom, s.TriggerSlots = slots, from, len(kept)
		if len(kept) == 0 {
			s.TriggerFrom = nil
		}
	}
}

// sourceOnly is the spell's own source restriction this wish plans for
// (ManaSpendContext.SourceOnly), zero for none or no wish.
func (w *autoTapWish) sourceOnly() ManaSourceKinds {
	if w == nil {
		return 0
	}
	return w.spend.SourceOnly
}
