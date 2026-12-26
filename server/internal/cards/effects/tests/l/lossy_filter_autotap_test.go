package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lossy_filter_autotap_test.go — tap57 (#8430). A mana ability that costs more
// than it makes ("{2}, {T}: Add one mana of any color": School of the
// Unseen, Celestial Prism) was dropped from every
// costed plan (netPositiveCosted: "activating it can only shrink the
// pool, so no plan needs it"). It shrinks the pool, but it changes the
// colour, so two Forests and School of the Unseen could not pay {U}.

type tap57Src struct{ name, typeLine string }

var (
	tap57Forest = tap57Src{"Forest", "Basic Land — Forest"}
	tap57Island = tap57Src{"Island", "Basic Land — Island"}
	tap57School = tap57Src{"School of the Unseen", "Land"}
	tap57Prism  = tap57Src{"Celestial Prism", "Artifact"}
	tap57Shores = tap57Src{"Unknown Shores", "Land"}
	tap57Wastes = tap57Src{"Wastes", "Basic Land"}
)

func tap57Board(t *testing.T, srcs ...tap57Src) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMainOf(t, g, 0)
	p := g.Seats[0]
	p.Hand.Cards = nil
	var ids []uuid.UUID
	for _, s := range srcs {
		o := effectstest.OracleByName(s.name)
		if o == "" {
			t.Fatalf("%s is not in the catalog", s.name)
		}
		ids = append(ids, effectstest.PushCatalogPermanent(g, p.ID, s.name, s.typeLine, o, false))
	}
	return g, p, ids
}

func tap57Tapped(g *game.Game, ids []uuid.UUID) (n int) {
	for _, id := range ids {
		if c := effectstest.FindBattlefieldCardByID(g, id); c != nil && c.Tapped {
			n++
		}
	}
	return n
}

// The miss: the lossy filter pays the colour no other source makes.
func TestAutoTapFundsAFilterThatCostsMoreThanItMakes(t *testing.T) {
	for _, tc := range []struct {
		name string
		srcs []tap57Src
		cost string
	}{
		{"School and two Forests", []tap57Src{tap57School, tap57Forest, tap57Forest}, "{U}"},
		{"School and three Forests", []tap57Src{tap57School, tap57Forest, tap57Forest, tap57Forest}, "{U}{G}"},
		{"Celestial Prism and two Forests", []tap57Src{tap57Prism, tap57Forest, tap57Forest}, "{R}"},
	} {
		g, p, ids := tap57Board(t, tc.srcs...)
		id := effectstest.HandSpell(p, "Paid", "Sorcery", tc.cost)
		if !effectstest.CastMove(g, p.ID, id) {
			t.Errorf("%s, %s: the move list offers no cast", tc.name, tc.cost)
		}
		if err := g.CastSpell(p.ID, id, game.CastSpellParams{AutoTap: true}); err != nil {
			t.Errorf("%s, %s: %v", tc.name, tc.cost, err)
			continue
		}
		if n := p.ManaPool.Total(); n != 0 {
			t.Errorf("%s, %s: %d mana floating, want none", tc.name, tc.cost, n)
		}
		if n := tap57Tapped(g, ids); n != len(ids) {
			t.Errorf("%s, %s: %d of %d sources tapped, want all", tc.name, tc.cost, n, len(ids))
		}
	}
}

// Guards: a source that makes the colour itself, or a filter that costs
// no more than it makes, pays first, and a payment the board covers without
// the lossy row never takes it. (School's own "{T}: Add {C}" row is an
// ordinary source, so it may pay a generic or {C} pip.) spare is a source
// that must stay untapped, or -1.
func TestAutoTapLeavesALossyFilterWhenSomethingElsePays(t *testing.T) {
	for _, tc := range []struct {
		name  string
		srcs  []tap57Src
		cost  string
		taps  int
		spare int // the index of the source left untapped
	}{
		{"School, Forest, Island for {U}", []tap57Src{tap57School, tap57Forest, tap57Island}, "{U}", 1, 0},
		{"School and Shores and a Forest for {U}", []tap57Src{tap57School, tap57Shores, tap57Forest}, "{U}", 2, -1},
		{"School and two Forests for {1}", []tap57Src{tap57School, tap57Forest, tap57Forest}, "{1}", 1, -1},
		{"School and two Forests for {2}", []tap57Src{tap57School, tap57Forest, tap57Forest}, "{2}", 2, -1},
		{"School and Wastes for {C}", []tap57Src{tap57School, tap57Wastes}, "{C}", 1, -1},
	} {
		g, p, ids := tap57Board(t, tc.srcs...)
		id := effectstest.HandSpell(p, "Paid", "Sorcery", tc.cost)
		if err := g.CastSpell(p.ID, id, game.CastSpellParams{AutoTap: true}); err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if n := p.ManaPool.Total(); n != 0 {
			t.Errorf("%s: %d mana floating, want none", tc.name, n)
		}
		if n := tap57Tapped(g, ids); n != tc.taps {
			t.Errorf("%s: %d sources tapped, want %d", tc.name, n, tc.taps)
		}
		if tc.spare >= 0 {
			if c := effectstest.FindBattlefieldCardByID(g, ids[tc.spare]); c == nil || c.Tapped {
				t.Errorf("%s: %s was tapped, want it left", tc.name, tc.srcs[tc.spare].name)
			}
		}
	}
}

// Nothing is cast that the board can't pay: School and one Forest is
// still no {U}.
func TestAutoTapLossyFilterStillNeedsItsWholeCost(t *testing.T) {
	g, p, ids := tap57Board(t, tap57School, tap57Forest)
	id := effectstest.HandSpell(p, "Paid", "Sorcery", "{U}")
	if effectstest.CastMove(g, p.ID, id) {
		t.Errorf("School and one Forest: the move list offers a {U} cast")
	}
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{AutoTap: true}); err == nil {
		t.Errorf("School and one Forest paid {U}")
	}
	if n := tap57Tapped(g, ids); n != 0 {
		t.Errorf("a refused payment tapped %d sources", n)
	}
}
