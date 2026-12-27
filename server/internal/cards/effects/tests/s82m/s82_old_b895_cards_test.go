package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b895_cards_test.go — Limited Edition Alpha's Auras, batch 895, played from the real
// catalog entries (S82 OLD batch 895, #5642).

const (
	b895CursedLandOracle = "0d61239f-28e4-4adb-8f6e-b56e9c8699af"
	b895FarmsteadOracle  = "0d71b157-09a0-4fd4-beb9-103117a784ad"
	b895AnimateOracle    = "2dd7a4dc-902a-4e85-8a3b-c96a898fba86"
	b895FeedbackOracle   = "2ff92886-5c17-47a4-a02b-a97432d9203e"
	b895ConsecrateOracle = "4627691c-4ed4-4add-9cc3-2e019be2f9fd"
	b895LivingOracle     = "4ff9af56-ac18-4966-9e48-183e1ca1c2d0"
	b895KudzuOracle      = "51ca5965-ae39-4e51-8948-9a230a03f906"
	b895LanceOracle      = "5960dd01-6797-4c73-b48a-f637b9c288cc"
	b895WebOracle        = "5aa12aff-db3c-4be5-822b-3afdf536b33e"
)

func TestS82OldB895CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		b895CursedLandOracle: "Cursed Land",
		b895FarmsteadOracle:  "Farmstead",
		b895AnimateOracle:    "Animate Artifact",
		b895FeedbackOracle:   "Feedback",
		b895ConsecrateOracle: "Consecrate Land",
		b895LivingOracle:     "Living Artifact",
		b895KudzuOracle:      "Kudzu",
		b895LanceOracle:      "Lance",
		b895WebOracle:        "Web",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func b895Land(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest",
		Owner: owner, Controller: owner,
	})
}

func TestCursedLandAndFeedbackHurtTheControllerOfWhatTheyEnchantAtTheirUpkeep(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, typeLine string
	}{
		{"Cursed Land", b895CursedLandOracle, "Basic Land — Forest"},
		{"Feedback", b895FeedbackOracle, "Enchantment"},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		host := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Host", TypeLine: tc.typeLine, Owner: opp.ID, Controller: opp.ID,
		})
		effectstest.PushAuraOnLand(t, g, me.ID, tc.name, tc.oracle, host)
		myLife, oppLife := me.Life, opp.Life
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		if opp.Life != oppLife-1 {
			t.Errorf("%s: the host's controller took %d, want 1", tc.name, oppLife-opp.Life)
		}
		if me.Life != myLife {
			t.Errorf("%s: its own controller took %d damage", tc.name, myLife-me.Life)
		}
		// My own upkeep, a turn later, hurts nobody.
		effectstest.AdvanceToUpkeepOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if opp.Life != oppLife-1 || me.Life != myLife {
			t.Errorf("%s: damage on my upkeep (me %d, opp %d)", tc.name, myLife-me.Life, oppLife-opp.Life)
		}
	}
}

func TestLanceAndWebGrantTheirAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.AuraBear(g, me.ID)
	effectstest.PushAuraOnLand(t, g, me.ID, "Lance", b895LanceOracle, bear)
	if !effectstest.HasAbility(effectstest.EffectiveAbilities(t, g, bear), "first strike") {
		t.Error("Lance gave no first strike")
	}
	effectstest.PushAuraOnLand(t, g, me.ID, "Web", b895WebOracle, bear)
	if !effectstest.HasAbility(effectstest.EffectiveAbilities(t, g, bear), "reach") {
		t.Error("Web gave no reach")
	}
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 4 {
		t.Errorf("the Bear is %d/%d, want 2/4", p, tough)
	}
}

func TestConsecrateLandMakesTheLandIndestructibleAndKeepsOtherAurasOff(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := b895Land(g, me.ID)
	effectstest.PushAuraOnLand(t, g, me.ID, "Consecrate Land", b895ConsecrateOracle, land)
	if !effectstest.HasAbility(effectstest.EffectiveAbilities(t, g, land), "indestructible") {
		t.Fatal("the land is not indestructible")
	}
	effectstest.DestroyNow(t, g, land)
	if !g.Battlefield.Contains(land) {
		t.Error("the land was destroyed")
	}
	other := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Cursed Land", TypeLine: "Enchantment — Aura", OracleID: b895CursedLandOracle,
		Owner: me.ID, Controller: me.ID,
	})
	g.WithWriteLock(func() {
		if g.AttachLegalForEffect(other, land) {
			t.Error("another Aura could attach to the Consecrated land")
		}
	})
}

