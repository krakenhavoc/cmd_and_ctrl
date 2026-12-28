package game

import "strings"

// autotap_costed_keep_funding.go — tap80, #9051. A chain member's
// generic {1} (a Signet's, an Odyssey filter land's) is booked onto the
// first free slot of a source made before it (costedSolver.generic). A
// two-mana source has two slots, so the booking picked which of its two
// colours funds the member and which floats, without asking which colour
// a held card needs: Gruul Turf funded Dimir Signet with its {R} and
// floated {G} beside a held {R}; Izzet Boilerworks funded Mossfire Valley
// with its {U} beside a held {U}.
//
// keepFunding runs once a chain is solved. A slot is open when it is
// free, or booked for the spell's own generic: the pool pays that
// generic at cast time from whatever is open, keeping the held cards'
// colours last (spendGenericKeeping), so the solver's pick there is
// bookkeeping. For each generic mana booked to a chain member in a
// colour the held cards need more of than is open (spendWish.keep,
// heldKeepColors), keepFunding moves the booking to an open single-colour
// slot of a source already in the plan and made before that member (the
// cycle rule), when that slot's colour is open more than the held cards
// need. The freed slot becomes open, and takes over the spell-generic
// booking if the slot it swapped with had one.
//
// ORDERING ONLY: the same sources are tapped, every member's generic is
// still paid by mana made before it, and a generic mana is paid by any
// colour, so the plan pays exactly what it paid. Nothing changes with
// nothing held (keep is zero for every payment but an auto-paid cast).

// keepFunding re-books the chain's generic funding off colours the held
// cards need (see the file comment).
func (s *costedSolver) keepFunding(keep [5]int) {
	if keep == ([5]int{}) {
		return
	}
	float := s.floatingColours()
	for i := range s.srcs {
		for k := range s.srcs[i].Slots {
			if !s.gen[i][k] || s.owner[i][k] >= s.m {
				continue
			}
			kc := strings.Index("WUBRG", s.color[i][k])
			if len(s.color[i][k]) != 1 || kc < 0 || float[kc] >= keep[kc] || !slotMakesOnly(s.srcs[i].Slots[k], kc) {
				continue
			}
			i2, k2, kd := s.spareFreeSlot(s.owner[i][k], float, keep)
			if i2 < 0 {
				continue
			}
			owner := s.owner[i][k]
			spell := s.consumed[i2][k2]
			s.unbook(i, k)
			if spell {
				s.unbook(i2, k2)
				s.book(i, k, s.m, "WUBRG"[kc:kc+1])
				s.gen[i][k] = true
			}
			s.book(i2, k2, owner, "WUBRG"[kd:kd+1])
			s.gen[i2][k2] = true
			float[kc]++
			float[kd]--
		}
	}
}

// slotMakesOnly reports whether a slot makes only colour kc, so the
// mana it floats once unbooked is that colour.
func slotMakesOnly(slot ProducedManaEntry, kc int) bool {
	return len(slot.Options) == 1 && slot.Options[0] == "WUBRG"[kc:kc+1]
}

// floatingColours counts, by colour, the open single-colour slots of the
// sources the plan spends (see keepFunding).
func (s *costedSolver) floatingColours() [5]int {
	var n [5]int
	for i := range s.srcs {
		if !s.used[i] {
			continue
		}
		for k, slot := range s.srcs[i].Slots {
			if !s.open(i, k) || len(slot.Options) != 1 {
				continue
			}
			if c := strings.Index("WUBRG", slot.Options[0]); len(slot.Options[0]) == 1 && c >= 0 {
				n[c]++
			}
		}
	}
	return n
}

// open reports whether slot k of source i is free, or booked for the
// spell's own generic (see keepFunding).
func (s *costedSolver) open(i, k int) bool {
	return !s.consumed[i][k] || (s.gen[i][k] && s.owner[i][k] == s.m)
}

// spareFreeSlot is an open single-colour slot of a spent source made
// before position `owner`, whose colour floats more than the held cards
// need, and that colour's index; or (-1, -1, -1).
func (s *costedSolver) spareFreeSlot(owner int, float, keep [5]int) (int, int, int) {
	for i := range s.srcs {
		if !s.used[i] || s.srcs[i].pos >= owner {
			continue
		}
		for k, slot := range s.srcs[i].Slots {
			if !s.open(i, k) || k >= s.srcs[i].ownSlots() || len(slot.Options) != 1 {
				continue
			}
			if d := strings.Index("WUBRG", slot.Options[0]); len(slot.Options[0]) == 1 && d >= 0 && float[d] > keep[d] {
				return i, k, d
			}
		}
	}
	return -1, -1, -1
}

// keepColors is the colours an auto-paid cast's held cards need
// (spendWish.keep), zero for any other payment or with no wish.
func (w *autoTapWish) keepColors() [5]int {
	if w == nil {
		return [5]int{}
	}
	return w.spend.keepColors()
}
