package game

import "testing"

// mana_life_loss_test.go — S82 seam S11-08: mana tagged by whether the
// ability that made it caused its controller to lose life, and a cost
// that only such mana may pay (ParsedCost.SourceOnly).

// tagLifeLossManaLocked tags only what the production added, splitting a
// run the new mana merged into, and only when life was lost.
func TestTagLifeLossManaSplitsAMergedRun(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		me.ManaPool.AddMana(ManaToken{Color: "B"}, ManaToken{Color: "B"})
		before := g.lifeLostSoFarLocked(me.ID)
		mark := markManaPool(me)
		me.ManaPool.AddMana(ManaToken{Color: "B"}, ManaToken{Color: "R"})
		// No life lost yet: nothing is tagged.
		g.tagLifeLossManaLocked(me, before, mark, "")
		for _, tok := range me.ManaPool {
			if tok.LifeLoss {
				t.Fatalf("pool %+v: tagged with no life lost", me.ManaPool)
			}
		}
		if err := g.ChangePlayerLifeForEffect(me.ID, me.ID, -2); err != nil {
			t.Fatal(err)
		}
		g.tagLifeLossManaLocked(me, before, mark, "")
	})
	var plain, tagged int
	for _, tok := range me.ManaPool {
		if tok.LifeLoss {
			tagged += tok.N()
		} else {
			plain += tok.N()
		}
	}
	if plain != 2 || tagged != 2 {
		t.Fatalf("pool %+v: want the two old {B} plain and the new {B}{R} tagged", me.ManaPool)
	}
	if !me.ManaPool[len(me.ManaPool)-1].Kinds().Has(ManaSourceLifeLoss) {
		t.Error("Kinds should report ManaSourceLifeLoss for tagged mana")
	}
}

// A cost carrying SourceOnly is paid only by mana whose kinds meet it; the
// same pool pays the same cost without it.
func TestCostSourceOnlyNarrowsThePool(t *testing.T) {
	cost := mustParseCost(t, "{1}{B}")
	pool := ManaPool{{Color: "B"}, {Color: "G"}}
	ctx := ManaSpendContext{Purpose: SpendPurposeCast}
	if !pool.CanPayFor(cost, 0, ctx) {
		t.Fatal("ordinary cost: should be payable")
	}
	cost.SourceOnly = ManaSourceLifeLoss
	if pool.CanPayFor(cost, 0, ctx) {
		t.Fatal("restricted cost: untagged mana must not pay")
	}
	if len(pool.MissingFor(cost, 0, ctx)) == 0 {
		t.Error("MissingFor should report the restricted cost as unpaid")
	}
	pool = ManaPool{{Color: "B", LifeLoss: true}, {Color: "G", LifeLoss: true}}
	if !pool.CanPayFor(cost, 0, ctx) {
		t.Fatal("restricted cost: tagged mana should pay")
	}
	// The spell's own restriction still binds beside the cost's.
	ctx.SourceOnly = ManaSourceBasicLand
	if pool.CanPayFor(cost, 0, ctx) {
		t.Error("both restrictions bind: tagged mana from no basic land must not pay")
	}
}

// Mana that only differs in the tag never merges into one run.
func TestLifeLossManaDoesNotMergeWithPlainMana(t *testing.T) {
	var pool ManaPool
	pool.AddMana(ManaToken{Color: "B"}, ManaToken{Color: "B", LifeLoss: true})
	if len(pool) != 2 {
		t.Fatalf("pool %+v: want two runs", pool)
	}
}
