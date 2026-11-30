package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b859_test.go — The Dark, batch 859 (pump and combat tricks, #5638): each test plays the
// real catalog entry through the real engine paths.

const (
	b859Dwellers  = "00358a89-2058-448b-a2fd-389f639ba2da"
	b859Sunken    = "17841133-c526-42a3-a1d2-a874e9bb7138"
	b859OrcGen    = "1f696446-30ba-42ab-b4fc-ee9c956b0a62"
	b859CavePeopl = "6a4e8d44-e6ee-40f7-8df4-52fa4cb346aa"
	b859BoneFlute = "8664a004-d786-4357-8856-2f8f5a9ae24d"
	b859WaterWurm = "cfa373c4-6e42-4cf3-94a4-841f2824603e"
	b859FireDrake = "fd3bcc9b-7d84-478e-aef5-2e44610107c7"
)

func TestS82OldB859CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		b859Dwellers: "Murk Dwellers", b859Sunken: "Sunken City", b859OrcGen: "Orc General",
		b859CavePeopl: "Cave People", b859BoneFlute: "Bone Flute", b859WaterWurm: "Water Wurm",
		b859FireDrake: "Fire Drake",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
}

func TestS82OldB859MurkDwellersGainPowerOnlyWhenUnblocked(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		dw := effectstest.B12Push(g, me.ID, "Murk Dwellers", "Creature — Zombie", b859Dwellers, 2, 2)
		var blocker uuid.UUID
		if blocked {
			blocker = effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := g.DeclareAttacker(dw, opp.ID); err != nil {
			t.Fatal(err)
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
		if blocked {
			if err := g.DeclareBlockers([]game.BlockDeclaration{{Blocker: blocker, Attacker: dw}}); err != nil {
				t.Fatal(err)
			}
		}
		effectstest.LockInBlocks(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		want := 4
		if blocked {
			want = 2
		}
		if p, _ := effectstest.PtOf(t, g, dw); p != want {
			t.Errorf("blocked=%v: power %d during combat, want %d", blocked, p, want)
		}
		effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
		if p, _ := effectstest.PtOf(t, g, dw); p != 2 {
			t.Errorf("blocked=%v: power %d after combat, want 2 (until end of combat)", blocked, p)
		}
	}
}

func TestS82OldB859SunkenCityPumpsBlueCreaturesAndTaxesYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	city := effectstest.B12Push(g, me.ID, "Sunken City", "Enchantment", b859Sunken, 0, 0)
	blue := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Merfolk", TypeLine: "Creature — Merfolk",
		Colors: []string{"U"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	red := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Goblin", TypeLine: "Creature — Goblin",
		Colors: []string{"R"}, Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	if p, tough := effectstest.PtOf(t, g, blue); p != 2 || tough != 2 {
		t.Errorf("the blue creature is %d/%d, want 2/2", p, tough)
	}
	if p, tough := effectstest.PtOf(t, g, red); p != 1 || tough != 1 {
		t.Errorf("the red creature is %d/%d, want 1/1", p, tough)
	}
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.FloatForTest(g, me, "UU")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if !g.Battlefield.Contains(city) {
		t.Fatal("paying {U}{U} did not keep Sunken City")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if g.Battlefield.Contains(city) {
		t.Error("declining {U}{U} did not sacrifice Sunken City")
	}
	if p, _ := effectstest.PtOf(t, g, blue); p != 1 {
		t.Errorf("the blue creature kept the bonus after the City left: power %d", p)
	}
}

func TestS82OldB859OrcGeneralSacrificesAnOrcOrGoblinToPumpTheOtherOrcs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := effectstest.Top100ActiveSeat(g), effectstest.Top100Opponent(g)
	gen := effectstest.B12Push(g, me.ID, "Orc General", "Creature — Orc Warrior", b859OrcGen, 2, 2)
	orc := effectstest.B12Creature(g, me.ID, "Orc", "Creature — Orc", 1, 1)
	theirOrc := effectstest.B12Creature(g, opp.ID, "Their Orc", "Creature — Orc", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	fodder := effectstest.B12Creature(g, me.ID, "Goblin", "Creature — Goblin", 1, 1)
	if err := g.ActivateCatalogAbility(me.ID, gen, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("sacrificed a Bear")
	}
	if err := g.ActivateCatalogAbility(me.ID, gen, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{gen}}); err == nil {
		t.Fatal("sacrificed the General itself")
	}
	effectstest.ApaActivate(t, g, me, gen, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{fodder}})
	if g.Battlefield.Contains(fodder) {
		t.Error("the Goblin was not sacrificed")
	}
	for name, id := range map[string]uuid.UUID{"your Orc": orc, "their Orc": theirOrc} {
		if p, tough := effectstest.PtOf(t, g, id); p != 2 || tough != 2 {
			t.Errorf("%s is %d/%d, want 2/2", name, p, tough)
		}
	}
	if p, _ := effectstest.PtOf(t, g, gen); p != 2 {
		t.Errorf("the General pumped itself: power %d", p)
	}
	if p, _ := effectstest.PtOf(t, g, bear); p != 2 {
		t.Errorf("the Bear is not an Orc but has power %d", p)
	}
}

func TestS82OldB859CavePeopleShrinkWhenAttackingAndGiveMountainwalk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cave := effectstest.B12Push(g, me.ID, "Cave People", "Creature — Human", b859CavePeopl, 1, 4)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, cave)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, cave); p != 2 || tough != 2 {
		t.Errorf("an attacking Cave People is %d/%d, want 2/2", p, tough)
	}
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if p, tough := effectstest.PtOf(t, g, cave); p != 2 || tough != 2 {
		t.Errorf("until end of turn: %d/%d after combat, want 2/2", p, tough)
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToMainOf(t, g, 0)
	effectstest.Untap(g, cave)
	effectstest.ApaMana(me, "R", "R", "R")
	effectstest.ApaActivate(t, g, me, cave, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bear)})
	if !effectstest.EffectiveAbilitiesContain(t, g, bear, "mountainwalk") {
		t.Error("the target did not gain mountainwalk")
	}
}

