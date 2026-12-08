package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	aGoodThingOracle       = "9cfdc604-71de-44e4-8ba7-2a3ee03aab68"
	aGoodThingDisenchant   = "a7e97fa9-4b72-4548-b854-5be5f18a6f1a"
	aGoodThingTranquility  = "f671e3c3-cd59-4d06-a1af-5d04892cf74d"
	aGoodThingEviction     = "3c8d4999-e18b-48d8-8ed9-f2feaa38300d"
	aGoodThingSimplify     = "853cac98-34dc-471f-af87-1a94b0022b67"
	aGoodThingEnchantments = "Enchantment"
)

func aGoodThingTable(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	thing := effectstest.PushCatalogPermanent(g, me.ID, "A Good Thing", aGoodThingEnchantments, aGoodThingOracle, false)
	theirs := effectstest.B12Permanent(g, opp.ID, "Their Enchantment", aGoodThingEnchantments)
	return g, me, opp, thing, theirs
}

func aGoodThingOnBattlefield(g *game.Game, id uuid.UUID) bool {
	return effectstest.FindBattlefieldCardForTest(g, id) != nil
}

// Its controller's own spells can't target it; an opponent's could.
func TestAGoodThingCantBeTargetedByItsControllersSpells(t *testing.T) {
	g, me, opp, thing, theirs := aGoodThingTable(t)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Disenchant", TypeLine: "Instant", OracleID: aGoodThingDisenchant, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Targets: effectstest.CardRefs(thing)}); err == nil {
		t.Fatal("its controller's Disenchant targeted A Good Thing")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Targets: effectstest.CardRefs(theirs)}); err != nil {
		t.Fatalf("Disenchant on another enchantment: %v", err)
	}
	var mine, theirsOK bool
	g.ReadSnapshot(func() {
		c, _ := g.LookupCardForEffect(thing)
		src, _ := g.LookupCardForEffect(id)
		mine = game.CanBeTargetedBy(&c, game.ZoneBattlefield, game.TargetSource{Controller: me.ID, Object: &src})
		theirsOK = game.CanBeTargetedBy(&c, game.ZoneBattlefield, game.TargetSource{Controller: opp.ID, Object: &src})
	})
	if mine || !theirsOK {
		t.Fatalf("targetable by its controller=%v (want false), by an opponent=%v (want true)", mine, theirsOK)
	}
}

// Its controller's Tranquility can't destroy it; it destroys the rest. An
// effect nobody controls still can.
func TestAGoodThingSurvivesItsControllersDestroy(t *testing.T) {
	g, _, _, thing, theirs := aGoodThingTable(t)
	effectstest.CastCatalogSpell(t, g, "Tranquility", "Sorcery", aGoodThingTranquility, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !aGoodThingOnBattlefield(g, thing) {
		t.Fatal("its controller's Tranquility destroyed A Good Thing")
	}
	if aGoodThingOnBattlefield(g, theirs) {
		t.Fatal("Tranquility did not destroy the other enchantment")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(thing); err != nil {
			t.Fatal(err)
		}
	})
	if aGoodThingOnBattlefield(g, thing) {
		t.Fatal("a destroy that is no spell of its controller's was stopped")
	}
}

// Nor exile it.
func TestAGoodThingSurvivesItsControllersExile(t *testing.T) {
	g, me, _, thing, theirs := aGoodThingTable(t)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Merciless Eviction", TypeLine: "Sorcery", OracleID: aGoodThingEviction, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Modes: []int{2}}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !aGoodThingOnBattlefield(g, thing) {
		t.Fatal("its controller's Merciless Eviction exiled A Good Thing")
	}
	if !effectstest.InExile(g, theirs) {
		t.Fatal("Merciless Eviction did not exile the other enchantment")
	}
}

// Nor make its controller sacrifice it: Simplify takes their other
// enchantment, and with none it takes nothing.
func TestAGoodThingCantBeSacrificedToItsControllersEffect(t *testing.T) {
	for _, other := range []bool{true, false} {
		g, me, _, thing, _ := aGoodThingTable(t)
		var mine uuid.UUID
		if other {
			mine = effectstest.B12Permanent(g, me.ID, "My Other Enchantment", aGoodThingEnchantments)
		}
		effectstest.CastCatalogSpell(t, g, "Simplify", "Sorcery", aGoodThingSimplify, nil)
		effectstest.PassPriorityAroundTable(t, g)
		for i := 0; i < 4; i++ {
			c := effectstest.LatestChooseCardsFor(g, me.ID)
			if c == nil {
				break
			}
			for _, id := range c.ChooseCards {
				if id == thing {
					t.Fatal("A Good Thing was offered to Simplify")
				}
			}
			if err := g.ResolveChooseCards(c.ID, me.ID, c.ChooseCards[:1]); err != nil {
				t.Fatal(err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !aGoodThingOnBattlefield(g, thing) {
			t.Fatalf("other=%v: Simplify made its controller sacrifice A Good Thing", other)
		}
		if other && aGoodThingOnBattlefield(g, mine) {
			t.Fatal("Simplify did not take the other enchantment")
		}
	}
}

// The upkeep doubles its controller's life, and at 1,000 or more they lose.
func TestAGoodThingDoublesLifeThenLosesAtAThousand(t *testing.T) {
	for _, tc := range []struct {
		life, want int
		lose       bool
	}{{40, 80, false}, {499, 998, false}, {500, 1000, true}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "A Good Thing", aGoodThingEnchantments, aGoodThingOracle, false)
		me.Life = tc.life
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if me.Life != tc.want {
			t.Fatalf("life %d → %d, want %d", tc.life, me.Life, tc.want)
		}
		if me.Eliminated != tc.lose {
			t.Fatalf("life %d: lost=%v, want %v", tc.life, me.Eliminated, tc.lose)
		}
	}
}
