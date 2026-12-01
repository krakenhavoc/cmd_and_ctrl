package game

import "github.com/google/uuid"

// counter_cap.go — "can't have more than N <kind> counters on it" (S82,
// Rasputin Dreamweaver):
//
//	CR 122.4: "If a permanent with an ability that says it can't have
//	more than N counters of a certain kind on it has more than N counters
//	of that kind on it, all but N of those counters are removed from it as
//	a state-based action."
//	CR 704.5r: the same rule in the state-based action list.
//
// The ability is data on the permanent's effective characteristic
// (Characteristic.CounterCapKind / CounterCap), written by an ordinary
// layer-6 static of the permanent itself. Placement is not refused: a
// counter put on past the cap really is put on, so "whenever a counter is
// put on" still triggers, and the excess comes off at the next state check.

// capCountersLocked is CR 704.5r: every permanent whose own ability caps a
// counter kind and has more than that many loses all but N of them. Reports
// whether it removed any. The removal goes through applyCounterLocked, the
// path every rules-driven removal takes, so the counter events and the
// "last counter removed" bookkeeping are the usual ones.
//
// Caller must hold g.mu.
func (g *Game) capCountersLocked() (fired bool) {
	type excess struct {
		id   uuid.UUID
		kind string
		n    int
	}
	var over []excess
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Counters == nil {
			continue
		}
		e := c.Effective()
		if e.CounterCapKind == "" || e.CounterCap < 0 {
			continue
		}
		if have := c.Counters[e.CounterCapKind]; have > e.CounterCap {
			over = append(over, excess{c.InstanceID, e.CounterCapKind, have - e.CounterCap})
		}
	}
	for _, o := range over {
		if err := g.applyCounterLocked(o.id, o.kind, -o.n); err == nil {
			fired = true
		}
	}
	return fired
}
