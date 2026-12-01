package testsav

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// bargaining_table_test.go — #5458 (S82): "{X}, {T}: Draw a card. X is the
// number of cards in an opponent's hand."

const bargainingTableOracle = "151d9035-c8e8-4794-8405-dc7744eb99a2"

// bargainingHands sets each opponent's hand to the given sizes.
func bargainingHands(g *game.Game, sizes ...int) {
	g.WithWriteLock(func() {
		for i, n := range sizes {
			p := g.Seats[i+1]
			p.Hand.Cards = nil
			for j := 0; j < n; j++ {
				p.Hand.PushTop(game.NewCard("Card", p.ID))
			}
		}
	})
}

// The clause it was skipped for (CR 107.3c): X must be one opponent's
// hand size, paid at that size, and the activator draws one card.
func TestBargainingTableXIsAnOpponentsHandSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	table := effectstest.PushCatalogPermanent(g, me.ID, "Bargaining Table", "Artifact", bargainingTableOracle, false)
	bargainingHands(g, 2, 5, 2)
	effectstest.FillPool(me, 5)
	for _, x := range []int{0, 3, 4, 6} {
		if err := g.ActivateCatalogAbility(me.ID, table, 0, game.ActivateAbilityParams{Strict: true, XValue: x}); err == nil {
			t.Fatalf("X = %d, no opponent's hand size, was accepted", x)
		}
		if effectstest.B16Tapped(t, g, table) || me.ManaPool.Total() != 5 {
			t.Fatalf("X = %d: a refused activation paid something", x)
		}
	}
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, table, 0, game.ActivateAbilityParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("X = 2: %v", err)
	}
	if me.ManaPool.Total() != 3 || !effectstest.B16Tapped(t, g, table) {
		t.Fatalf("pool %v, tapped %v: want {2} paid and the Table tapped", me.ManaPool, effectstest.B16Tapped(t, g, table))
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d -> %d, want one card drawn", hand, me.Hand.Size())
	}
}

// The enumerator offers the Table only at an opponent's hand size, and the
// view lists exactly the sizes.
func TestBargainingTableMovesAndViewOfferOnlyTheCounts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	table := effectstest.PushCatalogPermanent(g, me.ID, "Bargaining Table", "Artifact", bargainingTableOracle, false)
	bargainingHands(g, 1, 3, 9)
	effectstest.FillPool(me, 4)
	var vals []int
	g.WithWriteLock(func() {
		ab := game.ActivatedAbilitiesForCard(*effectstest.FindBattlefieldCardForTest(g, table))
		vals = g.DefinedXValuesForEffect(me.ID, ab[0].Cost.DefinedX)
	})
	if len(vals) != 3 || vals[0] != 1 || vals[1] != 3 || vals[2] != 9 {
		t.Fatalf("values = %v, want [1 3 9]", vals)
	}
	seen := map[int]bool{}
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != legal.TypeActivateAbility || m.Source != table {
			continue
		}
		var p struct {
			XValue int `json:"x_value"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		seen[p.XValue] = true
	}
	if len(seen) != 2 || !seen[1] || !seen[3] {
		t.Errorf("moves at X = %v, want 1 and 3 (9 is more than the pool pays)", seen)
	}
	_ = uuid.Nil
}
