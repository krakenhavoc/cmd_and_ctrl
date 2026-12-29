package game

import (
	"fmt"
	"math/rand"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// #9446: CR 106.7's "could produce" walk over the "derives from" graph
// visited every ordering of a board's derived sources (Reflecting Pool,
// Exotic Orchard, Fellwar Stone, Cactus Preserve…), so ten of them
// stopped a table. These tests pin the reachability walk that replaced
// it: it gives the old ancestor-path walk's answer on random mixed
// boards, and it answers ten Pools in well under 50 ms.

func testOwnLandMatch(_ *Game, cand Card, controller uuid.UUID) bool {
	return cand.Controller == controller && strings.Contains(cand.TypeLine, "Land")
}

func testOpponentLandMatch(_ *Game, cand Card, controller uuid.UUID) bool {
	return cand.Controller != controller && strings.Contains(cand.TypeLine, "Land")
}

// testPoolAbility is Reflecting Pool's shape: any type a land you
// control could produce.
func testPoolAbility() []ManaAbilityShape {
	return []ManaAbilityShape{{TapCost: true, DerivedMatch: testOwnLandMatch, DerivesFromOtherSources: true, Label: "pool"}}
}

// testOrchardAbility is Exotic Orchard's shape: any COLOR a land an
// opponent controls could produce.
func testOrchardAbility() []ManaAbilityShape {
	return []ManaAbilityShape{{TapCost: true, DerivedMatch: testOpponentLandMatch, DerivedColorsOnly: true, DerivesFromOtherSources: true, Label: "orchard"}}
}

// ancestorPathProducible is the walk #9446 replaced, kept here as the
// reference answer: recurse into every matching permanent not on the
// current path.
func ancestorPathProducible(g *Game, c Card, path map[uuid.UUID]bool) []string {
	if path[c.InstanceID] {
		return nil
	}
	path[c.InstanceID] = true
	defer delete(path, c.InstanceID)
	own, derived := g.producibleOwnManaLocked(c, path)
	seen := map[string]bool{}
	for _, m := range own {
		seen[m] = true
	}
	for _, ab := range derived {
		if ab.DerivedMatch == nil {
			continue
		}
		for _, cand := range g.Battlefield.Cards {
			if cand.InstanceID == c.InstanceID || !ab.DerivedMatch(g, cand, c.Controller) {
				continue
			}
			for _, m := range ancestorPathProducible(g, cand, path) {
				if ab.DerivedColorsOnly && m == "C" {
					continue
				}
				seen[m] = true
			}
		}
	}
	return orderedManaSymbols(seen)
}

// TestProducibleReachMatchesTheAncestorPathWalk is a randomized
// differential test: two or three players, each with a few Pools,
// Orchards, basics and Wastes, and every permanent asked both ways.
func TestProducibleReachMatchesTheAncestorPathWalk(t *testing.T) {
	seed := time.Now().UnixNano()
	rng := rand.New(rand.NewSource(seed))
	basics := []string{"Plains", "Island", "Swamp", "Mountain", "Forest"}
	for trial := 0; trial < 60; trial++ {
		g := newActiveGame(t)
		players := g.Seats[:min(len(g.Seats), 2+rng.Intn(2))]
		n := 2 + rng.Intn(6)
		for i := 0; i < n; i++ {
			owner := players[rng.Intn(len(players))]
			switch k := rng.Intn(6); {
			case k < 2:
				pushIntrinsicPermanent(g, owner, "Pool", "Land", testPoolAbility(), nil)
			case k < 4:
				pushIntrinsicPermanent(g, owner, "Orchard", "Land", testOrchardAbility(), nil)
			case k == 4:
				b := basics[rng.Intn(len(basics))]
				pushIntrinsicPermanent(g, owner, b, "Basic Land — "+b, nil, nil)
			default:
				pushIntrinsicPermanent(g, owner, "Wastes", "Basic Land", []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}, nil)
			}
		}
		var desc []string
		g.mu.RLock()
		for _, c := range g.Battlefield.Cards {
			desc = append(desc, fmt.Sprintf("%s@%s", c.Name, c.Controller.String()[:4]))
		}
		for _, c := range g.Battlefield.Cards {
			want := ancestorPathProducible(g, c, map[uuid.UUID]bool{})
			got := g.ProducibleManaLocked(c)
			if !reflect.DeepEqual(got, want) {
				g.mu.RUnlock()
				t.Fatalf("seed %d trial %d: %s could produce %v, the ancestor-path walk says %v; board %v", seed, trial, c.Name, got, want, desc)
			}
		}
		g.mu.RUnlock()
	}
}

// TestTenReflectingPoolsAnswerQuickly is the done-when: ten own-land
// derivers and one basic answer CR 106.7 for every source in well under
// 50 ms, each answering {G}. The ancestor-path walk took about 3 s for
// one question at ten Pools.
func TestTenReflectingPoolsAnswerQuickly(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	pushIntrinsicPermanent(g, me, "Forest", "Basic Land — Forest", nil, nil)
	for i := 0; i < 10; i++ {
		pushIntrinsicPermanent(g, me, "Pool", "Land", testPoolAbility(), nil)
	}
	start := time.Now()
	g.mu.RLock()
	for _, c := range g.Battlefield.Cards {
		if got := g.ProducibleManaLocked(c); !reflect.DeepEqual(got, []string{"G"}) {
			t.Errorf("%s could produce %v, want [G]", c.Name, got)
		}
	}
	g.mu.RUnlock()
	if took := time.Since(start); took > 50*time.Millisecond {
		t.Errorf("CR 106.7 for 11 sources took %v, want well under 50ms", took)
	}
}
