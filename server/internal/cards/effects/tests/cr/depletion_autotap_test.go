package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// depletion_autotap_test.go — tap45 (#8134). A land whose row spends a
// counter and is sacrificed when the last one goes (the Mercadian Masques
// depletion lands, Gemstone Mine) was never auto-tapped: its "if there
// are no counters on this land, sacrifice it" was an opaque rider, and
// Gemstone Mine removed its counter inside that rider. Alone on the
// board, Hickory Woodlot could not pay {G}{G}. Now the rider is declared
// (SacrificeWhenOutOf), the Mine's counter is its cost, and the planner
// taps such a land when nothing that untaps could pay.

const (
	tap45Woodlot  = "26259c65-8f4e-42a6-b8a7-f65c36d35c4d"
	tap45PeatBog  = "a176924c-78fc-4151-b2b5-1547b1114a40"
	tap45Gemstone = "0c828f10-4775-492f-9224-1e2814ad2cad"
	tap45Forest   = "b34bb2dc-c1af-4d77-b0b3-a0fb342a5fc6"
	tap45Island   = "b2c6aa39-2d2a-459c-a555-fb48ba993373"
)

type tap45Land struct {
	name, typeLine, oracle, counter string
	n                               int
}

// tap45Lands is seat 0's precombat main with an empty hand and the given
// lands, none of them tapped; a counter kind puts n of them on the land.
func tap45Lands(t *testing.T, lands ...tap45Land) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMainOf(t, g, 0)
	p := g.Seats[0]
	p.Hand.Cards = nil
	var ids []uuid.UUID
	for _, l := range lands {
		id := effectstest.PushCatalogPermanent(g, p.ID, l.name, l.typeLine, l.oracle, false)
		if l.counter != "" {
			g.WithWriteLock(func() {
				effectstest.FindBattlefieldCardByID(g, id).Counters = map[string]int{l.counter: l.n}
			})
		}
		ids = append(ids, id)
	}
	return g, p, ids
}

func tap45Woodlots(n int) tap45Land {
	return tap45Land{"Hickory Woodlot", "Land", tap45Woodlot, "depletion", n}
}

func tap45Mine(n int) tap45Land {
	return tap45Land{"Gemstone Mine", "Land", tap45Gemstone, "mining", n}
}

var (
	tap45AForest  = tap45Land{"Forest", "Basic Land — Forest", tap45Forest, "", 0}
	tap45AnIsland = tap45Land{"Island", "Basic Land — Island", tap45Island, "", 0}
)

func tap45Cast(t *testing.T, g *game.Game, p *game.Player, cost string) {
	t.Helper()
	id := effectstest.HandSpell(p, "Paid", "Sorcery", cost)
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{AutoTap: true}); err != nil {
		t.Fatalf("auto-tapped %s: %v", cost, err)
	}
	if n := p.ManaPool.Total(); n != 0 {
		t.Errorf("%s: %d mana floating, want none", cost, n)
	}
}

// tap45State is the land's counters of `kind`, and whether it is still on
// the battlefield and tapped.
func tap45State(g *game.Game, id uuid.UUID, kind string) (n int, there, tapped bool) {
	c := effectstest.FindBattlefieldCardByID(g, id)
	if c == nil {
		return 0, false, false
	}
	return c.Counters[kind], true, c.Tapped
}

// The issue's board: Hickory Woodlot alone pays {G}{G} and spends one
// depletion counter; with its last counter it pays and is sacrificed.
func TestAutoTapPaysWithADepletionLand(t *testing.T) {
	for _, tc := range []struct {
		counters, left int
		there          bool
	}{{2, 1, true}, {1, 0, false}} {
		g, p, ids := tap45Lands(t, tap45Woodlots(tc.counters))
		tap45Cast(t, g, p, "{G}{G}")
		n, there, tapped := tap45State(g, ids[0], "depletion")
		if there != tc.there || (there && (n != tc.left || !tapped)) {
			t.Errorf("Woodlot with %d counters: on the battlefield %v, %d counters, tapped %v; want on the battlefield %v with %d, tapped",
				tc.counters, there, n, tapped, tc.there, tc.left)
		}
	}
	g, p, _ := tap45Lands(t, tap45Land{"Peat Bog", "Land", tap45PeatBog, "depletion", 2})
	tap45Cast(t, g, p, "{1}{B}")
}

