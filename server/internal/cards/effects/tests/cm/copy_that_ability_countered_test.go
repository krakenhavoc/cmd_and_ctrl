package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Copy that ability" names the ability without targeting it, so an ability
// countered in response is copied as it last existed on the stack (CR 608.2h,
// CR 707.10). Rings of Brighthearth's ruling (2020-11-10): "The triggered
// ability of Rings of Brighthearth and the copy it creates both resolve
// before the ability that caused it to trigger. They resolve even if that
// ability is countered."

// copyAbilityCounter counters the activated ability of `source` on the stack.
func copyAbilityCounter(t *testing.T, g *game.Game, source uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		for id, it := range g.StackMeta {
			if it != nil && it.Kind == game.StackItemActivated && it.SourceCardID == source {
				if err := g.CounterTargetForEffect(id); err != nil {
					t.Fatalf("counter the ability: %v", err)
				}
				return
			}
		}
		t.Fatal("the activated ability is not on the stack")
	})
}

func TestRingsOfBrighthearthCopiesACounteredAbility(t *testing.T) {
	for _, countered := range []bool{false, true} { // false is the control, passes today
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Rings of Brighthearth", "Artifact", effectstest.RingsOfBrighthearthOracle, false)
		monolith := effectstest.PushCatalogPermanent(g, me.ID, "Basalt Monolith", "Artifact", effectstest.AcBasaltMonolithOracle, false)
		effectstest.FloatForTest(g, me, "CCCCC")
		if err := g.ActivateCatalogAbility(me.ID, monolith, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		if countered {
			copyAbilityCounter(t, g, monolith)
		}
		effectstest.PassPriorityAroundTable(t, g)
		pay := effectstest.LatestChoiceOfKind(g, game.PendingChoicePayUnless)
		if pay == nil {
			t.Fatalf("countered %v: the Rings did not offer the {2}", countered)
		}
		if err := g.ResolvePayUnless(pay.ID, me.ID, true); err != nil {
			t.Fatalf("pay {2}: %v", err)
		}
		if n := effectstest.AcCopiesOnStack(g); n != 1 {
			t.Errorf("countered %v: paying {2} made %d copies, want 1", countered, n)
		}
	}
}

// Illusionist's Bracers: "copy that ability", with no payment.
func TestIllusionistsBracersCopiesACounteredAbility(t *testing.T) {
	const bracersOracle = "1d1d78af-7982-419d-b9be-2bf4c149d97d"
	const pyromancerOracle = "29b3cb3e-aeb1-43eb-8095-9f7881aa34bd"
	for _, countered := range []bool{false, true} { // false is the control, passes today
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
		pyro := effectstest.B12Push(g, me.ID, "Prodigal Pyromancer", "Creature — Human Wizard", pyromancerOracle, 1, 1)
		effectstest.PushTestPermanent(g, me.ID, game.Card{
			Name: "Illusionist's Bracers", TypeLine: "Artifact — Equipment", OracleID: bracersOracle,
			AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: pyro},
		})
		life := opp.Life
		if err := g.ActivateCatalogAbility(me.ID, pyro, 0, game.ActivateAbilityParams{
			Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
		}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		want := 2
		if countered {
			copyAbilityCounter(t, g, pyro)
			want = 1
		}
		for i := 0; i < 4 && !effectstest.StackFullyEmpty(g); i++ {
			effectstest.PassPriorityAroundTable(t, g)
			if p := effectstest.CopyPromptFor(g, me.ID); p != nil {
				if err := g.ResolvePickTarget(p.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
					t.Fatalf("keep the copy's target: %v", err)
				}
			}
		}
		if got := life - opp.Life; got != want {
			t.Errorf("countered %v: %d damage, want %d", countered, got, want)
		}
	}
}

// The record travels with a clone (undo) and with a restore taken while the
// Rings' question is open.
func TestTheRecordOfACounteredAbilityIsClonedAndRestored(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Rings of Brighthearth", "Artifact", effectstest.RingsOfBrighthearthOracle, false)
	monolith := effectstest.PushCatalogPermanent(g, me.ID, "Basalt Monolith", "Artifact", effectstest.AcBasaltMonolithOracle, false)
	effectstest.FloatForTest(g, me, "CCCCC")
	if err := g.ActivateCatalogAbility(me.ID, monolith, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	copyAbilityCounter(t, g, monolith)
	effectstest.PassPriorityAroundTable(t, g)
	for name, table := range map[string]*game.Game{"clone": g.Clone(), "restore": effectstest.RestoreRoundTrip(t, g, true)} {
		pay := effectstest.LatestChoiceOfKind(table, game.PendingChoicePayUnless)
		if pay == nil {
			t.Fatalf("%s: the {2} is not offered", name)
		}
		if err := table.ResolvePayUnless(pay.ID, table.Seats[0].ID, true); err != nil {
			t.Fatalf("%s: pay {2}: %v", name, err)
		}
		if n := effectstest.AcCopiesOnStack(table); n != 1 {
			t.Errorf("%s: %d copies, want 1", name, n)
		}
	}
}

// Agrus Kos: "If you do, copy that ability for each other creature you control
// that ability could target."
func TestAgrusKosCopiesACounteredAbilityForEachOtherCreature(t *testing.T) {
	const agrusOracle, pyromancerOracle = "3d19823a-dbb8-4384-81f4-5c6818b7f46d", "29b3cb3e-aeb1-43eb-8095-9f7881aa34bd"
	for _, countered := range []bool{false, true} { // false is the control
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		agrus := effectstest.B12Push(g, me.ID, "Agrus Kos, Eternal Soldier", "Legendary Creature — Spirit Soldier", agrusOracle, 3, 4)
		wall := effectstest.B12Creature(g, me.ID, "Wall", "Creature — Wall", 0, 5)
		pyro := effectstest.B12Push(g, me.ID, "Prodigal Pyromancer", "Creature — Human Wizard", pyromancerOracle, 1, 2)
		if err := g.ActivateCatalogAbility(me.ID, pyro, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(agrus)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		want := 1
		if countered {
			copyAbilityCounter(t, g, pyro)
			want = 0
		}
		for i := 0; i < 8 && !effectstest.HasPayUnlessFor(g, me.ID); i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		effectstest.B10AddMana(me, "C", "W")
		effectstest.AnswerPayUnless(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.FindCardAnywhere(t, g, agrus).DamageMarked; got != want {
			t.Errorf("countered %v: Agrus Kos has %d damage, want %d", countered, got, want)
		}
		for name, id := range map[string]uuid.UUID{"the Wall": wall, "the Pyromancer": pyro} {
			if got := effectstest.FindCardAnywhere(t, g, id).DamageMarked; got != 1 {
				t.Errorf("countered %v: %s has %d damage, want 1 from its copy", countered, name, got)
			}
		}
	}
}

// Repeated Reverberation: "copy that spell or ability twice", through a
// delayed trigger's body.
func TestRepeatedReverberationCopiesACounteredLoyaltyAbilityTwice(t *testing.T) {
	g, me, _ := effectstest.SpendTable(t)
	chandra := effectstest.GuffbChandra(g, me.ID)
	effectstest.CastCatalogSpell(t, g, "Repeated Reverberation", "Instant", effectstest.GuffbReverbOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(me.ID, chandra, effectstest.GuffbChandraAddRR, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	before := me.ManaPool.Total()
	copyAbilityCounter(t, g, chandra)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.ManaPool.Total() - before; got != 4 {
		t.Errorf("%d mana from the two copies, want 4", got)
	}
}

// Sunken Palace: "copy that spell or ability", named by the payload rather
// than by an event.
func TestSunkenPalaceCopiesACounteredAbility(t *testing.T) {
	const palaceOracle, looterOracle = "c098c507-5154-423a-a70b-f6dfd4959cf6", "test-copy-that-ability-looter"
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: looterOracle, Name: "Test Adept", Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{U}: You gain 1 life.", Cost: effects.ManaCost("{U}"), Effect: effects.Do(effects.GainLife{Amount: 1}),
		}},
	})
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	palace := effectstest.PushCatalogPermanent(g, me.ID, "Sunken Palace", "Land — Cave", palaceOracle, false)
	adept := effectstest.B12Push(g, me.ID, "Test Adept", "Creature — Human Wizard", looterOracle, 1, 1)
	var yard []uuid.UUID
	for i := 0; i < 7; i++ {
		id := uuid.New()
		yard = append(yard, id)
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: "Spent", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	effectstest.FloatMana(t, g, me, "{C}{U}")
	if err := g.ActivateManaAbility(me.ID, palace, 1, game.ManaAbilityParams{ExileIDs: yard}); err != nil {
		t.Fatalf("activate the Palace: %v", err)
	}
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, adept, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the Adept: %v", err)
	}
	copyAbilityCounter(t, g, adept)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Life - life; got != 1 {
		t.Errorf("gained %d life, want 1 from the copy", got)
	}
}

// Lithoform Engine: "Copy target activated or triggered ability you control."
// It targets the ability, so one countered in response is not copied (CR
// 608.2b), even though it is remembered for a card that doesn't target it.
func TestLithoformEngineDoesNotCopyACounteredAbility(t *testing.T) {
	for _, countered := range []bool{false, true} { // false is the control
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		engine := effectstest.PushCatalogPermanent(g, me.ID, "Lithoform Engine", "Legendary Artifact", effectstest.LithoformEngineOracle, false)
		monolith := effectstest.PushCatalogPermanent(g, me.ID, "Basalt Monolith", "Artifact", effectstest.AcBasaltMonolithOracle, false)
		effectstest.FloatForTest(g, me, "CCCCC")
		if err := g.ActivateCatalogAbility(me.ID, monolith, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate the Monolith: %v", err)
		}
		target := effectstest.AcItemOnStack(g, "{3}").ID
		if err := g.ActivateCatalogAbility(me.ID, engine, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(target)}); err != nil {
			t.Fatalf("activate the Engine: %v", err)
		}
		want := 1
		if countered {
			copyAbilityCounter(t, g, monolith)
			want = 0
		}
		// The Engine's ability is on top: resolve only it.
		made := 0
		for i := 0; i < 4 && made == 0; i++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
			made = effectstest.AcCopiesOnStack(g)
		}
		if made != want {
			t.Errorf("countered %v: the Engine made %d copies, want %d", countered, made, want)
		}
		g.WithWriteLock(func() {
			if err := g.CopyAbilityForEffect(target, me.ID, false); countered && err != game.ErrCardNotFound {
				t.Errorf("CopyAbilityForEffect found the countered ability: %v", err)
			}
		})
	}
}

// "This ability can't be copied" holds for one that was countered: Gogo's own.
func TestACounteredUncopyableAbilityIsNotCopied(t *testing.T) {
	const oracle = "test-copy-that-ability-uncopyable"
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: oracle, Name: "Test Mimic", Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{0}: You gain 1 life. This ability can't be copied.", Uncopyable: true, Effect: effects.Do(effects.GainLife{Amount: 1}),
		}},
	})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mimic := effectstest.B12Push(g, me.ID, "Test Mimic", "Creature — Shapeshifter", oracle, 1, 1)
	if err := g.ActivateCatalogAbility(me.ID, mimic, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	id := effectstest.AcItemOnStack(g, "{0}").ID
	copyAbilityCounter(t, g, mimic)
	g.WithWriteLock(func() {
		if err := g.CopyLastKnownAbilityForEffect(id, me.ID, false); err != nil {
			t.Fatalf("copy: %v", err)
		}
	})
	if n := effectstest.AcCopiesOnStack(g); n != 0 {
		t.Errorf("%d copies of an ability that can't be copied", n)
	}
}
