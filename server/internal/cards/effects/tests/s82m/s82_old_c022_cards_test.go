package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c022_cards_test.go — S82 OLD gap batch c022 (#5590, #5593, #5597,
// #5600, #5606). Every test plays the real catalog entry through the engine.

const (
	oldC022Feast     = "e728a67f-764c-4d4a-81a2-7580ef9d6244"
	oldC022Briarhorn = "fcc7dd32-2198-446c-9144-e50d56ef53ed"
	oldC022Flitter   = "02f8ec49-f490-408b-a76e-58e160a5a5a7"
	oldC022Frozen    = "7101f0ab-89ce-4b13-a5a8-4cabd6c8670d"
	oldC022Hell      = "d0b17b41-bf8e-4ffd-9301-8db745b01112"
	oldC022Hive      = "1aa5df06-a61d-47e8-b12d-34009854d088"
	oldC022Myr       = "7635fb35-7ac8-4e61-8a52-6b0c14cd88b8"
	oldC022Engine    = "288afdb9-708d-4a52-991a-e1b07f62ee99"
	oldC022Tank      = "62a3f892-11cf-4064-8186-381ae0f9aa23"
	oldC022Shard     = "076fa82d-2a62-4590-bff7-69f0d3bee647"
)

func TestOldC022CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC022Feast: "Phosphorescent Feast", oldC022Briarhorn: "Briarhorn", oldC022Flitter: "Marsh Flitter",
		oldC022Frozen: "Frozen Solid", oldC022Hell: "Helldozer", oldC022Hive: "Living Hive",
		oldC022Myr: "Lodestone Myr", oldC022Engine: "Nuisance Engine", oldC022Tank: "Serum Tank",
		oldC022Shard: "Skeleton Shard",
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

func TestOldC022PhosphorescentFeastGainsTwoPerGreenSymbolInTheRevealedCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	hand := func(name, cost string) uuid.UUID {
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Elf", ManaCost: cost, Owner: me.ID, Controller: me.ID})
		return id
	}
	a := hand("Double Green", "{1}{G}{G}")
	b := hand("Hybrid", "{G/W}{W}")
	hand("Left Behind", "{G}{G}{G}")
	land := effectstest.PushCatalogHandCard(me, "Forest", "Basic Land — Forest", "")
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Phosphorescent Feast", "Sorcery", oldC022Feast, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, a, b, land)
	effectstest.PassPriorityAroundTable(t, g)
	if want := life + 2*3; me.Life != want {
		t.Errorf("life is %d, want %d (three green symbols among the revealed cards)", me.Life, want)
	}
}

func TestOldC022PhosphorescentFeastMayRevealNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Green", TypeLine: "Creature — Elf", ManaCost: "{G}{G}", Owner: me.ID, Controller: me.ID})
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Phosphorescent Feast", "Sorcery", oldC022Feast, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("life moved to %d with nothing revealed", me.Life)
	}
}

func TestOldC022BriarhornPumpsATargetCreatureWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	horn := effectstest.B38CastCreature(t, g, "Briarhorn", "Creature — Elemental", oldC022Briarhorn, 3, 3)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AssertKeywords(t, g, horn, "flash")
	if p, th := effectstest.PtOf(t, g, bear); p != 5 || th != 5 {
		t.Errorf("the target is %d/%d, want 5/5", p, th)
	}
	if !g.Battlefield.Contains(horn) {
		t.Error("a hard-cast Briarhorn did not stay")
	}
}

func TestOldC022BriarhornEvokedPumpsAndIsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatMana(t, g, me, "{C}{G}")
	horn := effectstest.CastWithAltCost(t, g, "Briarhorn", "Creature — Elemental", oldC022Briarhorn, "evoke")
	effectstest.PassUntilOnBattlefield(t, g, horn)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, bear)
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(horn) {
		t.Error("an evoked Briarhorn stayed on the battlefield")
	}
	if p, th := effectstest.PtOf(t, g, bear); p != 5 || th != 5 {
		t.Errorf("the target is %d/%d, want 5/5", p, th)
	}
}