// Gemstone Mine alone pays {U}, and its counter comes off as the cost; the
// last one sacrifices it.
func TestAutoTapPaysWithGemstoneMine(t *testing.T) {
	for _, tc := range []struct {
		counters, left int
		there          bool
	}{{3, 2, true}, {1, 0, false}} {
		g, p, ids := tap45Lands(t, tap45Mine(tc.counters))
		tap45Cast(t, g, p, "{U}")
		n, there, _ := tap45State(g, ids[0], "mining")
		if there != tc.there || (there && n != tc.left) {
			t.Errorf("Mine with %d counters: on the battlefield %v with %d; want %v with %d", tc.counters, there, n, tc.there, tc.left)
		}
	}
	g, p, ids := tap45Lands(t, tap45Mine(2), tap45AnIsland)
	tap45Cast(t, g, p, "{1}{U}")
	if n, _, _ := tap45State(g, ids[0], "mining"); n != 1 {
		t.Errorf("{1}{U} from the Mine and an Island: %d mining counters left, want 1", n)
	}
}

// Guards: a land that untaps pays first, so the counter is kept.
func TestAutoTapKeepsADepletionCounterWhenALandPays(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lands []tap45Land
		cost  string
		kind  string
	}{
		{"Forest beside a Woodlot", []tap45Land{tap45Woodlots(2), tap45AForest}, "{G}", "depletion"},
		{"two Forests beside a Woodlot", []tap45Land{tap45Woodlots(2), tap45AForest, tap45AForest}, "{G}{G}", "depletion"},
		{"Island beside a Mine", []tap45Land{tap45Mine(3), tap45AnIsland}, "{U}", "mining"},
		{"Island and Forest beside a Mine", []tap45Land{tap45Mine(3), tap45AnIsland, tap45AForest}, "{1}{U}", "mining"},
	} {
		g, p, ids := tap45Lands(t, tc.lands...)
		want, _, _ := tap45State(g, ids[0], tc.kind)
		tap45Cast(t, g, p, tc.cost)
		if n, there, tapped := tap45State(g, ids[0], tc.kind); !there || tapped || n != want {
			t.Errorf("%s, %s: the counter land is tapped %v with %d counters (on the battlefield %v); want it untouched with %d",
				tc.name, tc.cost, tapped, n, there, want)
		}
	}
}

// The preview marks the payment that takes the last counter as a
// sacrifice, and an earlier one as a tap only.
func TestAutoTapPreviewMarksTheLastDepletionAsASacrifice(t *testing.T) {
	for _, tc := range []struct {
		counters  int
		sacrifice bool
	}{{2, false}, {1, true}} {
		g, p, _ := tap45Lands(t, tap45Woodlots(tc.counters))
		c := game.NewCard("Paid", p.ID)
		c.TypeLine, c.ManaCost, c.Controller = "Sorcery", "{G}{G}", p.ID
		p.Hand.PushTop(c)
		cost, err := game.ParseCost("{G}{G}")
		if err != nil {
			t.Fatal(err)
		}
		entries, ok := g.AutoTapPlanToppingUp(p.ID, cost, 0, game.ManaSpendForCast(c).PaidBy(p.ID), nil, 0)
		if !ok || len(entries) != 1 {
			t.Fatalf("Woodlot with %d counters: plan %v (ok %v), want the Woodlot alone", tc.counters, entries, ok)
		}
		if e := entries[0]; !e.Taps || e.Sacrifices != tc.sacrifice {
			t.Errorf("Woodlot with %d counters: preview taps %v, sacrifices %v; want taps, sacrifices %v", tc.counters, e.Taps, e.Sacrifices, tc.sacrifice)
		}
	}
}

