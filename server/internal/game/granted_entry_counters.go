package game

// granted_entry_counters.go — #5574 (S82 seam "optional-variable-extra-
// cost"): a granted optional cost whose payoff is counters on the
// permanent the spell becomes. Chorus of the Conclave:
//
//	"As an additional cost to cast creature spells, you may pay any
//	 amount of mana. If you do, that creature enters with that many
//	 additional +1/+1 counters on it."
//
// The cost half is a GrantedOptionalCost (granted_optional_cost.go) whose
// mana is {1} and which may be paid any number of times (Repeat, the
// multikicker shape): "any amount of mana" is announced at CR 601.2b
// ("If the spell has alternative or additional costs that will be paid
// as it's being cast ... the player announces their intentions to pay
// any or all of those costs") as a number of payments, and each payment
// adds {1} to the total cost at CR 601.2f, so paying N times pays {N}.
// CR 107.1c: "any number" may be zero, which is declining the cost.
//
// The counters half is a replacement effect on the entry, CR 614.1c
// ("Effects that read "[This permanent] enters with . . ." ... are
// replacement effects"), so it is seeded onto the entry event with the
// card's own "enters with" clauses (applyCastEntryCountersLocked) and
// every other replacement in the window sees it. It reads the payment
// record of the resolving spell (PaidCost.GrantedOptional, one entry per
// payment), not the permanent that granted the cost: the spell's
// announcement fixed the amount (CR 601.2b), so the counters arrive
// whether or not the grantor is still on the battlefield.
//
// The table is package data (a key and a counter kind), not a route from
// Game. A key is an on-disk identity (PaidCost.GrantedOptional): never
// renamed, never reused.

// GrantedAnyAmountCountersKey is the key of Chorus of the Conclave's
// granted "pay any amount of mana" cost, whose payments become +1/+1
// counters (effects.PayAnyAmountForCountersOnCreatureSpells).
const GrantedAnyAmountCountersKey = "granted-any-amount-counters"

// grantedOptionalEntryCounters maps a granted optional cost key to the
// counter kind each payment of it puts on the entering permanent.
var grantedOptionalEntryCounters = map[string]string{
	GrantedAnyAmountCountersKey: CounterPlusOne,
}

// grantedEntryCountersLocked seeds onto a resolving permanent spell's
// entry event the counters its paid granted optional costs give it: one
// counter of the listed kind per payment. Nothing for a spell that
// paid none, and nothing for an entry that is not a resolving spell (a
// nil item: nothing was cast, CR 107.3b's reasoning).
//
// Caller must hold g.mu.
func (g *Game) grantedEntryCountersLocked(ev *ReplacementEvent, item *StackItem) {
	if ev == nil || item == nil || len(item.Paid.GrantedOptional) == 0 || len(grantedOptionalEntryCounters) == 0 {
		return
	}
	for _, k := range item.Paid.GrantedOptional {
		if kind, ok := grantedOptionalEntryCounters[k]; ok {
			ev.AddCounterAtETB(kind, 1)
		}
	}
}