func TestOldC022MarshFlitterMakesTwoGoblinsAndSacrificesOneToGrow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	flitter := effectstest.B38CastCreature(t, g, "Marsh Flitter", "Creature — Faerie Rogue", oldC022Flitter, 1, 1)
	if n := effectstest.NamedOnBattlefield(g, "Goblin Rogue", me.ID); n != 2 {
		t.Fatalf("%d Goblin Rogue tokens, want 2", n)
	}
	effectstest.AssertKeywords(t, g, flitter, "flying")
	var goblin uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Goblin Rogue" && c.Controller == me.ID {
			goblin = c.InstanceID
			break
		}
	}
	// Sacrificing the Flitter itself (not a Goblin) is refused.
	if err := effectstest.RavB2Activate(t, g, me.ID, flitter, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{flitter}}); err == nil {
		t.Error("a non-Goblin was sacrificed to the cost")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, flitter, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{goblin}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(goblin) {
		t.Error("the Goblin was not sacrificed")
	}
	if p, th := effectstest.PtOf(t, g, flitter); p != 3 || th != 3 {
		t.Errorf("Marsh Flitter is %d/%d, want 3/3", p, th)
	}
}

func TestOldC022FrozenSolidKeepsTheCreatureTappedAndDestroysItWhenDamaged(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	host := effectstest.B12Creature(g, opp.ID, "Host", "Creature — Bear", 4, 4)
	free := effectstest.B12Creature(g, opp.ID, "Free", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.AuraCast(t, g, "Frozen Solid", oldC022Frozen, host)
	effectstest.TapCard(g, host)
	effectstest.TapCard(g, free)
	effectstest.AdvanceToMainOf(t, g, 1)
	if tapped, _ := effectstest.BattlefieldCardTapped(g, host); !tapped {
		t.Error("the enchanted creature untapped")
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, free); tapped {
		t.Error("an unenchanted creature stayed tapped")
	}
	src := effectstest.B12Creature(g, me.ID, "Pinger", "Creature — Bear", 1, 1)
	effectstest.Damage(t, g, src, host, 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(host) {
		t.Error("the damaged enchanted creature survived Frozen Solid")
	}
}

func TestOldC022HelldozerDestroysALandAndUntapsOnlyForANonbasic(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hell := effectstest.PushCatalogPermanent(g, me.ID, "Helldozer", "Creature — Zombie Giant", oldC022Hell, false)
	basic := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	nonbasic := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Karakas", TypeLine: "Legendary Land"})
	effectstest.RavB2MustActivate(t, g, me.ID, hell, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(basic)}, "B", "B", "B")
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(basic) {
		t.Fatal("the basic land survived")
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, hell); !tapped {
		t.Error("Helldozer untapped after destroying a basic land")
	}
	g.WithWriteLock(func() { _ = g.UntapTargetForEffect(hell) })
	effectstest.RavB2MustActivate(t, g, me.ID, hell, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(nonbasic)}, "B", "B", "B")
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(nonbasic) {
		t.Fatal("the nonbasic land survived")
	}
	if tapped, _ := effectstest.BattlefieldCardTapped(g, hell); tapped {
		t.Error("Helldozer stayed tapped after destroying a nonbasic land")
	}
}

func TestOldC022LivingHiveMakesAnInsectPerCombatDamageToAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	hive := effectstest.B12Push(g, me.ID, "Living Hive", "Creature — Elemental Insect", oldC022Hive, 6, 6)
	effectstest.AssertKeywords(t, g, hive, "trample")
	effectstest.DealCombatDamageToPlayer(g, hive, opp.ID, 4)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.NamedOnBattlefield(g, "Insect", me.ID); n != 4 {
		t.Errorf("%d Insect tokens, want 4", n)
	}
}

func TestOldC022LodestoneMyrTapsArtifactsToGrow(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	myr := effectstest.B12Push(g, me.ID, "Lodestone Myr", "Artifact Creature — Myr", oldC022Myr, 2, 2)
	rock := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AssertKeywords(t, g, myr, "trample")
	if err := effectstest.RavB2Activate(t, g, me.ID, myr, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{bear}}); err == nil {
		t.Error("a nonartifact paid the cost")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, myr, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{rock}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, myr); p != 3 || th != 3 {
		t.Errorf("Lodestone Myr is %d/%d, want 3/3", p, th)
	}
	// It can tap itself too.
	effectstest.RavB2MustActivate(t, g, me.ID, myr, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{myr}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, myr); p != 4 {
		t.Errorf("Lodestone Myr has power %d after tapping itself, want 4", p)
	}
}

