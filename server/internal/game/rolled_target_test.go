package game

import (
	"testing"

	"github.com/google/uuid"
)

// S10-09: the rolls bind onto a copy of the relation, never the catalog's,
// and read back from the item's CastValues exactly.
func TestBindStepRollsCopiesTheRelation(t *testing.T) {
	shared := &TargetRelation{Slot: 0, Kind: TargetRolledTypeRandomOpponent}
	steps := []AnnouncedClause{{Slot: 0}, {Slot: 1, Clause: TargetClause{Relation: shared}}}
	opp := uuid.New()
	vals := map[string]int{rolledTypeKey: 2, rolledOpponentKeyPrefix + opp.String(): 1}
	bindStepRolls(steps, vals)
	if shared.RolledType != "" || shared.RolledOpponent != uuid.Nil {
		t.Fatal("the catalog's relation was written")
	}
	r := steps[1].Clause.Relation
	if r == shared || r.RolledType != "Creature" || r.RolledOpponent != opp {
		t.Fatalf("bound relation %+v, want Creature and %v on a copy", r, opp)
	}
	if ty, who := rollsFromValues(nil); ty != "" || who != uuid.Nil {
		t.Fatal("nothing rolled read back as a roll")
	}
}

// S10-09: an X-counted random clause draws X; X = 0 draws nothing.
func TestRandomStepCountIsTheAnnouncedX(t *testing.T) {
	for x, want := range map[int]int{0: 0, 1: 1, 3: 3} {
		s := []AnnouncedClause{{Clause: TargetClause{Min: 1, Max: 1, CountFromX: true, AtRandom: true}}}
		resolveStepCountsFromX(s, x)
		if got := randomStepCount(s[0]); got != want {
			t.Errorf("X=%d draws %d, want %d", x, got, want)
		}
	}
}
