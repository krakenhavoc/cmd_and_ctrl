package testss82m

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S9-21 (#6479): The Sad Creaturez — creatures that haven't shared their
// feelings can't attack or block.

const seam921SadCreaturez = "170b33a2-86f2-4ca2-af4f-062a1c876c4a"

func seam921Restricted(g *game.Game, id uuid.UUID) (cantAttack, cantBlock bool) {
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				r := c.Effective().Restrictions
				cantAttack, cantBlock = r.Has(game.CantAttack), r.Has(game.CantBlock)
			}
		}
	})
	return cantAttack, cantBlock
}

func TestSeam921SadCreaturezFeelingsGateAttacksAndBlocks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	sad := effectstest.B12Push(g, me.ID, "The Sad Creaturez", "Legendary Creature — Elemental", seam921SadCreaturez, 2, 4)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	g.BumpLayerVersionForTest()
	for name, id := range map[string]uuid.UUID{"The Sad Creaturez": sad, "my bear": bear, "their bear": theirs} {
		if a, b := seam921Restricted(g, id); !a || !b {
			t.Errorf("%s before sharing: can't attack %v, can't block %v; want both", name, a, b)
		}
	}

	// Every creature has the granted row; activating it shares.
	idx, ref := effectstest.GrantedActivatedIndex(t, g, bear)
	if idx < 0 {
		t.Fatal("the bear has no granted share ability")
	}
	if _, ref2 := effectstest.GrantedActivatedIndex(t, g, theirs); ref2 == "" {
		t.Error("an opponent's creature lacks the granted ability")
	}
	life := me.Life
	effectstest.FillPoolColored(me, "C", 2)
	effectstest.B16Activate(t, g, me.ID, bear, idx, game.ActivateAbilityParams{Ref: ref, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("the bear is %d/%d after sharing, want 3/3 (a +1/+1 counter)", p, tough)
	}
	if me.Life != life+1 {
		t.Errorf("life %d after sharing, want %d", me.Life, life+1)
	}
	if a, b := seam921Restricted(g, bear); a || b {
		t.Errorf("the bear shared its feelings but still can't attack %v / block %v", a, b)
	}
	if a, b := seam921Restricted(g, sad); !a || !b {
		t.Error("The Sad Creaturez is free though it has not shared")
	}
	if a, _ := seam921Restricted(g, theirs); !a {
		t.Error("an opponent's creature is free though it has not shared")
	}
	effectstest.AdvanceToDeclareAttackersOf(t, g, g.Turn.ActiveSeat)
	if err := g.Clone().DeclareAttacker(sad, opp.ID); !errors.Is(err, game.ErrCantAttack) {
		t.Errorf("The Sad Creaturez attacking without sharing: %v, want ErrCantAttack", err)
	}
	if err := g.Clone().DeclareAttacker(bear, opp.ID); err != nil {
		t.Errorf("the bear that shared attacking: %v", err)
	}
}

func TestSeam921SadCreaturezSharingIsSorcerySpeedAndEndsWithTheObject(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "The Sad Creaturez", "Legendary Creature — Elemental", seam921SadCreaturez, 2, 4)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.BumpLayerVersionForTest()
	idx, ref := effectstest.GrantedActivatedIndex(t, g, bear)
	if idx < 0 {
		t.Fatal("the bear has no granted share ability")
	}
	effectstest.FillPoolColored(me, "C", 2)
	effectstest.B16Activate(t, g, me.ID, bear, idx, game.ActivateAbilityParams{Ref: ref, Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if a, _ := seam921Restricted(g, bear); a {
		t.Fatal("the bear did not share its feelings")
	}
	// The bear leaves and comes back: a new object that has not shared.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, bear); err != nil {
		t.Fatalf("bear to the graveyard: %v", err)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, bear); err != nil {
		t.Fatalf("bear back: %v", err)
	}
	g.BumpLayerVersionForTest()
	if a, b := seam921Restricted(g, bear); !a || !b {
		t.Error("the returned bear is free though the new object has not shared")
	}
	// Not outside a main phase: "Activate only as a sorcery".
	effectstest.FillPoolColored(me, "C", 2)
	effectstest.AdvanceToDeclareAttackersOf(t, g, g.Turn.ActiveSeat)
	idx, ref = effectstest.GrantedActivatedIndex(t, g, bear)
	if err := g.Clone().ActivateCatalogAbility(me.ID, bear, idx, game.ActivateAbilityParams{Ref: ref, Strict: true}); err == nil {
		t.Error("the share ability was activated in combat")
	}
}

func TestSeam921SadCreaturezIsRegistered(t *testing.T) {
	spec, ok := effects.Lookup(seam921SadCreaturez)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("The Sad Creaturez: %+v", spec)
	}
}
