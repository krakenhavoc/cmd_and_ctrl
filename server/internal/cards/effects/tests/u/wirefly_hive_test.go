package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wirefly Hive (S82 OLD gap d069, #5605): "{3}, {T}: Flip a coin. If you win the
// flip, create a 2/2 colorless Insect artifact creature token with flying named
// Wirefly. If you lose the flip, destroy all permanents named Wirefly."

const wireflyHiveOracle = "846bedc3-a1e0-4f11-a095-85b60ad482da"

func wireflyCount(g *game.Game) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Wirefly" {
			n++
		}
	}
	return n
}

func TestWireflyHiveFlipMakesAWireflyOrDestroysEveryWirefly(t *testing.T) {
	won, lost := 0, 0
	for table := 0; table < 60 && (won < 2 || lost == 0); table++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		hive := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Wirefly Hive", OracleID: wireflyHiveOracle, TypeLine: "Artifact"})
		// One Wirefly each, plus a differently named creature that must survive.
		effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Wirefly", TypeLine: "Token Artifact Creature — Insect", Power: 2, Toughness: 2})
		effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Wirefly", TypeLine: "Token Artifact Creature — Insect", Power: 2, Toughness: 2})
		bystander := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Bystander", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
		effectstest.ApaMana(me, "R", "R", "R")
		if err := g.ActivateCatalogAbility(me.ID, hive, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		ask := effectstest.LatestChoiceOfKind(g, game.PendingChoiceCoinCall)
		if ask == nil {
			t.Fatal("no coin call was asked")
		}
		if err := g.ResolveCoinCall(ask.ID, me.ID, "heads"); err != nil {
			t.Fatalf("ResolveCoinCall: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		evs := effectstest.RandomEvents(g, game.EventFlipCoin)
		if len(evs) == 0 {
			t.Fatal("no coin was flipped")
		}
		if evs[len(evs)-1].Won {
			won++
			if n := wireflyCount(g); n != 3 {
				t.Errorf("won flip: %d Wireflies, want 3", n)
			}
		} else {
			lost++
			if n := wireflyCount(g); n != 0 {
				t.Errorf("lost flip: %d Wireflies left, want 0 (every player's)", n)
			}
		}
		if !g.Battlefield.Contains(bystander) {
			t.Error("a permanent not named Wirefly was destroyed")
		}
		if !g.Battlefield.Contains(hive) {
			t.Error("Wirefly Hive left the battlefield")
		}
	}
	if won == 0 || lost == 0 {
		t.Fatalf("saw %d won and %d lost flips; want both", won, lost)
	}
}

// The cost is {3} and {T}: with no mana, a strict activation is refused.
func TestWireflyHiveNeedsThreeMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hive := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Wirefly Hive", OracleID: wireflyHiveOracle, TypeLine: "Artifact"})
	if err := g.ActivateCatalogAbility(me.ID, hive, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with an empty pool")
	}
}
