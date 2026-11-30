package game

import "testing"

// granted_entry_counters_test.go — #5574: the counters a granted optional
// cost's payments put on the permanent its spell becomes (CR 614.1c:
// "Effects that read "[This permanent] enters with . . ." ... are
// replacement effects").

const testGrantedEntryCountersKey = GrantedAnyAmountCountersKey

// CR 601.2b: the caster announces how many times the cost is paid; each
// payment is one entry of PaidCost.GrantedOptional and one counter.
func TestGrantedEntryCountersArePerPayment(t *testing.T) {
	g := &Game{}
	ev := &ReplacementEvent{}
	item := &StackItem{Paid: PaidCost{GrantedOptional: []string{
		testGrantedEntryCountersKey, "granted-other-key", testGrantedEntryCountersKey, testGrantedEntryCountersKey,
	}}}
	g.grantedEntryCountersLocked(ev, item)
	if got := ev.EntersWithCounters[CounterPlusOne]; got != 3 {
		t.Fatalf("enters with %d +1/+1 counters, want 3 (one per payment, the unregistered key adds none)", got)
	}
}

// Nothing for a spell that paid nothing, and nothing for an entry that is
// not a resolving spell (nil item: nothing was cast).
func TestGrantedEntryCountersNeedAPayment(t *testing.T) {
	g := &Game{}
	ev := &ReplacementEvent{}
	g.grantedEntryCountersLocked(ev, &StackItem{})
	g.grantedEntryCountersLocked(ev, nil)
	if len(ev.EntersWithCounters) != 0 {
		t.Fatalf("enters with %v, want nothing", ev.EntersWithCounters)
	}
}
