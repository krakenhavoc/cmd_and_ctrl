package game

import (
	"math/rand/v2"
	"strings"
	"testing"
)

// autotap_tap123_held_hybrid_test.go — #10097 (tap123, round 11). The
// Emperor game 16220702 (seat 1, data162's table emp-07, dealt with the
// chairs as listed) offered Ulalek, Fused Atrocity {C/W}{C/U}{C/B}{C/R}{C/G}
// from the command zone on Plains, Sol Ring, Talisman of Impulse and
// Clifftop Retreat, and the cast was refused on turns 2, 3 and 4. The seat
// held Eldrazi Displacer {2}{W}. The plan paid ({W}, {C}{C}, {C}, {R}), but
// the executor's greedy ledger let the three {C} book {C/U}, {C/B} and
// {C/R}, so tap78's keepRecolor remade the Clifftop's {R} as a {W} for the
// Displacer and {C/G} went unpaid (planColourNeeded).

const ulalekCost = "{C/W}{C/U}{C/B}{C/R}{C/G}"

// The three boards of data162's table that were refused, turn by turn.
var ulalekRefusedBoards = [][]string{
	{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat"},
	{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat", "Glacial Fortress"},
	{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat", "Glacial Fortress", "Plains"},
}

func TestUlalekPaysBesideAHeldWhiteCard(t *testing.T) {
	for _, board := range ulalekRefusedBoards {
		for _, held := range []string{"{2}{W}", "{W}", "{W}{W}"} {
			for _, order := range permutationsOf(board) {
				g, p, _ := board7247(t, strings.Join(order, ","))
				pushHandSpell(p, "Eldrazi Displacer", "Creature — Eldrazi", held)
				if err := castAutoTapped(g, p, ulalekCost); err != nil {
					t.Fatalf("%v, holding %s: auto-tapped %s: %v", order, held, ulalekCost, err)
				}
			}
		}
	}
}

// The game's own hand: Mountain, Eldrazi Displacer, Ulamog's Dreadsire,
// Plains and Eldritch Immunity.
func TestUlalekPaysWithTheGamesHand(t *testing.T) {
	for _, board := range ulalekRefusedBoards {
		g, p, _ := board7247(t, strings.Join(board, ","))
		pushHandSpell(p, "Mountain", "Basic Land — Mountain", "")
		pushHandSpell(p, "Eldrazi Displacer", "Creature — Eldrazi", "{2}{W}")
		pushHandSpell(p, "Ulamog's Dreadsire", "Creature — Eldrazi", "{10}")
		pushHandSpell(p, "Plains", "Basic Land — Plains", "")
		pushHandSpell(p, "Eldritch Immunity", "Kindred Instant — Eldrazi", "{C}")
		if err := castAutoTapped(g, p, ulalekCost); err != nil {
			t.Fatalf("%v: auto-tapped %s: %v", board, ulalekCost, err)
		}
	}
}

func TestPlanColourNeeded(t *testing.T) {
	cost, err := ParseCost(ulalekCost)
	if err != nil {
		t.Fatal(err)
	}
	ledger := colourLedger(cost.unfolded().Required)
	slots := func(cs ...string) []plannedSlot {
		out := make([]plannedSlot, len(cs))
		for i, c := range cs {
			out[i] = plannedSlot{Color: c}
		}
		return out
	}
	plan := tapPlan{{Slots: slots("W")}, {Slots: slots("C", "C")}, {Slots: slots("C")}, {Slots: slots("R")}}
	if !planColourNeeded(plan, ledger, planSlotRef{3, 0}, nil) {
		t.Error("the Clifftop's {R} pays {C/R}: needed")
	}
	plan = append(plan, plannedTap{Slots: slots("W")})
	if planColourNeeded(plan, ledger, planSlotRef{4, 0}, nil) {
		t.Error("a second {W} pays nothing a {C} can't: not needed")
	}
	if planColourNeeded(plan, ledger, planSlotRef{0, 0}, nil) {
		t.Error("either {W} pays {C/W}, so neither alone is needed")
	}
	if !planColourNeeded(plan, ledger, planSlotRef{0, 0}, map[planSlotRef]bool{{4, 0}: true}) {
		t.Error("with the second {W} recoloured, the first is needed")
	}
}

// Holding cards never decides whether a cast can be paid (ADR 0136: the
// keep is an ordering): on random boards and hybrid-heavy costs, a cast
// that pays with an empty hand pays beside random held cards too.
func TestHeldCardsNeverRefuseAPayableHybridCast(t *testing.T) {
	sources := []string{
		"Plains", "Island", "Swamp", "Mountain", "Forest", "Sol Ring", "Talisman of Impulse",
		"Clifftop Retreat", "Glacial Fortress", "Tundra", "Command Tower", "Gemstone Caverns",
		"Talisman of Dominance", "Shivan Reef", "Drowned Catacomb", "Scrubland", "Golgari Rot Farm",
	}
	costs := []string{
		ulalekCost, "{C/W}{C/U}", "{C/B}{C/R}{1}", "{W/U}{U/B}{B/R}", "{R/G}{G/W}{1}",
		"{2}{C/G}{W}", "{C/W}{C/U}{C/B}", "{C/R}{C/G}{G}",
	}
	helds := []string{"{W}", "{2}{W}", "{U}{U}", "{B}", "{1}{R}", "{G}", "{C}", "{W}{B}", "{R}{G}"}
	r := rand.New(rand.NewPCG(123, 10097))
	tried := 0
	for range 600 {
		n := 3 + r.IntN(4)
		board := make([]string, n)
		for i := range board {
			board[i] = sources[r.IntN(len(sources))]
		}
		cost := costs[r.IntN(len(costs))]
		g, p, _ := board7247(t, strings.Join(board, ","))
		if castAutoTapped(g, p, cost) != nil {
			continue
		}
		tried++
		g, p, _ = board7247(t, strings.Join(board, ","))
		var held []string
		for range 1 + r.IntN(2) {
			h := helds[r.IntN(len(helds))]
			held = append(held, h)
			pushHandSpell(p, "Held "+h, "Instant", h)
		}
		if err := castAutoTapped(g, p, cost); err != nil {
			t.Errorf("%v paying %s: pays with an empty hand, refused holding %v: %v", board, cost, held, err)
		}
	}
	if tried < 100 {
		t.Fatalf("only %d payable boards: the probe is too thin", tried)
	}
}
