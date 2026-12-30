package game

import (
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// #10299 (perf12): the view asks ManaAbilityIdentityProduces for every
// battlefield mana ability, in place of ManaAbilityIdentity and then
// ManaAbilityProducesLocked. These tests hold the shared reading to the
// two separate answers, on random boards of derived (Reflecting Pool,
// Exotic Orchard), computed, commander-identity and fixed rows, and
// hold the derived walk to a bounded allocation.

// testCountLandsAbility is a Gaea's Cradle-shaped computed row: {G} for
// each land its controller controls.
func testCountLandsAbility() []ManaAbilityShape {
	return []ManaAbilityShape{{
		TapCost: true,
		Label:   "count",
		ProducedFunc: func(g *Game, controller, _ uuid.UUID) ManaOutput {
			n := 0
			for _, c := range g.Battlefield.Cards {
				if c.Controller == controller && strings.Contains(c.TypeLine, "Land") {
					n++
				}
			}
			return ManaOutput{Text: strings.Repeat("{G}", n)}
		},
	}}
}

// testTowerAbility is Command Tower's shape.
func testTowerAbility() []ManaAbilityShape {
	return []ManaAbilityShape{{TapCost: true, Produced: "{W|U|B|R|G}", Label: "tower", NarrowToCommanderIdentity: true}}
}

func TestManaAbilityIdentityProducesIsTheSeparateAnswers(t *testing.T) {
	seed := time.Now().UnixNano()
	rng := rand.New(rand.NewSource(seed))
	basics := []string{"Plains", "Island", "Swamp", "Mountain", "Forest"}
	var asked, produced int
	for trial := 0; trial < 60; trial++ {
		g := newActiveGame(t)
		players := g.Seats[:min(len(g.Seats), 2+rng.Intn(2))]
		if rng.Intn(2) == 0 {
			setCommanderCostForTest(t, players[0], "{1}{G}{U}")
		}
		n := 2 + rng.Intn(8)
		for i := 0; i < n; i++ {
			owner := players[rng.Intn(len(players))]
			switch k := rng.Intn(8); {
			case k < 2:
				pushIntrinsicPermanent(g, owner, "Pool", "Land", testPoolAbility(), nil)
			case k < 4:
				pushIntrinsicPermanent(g, owner, "Orchard", "Land", testOrchardAbility(), nil)
			case k == 4:
				pushIntrinsicPermanent(g, owner, "Cradle", "Land", testCountLandsAbility(), nil)
			case k == 5:
				pushIntrinsicPermanent(g, owner, "Tower", "Land", testTowerAbility(), nil)
			case k == 6:
				b := basics[rng.Intn(len(basics))]
				pushIntrinsicPermanent(g, owner, b, "Basic Land — "+b, nil, nil)
			default:
				pushIntrinsicPermanent(g, owner, "Wastes", "Basic Land", []ManaAbilityShape{{TapCost: true, Produced: "{C}", Label: "Add {C}"}}, nil)
			}
		}
		g.mu.RLock()
		var desc []string
		for _, c := range g.Battlefield.Cards {
			desc = append(desc, fmt.Sprintf("%s@%s", c.Name, c.Controller.String()[:4]))
		}
		for _, c := range g.Battlefield.Cards {
			for i, ab := range ManaAbilitiesOf(&c) {
				for _, fixed := range []string{"", ab.Produced, "{G}"} {
					asked++
					noMana, opts, diff, now := ManaAbilityIdentityProduces(g, c.Controller, c.InstanceID, ab, fixed)
					wantNoMana, wantOpts, wantDiff := ManaAbilityIdentity(g, c.Controller, c.InstanceID, ab)
					wantNow := ""
					if fixed == "" && !wantNoMana {
						wantNow = ManaAbilityProducesLocked(g, c.Controller, c.InstanceID, ab)
					}
					if wantNow != "" {
						produced++
					}
					if noMana != wantNoMana || !reflect.DeepEqual(opts, wantOpts) || diff != wantDiff || now != wantNow {
						g.mu.RUnlock()
						t.Fatalf("seed %d trial %d: %s ability %d (fixed %q): shared (%v, %v, %v, %q), separately (%v, %v, %v, %q); board %v",
							seed, trial, c.Name, i, fixed, noMana, opts, diff, now, wantNoMana, wantOpts, wantDiff, wantNow, desc)
					}
				}
			}
		}
		g.mu.RUnlock()
	}
	if asked == 0 || produced == 0 {
		t.Fatalf("seed %d: too little exercised: %d asks, %d with a produces-now answer", seed, asked, produced)
	}
}

// TestDerivedWalkDoesNotCopyTheBoard pins the walk's allocation: forty
// Pools beside one Forest each answer CR 106.7 without a copy of every
// permanent reached. With the queue and the starts holding Card values,
// each question allocated about 810 KB here (a Card is near 3 KB, copied
// into two growing slices); holding pointers, about 37 KB, the walk's
// maps and the answer.
func TestDerivedWalkDoesNotCopyTheBoard(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	pushIntrinsicPermanent(g, me, "Forest", "Basic Land — Forest", nil, nil)
	for i := 0; i < 40; i++ {
		pushIntrinsicPermanent(g, me, "Pool", "Land", testPoolAbility(), nil)
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	pool := g.Battlefield.Cards[len(g.Battlefield.Cards)-1]
	if got := g.ProducibleManaLocked(pool); !reflect.DeepEqual(got, []string{"G"}) {
		t.Fatalf("a Pool could produce %v, want [G]", got)
	}
	cardSize := int(reflect.TypeOf(Card{}).Size())
	var ms0, ms1 runtime.MemStats
	runtime.ReadMemStats(&ms0)
	const runs = 20
	for i := 0; i < runs; i++ {
		_ = g.ProducibleManaLocked(pool)
	}
	runtime.ReadMemStats(&ms1)
	per := int(ms1.TotalAlloc-ms0.TotalAlloc) / runs
	// 41 permanents reached: a copy of each in the queue alone is 41
	// cards. Allow half of that for the maps and the answer.
	if limit := 41 * cardSize / 2; per > limit {
		t.Errorf("one CR 106.7 question over 41 permanents allocated %d bytes, want under %d (a Card is %d bytes)", per, limit, cardSize)
	}
}
