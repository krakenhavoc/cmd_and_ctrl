package game

import (
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"
)

// produce_mana_scan_test.go pins producesManaReplacementsExistLocked's
// answer (#7234, #3615 perf7) while it reads the battlefield through
// pointers instead of copying every permanent.

// TestProducesManaReplacementsExistAsScanned pins the scan's answer on
// random boards (#7234): a produce-mana replacement switched on or off
// by its designation, beside replacements that watch something else.
func TestProducesManaReplacementsExistAsScanned(t *testing.T) {
	const (
		doubler   = "00000000-0000-4000-8000-000000072341"
		monstrous = "00000000-0000-4000-8000-000000072342"
		counters  = "00000000-0000-4000-8000-000000072343"
	)
	gated := manaProducedReplacement(uuid.Nil, 2, "when monstrous")
	gated.ActiveWhen = Designation{Kind: DesignationMonstrous}
	stubCatalogReplacements(t, map[string][]ReplacementEffect{
		doubler:   {manaProducedReplacement(uuid.Nil, 2, "doubler")},
		monstrous: {counterDoubler("counters first"), gated},
		counters:  {counterDoubler("counters")},
	})
	// scanned is the answer as the loop read it before #7234, a copy
	// of every permanent included.
	scanned := func(g *Game) bool {
		for i := range g.Battlefield.Cards {
			for _, eff := range CatalogReplacements(CatalogAbilityKey(g.Battlefield.Cards[i])) {
				if eff.ActiveWhen.Active(g.Battlefield.Cards[i]) && eventKindMatches(eff.Watches, RepEventProduceMana) {
					return true
				}
			}
		}
		return false
	}
	rng := rand.New(rand.NewPCG(7234, 3))
	keys := []string{doubler, monstrous, counters, ""}
	seen := map[bool]int{}
	for i := 0; i < 300; i++ {
		g := newActiveGame(t)
		owner := g.Seats[0].ID
		for n := rng.IntN(6); n > 0; n-- {
			k := keys[rng.IntN(len(keys))]
			if k == "" {
				pushBear(g, owner)
				continue
			}
			id := pushReplacementSource(g, k, owner)
			if rng.IntN(2) == 0 {
				for j := range g.Battlefield.Cards {
					if g.Battlefield.Cards[j].InstanceID == id {
						g.Battlefield.Cards[j].Monstrous = true
					}
				}
			}
		}
		want := scanned(g)
		seen[want]++
		if got := g.producesManaReplacementsExistLocked(); got != want {
			t.Fatalf("board %d: producesManaReplacementsExistLocked = %v, the scan says %v", i, got, want)
		}
	}
	if seen[true] == 0 || seen[false] == 0 {
		t.Fatalf("boards cover only one answer: %v", seen)
	}
}
