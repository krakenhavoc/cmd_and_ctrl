package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// autotap_tap96_depletion_pain_test.go — tap96, the auto-tapper on mana
// abilities that cost a sacrifice or life.
//
// #9780: two depletion lands (#8134) tie on every key of the order, so
// the one on its last counter, which its rider sacrifices, was spent
// while its fuller neighbour could pay and stay.
//
// #9781: the preview's damage left out what the planner books as pain
// beyond the row's own rider, so City of Brass was listed as a free tap.

const (
	tap96GemstoneMine   = "0c828f10-4775-492f-9224-1e2814ad2cad"
	tap96HickoryWoodlot = "26259c65-8f4e-42a6-b8a7-f65c36d35c4d"
	tap96CityOfBrass    = "f25351e3-539b-4bbc-b92d-6480acf4d722"
	tap96CrystalVein    = "616d6013-24f4-4999-9bf3-5b0764e52fa6"
)

func tap96Board(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	return g, me
}

// tap96Counted puts a land with `n` counters of `kind` under me.
func tap96Counted(g *game.Game, me *game.Player, name, oracle, kind string, n int) uuid.UUID {
	id := effectstest.PushCatalogPermanent(g, me.ID, name, "Land", oracle, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].Counters = map[string]int{kind: n}
			}
		}
	})
	return id
}

func tap96Cast(t *testing.T, g *game.Game, me *game.Player, cost string) {
	t.Helper()
	sp := effectstest.HandSpell(me, "Spell", "Sorcery", cost)
	if err := g.CastSpell(me.ID, sp, game.CastSpellParams{FromZone: "hand", Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("cast %s: %v", cost, err)
	}
}

// The last-counter land is listed first, so board order alone would pick it.
func TestAutoTapSpendsTheFullerDepletionLandFirst(t *testing.T) {
	cases := []struct {
		name, oracle, kind, cost string
	}{
		{"Gemstone Mine", tap96GemstoneMine, "mining", "{U}"},
		{"Gemstone Mine", tap96GemstoneMine, "mining", "{1}"},
		{"Hickory Woodlot", tap96HickoryWoodlot, "depletion", "{G}{G}"},
	}
	for _, c := range cases {
		g, me := tap96Board(t)
		last := tap96Counted(g, me, c.name, c.oracle, c.kind, 1)
		fuller := tap96Counted(g, me, c.name, c.oracle, c.kind, 3)
		tap96Cast(t, g, me, c.cost)
		if _, ok := effectstest.BattlefieldCard(g, last); !ok {
			t.Errorf("%s for %s: the one on its last counter was sacrificed beside one with 3", c.name, c.cost)
		}
		if f, ok := effectstest.BattlefieldCard(g, fuller); !ok || !f.Tapped || f.Counters[c.kind] != 2 {
			t.Errorf("%s for %s: the fuller one is %+v (on the battlefield %v), want it tapped at 2", c.name, c.cost, f.Counters, ok)
		}
	}
}

// Guard (tap51, #8266): a Treasure still pays before a depletion land
// spends a counter, the fuller one included.
func TestAutoTapStillCracksATreasureBeforeAMinesCounter(t *testing.T) {
	g, me := tap96Board(t)
	mine := tap96Counted(g, me, "Gemstone Mine", tap96GemstoneMine, "mining", 3)
	treasure := effectstest.PushTreasure(g, me)
	tap96Cast(t, g, me, "{U}")
	if m, _ := effectstest.BattlefieldCard(g, mine); m.Tapped {
		t.Error("the Mine paid beside a Treasure")
	}
	if _, ok := effectstest.BattlefieldCard(g, treasure); ok {
		t.Error("the Treasure stayed")
	}
}

// Guard: with only the last-counter Mine left, it still pays, and the
// preview says it is sacrificed.
func TestAutoTapStillSpendsAMinesLastCounterWhenNothingElsePays(t *testing.T) {
	g, me := tap96Board(t)
	mine := tap96Counted(g, me, "Gemstone Mine", tap96GemstoneMine, "mining", 1)
	cost, err := game.ParseCost("{U}")
	if err != nil {
		t.Fatal(err)
	}
	plan, ok := g.AutoTapPlanToppingUp(me.ID, cost, 0, game.ManaSpendContext{}, nil, 0)
	if !ok || len(plan) != 1 || plan[0].CardID != mine || !plan[0].Sacrifices {
		t.Fatalf("plan %+v ok %v, want the Mine, sacrificed", plan, ok)
	}
	tap96Cast(t, g, me, "{U}")
	if _, on := effectstest.BattlefieldCard(g, mine); on {
		t.Error("the Mine stayed after its last counter")
	}
}

// #9781: City of Brass's tap trigger is 1 damage in the preview, as the
// planner prices it; Crystal Vein beside it is free.
func TestAutoTapPreviewCountsCityOfBrassDamage(t *testing.T) {
	g, me := tap96Board(t)
	vein := effectstest.PushCatalogPermanent(g, me.ID, "Crystal Vein", "Land", tap96CrystalVein, false)
	brass := effectstest.PushCatalogPermanent(g, me.ID, "City of Brass", "Land", tap96CityOfBrass, false)
	cost, err := game.ParseCost("{2}")
	if err != nil {
		t.Fatal(err)
	}
	plan, ok := g.AutoTapPlanToppingUp(me.ID, cost, 0, game.ManaSpendContext{}, nil, 0)
	if !ok || len(plan) != 2 {
		t.Fatalf("plan %+v ok %v, want the Vein's {C} and City of Brass", plan, ok)
	}
	for _, e := range plan {
		switch e.CardID {
		case brass:
			if e.Damage != 1 || e.Life != 0 {
				t.Errorf("City of Brass entry %+v, want damage 1", e)
			}
		case vein:
			if e.Damage != 0 || e.Life != 0 || e.Sacrifices {
				t.Errorf("Crystal Vein entry %+v, want a plain tap", e)
			}
		}
	}
}
