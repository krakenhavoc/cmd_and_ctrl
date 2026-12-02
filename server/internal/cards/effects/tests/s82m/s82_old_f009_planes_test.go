package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f009_planes_test.go — Planechase Anthology planes, gap7 batch f009 (#6479, S82).

var (
	f009Otaria  = effectstest.PlaneFixture{Oracle: "29e3371d-aa41-46a9-921a-96565be47eff", Name: "Otaria", TypeLine: "Plane — Dominaria"}
	f009Raven   = effectstest.PlaneFixture{Oracle: "b53e06af-be18-4f75-9dd0-7494ec867b13", Name: "Raven's Run", TypeLine: "Plane — Shadowmoor"}
	f009Sanctum = effectstest.PlaneFixture{Oracle: "f0c8ce35-b627-485c-bd64-d7eae47b8efa", Name: "Sanctum of Serra", TypeLine: "Plane — Serra's Realm"}
	f009Shiv    = effectstest.PlaneFixture{Oracle: "70edae19-e278-401d-9772-508bd66320a6", Name: "Shiv", TypeLine: "Plane — Dominaria"}
)

func f009Chaos(t *testing.T, g *game.Game, roller uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
}

func f009Blank(t *testing.T, g *game.Game, roller uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: roller, Sides: 6, PlanarFace: game.PlanarFaceBlank})
	})
}

func f009Registered(t *testing.T, planes ...effectstest.PlaneFixture) {
	t.Helper()
	for _, p := range planes {
		spec, ok := effects.Lookup(p.Oracle)
		if !ok {
			t.Errorf("%s is not registered", p.Name)
			continue
		}
		if spec.Name != p.Name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", p.Name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF009OtariaGivesInstantsAndSorceriesFlashbackToTheirOwners(t *testing.T) {
	f009Registered(t, f009Otaria)
	g, _ := effectstest.NewPlaneGame(t, f009Otaria)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.OpponentOf(g)
	bolt := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Draw", "Sorcery")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == bolt {
				me.Graveyard.Cards[i].ManaCost = "{1}{U}"
			}
		}
	})
	bear := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Bear", "Creature — Bear")
	theirs := effectstest.PushGraveyardCardWithTypeLineID(opp, "Their Sorcery", "Sorcery")
	effectstest.FloatMana(t, g, me, "{C}{U}")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "flashback"}); err == nil {
		t.Error("a creature card was cast with flashback")
	}
	if err := g.CastSpell(opp.ID, theirs, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "flashback"}); err == nil {
		t.Error("an opponent cast a flashback spell on the planar controller's turn at sorcery speed")
	}
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "flashback"}); err != nil {
		t.Fatalf("flashback cast of a sorcery card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bolt) {
		t.Error("a flashed-back spell was not exiled as it resolved")
	}
}

func TestF009OtariaOpponentsOwnGraveyardHasFlashbackOnTheirTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f009Otaria)
	effectstest.AdvanceToMain(t, g)
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.AdvanceToMain(t, g)
	card := effectstest.PushGraveyardCardWithTypeLineID(next, "Their Sorcery", "Sorcery")
	effectstest.FloatMana(t, g, next, "{C}")
	if err := g.CastSpell(next.ID, card, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "flashback"}); err != nil {
		t.Fatalf("a player could not flash back their own card: %v", err)
	}
}

func TestF009OtariaChaosTakesAnExtraTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f009Otaria)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f009Blank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ExtraTurns) != 0 {
		t.Fatal("a blank took an extra turn")
	}
	f009Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ExtraTurns) != 1 {
		t.Fatalf("%d extra turns queued after chaos, want 1", len(g.ExtraTurns))
	}
}

