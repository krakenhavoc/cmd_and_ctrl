package game

// autotap_screen.go — #6780: a cheap test that no plan can exist, asked
// before the planner's search.
//
// The coloured pass (solveColored) is a backtracking search bounded by
// AutoTapBudget nodes, and every node walks every candidate. On a board
// with many candidates, a cost no plan can pay is the expensive case: the
// search tries every way to book the requirements it can pay before it
// learns the last one cannot be paid, and stops only when the budget runs
// out. Sixty lands that each make any colour took about 100 ms to refuse
// a cost with a {C} in it, and the legal-move enumerator asks the
// planner about every card in hand in every priority window.
//
// planCannotExist answers "no" sooner when the board cannot pay at all,
// with a relaxation of the planner's problem: every candidate of one
// permanent is merged into one source that makes, in each slot, any
// colour one of its candidates makes there; each slot makes as much mana
// as its largest amount; and pain, energy and the mana a costed ability
// owes are ignored. Any plan the planner could find is a plan of the
// relaxed problem, so when the relaxed problem has none (a requirement no
// merged slot can pay, or less mana than the cost asks for), neither has
// the planner's, and the answer is exact. When the relaxed problem has
// a plan the planner searches as before, so the screen changes how fast a
// refusal comes and never what is paid or what is refused.

import "github.com/google/uuid"

// screenSlot is one merged slot: the colours it can make and the source
// kinds its mana carries ({S}, {L}, {Z}).
type screenSlot struct {
	options []string
	kinds   ManaSourceKinds
}

// planCannotExist reports whether no choice of `sources` can pay `cost`
// with `xValue`, by the relaxation above. False means a plan may exist.
//
// `onePerPermanent` merges the candidates of one permanent, as the
// ordinary planner books at most one of them (#779). The costed planner
// passes false and every candidate counts on its own: looser, and still
// exact when it says no.
func planCannotExist(sources []tapSource, cost ParsedCost, xValue int, onePerPermanent bool) bool {
	cost = cost.unfolded()
	// Merge each permanent's candidates, slot by slot.
	type merged struct {
		slots []screenSlot
		mana  []int
	}
	byCard := make(map[uuid.UUID]*merged, len(sources))
	order := make([]uuid.UUID, 0, len(sources))
	for i := range sources {
		s := &sources[i]
		key := s.CardID
		if !onePerPermanent {
			key = uuid.UUID{}
			key[0], key[1], key[2], key[3] = 0xff, byte(i>>16), byte(i>>8), byte(i)
		}
		m := byCard[key]
		if m == nil {
			m = &merged{}
			byCard[key] = m
			order = append(order, key)
		}
		for k, slot := range s.Slots {
			for len(m.slots) <= k {
				m.slots = append(m.slots, screenSlot{})
				m.mana = append(m.mana, 0)
			}
			for _, o := range slot.Options {
				if !colorOffered(m.slots[k].options, o) {
					m.slots[k].options = append(m.slots[k].options, o)
				}
			}
			m.slots[k].kinds |= s.slotKinds(k)
			m.mana[k] = max(m.mana[k], slotMana(slot))
		}
	}
	var slots []screenSlot
	total := 0
	for _, id := range order {
		m := byCard[id]
		slots = append(slots, m.slots...)
		for _, n := range m.mana {
			total += n
		}
	}
	// Every requirement takes at least one mana, paid or deferred to
	// generic.
	if total < len(cost.Required)+cost.GenericWithX(xValue) {
		return true
	}
	// A requirement that cannot be deferred to generic (a widened slot
	// and a two-mana hybrid can) needs a slot of its own that pays it.
	// One slot is one booking here, as it is in the coloured pass.
	match := make([]int, len(slots))
	for i := range match {
		match[i] = -1
	}
	var augment func(r int, seen []bool) bool
	augment = func(r int, seen []bool) bool {
		req := cost.Required[r]
		for j := range slots {
			if seen[j] || !screenSlotPays(slots[j], req) {
				continue
			}
			seen[j] = true
			if match[j] < 0 || augment(match[j], seen) {
				match[j] = r
				return true
			}
		}
		return false
	}
	for r, req := range cost.Required {
		if req.AnyMana || req.isTwobrid() {
			continue
		}
		if !augment(r, make([]bool, len(slots))) {
			return true
		}
	}
	return false
}

// slotMana is the most mana one activation adds through `slot`: its
// largest amount ("N mana of any one color"), its count of different
// colours, or one.
func slotMana(slot ProducedManaEntry) int {
	n := max(1, slot.Distinct)
	for _, a := range slot.Amounts {
		n = max(n, a)
	}
	return n
}

// screenSlotPays is slotPays for a merged slot.
func screenSlotPays(s screenSlot, req ColorRequirement) bool {
	for _, o := range s.options {
		if req.PaidBy(o, s.kinds) {
			return true
		}
	}
	return false
}
