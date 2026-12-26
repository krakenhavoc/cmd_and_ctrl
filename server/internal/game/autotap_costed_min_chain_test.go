package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_costed_min_chain_test.go — #8548 (judged97): the costed search
// skips the chain lengths that cannot make the mana the cost needs
// (minCostedChain), so the budget reaches the chain that pays.

// urDragonBoard is 9700301 round 8 after the turn plan cast Dimir Signet
// and Talisman of Curiosity for The Ur-Dragon: six untapped lands, four
// Signets and the Talisman.
const urDragonBoard = "Arcane Sanctum,Mountain,Forest,Tropical Island,Mountain,Plains,Orzhov Signet,Azorius Signet,Boros Signet,Dimir Signet,Talisman of Curiosity"

// The Ur-Dragon at {6}{W}{U}{B}{R}{G} needs every Signet in the chain.
// The search spent AutoTapBudget on the chains of one to three Signets,
// none of which makes eleven mana, and called the cast unpayable.
func TestAutoTapReachesTheFourSignetChainForTheUrDragon(t *testing.T) {
	g, p, _ := board7247(t, urDragonBoard)
	const urDragon = "{6}{W}{U}{B}{R}{G}"
	if !topUpPays(g, p.ID, costFor(t, urDragon)) {
		t.Fatalf("%s reads unpayable on %s", urDragon, urDragonBoard)
	}
	// Every permanent is tapped, nothing floats, and the Talisman's {G}
	// (its painful colour) is not needed: the Forest or Tropical Island
	// makes it.
	if n := pay7247(t, g, p, urDragon); n != 11 {
		t.Errorf("tapped %d permanents, want 11", n)
	}
}

// The guard: without the Talisman the board makes ten mana, and eleven
// is still refused. Ten is still paid.
func TestAutoTapRefusesTheUrDragonOneManaShort(t *testing.T) {
	g, p, _ := board7247(t, "Arcane Sanctum,Mountain,Forest,Tropical Island,Mountain,Plains,Orzhov Signet,Azorius Signet,Boros Signet,Dimir Signet")
	if topUpPays(g, p.ID, costFor(t, "{6}{W}{U}{B}{R}{G}")) {
		t.Error("eleven mana paid from ten sources' worth")
	}
	if !topUpPays(g, p.ID, costFor(t, "{5}{W}{U}{B}{R}{G}")) {
		t.Error("{5}{W}{U}{B}{R}{G} reads unpayable from ten mana")
	}
}

// minCostedChain's bound: the ordinary permanents' mana and the largest
// net gains, never fewer than one, and never past the longest chain.
func TestMinCostedChainCountsTheManaAChainMakes(t *testing.T) {
	land := func(n int) []tapSource {
		var out []tapSource
		for range n {
			out = append(out, tapSource{CardID: uuid.New(), Slots: []ProducedManaEntry{{Options: []string{"W"}}}})
		}
		return out
	}
	signet := func(n int) []tapSource {
		var out []tapSource
		for range n {
			out = append(out, tapSource{CardID: uuid.New(), Slots: []ProducedManaEntry{{Options: []string{"W"}}, {Options: []string{"U"}}}, Cost: ParsedCost{Generic: 1}})
		}
		return out
	}
	for _, tc := range []struct {
		name           string
		lands, signets int
		cost           string
		want           int
	}{
		{"the lands pay alone", 5, 4, "{4}{W}", 1},
		{"one Signet short of the lands", 5, 4, "{5}{W}", 1},
		{"three Signets needed", 5, 4, "{7}{W}", 3},
		{"every Signet needed", 7, 4, "{10}{W}", 4},
		{"no chain is enough", 2, 2, "{9}", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := minCostedChain(signet(tc.signets), land(tc.lands), nil, costFor(t, tc.cost), 0); got != tc.want {
				t.Errorf("minCostedChain = %d, want %d", got, tc.want)
			}
		})
	}
}