func TestOldC022NuisanceEngineMakesAZeroOnePest(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	engine := effectstest.PushCatalogPermanent(g, me.ID, "Nuisance Engine", "Artifact", oldC022Engine, false)
	effectstest.RavB2MustActivate(t, g, me.ID, engine, 0, game.ActivateAbilityParams{}, "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.IsToken() && c.Name == "Pest" && c.Controller == me.ID {
			found = true
			if c.Power != 0 || c.Toughness != 1 || len(c.Colors) != 0 || !c.IsArtifact() || !c.IsCreature() {
				t.Errorf("token is %d/%d %v %q, want a colorless 0/1 artifact creature", c.Power, c.Toughness, c.Colors, c.TypeLine)
			}
		}
	}
	if !found {
		t.Error("no Pest token")
	}
}

func TestOldC022SerumTankChargesOnEveryArtifactAndDrawsForACounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	if opp.ID == me.ID {
		opp = g.Seats[2]
	}
	effectstest.SeedLibrary(me, "A", "B", "C")
	tank := effectstest.CastCatalogSpell(t, g, "Serum Tank", "Artifact", oldC022Tank, nil)
	effectstest.PassPriorityAroundTable(t, g)
	counters := func() int { return effectstest.CounterOnBattlefieldCard(g, tank, game.CounterCharge) }
	if counters() != 1 {
		t.Fatalf("%d charge counters after entering, want 1 (this artifact enters)", counters())
	}
	effectstest.CastCatalogSpell(t, g, "Widget", "Artifact", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Widget", TypeLine: "Artifact"})
	effectstest.PushCatalogPermanent(g, opp.ID, "Their Gizmo", "Artifact", "", false)
	if counters() != 2 {
		t.Fatalf("%d charge counters, want 2 (another artifact entered)", counters())
	}
	hand := me.Hand.Size()
	effectstest.RavB2MustActivate(t, g, me.ID, tank, 0, game.ActivateAbilityParams{}, "C", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 || counters() != 1 {
		t.Errorf("hand %d (want %d), counters %d (want 1)", me.Hand.Size(), hand+1, counters())
	}
}

func TestOldC022SerumTankCannotDrawWithoutACounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tank := effectstest.PushCatalogPermanent(g, me.ID, "Serum Tank", "Artifact", oldC022Tank, false)
	if err := effectstest.RavB2Activate(t, g, me.ID, tank, 0, game.ActivateAbilityParams{}, "C", "C", "C"); err == nil {
		t.Error("activated with no charge counter")
	}
}

func TestOldC022SkeletonShardReturnsAnArtifactCreatureCardForThreeOrForBlack(t *testing.T) {
	for _, mana := range [][]string{{"C", "C", "C"}, {"B"}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		shard := effectstest.PushCatalogPermanent(g, me.ID, "Skeleton Shard", "Artifact", oldC022Shard, false)
		golem := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: golem, Name: "Golem", TypeLine: "Artifact Creature — Golem", Owner: me.ID, Controller: me.ID})
		plain := uuid.New()
		me.Graveyard.PushTop(game.Card{InstanceID: plain, Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
		if err := effectstest.RavB2Activate(t, g, me.ID, shard, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(plain)}, "C", "C", "C"); err == nil {
			t.Fatal("a nonartifact creature card was accepted")
		}
		g.WithWriteLock(func() { _ = g.UntapTargetForEffect(shard) })
		idx := 0
		if len(mana) == 1 {
			idx = 1
		}
		effectstest.RavB2MustActivate(t, g, me.ID, shard, idx, game.ActivateAbilityParams{Targets: effectstest.CardRefs(golem)}, mana...)
		effectstest.PassPriorityAroundTable(t, g)
		if !me.Hand.Contains(golem) {
			t.Errorf("%v: the artifact creature card was not returned to hand", mana)
		}
	}
}
