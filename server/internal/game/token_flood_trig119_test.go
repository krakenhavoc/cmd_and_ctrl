package game

import (
	"math/rand/v2"
	"sort"
	"testing"

	"github.com/google/uuid"
)

// token_flood_trig119_test.go — trig119's audit of many tokens entering
// at once. The trigger-order check, the stack's "can't be countered"
// chip and the order prompt's labels each did work per pair of triggers
// that a batch of hundreds made slow. These tests pin the faster forms
// to the answers of the forms they replace.

// randomIDSet is n random IDs, with the first byte drawn from a few
// values so that many IDs share a prefix.
func randomIDSet(r *rand.Rand, n int) map[uuid.UUID]bool {
	set := map[uuid.UUID]bool{}
	for len(set) < n {
		var id uuid.UUID
		for i := range id {
			id[i] = byte(r.IntN(256))
		}
		id[0] = byte(r.IntN(3))
		set[id] = r.IntN(4) != 0 // a false value is still a key
	}
	return set
}

// sortedIDs orders IDs exactly as their String forms sort, which is the
// order every "name the first" sentence used before trig119.
func TestSortedIDsKeepsTheStringOrder(t *testing.T) {
	r := rand.New(rand.NewPCG(119, 1))
	for range 200 {
		set := randomIDSet(r, 1+r.IntN(40))
		got := sortedIDs(set)
		want := make([]uuid.UUID, 0, len(set))
		for id := range set {
			want = append(want, id)
		}
		sort.Slice(want, func(i, j int) bool { return want[i].String() < want[j].String() })
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("place %d: %s, want %s", i, got[i], want[i])
			}
		}
	}
}

// firstIDWhere is the first match of a loop over sortedIDs, or none.
func TestFirstIDWhereIsTheFirstSortedMatch(t *testing.T) {
	r := rand.New(rand.NewPCG(119, 2))
	for range 500 {
		set := randomIDSet(r, r.IntN(30))
		keep := map[uuid.UUID]bool{}
		for id := range set {
			keep[id] = r.IntN(5) == 0
		}
		var want uuid.UUID
		wantOK := false
		for _, id := range sortedIDs(set) {
			if keep[id] {
				want, wantOK = id, true
				break
			}
		}
		got, ok := firstIDWhere(set, func(id uuid.UUID) bool { return keep[id] })
		if ok != wantOK || got != want {
			t.Fatalf("got %s %v, want %s %v", got, ok, want, wantOK)
		}
	}
}

// The view's one-read form of the ability chip answers as the per-item
// gate does, for every Whose, both controllers, a spell and an item with
// no controller.
func TestAbilityCantBeCounteredReaderMatchesTheGate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		shields []CounterShieldStatic
	}{
		{"no shield", nil},
		{"any player", []CounterShieldStatic{{Whose: CounterShieldAnyPlayer, Abilities: true}}},
		{"you control", []CounterShieldStatic{{Whose: CounterShieldYouControl, Abilities: true}}},
		{"you cast", []CounterShieldStatic{{Whose: CounterShieldYouCast, Abilities: true}}},
		{"spells only", []CounterShieldStatic{{Whose: CounterShieldAnyPlayer}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withCounterShields(t, tc.shields...)
			g := newActiveGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			src := pushShieldSource(g, me)
			ids := []uuid.UUID{
				pushAbilityFor(g, StackItemActivated, me, src),
				pushAbilityFor(g, StackItemTriggered, me, src),
				pushAbilityFor(g, StackItemTriggered, opp, src),
				pushSpellFor(t, g, "Instant", me, me),
			}
			nobody := pushAbilityFor(g, StackItemTriggered, me, src)
			g.StackMeta[nobody].Controller = uuid.Nil
			ids = append(ids, nobody, uuid.New())
			g.mu.Lock()
			defer g.mu.Unlock()
			read := g.AbilityCantBeCounteredReaderForEffect()
			for i, id := range ids {
				if got, want := read(id), g.AbilityCantBeCounteredForEffect(id); got != want {
					t.Errorf("item %d: the reader says %v, the gate %v", i, got, want)
				}
			}
		})
	}
}
