package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d037_cards_test.go — Legions, gap batch d037 (#5609, S82). Every
// test plays the real catalog entry through the engine.

const (
	d037SpectralSliver  = "b08d4381-1a75-4c59-9551-b3133f7495a3"
	d037StarlightInvoke = "4d27a90b-dae4-48a0-9eb2-e199ff548867"
	d037StoicChampion   = "1203a80f-11ac-46ed-aa2a-5a6782b6303d"
	d037SunstrikeLegion = "e554646f-27c0-49b3-a92c-2191e87d87b7"
	d037SwoopingTalon   = "c292d5cc-b6f4-4bb5-bc74-ff67e0643293"
	d037TotemSpeaker    = "61aa0e56-e8d9-4223-895f-e54cdc5a3f0f"
	d037TribalForcemage = "245934d9-c7b7-4a97-9c56-7760d934ef27"
	d037VexingBeetle    = "30d3645f-307d-4164-a8f0-336d484b5020"
	d037VileDeacon      = "123147b4-57d0-44cd-bdd5-a449ac86c1cb"
	d037VoidmageApprent = "980939db-d867-4c16-a288-52f6528f2376"
	d037AuraExtraction  = "84100106-1f97-4859-aadd-a35796ee000f"
	d037Resupply        = "129ec223-e76d-491d-b299-07ac91168d31"
)

func TestD037EveryCardIsRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Spectral Sliver": d037SpectralSliver, "Starlight Invoker": d037StarlightInvoke,
		"Stoic Champion": d037StoicChampion, "Sunstrike Legionnaire": d037SunstrikeLegion,
		"Swooping Talon": d037SwoopingTalon, "Totem Speaker": d037TotemSpeaker,
		"Tribal Forcemage": d037TribalForcemage, "Vexing Beetle": d037VexingBeetle,
		"Vile Deacon": d037VileDeacon, "Voidmage Apprentice": d037VoidmageApprent,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered as %q, %v, caveats %v; want its name, Full and none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestD037MorphCostsArePrinted(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Tribal Forcemage", d037TribalForcemage, "{1}{G}"},
		{"Voidmage Apprentice", d037VoidmageApprent, "{2}{U}{U}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil || ac.ManaCost != effects.MorphCastCost || ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s has the wrong morph cost: %+v", tc.name, ac)
		}
	}
}

func d037Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	effectstest.AdvanceToMain(t, g)
	return g, me, opp
}

func TestD037SpectralSliverGivesEverySliverAPump(t *testing.T) {
	g, me, opp := d037Table(t)
	effectstest.B12Push(g, me.ID, "Spectral Sliver", "Creature — Sliver Spirit", d037SpectralSliver, 2, 2)
	mine := effectstest.TspB1Sliver(g, me.ID, "My Sliver", 1, 1)
	theirs := effectstest.TspB1Sliver(g, opp.ID, "Their Sliver", 1, 1)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	effectstest.TspB1ActivateGranted(t, g, me.ID, mine, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 2 || tough != 2 {
		t.Errorf("my Sliver is %d/%d, want 2/2", p, tough)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 1 || tough != 1 {
		t.Errorf("their Sliver is %d/%d, want 1/1", p, tough)
	}
}

func TestD037StarlightInvokerGainsFiveLife(t *testing.T) {
	g, me, _ := d037Table(t)
	inv := effectstest.B12Push(g, me.ID, "Starlight Invoker", "Creature — Human Cleric Mutant", d037StarlightInvoke, 1, 3)
	effectstest.FloatMana(t, g, me, "{W}{C}{C}{C}{C}{C}{C}{C}")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, inv, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+5 {
		t.Errorf("life %d, want %d", me.Life, life+5)
	}
}

func TestD037StoicChampionGrowsOnAnyPlayersCycle(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	champ := effectstest.B12Push(g, me.ID, "Stoic Champion", "Creature — Human Soldier", d037StoicChampion, 2, 2)
	effectstest.SeedLibrary(me, "A", "B")
	effectstest.CycleFromHand(t, g, "Aura Extraction", "Instant", d037AuraExtraction, "{C}{C}")
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, champ); p != 4 || tough != 4 {
		t.Errorf("Stoic Champion is %d/%d after a cycle, want 4/4", p, tough)
	}
}

func TestD037SunstrikeLegionnaireUntapsWhenAnotherCreatureEnters(t *testing.T) {
	g, me, opp := d037Table(t)
	leg := effectstest.B12Push(g, me.ID, "Sunstrike Legionnaire", "Creature — Human Soldier", d037SunstrikeLegion, 1, 2)
	effectstest.ArnTap(t, g, leg)
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(opp.ID, effects.TokenCard("3/3 green Beast"), 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ArnTapped(t, g, leg) {
		t.Error("the Legionnaire stayed tapped when another creature entered")
	}
}

func TestD037SunstrikeLegionnaireTapsOnlySmallCreatures(t *testing.T) {
	g, me, opp := d037Table(t)
	leg := effectstest.B12Push(g, me.ID, "Sunstrike Legionnaire", "Creature — Human Soldier", d037SunstrikeLegion, 1, 2)
	small := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Small", TypeLine: "Creature — Bear", ManaCost: "{3}", Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID,
	})
	big := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Big", TypeLine: "Creature — Bear", ManaCost: "{4}", Power: 4, Toughness: 4, Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, leg, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(big)}); err == nil {
		t.Fatal("the Legionnaire targeted a mana value 4 creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, leg, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(small)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.ArnTapped(t, g, small) || !effectstest.ArnTapped(t, g, leg) {
		t.Error("the small creature or the Legionnaire is untapped")
	}
}

