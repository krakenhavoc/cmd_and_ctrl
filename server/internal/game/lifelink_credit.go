package game

import "github.com/google/uuid"

// lifelink_credit.go — one source's lifelink is one life gain.
//
// CR 702.15e: several SOURCES with lifelink dealing damage at the same
// time cause separate life gain events. One source that deals damage to
// several creatures and players at the same time causes one, for the
// total: a gain is "whenever a source causes a player to gain life"
// (CR 119.9). The engine opens one damage event per (source, recipient),
// so a trampler over one blocker used to gain life twice: Ajani's
// Pridemate triggered twice, and Angel of Vitality's "plus 1" was added
// twice.
//
// A section that deals several simultaneous damage events — a combat
// damage step, a DamageInstanceForEffect scope, an Each walk, a group a
// divided shield held — opens a hold. The credits due while it is open
// are summed by (DamageInstance, source, beneficiary), and each sum is
// one RepEventLife when the section closes, in the order the sources
// first dealt their damage. Everything is still inside the one mutation,
// so state-based actions and triggers see the damage and the gain
// together.
//
// A damage event paused on a CR 616 prompt lands after its section has
// closed, so its own credit is a gain of its own: nothing about the
// others is kept across the prompt.

// lifelinkCredit is the life one source's damage in one instance owes
// one player.
type lifelinkCredit struct {
	inst   DamageInstance
	source uuid.UUID
	to     uuid.UUID
	amount int
}

// holdLifelinkLocked opens a section whose lifelink credits are summed.
// The returned func closes it; defer it. Sections nest: only the
// outermost one's close pays what is owed.
//
// Caller must hold g.mu (write).
func (g *Game) holdLifelinkLocked() func() {
	g.lifelinkHold++
	return func() {
		if g.lifelinkHold > 0 {
			g.lifelinkHold--
		}
		if g.lifelinkHold == 0 {
			g.payLifelinkLocked(0)
		}
	}
}

// oweLifelinkLocked notes a credit for the open section, and reports
// false when none is open: the caller then pays it at once.
//
// Caller must hold g.mu (write).
func (g *Game) oweLifelinkLocked(inst DamageInstance, source, to uuid.UUID, amount int) bool {
	if g.lifelinkHold == 0 || inst == 0 {
		return false
	}
	for i := range g.lifelinkOwed {
		if o := &g.lifelinkOwed[i]; o.inst == inst && o.source == source && o.to == to {
			o.amount += amount
			return true
		}
	}
	g.lifelinkOwed = append(g.lifelinkOwed, lifelinkCredit{inst: inst, source: source, to: to, amount: amount})
	return true
}

// payLifelinkLocked pays the credits owed for `inst`, or every credit
// owed when it is zero. The entries are taken off the list first: a gain
// can emit events of its own.
//
// Caller must hold g.mu (write).
func (g *Game) payLifelinkLocked(inst DamageInstance) {
	var due, kept []lifelinkCredit
	for _, o := range g.lifelinkOwed {
		if inst == 0 || o.inst == inst {
			due = append(due, o)
		} else {
			kept = append(kept, o)
		}
	}
	g.lifelinkOwed = kept
	for _, o := range due {
		// An error means the beneficiary is no longer seated: nothing to
		// gain, and never a reason to fail the damage.
		_ = g.ChangePlayerLifeForEffect(o.source, o.to, o.amount)
	}
}