// Manual activation is unchanged: the Mine's counter comes off, and the
// last one sacrifices it.
func TestGemstoneMineActivatedByHandStillSpendsItsCounter(t *testing.T) {
	for _, tc := range []struct {
		counters, left int
		there          bool
	}{{2, 1, true}, {1, 0, false}} {
		g, p, ids := tap45Lands(t, tap45Mine(tc.counters))
		if err := g.ActivateManaAbility(p.ID, ids[0], 0, game.ManaAbilityParams{}); err != nil {
			t.Fatalf("activate the Mine with %d counters: %v", tc.counters, err)
		}
		// The colour is the activator's pick: the mana, or the prompt for it.
		if got := p.ManaPool.Total(); got != 1 && len(g.PendingChoices) == 0 {
			t.Errorf("pool holds %d mana and no colour is asked, want one mana", got)
		}
		n, there, _ := tap45State(g, ids[0], "mining")
		if there != tc.there || (there && n != tc.left) {
			t.Errorf("Mine with %d counters, activated: on the battlefield %v with %d; want %v with %d", tc.counters, there, n, tc.there, tc.left)
		}
	}
	g, p, ids := tap45Lands(t, tap45Mine(0))
	if err := g.ActivateManaAbility(p.ID, ids[0], 0, game.ManaAbilityParams{}); err == nil {
		t.Errorf("a Mine with no counters activated (pool %d)", p.ManaPool.Total())
	}
}

// tap57 (#8134, owner decision 2026-12-25: "only when no other source can
// pay"): a Treasure is cracked before a depletion land or Gemstone Mine
// spends a counter. Among the sacrifices a land comes after a Treasure
// (tap51, #8266), and every use of a counter land ranks with them.
func TestAutoTapCracksATreasureBeforeSpendingADepletionCounter(t *testing.T) {
	for _, tc := range []struct {
		name string
		land tap45Land
		kind string
		cost string
	}{
		{"Woodlot with 2", tap45Woodlots(2), "depletion", "{G}"},
		{"Woodlot with 1", tap45Woodlots(1), "depletion", "{G}"},
		{"Mine with 3", tap45Mine(3), "mining", "{U}"},
	} {
		g, p, ids := tap45Lands(t, tc.land)
		treasure := effectstest.PushTreasure(g, p)
		want, _, _ := tap45State(g, ids[0], tc.kind)
		tap45Cast(t, g, p, tc.cost)
		if effectstest.FindBattlefieldCardByID(g, treasure) != nil {
			t.Errorf("%s, %s: the Treasure is still there", tc.name, tc.cost)
		}
		if n, there, tapped := tap45State(g, ids[0], tc.kind); !there || tapped || n != want {
			t.Errorf("%s, %s: the land is tapped %v with %d counters (there %v); want it untouched with %d",
				tc.name, tc.cost, tapped, n, there, want)
		}
	}
}

// All six catalog lands that are sacrificed when their last counter goes
// are planned alone: the five depletion lands and Gemstone Mine.
func TestAutoTapPlansEveryDepletionLand(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, counter, cost string
	}{
		{"Hickory Woodlot", tap45Woodlot, "depletion", "{G}{G}"},
		{"Peat Bog", tap45PeatBog, "depletion", "{B}{B}"},
		{"Remote Farm", "", "depletion", "{W}{W}"},
		{"Sandstone Needle", "", "depletion", "{R}{R}"},
		{"Saprazzan Skerry", "", "depletion", "{U}{U}"},
		{"Gemstone Mine", tap45Gemstone, "mining", "{B}"},
	} {
		oracle := tc.oracle
		if oracle == "" {
			if oracle = effectstest.OracleByName(tc.name); oracle == "" {
				t.Fatalf("%s is not in the catalog", tc.name)
			}
		}
		g, p, ids := tap45Lands(t, tap45Land{tc.name, "Land", oracle, tc.counter, 2})
		tap45Cast(t, g, p, tc.cost)
		if n, there, _ := tap45State(g, ids[0], tc.counter); !there || n != 1 {
			t.Errorf("%s paid %s: on the battlefield %v with %d %s counters, want 1", tc.name, tc.cost, there, n, tc.counter)
		}
	}
}

// The move list offers a cast only one of these lands pays for (the #544
// invariant: every offered move carries auto_tap and is accepted).
func TestTheMoveListCountsADepletionLand(t *testing.T) {
	for _, l := range []tap45Land{tap45Woodlots(1), tap45Mine(2)} {
		g, p, _ := tap45Lands(t, l)
		cost := "{G}"
		if l.counter == "mining" {
			cost = "{U}"
		}
		id := effectstest.HandSpell(p, "Paid", "Sorcery", cost)
		if !effectstest.CastMove(g, p.ID, id) {
			t.Errorf("%s alone: the move list offers no cast of a %s sorcery", l.name, cost)
		}
	}
}
