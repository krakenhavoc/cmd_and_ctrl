package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_7609_test.go — #7609: the five boards #7247 left because their
// better payment taps one more permanent, which the owner's #7038 ruling
// allows, and the costed retry's own one-more-tap (autotap_stranded.go).
//
// ASSUMED: the audit's table names only what each payment tapped and how
// many held cards stayed payable. So each board here is the permanents of
// both payments and nothing else, the hand is one card (a cost chosen so
// the listed engine payment strands it and the listed better one does
// not, where such a cost exists), and there is no land in hand.

// pays7609 is one board: the cost paid, the held card, and what the
// payment may tap.
type pays7609 struct {
	name, board, cost, held string
	listedEngine            []string // the payment the audit saw
	strands                 bool     // that payment leaves the held card unpayable
	most                    int      // permanents the listed better payment taps
}

var boards7609 = []pays7609{
	// 49000 r6, Vizier of the Anointed. The listed payment left the two
	// Signets with nothing to fund them. The engine now taps the Chancery
	// and funds one Signet, three permanents, and the other two make {W}{U}.
	{"Vizier of the Anointed", "Azorius Chancery,Island,Shivan Reef,Azorius Signet,Izzet Signet", "{3}{U}", "{W}{U}",
		[]string{"Azorius Chancery", "Island", "Shivan Reef"}, true, 4},
	// 49011 r11, Sol Ring. Both listed payments make three mana, so the
	// cost is taken to be {3}: Sol Ring's {1} and a {2} the table doesn't
	// explain (a tax, or Trinisphere).
	{"Sol Ring", "Izzet Boilerworks,Mountain,Izzet Signet,Shadowblood Ridge", "{3}", "{U}{R}",
		[]string{"Izzet Boilerworks", "Mountain"}, true, 3},
	// 49406 r22, Guardian of Tazeem.
	{"Guardian of Tazeem", "Adarkar Wastes,Azorius Chancery,Hallowed Fountain,Talisman of Progress,Azorius Signet,Skycloud Expanse", "{3}{U}{U}", "{W}{U}",
		[]string{"Adarkar Wastes", "Azorius Chancery", "Hallowed Fountain", "Talisman of Progress"}, true, 5},
	// 49601 r7, Foray of Orcs. The listed payment leaves Shivan Reef and
	// Izzet Signet, which make the {U}{R} the Boilerworks makes, so it
	// strands no held card the better one keeps.
	{"Foray of Orcs", "Island,Izzet Boilerworks,Talisman of Creativity,Izzet Signet,Shivan Reef", "{3}{R}", "{U}{R}",
		[]string{"Island", "Izzet Boilerworks", "Talisman of Creativity"}, false, 4},
	// 49809 r7, Tireless Provisioner. Likewise: Brushland and Selesnya
	// Signet make the {G}{W} Selesnya Sanctuary makes.
	{"Tireless Provisioner", "Selesnya Sanctuary,Wooded Bastion,Brushland,Selesnya Signet", "{2}{G}", "{G}{W}",
		[]string{"Selesnya Sanctuary", "Wooded Bastion"}, false, 3},
}

func TestAutoTapKeepsTheHeldCardOnTheOneMoreTapBoards(t *testing.T) {
	for _, b := range boards7609 {
		t.Run(b.name, func(t *testing.T) {
			g, p, ids := board7247(t, b.board)
			pushTypedCardToHandWithCost(p, "Held", "Creature", b.held)

			// The row itself: what the listed payment does to the held card.
			listed := map[uuid.UUID]bool{}
			for _, name := range b.listedEngine {
				listed[ids[name][0]] = true
			}
			j := &heldJudge{g: g, controller: p.ID, held: heldCardsFor(g, p.ID, uuid.Nil), sources: NewManaSourceMemo(g)}
			if got := !j.payable(j.held[0], listed); got != b.strands {
				t.Fatalf("the listed payment strands %s = %v, want %v", b.held, got, b.strands)
			}

			if n := pay7247(t, g, p, b.cost); n > b.most {
				t.Errorf("tapped %d permanents, want at most the %d of the listed better payment", n, b.most)
			}
			wantStillPays7247(t, g, p, b.held)
		})
	}
}

// The gap the rows point at: two Izzet Boilerworks pay {3}{U} and leave
// two Izzet Signets nothing can fund, so a held {1}{R} can't be cast. One
// Boilerworks funds both Signets, one tap more, and the other pays for
// the held card.
func TestAutoTapFundsTwoSignetsFromOneBounceLandForAHeldCard(t *testing.T) {
	g, p, _ := board7247(t, "Izzet Boilerworks,Izzet Signet,Izzet Signet,Izzet Boilerworks")
	pushTypedCardToHandWithCost(p, "Held", "Creature", "{1}{R}")
	if n := pay7247(t, g, p, "{3}{U}"); n != 3 {
		t.Errorf("tapped %d permanents, want 3", n)
	}
	wantStillPays7247(t, g, p, "{1}{R}")
}

// The guards: the same board taps the two Boilerworks when the extra tap
// buys nothing, with a held card the board can't pay for beside the spell.
func TestAutoTapOneMoreCostedTapNeedsAHeldCard(t *testing.T) {
	g, p, ids := board7247(t, "Izzet Boilerworks,Izzet Signet,Izzet Signet,Izzet Boilerworks")
	pushTypedCardToHandWithCost(p, "Held", "Creature", "{3}{R}{R}")
	if n := pay7247(t, g, p, "{3}{U}"); n != 2 {
		t.Errorf("tapped %d permanents, want 2", n)
	}
	keepCostedTapped(t, g, nil, map[string]uuid.UUID{"Izzet Signet": ids["Izzet Signet"][0], "the other Izzet Signet": ids["Izzet Signet"][1]})
}

// And never two taps more than the planner's first plan, however many the
// checks before this one added.
func TestAutoTapOneMoreCostedTapIsCountedFromTheFirstPlan(t *testing.T) {
	g, p, ids := board7247(t, "Izzet Boilerworks,Izzet Signet,Izzet Signet,Izzet Boilerworks")
	pushTypedCardToHandWithCost(p, "Held", "Creature", "{1}{R}")
	cost := costFor(t, "{3}{U}")
	out := map[uuid.UUID]bool{ids["Izzet Signet"][0]: true, ids["Izzet Signet"][1]: true}
	plan, ok := g.autoTapWishedLocked(p.ID, cost, 0, out, &autoTapWish{})
	if !ok || plannedPermanents(plan) != 2 {
		t.Fatalf("the two Boilerworks should pay {3}{U}: %v, %v", plan, ok)
	}
	if _, ok := g.unstrandCostedLocked(p, plan, 2, cost, cost, 0, nil, &autoTapWish{}); !ok {
		t.Error("three permanents refused where the first plan tapped two")
	}
	if better, ok := g.unstrandCostedLocked(p, plan, 1, cost, cost, 0, nil, &autoTapWish{}); ok {
		t.Errorf("took %d permanents where the first plan tapped one", plannedPermanents(better))
	}
}
