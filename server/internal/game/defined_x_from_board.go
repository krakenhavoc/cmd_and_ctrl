package game

import "github.com/google/uuid"

// defined_x_from_board.go — #5458 (S82 seam defined-x-from-board): an
// activated ability's {X} that its text defines from the board (CR 107.3c),
// priced by the one pricer (AbilityManaCostAtXForEffect) so the activation,
// the menu row, the legal-move enumerator and the auto-tap preview charge it
// alike:
//
//   - AbilityCost.ManaPerCounterTimes: N generic mana per counter of a kind
//     on the source (Voodoo Doll's "{X}{X} … X is the number of pin counters
//     on this artifact").
//   - AbilityCost.ManaFromTargetSpellManaValue: N times the mana value of
//     the spell the ability targets (Reflecting Mirror's "X is twice the
//     mana value of that spell"), read after the targets are announced
//     (CR 602.2b through 601.2c and 601.2f).

// targetSpellManaValueLocked is the mana value of the first target in
// `targets` that is a spell on the stack, its announced X counted (CR
// 202.3e), and 0 when there is none (before targets are chosen, or a target
// that is not a spell). Caller must hold g.mu.
func (g *Game) targetSpellManaValueLocked(targets []TargetRef) int {
	for _, t := range targets {
		if t.Kind != TargetCard || !g.isSpellOnStackLocked(t.ID) {
			continue
		}
		c, ok := g.LookupCardForEffect(t.ID)
		if !ok {
			continue
		}
		if mv, ok := g.ManaValueForEffect(c); ok {
			return mv
		}
	}
	return 0
}

// isSpellOnStackLocked reports whether `id` is a spell on the stack (not an
// ability). Caller must hold g.mu.
func (g *Game) isSpellOnStackLocked(id uuid.UUID) bool {
	if g == nil || g.Stack == nil || !g.Stack.Contains(id) {
		return false
	}
	item := g.StackMeta[id]
	return item != nil && item.Kind == StackItemSpell
}