func TestF009RavensRunGivesWitherAndPutsThreeSizesOfCounter(t *testing.T) {
	f009Registered(t, f009Raven)
	g, _ := effectstest.NewPlaneGame(t, f009Raven)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	a := effectstest.B12Creature(g, me.ID, "Ox A", "Creature — Ox", 5, 5)
	b := effectstest.B12Creature(g, opp.ID, "Ox B", "Creature — Ox", 5, 5)
	c := effectstest.B12Creature(g, opp.ID, "Ox C", "Creature — Ox", 5, 5)
	g.BumpLayerVersionForTest()
	for _, id := range []uuid.UUID{a, b, c} {
		if card := effectstest.TmtB1Card(t, g, id); !game.HasKeyword(&card, "wither") {
			t.Errorf("%s has no wither", card.Name)
		}
	}
	f009Blank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	f009Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, a)
	effectstest.AnswerPickTarget(t, g, b)
	effectstest.AnswerPickTarget(t, g, c)
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]int{a: 1, b: 2, c: 3} {
		if got := effectstest.CounterOnBattlefieldCard(g, id, game.CounterMinusOne); got != want {
			t.Errorf("a creature has %d -1/-1 counters, want %d", got, want)
		}
	}
}

func TestF009SanctumOfSerraDestroysNonlandsOnTheWayOutAndResetsLife(t *testing.T) {
	f009Registered(t, f009Sanctum)
	g, _ := effectstest.NewPlaneGame(t, f009Sanctum)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Life = 7
	f009Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 20 {
		t.Errorf("life %d after the chaos ability, want 20", me.Life)
	}
	me.Life = 30
	f009Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMayChoice(t, g, me.ID, false)
	if me.Life != 30 {
		t.Errorf("life %d after declining, want 30", me.Life)
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	land := effectstest.PushVanillaCreature(g, me.ID, "Not Destroyed", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == land {
				g.Battlefield.Cards[i].TypeLine = "Land"
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 0, 0
			}
		}
	})
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, bear); ok {
		t.Error("a nonland permanent survived planeswalking away")
	}
	if _, ok := effectstest.BattlefieldCard(g, land); !ok {
		t.Error("a land was destroyed")
	}
}

func TestF009ShivGivesFirebreathingAndChaosMakesADragon(t *testing.T) {
	f009Registered(t, f009Shiv)
	g, _ := effectstest.NewPlaneGame(t, f009Shiv)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.BumpLayerVersionForTest()
	effectstest.FloatMana(t, g, me, "{R}")
	if err := g.ActivateCatalogAbility(me.ID, bear, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("a creature could not activate the granted firebreathing: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.MkmMPPT(t, g, bear); p != 3 {
		t.Errorf("power %d after one {R}, want 3", p)
	}
	f009Blank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, me.ID, "Dragon"); n != 0 {
		t.Fatal("a blank made a Dragon")
	}
	f009Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Dragon" && c.Controller == me.ID && c.IsToken() {
			found = c.CurrentPower() == 5 && c.CurrentToughness() == 5 && c.HasColor("R") && game.HasKeyword(&c, "flying")
		}
	}
	if !found {
		t.Error("no 5/5 red flying Dragon token")
	}
}

var f009Prahv = effectstest.PlaneFixture{Oracle: "34a31865-b701-4ce1-8912-29fc41ecdda3", Name: "Prahv", TypeLine: "Plane — Ravnica"}

func TestF009PrahvCastingStopsAttackingAndAttackingStopsCasting(t *testing.T) {
	f009Registered(t, f009Prahv)
	g, _ := effectstest.NewPlaneGame(t, f009Prahv)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	g.BumpLayerVersionForTest()
	effectstest.AssertRestrictions(t, g, bear, 0)
	spell := effectstest.PushHandCardWithManaCost(me, "Cheap Instant", "Instant", "{C}")
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.BumpLayerVersionForTest()
	effectstest.AssertRestrictions(t, g, bear, game.CantAttack)
	effectstest.AssertRestrictions(t, g, theirs, 0)
}

func TestF009PrahvAttackingStopsCasting(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f009Prahv)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.BumpLayerVersionForTest()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	spell := effectstest.PushHandCardWithManaCost(me, "Cheap Instant", "Instant", "{C}")
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the planar controller cast a spell after attacking")
	}
}

func TestF009PrahvChaosGainsLifeForCardsInHand(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f009Prahv)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	life, hand := me.Life, len(me.Hand.Cards)
	f009Chaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+hand {
		t.Errorf("life %d, want %d", me.Life, life+hand)
	}
}
