package game

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// perf5: the costed solver sorts its sources into the generic order once
// (costedSolver.genericOrderOnce) and skips the used ones as it recruits,
// where it used to sort the unused ones again at every leaf of the
// coloured search. The two must agree for every set of used sources, or
// a payment would recruit a different land. This checks that on random
// candidate lists: several candidates per permanent, every rank key the
// generic comparator reads, and ties left for the stable sort to break.
func TestCostedGenericOrderOnceMatchesPerLeafSort(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 7065))
	colors := []string{"W", "U", "B", "R", "G", "C"}
	for trial := 0; trial < 2000; trial++ {
		n := 1 + r.IntN(40)
		perms := make([]uuid.UUID, 1+r.IntN(n))
		for i := range perms {
			perms[i] = uuid.New()
		}
		srcs := make([]costedSrc, n)
		for i := range srcs {
			var slots []ProducedManaEntry
			for k := 0; k < 1+r.IntN(3); k++ {
				var opts []string
				for _, c := range colors {
					if r.IntN(3) == 0 {
						opts = append(opts, c)
					}
				}
				if len(opts) == 0 {
					opts = []string{colors[r.IntN(len(colors))]}
				}
				slots = append(slots, ProducedManaEntry{Options: opts})
			}
			flag := func() bool { return r.IntN(6) == 0 }
			srcs[i] = costedSrc{pos: posOrdinary, tapSource: tapSource{
				CardID:             perms[r.IntN(len(perms))],
				Slots:              slots,
				Frozen:             flag(),
				Sacrifices:         flag(),
				SacrificesCreature: flag(),
				Wanted:             flag(),
				RiderRank:          int8(r.IntN(3) - 1),
				Restricted:         flag(),
				ReadsColor:         flag(),
				LeavesHand:         flag(),
				GrantedCreature:    flag(),
				FreeOncePerTurn:    flag(),
				Pain:               r.IntN(2),
				Table:              flag(),
				Energy:             r.IntN(2),
				HandDemand:         r.IntN(3),
				Keep:               int8(r.IntN(3)),
				Doomed:             flag(),
			}}
		}
		s := &costedSolver{srcs: srcs, used: make([]bool, n)}
		once := slices.Clone(s.genericOrderOnce())
		for leaf := 0; leaf < 20; leaf++ {
			for i := range s.used {
				s.used[i] = r.IntN(2) == 0
			}
			plain := make([]tapSource, n)
			for i := range srcs {
				plain[i] = srcs[i].tapSource
			}
			want := orderUnusedByGenericPreference(plain, s.used)
			got := slices.DeleteFunc(slices.Clone(once), func(i int) bool { return s.used[i] })
			if !slices.Equal(got, want) {
				t.Fatalf("trial %d leaf %d: once-sorted order %v, per-leaf sort %v", trial, leaf, got, want)
			}
		}
		if !slices.Equal(s.genericOrderOnce(), once) {
			t.Fatalf("trial %d: genericOrderOnce changed between calls", trial)
		}
	}
}

// BenchmarkPerf5CostedSearchExhausted is the costed search that spends
// its whole budget (AutoTapBudget) and finds nothing: 28 Forests, 12
// Islands and three Simic Signets, asked for a cost one mana more than
// they make. Every Signet nets one, so the waived-cost bound
// (planCannotExist) lets the search start. On curated 52001 B (#3615,
// data21) the stranded-Signet check (autotap_stranded.go) asks this kind
// of search over every candidate up to 25 times per payment question on
// a 40-land board, and each one sorted every source again at every leaf.
//
// eng29 (#9062) pins this one too: generic() rescanned every source from
// the first after each recruit, and the search asked the taken map once
// per candidate per node. About 2.7 ms an op on develop bf29be9102, 1.3
// ms after (one core of the cloud runner); seed 1210005's heads-up game
// (mono-red-aggro against simic-ramp, 40 life) went from 31 s to 17 s
// with every decision the same.
func BenchmarkPerf5CostedSearchExhausted(b *testing.B) {
	g, p, cost := perf5SignetBoard(b)
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, ok := g.autoTapCostedLocked(p, cost, 0, nil, &autoTapWish{}); ok {
		b.Fatal("43 mana paid a cost of 44")
	}
	b.ReportAllocs()
	for b.Loop() {
		g.autoTapCostedLocked(p, cost, 0, nil, &autoTapWish{})
	}
}

// perf5SignetBoard is 28 Forests, 12 Islands and three Simic Signets,
// with a cost one mana more than they make.
func perf5SignetBoard(b *testing.B) (*Game, *Player, ParsedCost) {
	const simic = "test-perf5-simic-signet"
	prev := CatalogManaAbilities
	CatalogManaAbilities = func(oracleID string) []ManaAbilityShape {
		if oracleID == simic {
			return []ManaAbilityShape{{TapCost: true, ManaCost: "{1}", Produced: "{G}{U}", Label: "{1}, {T}: Add {G}{U}"}}
		}
		if prev != nil {
			return prev(oracleID)
		}
		return nil
	}
	b.Cleanup(func() { CatalogManaAbilities = prev })
	g := newActiveGameWithSeats(b, 2)
	p := g.Seats[0]
	for range 28 {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", "")
	}
	for range 12 {
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", "")
	}
	for range 3 {
		pushBattlefieldForTest(g, p.ID, "Simic Signet", "Artifact", simic)
	}
	cost, err := ParseCost("{19}{G}{G}{G}{G}{G}{G}{G}{G}{G}{G}{G}{G}{G}{G}{G}{U}{U}{U}{U}{U}{U}{U}{U}{U}{U}")
	if err != nil {
		b.Fatal(err)
	}
	return g, p, cost.unfolded()
}
