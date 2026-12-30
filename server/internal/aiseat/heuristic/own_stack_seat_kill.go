package heuristic

// own_stack_seat_kill.go is #10290, under Config.PriceStackDoom: damage at
// an opponent whose last life the bot's own stack already takes is no
// kill.
//
// data183, seed 18311008, round 8: heuristic2 was on 3 and the bot's
// Lightning Bolt was on the stack at it. giftsValue read the seat's life
// as it was, so Incinerate at the same seat was priced at the full
// LethalBonus (+27.85, the Bolt's own price) over The Eternal Wanderer at
// +4.32. Incinerate resolved first and killed the seat, and the Bolt was
// countered by game rules (CR 608.2b): one burn spell did nothing, and
// Shock went at the Wanderer after it. #10257 (activation_kill.go) reads
// the same thing for a repeated activation, and stack_doom.go for a
// permanent.
//
// Only the bot's own items count: an opponent's burn may yet be
// redirected or countered by its own controller's choice, and the bot
// does not lean on it.

// ownStackDamageAt is the declared damage the bot's own spells and
// activated abilities on the stack deal seat or a seat sharing its life
// total (CR 810.8a), skipping an item a counter above it takes off the
// stack.
func (st *state) ownStackDamageAt(seat string) int {
	if st.view == nil {
		return 0
	}
	n := 0
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || len(it.Targets) == 0 {
			continue
		}
		if st.doomReadsCounters && st.targetCountered(i) {
			continue
		}
		for _, ref := range it.Targets {
			if ref.Kind != "player" || !st.sameLife(ref.ID, seat) {
				continue
			}
			switch it.Kind {
			case "spell":
				card := st.stack[it.SourceCardID]
				if card == nil {
					continue
				}
				cp := castParams{AlternativeCost: it.AltCost, Modes: it.Modes}
				if e := castEntryFor(card, cp, targetRef{Slot: ref.Slot, Mode: ref.Mode}); e != nil && e.Damage > 0 && !e.DamageIsX {
					n += e.Damage
				}
			case "activated":
				if _, row := st.stackItemRow(it); row != nil {
					if e := rowTargetEntry(row, ref.Slot); e != nil && e.Damage > 0 && !e.DamageIsX {
						n += e.Damage
					}
				}
			}
		}
	}
	return n
}

// ownStackKillsSeat reports whether the bot's own stack already takes
// the last life of seat, on life (Config.PriceStackDoom).
func (p *Policy) ownStackKillsSeat(st *state, seat string, life int) bool {
	return p.cfg.PriceStackDoom && seat != st.me && life > 0 && st.ownStackDamageAt(seat) >= life
}
