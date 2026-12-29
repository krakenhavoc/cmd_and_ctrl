package game

import (
	"testing"

	"github.com/google/uuid"
)

// suspect_goad_footprint_8686_test.go — #8686: Nelly Borca's "suspect
// target creature. Then goad all suspected creatures" writes its target and
// every suspected permanent, and ties with another item that adds to the
// suspected set, whatever that one targets.

func TestSuspectGoadWritesItsTargetAndEverySuspectedCreature8686(t *testing.T) {
	f := newCondFixture(t)
	target := pushBattlefieldForTest(f.g, f.opp.ID, "Target Bear", "Creature — Bear", "")
	suspected := pushBattlefieldForTest(f.g, f.opp.ID, "Suspected Bear", "Creature — Bear", "")
	plain := pushBattlefieldForTest(f.g, f.me.ID, "Plain Bear", "Creature — Bear", "")
	for i := range f.g.Battlefield.Cards {
		if f.g.Battlefield.Cards[i].InstanceID == suspected {
			f.g.Battlefield.Cards[i].Suspected = true
		}
	}
	a := f.targetedAccess(t, []uuid.UUID{target}, FootprintStep{Kind: FootprintSuspectTargetsGoadSuspected})
	if !a.writes[target] || !a.writes[suspected] || a.writes[plain] {
		t.Errorf("writes %v; want the target and the suspected Bear, not the plain one", a.writes)
	}
	if len(a.emits) != 0 {
		t.Errorf("emits %v, want nothing", a.emits)
	}
}

func TestSuspectGoadRefusesAnItemWithNoTarget8686(t *testing.T) {
	f := newCondFixture(t)
	if _, ok := f.access(t, FootprintStep{Kind: FootprintSuspectTargetsGoadSuspected}); ok {
		t.Error("described an item with no target")
	}
}

func TestSuspectGoadTiesOnlyWithWhatCanChangeTheSuspectedSet8686(t *testing.T) {
	step := FootprintStep{Kind: FootprintSuspectTargetsGoadSuspected}
	for _, c := range []struct {
		name  string
		other FootprintStep
		asks  bool
	}{
		{"a second suspect-and-goad of another creature", step, true},
		{"a life gain", FootprintStep{Kind: FootprintGainLife, N: 1}, false},
		{"damage to each opponent", FootprintStep{Kind: FootprintDamageEachOpponent, N: 2}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newCondFixture(t)
			mine := pushBattlefieldForTest(f.g, f.opp.ID, "Bear A", "Creature — Bear", "")
			theirs := pushBattlefieldForTest(f.g, f.opp.ID, "Bear B", "Creature — Bear", "")
			a := f.targetedAccess(t, []uuid.UUID{mine}, step)
			var b triggerAccess
			if c.other.Kind == FootprintSuspectTargetsGoadSuspected {
				b = f.targetedAccess(t, []uuid.UUID{theirs}, c.other)
			} else {
				b = f.mustAccess(t, c.other)
			}
			if got := f.conflict(a, b); (got != "") != c.asks {
				t.Errorf("reason %q, want asks=%v", got, c.asks)
			}
		})
	}
}