func TestD037SwoopingTalonLosesFlyingUntilEndOfTurn(t *testing.T) {
	g, me, _ := d037Table(t)
	talon := effectstest.B12Push(g, me.ID, "Swooping Talon", "Creature — Bird Soldier", d037SwoopingTalon, 2, 6)
	if !effectstest.HasEffectiveKeyword(t, g, talon, "flying") {
		t.Fatal("the Talon does not fly")
	}
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.ActivateCatalogAbility(me.ID, talon, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasEffectiveKeyword(t, g, talon, "flying") {
		t.Error("the Talon still flies")
	}
}

func TestD037TotemSpeakerGainsLifeWhenAnyBeastEnters(t *testing.T) {
	g, me, opp := d037Table(t)
	effectstest.B12Push(g, me.ID, "Totem Speaker", "Creature — Elf Druid", d037TotemSpeaker, 3, 3)
	life := me.Life
	g.WithWriteLock(func() { _ = g.CreateTokenForEffect(opp.ID, effects.TokenCard("3/3 green Beast"), 1) })
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d", me.Life, life+3)
	}
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if effectstest.B18TriggerPromptCount(g, me.ID) != 0 {
		t.Error("a Bear triggered the Speaker")
	}
}

func TestD037VexingBeetleIsBigWhenNoOpponentHasACreature(t *testing.T) {
	g, me, opp := d037Table(t)
	beetle := effectstest.B12Push(g, me.ID, "Vexing Beetle", "Creature — Insect", d037VexingBeetle, 3, 3)
	if p, tough := effectstest.EffectivePTOf(t, g, beetle); p != 6 || tough != 6 {
		t.Errorf("alone the Beetle is %d/%d, want 6/6", p, tough)
	}
	effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	if p, _ := effectstest.EffectivePTOf(t, g, beetle); p != 6 {
		t.Errorf("with my own creature the Beetle has power %d, want 6", p)
	}
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	if p, tough := effectstest.EffectivePTOf(t, g, beetle); p != 3 || tough != 3 {
		t.Errorf("with an opposing creature the Beetle is %d/%d, want 3/3", p, tough)
	}
	if spec, _ := effects.Lookup(d037VexingBeetle); !spec.CantBeCountered {
		t.Error("Vexing Beetle can be countered")
	}
}

func TestD037VileDeaconGetsPlusXPerClericOnTheBattlefield(t *testing.T) {
	g, me, opp := d037Table(t)
	deacon := effectstest.B12Push(g, me.ID, "Vile Deacon", "Creature — Human Cleric", d037VileDeacon, 2, 2)
	effectstest.B12Creature(g, me.ID, "My Cleric", "Creature — Human Cleric", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Cleric", "Creature — Human Cleric", 1, 1)
	effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 1, 1)
	effectstest.DeclareAttack(t, g, opp.ID, deacon)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, deacon); c.CurrentPower() != 5 || c.CurrentToughness() != 5 {
		t.Errorf("Vile Deacon is %d/%d, want 5/5 with three Clerics", c.CurrentPower(), c.CurrentToughness())
	}
}

func TestD037TribalForcemagePumpsTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	elf := effectstest.B12Creature(g, opp.ID, "Their Elf", "Creature — Elf", 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	me, id := d037FaceDown(t, g, "Tribal Forcemage", "Creature — Elf Wizard", d037TribalForcemage, 1, 1)
	effectstest.MkmMPTurnFaceUp(t, g, me, id, "G", "C")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Elf")
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.MkmMPPT(t, g, elf); p != 3 || tough != 3 {
		t.Errorf("their Elf is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, elf, "trample") {
		t.Error("their Elf lacks trample")
	}
	if p, tough := effectstest.MkmMPPT(t, g, bear); p != 2 || tough != 2 {
		t.Errorf("their Bear is %d/%d, want 2/2", p, tough)
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "trample") {
		t.Error("their Bear has trample")
	}
}

func d037FaceDown(t *testing.T, g *game.Game, name, typeLine, oracle string, power, toughness int) (*game.Player, uuid.UUID) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.S36CastFaceDown(t, g, name, typeLine, oracle, "morph", power, toughness)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	return me, id
}

func TestD037VoidmageApprenticeCountersATargetSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, id := d037FaceDown(t, g, "Voidmage Apprentice", "Creature — Human Wizard", d037VoidmageApprent, 1, 1)
	life := me.Life
	spell := effectstest.CastCatalogSpell(t, g, "Resupply", "Instant", d037Resupply, nil)
	effectstest.S36TurnUp(t, g, me, id, "U", "U", "C", "C")
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("the countered instant still gained life: %d, want %d", me.Life, life)
	}
	if !me.Graveyard.Contains(spell) {
		t.Error("the countered instant is not in its owner's graveyard")
	}
}