func TestS82OldB859BoneFluteShrinksEveryCreaturesPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := effectstest.Top100ActiveSeat(g), effectstest.Top100Opponent(g)
	flute := effectstest.BlbB1Push(g, me.ID, "Bone Flute", "Artifact", b859BoneFlute, 0, 0)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.ApaMana(me, "C", "C")
	effectstest.ApaActivate(t, g, me, flute, 0, game.ActivateAbilityParams{})
	if p, tough := effectstest.PtOf(t, g, mine); p != 1 || tough != 2 {
		t.Errorf("your Bear is %d/%d, want 1/2", p, tough)
	}
	if p, tough := effectstest.PtOf(t, g, theirs); p != 2 || tough != 3 {
		t.Errorf("their Ogre is %d/%d, want 2/3", p, tough)
	}
}

func TestS82OldB859WaterWurmGainsToughnessWhileAnOpponentControlsAnIsland(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wurm := effectstest.B12Push(g, me.ID, "Water Wurm", "Creature — Wurm", b859WaterWurm, 1, 1)
	if _, tough := effectstest.PtOf(t, g, wurm); tough != 1 {
		t.Fatalf("toughness %d with no Island, want 1", tough)
	}
	effectstest.BlbB1Push(g, me.ID, "Island", "Basic Land — Island", "", 0, 0)
	if _, tough := effectstest.PtOf(t, g, wurm); tough != 1 {
		t.Errorf("toughness %d with only your own Island, want 1", tough)
	}
	island := effectstest.BlbB1Push(g, opp.ID, "Island", "Basic Land — Island", "", 0, 0)
	if p, tough := effectstest.PtOf(t, g, wurm); p != 1 || tough != 2 {
		t.Errorf("%d/%d with an opposing Island, want 1/2", p, tough)
	}
	effectstest.LeaveBattlefield(t, g, opp.ID, island)
	if _, tough := effectstest.PtOf(t, g, wurm); tough != 1 {
		t.Errorf("toughness %d after the Island left, want 1", tough)
	}
}

func TestS82OldB859FireDrakePumpsOnlyOnceEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := effectstest.Top100ActiveSeat(g)
	drake := effectstest.B12Push(g, me.ID, "Fire Drake", "Creature — Drake", b859FireDrake, 1, 2)
	if !effectstest.EffectiveAbilitiesContain(t, g, drake, "flying") {
		t.Error("the Drake lacks flying")
	}
	effectstest.ApaMana(me, "R")
	effectstest.ApaActivate(t, g, me, drake, 0, game.ActivateAbilityParams{})
	if p, _ := effectstest.PtOf(t, g, drake); p != 2 {
		t.Errorf("power %d after one pump, want 2", p)
	}
	effectstest.ApaMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, drake, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("a second activation in the same turn was allowed")
	}
}
