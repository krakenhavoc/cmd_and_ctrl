package heuristic

// destroy_rows_kept.go is Config.DestroyRowsSeeKeptPicks (#8669): a
// trigger's or an activated row's destroy pick is worth no more than what
// its controller pays to keep the creature, as a cast's is.
//
// #8222 (DestroySeesKeptPicks), #8665 (undying and persist) and #8667
// (shield counters and regeneration shields) price a cast's destroy pick
// at keptPickPrice (destroy_kept_picks.go), but a destroy that comes from
// a trigger or a row read only indestructible (destroy_targets.go). So
// Ravenous Chupacabra's "Destroy target creature an opponent controls",
// Shriekmaw's, Acidic Slime's and a "{T}: Destroy target creature" row
// were priced at the whole body of a Yahenni with fodder, a Geralf's
// Messenger with no counter, or a creature with a shield counter. With
// the switch, each opposing creature such a label picks loses the part
// of its price keptPickPrice says its controller keeps. Off (the
// baseline and `heuristic-without:DestroyRowsSeeKeptPicks`) it is priced
// as removed.

// destroyRowKeptWaste is how much of a destroy-only trigger's or row's
// target price its picks lose to what their controllers keep, for the
// caller to subtract. An indestructible pick is dropIndestructible's.
func (p *Policy) destroyRowKeptWaste(st *state, targets []targetRef) float64 {
	if !p.cfg.DestroyRowsSeeKeptPicks {
		return 0
	}
	var waste float64
	seen := make(map[string]bool, len(targets))
	for _, t := range targets {
		if t.Kind != "card" || seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		c := st.bf[t.ID]
		if c == nil || p.ownOrMateCard(st, c) || !isCreature(c) || hasKeyword(c, "indestructible") {
			continue
		}
		v := st.cardTargetValue(p.cfg, t.ID)
		if v <= 0 {
			continue
		}
		waste += v - p.keptPickPrice(st, c, v)
	}
	return waste
}