func TestAnimateArtifactMakesAnArtifactACreatureWithItsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Rock", TypeLine: "Artifact", ManaCost: "{3}", Owner: me.ID, Controller: me.ID,
	})
	if g.Battlefield.Contains(rock) {
		c, _ := effectstest.BattlefieldCard(g, rock)
		if c.IsCreature() {
			t.Fatal("the Rock was a creature before the Aura")
		}
	}
	effectstest.PushAuraOnLand(t, g, me.ID, "Animate Artifact", b895AnimateOracle, rock)
	if p, tough := effectstest.PtOf(t, g, rock); p != 3 || tough != 3 {
		t.Errorf("the Rock is %d/%d, want 3/3", p, tough)
	}
	if c, _ := effectstest.BattlefieldCard(g, rock); !c.IsCreature() || !c.IsArtifact() {
		t.Fatalf("the Rock is not an artifact creature (creature %v, artifact %v)", c.IsCreature(), c.IsArtifact())
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(rock, game.CounterPlusOne, 1); err != nil {
			t.Fatal(err)
		}
		g.RecomputeLayersIfStaleLocked()
	})
	if p, tough := effectstest.PtOf(t, g, rock); p != 4 || tough != 4 {
		t.Errorf("with a +1/+1 counter the Rock is %d/%d, want 4/4", p, tough)
	}
}

func TestAnimateArtifactLeavesAnArtifactCreatureAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	golem := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{5}",
		Power: 2, Toughness: 1, Owner: me.ID, Controller: me.ID,
	})
	effectstest.PushAuraOnLand(t, g, me.ID, "Animate Artifact", b895AnimateOracle, golem)
	if p, tough := effectstest.PtOf(t, g, golem); p != 2 || tough != 1 {
		t.Errorf("the Golem is %d/%d, want its own 2/1", p, tough)
	}
}

func TestLivingArtifactCountsDamageToItsControllerAndTurnsCountersIntoLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Rock", TypeLine: "Artifact", Owner: opp.ID, Controller: opp.ID,
	})
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Living Artifact", b895LivingOracle, rock)
	src := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.EmitNoncombatDamage(g, src, me.ID, 3)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, aura); c.Counters["vitality"] != 3 {
		t.Fatalf("the Aura has %d vitality counters, want 3", c.Counters["vitality"])
	}
	// Damage to the artifact's controller is not damage to me.
	effectstest.EmitNoncombatDamage(g, src, opp.ID, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, aura); c.Counters["vitality"] != 3 {
		t.Errorf("damage to the other player changed the counters: %d", c.Counters["vitality"])
	}
	life := me.Life
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+1 {
		t.Errorf("life %d -> %d, want 1 gained", life, me.Life)
	}
	if c, _ := effectstest.BattlefieldCard(g, aura); c.Counters["vitality"] != 2 {
		t.Errorf("the Aura has %d vitality counters, want 2", c.Counters["vitality"])
	}
}

func TestLivingArtifactGainsNothingWithoutCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	rock := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Rock", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID,
	})
	effectstest.PushAuraOnLand(t, g, me.ID, "Living Artifact", b895LivingOracle, rock)
	life := me.Life
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("life %d -> %d with no counters", life, me.Life)
	}
}

func TestFarmsteadOffersTheLandsControllerALifeForWW(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		land := b895Land(g, opp.ID)
		effectstest.PushAuraOnLand(t, g, me.ID, "Farmstead", b895FarmsteadOracle, land)
		myLife, oppLife := me.Life, opp.Life
		effectstest.AdvanceToUpkeepOf(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		if pay {
			effectstest.FloatForTest(g, opp, "WW")
		}
		effectstest.AnswerPayUnless(t, g, opp.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		want := oppLife
		if pay {
			want++
		}
		if opp.Life != want {
			t.Errorf("pay=%v: the land's controller's life %d, want %d", pay, opp.Life, want)
		}
		if me.Life != myLife {
			t.Errorf("pay=%v: the Aura's controller's life changed", pay)
		}
	}
}

func TestKudzuDestroysTheLandItEnchantsWhenTappedAndMayMoveToAnother(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	land := b895Land(g, opp.ID)
	other := b895Land(g, opp.ID)
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Kudzu", b895KudzuOracle, land)
	g.WithWriteLock(func() {
		if err := g.TapTargetForEffect(land); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, other)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the tapped land was not destroyed")
	}
	if !g.Battlefield.Contains(aura) {
		t.Fatal("Kudzu left the battlefield after being moved")
	}
	if !effectstest.AttachedToNow(t, g, aura, other) {
		t.Error("Kudzu is not attached to the land its controller chose")
	}
}

func TestKudzuGoesToTheGraveyardWhenItsLandsControllerDeclinesToMoveIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	land := b895Land(g, opp.ID)
	b895Land(g, opp.ID)
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Kudzu", b895KudzuOracle, land)
	g.WithWriteLock(func() {
		if err := g.TapTargetForEffect(land); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(aura) {
		t.Error("Kudzu stayed on the battlefield attached to nothing")
	}
}
