package testsm

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

func cheddarRefusal(g *game.Game, attacker, blocker uuid.UUID) game.BlockRefusal {
	var r game.BlockRefusal
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		a, _ := g.LookupCardForEffect(attacker)
		b, _ := g.LookupCardForEffect(blocker)
		r = g.BlockPairRefusalLocked(&a, &b)
	})
	return r
}

func TestMisterCheddarMakesRatsAndSliversRatSliversWithRatmanship(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	cheddar := effectstest.PushCatalogPermanent(g, me.ID, "Mister Cheddar, Cheese Sliver", "Legendary Creature — Rat Sliver", "89986b4b-3ee0-4bfb-9fc2-38ba20fed129", false)
	sliver := effectstest.B16Creature(g, me.ID, "Muscle Sliver", "Creature — Sliver", 2, 2)
	rat := effectstest.B16Creature(g, me.ID, "Rat", "Creature — Rat", 1, 1)
	human := effectstest.B16Creature(g, me.ID, "Soldier", "Creature — Human Soldier", 2, 2)
	theirRat := effectstest.B16Creature(g, opp.ID, "Their Rat", "Creature — Rat", 1, 1)
	theirCat := effectstest.B16Creature(g, opp.ID, "Their Cat", "Creature — Cat", 2, 2)
	theirBear := effectstest.B16Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)

	for _, id := range []uuid.UUID{cheddar, sliver, rat} {
		c := effectstest.LayeredCard(t, g, id)
		if !c.HasSubtype("Rat") || !c.HasSubtype("Sliver") || !game.HasKeyword(&c, game.KeywordRatmanship) {
			t.Fatalf("%s: subtypes %v, abilities %v; want a Rat Sliver with ratmanship", c.Name, c.Effective().Subtypes, c.Effective().Abilities)
		}
	}
	if c := effectstest.LayeredCard(t, g, human); c.HasSubtype("Rat") || game.HasKeyword(&c, game.KeywordRatmanship) {
		t.Fatal("a Human you control is not a Rat or Sliver and must not change")
	}
	if c := effectstest.LayeredCard(t, g, theirRat); c.HasSubtype("Sliver") || game.HasKeyword(&c, game.KeywordRatmanship) {
		t.Fatal("an opponent's Rat is not yours and must not change")
	}

	if r := cheddarRefusal(g, sliver, theirBear); r.Reason != game.BlockReasonCantBeBlockedExceptBy || r.Source != sliver {
		t.Fatalf("a Bear blocking a ratmanship Sliver: %+v, want cant_be_blocked_except_by", r)
	}
	for _, blocker := range []uuid.UUID{theirRat, theirCat} {
		if r := cheddarRefusal(g, sliver, blocker); !r.Legal() {
			t.Fatalf("a Cat or Rat may block a creature with ratmanship: %+v", r)
		}
	}
	if r := cheddarRefusal(g, human, theirBear); !r.Legal() {
		t.Fatalf("a creature without ratmanship is blocked as usual: %+v", r)
	}

	// Gone, the grant ends: the Sliver is a plain Sliver again.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(cheddar); err != nil {
			t.Fatal(err)
		}
	})
	if c := effectstest.LayeredCard(t, g, sliver); c.HasSubtype("Rat") || game.HasKeyword(&c, game.KeywordRatmanship) {
		t.Fatal("ratmanship outlived Mister Cheddar")
	}
	if r := cheddarRefusal(g, sliver, theirBear); !r.Legal() {
		t.Fatalf("without Mister Cheddar the Bear may block: %+v", r)
	}
}
