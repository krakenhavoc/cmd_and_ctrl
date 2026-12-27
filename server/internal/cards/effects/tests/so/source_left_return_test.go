package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// source_left_return_test.go — an ability whose source died and came back
// while it waited. The card keeps its instance ID and is a new object, so
// "this creature" is not it (CR 400.7).

func TestCrystalGolemBackAsANewObjectDoesNotPhaseOut(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	golem := effectstest.B12Push(g, me.ID, "Crystal Golem", "Artifact Creature — Golem", "82246ef2-4267-4daf-9463-908c2e142e7d", 3, 3)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	sourceLeftDieAndReturn(t, g, golem)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(golem) {
		t.Error("the returned Golem phased out: it is a new object")
	}
}

func TestDreamFighterBackAsANewObjectDoesNotPhaseOut(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fighter := effectstest.B12Push(g, me.ID, "Dream Fighter", "Creature — Human Soldier", "ea8d1c55-e045-4a3f-92f0-4ecd86362b97", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.Pr7bAttack(t, g, opp.ID, fighter)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(bear, fighter); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.FinishBlockDeclarations(t, g)
	sourceLeftDieAndReturn(t, g, fighter)
	effectstest.PassPriorityAroundTable(t, g)
	if g.IsPhasedOutForEffect(fighter) {
		t.Error("the returned Fighter phased out: it is a new object")
	}
	if !g.IsPhasedOutForEffect(bear) {
		t.Error("the creature it fought did not phase out")
	}
}

func TestVoidStalkerBackAsANewObjectStays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	stalker := effectstest.PushCatalogPermanent(g, me.ID, "Void Stalker", "Creature — Elemental", "2313eef6-5414-462c-bf2f-f3283786735f", false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "UCC")
	if err := g.ActivateCatalogAbility(me.ID, stalker, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	sourceLeftDieAndReturn(t, g, stalker)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(stalker) {
		t.Error("the returned Stalker was put into a library: it is a new object")
	}
	if !opp.Library.Contains(bear) {
		t.Error("the target was not put into its owner's library")
	}
}

func TestGandalfBackAsANewObjectStaysAndHisOwnerDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedLibrary(me, "A", "B", "C", "D")
	gandalf := effectstest.B12Push(g, me.ID, "Gandalf, Wandering Wizard", "Legendary Creature — Avatar Wizard", "c996bc53-184d-4dc3-8244-e8d9528516a0", 3, 3)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCCCC")
	if err := g.ActivateCatalogAbility(me.ID, gandalf, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	hand := me.Hand.Size()
	sourceLeftDieAndReturn(t, g, gandalf)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(gandalf) {
		t.Error("the returned Gandalf was shuffled away: he is a new object")
	}
	if me.Hand.Size() != hand+3 {
		t.Errorf("drew %d, want 3", me.Hand.Size()-hand)
	}
}

func TestBoldPlagiaristBackAsANewObjectGetsNoCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	plagiarist := effectstest.B12Push(g, me.ID, "Bold Plagiarist", "Creature — Vampire Rogue", "85277284-1eba-4f87-bf7b-abf1dcbb7691", 2, 2)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { _ = g.AddCounterByForEffect(opp.ID, bear, game.CounterPlusOne, 2) })
	sourceLeftDieAndReturn(t, g, plagiarist)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterOn(g, plagiarist, game.CounterPlusOne); n != 0 {
		t.Errorf("the returned Plagiarist got %d counters: it is a new object", n)
	}
}

func TestSilentGravestoneBackAsANewObjectStays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	stone := effectstest.PushCatalogPermanent(g, me.ID, "Silent Gravestone", "Artifact", "803815c5-12be-48b3-a101-f416c1ef9b7b", false)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCC")
	if err := g.ActivateCatalogAbility(me.ID, stone, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	sourceLeftDieAndReturn(t, g, stone)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(stone) {
		t.Error("the returned Gravestone was exiled: it is a new object")
	}
}

func TestSaltskitterBackAsANewObjectStays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	skitter := effectstest.B12Push(g, me.ID, "Saltskitter", "Creature — Wurm", "831e9f71-9664-4dbb-94f5-935d7cf95d77", 3, 4)
	effectstest.AdvanceToMain(t, g)
	bear := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8 && !g.Battlefield.Contains(bear); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	sourceLeftDieAndReturn(t, g, skitter)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(skitter) {
		t.Error("the returned Saltskitter was exiled: it is a new object")
	}
}

func TestFrodoBackAsANewObjectIsNotEquipped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	frodo := effectstest.B12Push(g, me.ID, "Frodo, Determined Hero", "Legendary Creature — Halfling Warrior", "ae50be07-c8bc-45db-b47d-701c5d9ee633", 2, 2)
	sword := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Cheap Sword",
		TypeLine: "Artifact — Equipment", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
	effectstest.DeclareAttack(t, g, opp.ID, frodo)
	effectstest.HobAnswerTargets(t, g, me.ID, sword)
	sourceLeftDieAndReturn(t, g, frodo)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestTriggerPrompt(g, me.ID); p != nil {
		if err := g.ResolveTriggerPrompt(p.ID, me.ID, true); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if c, _ := effectstest.BattlefieldCard(g, sword); c.AttachedTo.ID != uuid.Nil {
		t.Error("the Equipment was attached to the returned Frodo: he is a new object")
	}
}

func TestBloodthirsterBackAsANewObjectIsNotUntapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	thirster := effectstest.B12Push(g, me.ID, "Bloodthirster", "Creature — Demon", "e971249a-64a3-4a9b-9a0c-e9d858ca8a55", 6, 6)
	effectstest.AttackWith(t, g, opp.ID, thirster)
	if g.Stack.Size() == 0 && len(g.StackMeta) == 0 {
		t.Fatal("setup: no trigger is waiting")
	}
	sourceLeftDieAndReturn(t, g, thirster)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(thirster) })
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.B16Tapped(t, g, thirster) {
		t.Error("the returned Bloodthirster was untapped: it is a new object")
	}
}
