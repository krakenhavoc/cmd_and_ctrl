package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// cast_random_choices_test.go — S82 GAP12 (#6479): the engine's own draws for
// a cast whose choices are made at random (The Snapstone Wielder).

// The mode draw keeps to the spell's bounds: "choose two" of four is two
// different options in printed order, and a repeatable "choose three" may
// repeat one (CR 700.2d).
func TestRandomModesKeepToTheBounds(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	four := []ModeOption{{}, {}, {}, {}}
	seen := map[int]bool{}
	g.WithWriteLock(func() {
		for i := range 30 {
			d := RandomDraw{Player: me, Source: uuid.NewSHA1(uuid.Nil, []byte{byte(i)})}
			modes, ok := g.randomModesLocked(me, "", &ModeSpec{Options: four, Min: 2, Max: 2}, d)
			if !ok || len(modes) != 2 || modes[0] >= modes[1] {
				t.Fatalf("choose two: %v (ok %v), want two different modes in order", modes, ok)
			}
			for _, m := range modes {
				seen[m] = true
			}
			rep, ok := g.randomModesLocked(me, "", &ModeSpec{Options: []ModeOption{{}, {}, {}}, Min: 3, Max: 3, Repeatable: true}, d)
			if !ok || len(rep) != 3 || !slices.IsSorted(rep) {
				t.Fatalf("repeatable choose three: %v (ok %v)", rep, ok)
			}
			// "Choose one or more" draws between one and all of them.
			some, ok := g.randomModesLocked(me, "", &ModeSpec{Options: four, Min: 1, Max: 0}, d)
			if !ok || len(some) < 1 || len(some) > 4 {
				t.Fatalf("choose one or more: %v (ok %v)", some, ok)
			}
		}
	})
	if len(seen) != 4 {
		t.Errorf("30 draws of two of four modes chose only %d of them", len(seen))
	}
}

// A division gives each target at least one and deals out the whole amount
// (CR 601.2d).
func TestRandomDivisionDealsTheWholeAmount(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0].ID
	step := AnnouncedClause{Option: -1, Clause: TargetClause{Min: 1, Max: 3, Divide: &DivideSpec{Total: 5}}}
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	targets := []TargetRef{{Kind: TargetPlayer, ID: a}, {Kind: TargetCard, ID: b}, {Kind: TargetCard, ID: c}}
	g.WithWriteLock(func() {
		for i := range 20 {
			dist := g.randomDivisionLocked([]AnnouncedClause{step}, targets, RandomDraw{Player: me, Source: uuid.NewSHA1(uuid.Nil, []byte{byte(i)})})
			sum := 0
			for _, id := range []uuid.UUID{a, b, c} {
				if dist[id] < 1 {
					t.Fatalf("a target got %d of the division", dist[id])
				}
				sum += dist[id]
			}
			if sum != 5 {
				t.Fatalf("the division adds up to %d, want 5", sum)
			}
		}
	})
}
