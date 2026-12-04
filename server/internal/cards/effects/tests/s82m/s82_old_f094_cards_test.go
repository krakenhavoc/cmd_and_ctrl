package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f094_cards_test.go — S82 GAP7 batch f094 (#6479): Alchemy cards of
// Dominaria United, Duskmourn, Eldraine, Kamigawa, Brothers' War and
// Aetherdrift.

const (
	f094WishGoodLuck    = "31f8dd0d-2495-4c37-a103-96f21164bda8"
	f094KnightCounselor = "e792e7d3-43c3-4a99-be04-318af41399b0"
	f094EagerFlameguide = "92fece5c-e370-4dbc-9ce8-86d9c096bd86"
	f094Ethrimik        = "7c48aa73-4576-4a21-ba0f-d5253128ee7c"
	f094HarrowingSwarm  = "068e44dc-578b-4d58-b354-4077bd222e1c"
	f094MangledSoul     = "c4478c23-2690-4a2c-bb34-cb3fe9537793"
	f094UnnaturalSumm   = "831954c6-a16d-47bc-80f8-831003521095"
	f094WelcomeDark     = "c332e88d-5c18-4603-980b-d9b9649dec1c"
	f094CraterousStomp  = "e0aa676e-2a3a-4ed5-93f9-65e53a8fcb96"
)

func TestF094CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f094WishGoodLuck: "Wish Good Luck", f094KnightCounselor: "Benalish Knight-Counselor",
		f094EagerFlameguide: "Eager Flameguide", f094Ethrimik: "Ethrimik, Imagined Fiend",
		f094HarrowingSwarm: "Harrowing Swarm", f094MangledSoul: "Mangled Soulrager",
		f094UnnaturalSumm: "Unnatural Summons", f094WelcomeDark: "Welcome the Darkness",
		f094CraterousStomp: "Craterous Stomp",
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

func TestF094WishGoodLuckMakesFoodATappedTreasureAndAVehicle(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "Wish Good Luck", "Sorcery", f094WishGoodLuck, nil)
	effectstest.PassPriorityAroundTable(t, g)
	var food, treasure, vehicle int
	for _, c := range g.Battlefield.Cards {
		if c.Controller != me.ID || !c.IsToken() {
			continue
		}
		switch c.Name {
		case "Food":
			food++
		case "Treasure":
			treasure++
			if !c.Tapped {
				t.Error("the Treasure entered untapped")
			}
		case "Vehicle":
			vehicle++
			if c.Power != 3 || c.Toughness != 2 {
				t.Errorf("the Vehicle is %d/%d, want 3/2", c.Power, c.Toughness)
			}
		}
	}
	if food != 1 || treasure != 1 || vehicle != 1 {
		t.Errorf("food %d, treasure %d, vehicle %d: want one each", food, treasure, vehicle)
	}
}

func TestF094UnnaturalSummonsCostsOneLessOnlyIfYouWereNotTheStartingPlayerAndManifestsDread(t *testing.T) {
	for _, tc := range []struct {
		starting, paid int
		ok             bool
	}{{0, 2, false}, {0, 3, true}, {1, 2, true}} {
		g, me, top, _ := effectstest.DreadTable(t)
		g.WithWriteLock(func() { g.StartingSeat = tc.starting })
		card := game.Card{Name: "Unnatural Summons", TypeLine: "Sorcery", ManaCost: "{1}{G}{G}", OracleID: f094UnnaturalSumm}
		err := effectstest.SocB19CastWithPool(g, me, card, "G", tc.paid, game.CastSpellParams{})
		if (err == nil) != tc.ok {
			t.Fatalf("starting seat %d, paid %d: err %v, want ok=%v", tc.starting, tc.paid, err, tc.ok)
		}
		if !tc.ok {
			continue
		}
		effectstest.AnswerDread(t, g, me, top)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.RequireManifested(t, g, me, top)
	}
}

func TestF094EthrimikPumpsOthersAndCantAttackOrBlockWhileYouControlAnotherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	eth := effectstest.CastAndResolveCreature(t, g, "Ethrimik, Imagined Fiend", "Legendary Creature — Illusion Beast", f094Ethrimik)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.PowerOf(t, g, bear); got != 3 {
		t.Errorf("the other creature has power %d, want 3", got)
	}
	cantAttack := effectstest.RestrictionsOf(t, g, eth)&game.CantAttackOrBlock == game.CantAttackOrBlock
	if !cantAttack {
		t.Error("Ethrimik can attack or block while you control another creature")
	}
}

func TestF094WelcomeTheDarknessRefusesXZeroAndSetsLifeToX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	card := game.Card{Name: "Welcome the Darkness", TypeLine: "Instant", ManaCost: "{X}{B}", OracleID: f094WelcomeDark}
	if err := effectstest.SocB19CastWithPool(g, me, card, "B", 1, game.CastSpellParams{XValue: 0}); err == nil {
		t.Fatal("cast with X = 0")
	}
	handBefore := me.Hand.Size()
	if err := effectstest.SocB19CastWithPool(g, me, card, "B", 3, game.CastSpellParams{XValue: 2}); err != nil {
		t.Fatalf("cast with X = 2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 2 {
		t.Errorf("life = %d, want 2", me.Life)
	}
	if got := me.Hand.Size() - handBefore; got < 2-1 {
		t.Errorf("hand grew by %d, want at least the 2 drawn (minus the spell cast)", got)
	}
	found := false
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.Name == "Demon" {
			found = true
			if p := effectstest.PowerOf(t, g, c.InstanceID); p != 2 {
				t.Errorf("the Demon has power %d, want 2", p)
			}
		}
	}
	if !found {
		t.Error("no Demon token")
	}
	effectstest.LoseLife(t, g, me, 0)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 5) })
	if me.Life != 2 {
		t.Errorf("life = %d after trying to gain 5, want 2 (can't gain life)", me.Life)
	}
}

func TestF094EagerFlameguideAddsCreatureOnlyManaAndExilesTwoWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	flame := effectstest.CastAndResolveCreature(t, g, "Eager Flameguide", "Enchantment Creature — Raccoon Glimmer", f094EagerFlameguide)
	effectstest.PassPriorityAroundTable(t, g)
	if n := me.ManaPool.Total(); n != 3 {
		t.Errorf("mana pool holds %d, want {C}{C}{C}", n)
	}
	for _, m := range me.ManaPool {
		if len(m.Restrictions) == 0 {
			t.Error("the mana carries no restriction")
		}
	}
	libBefore := me.Library.Size()
	effectstest.KillCreature(t, g, me.ID, flame)
	effectstest.PassPriorityAroundTable(t, g)
	if got := libBefore - me.Library.Size(); got != 2 {
		t.Errorf("library lost %d cards, want 2 exiled", got)
	}
}

func f094Cast(t *testing.T, g *game.Game, me *game.Player, name string, p, tough int) {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Bear", Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF094MangledSoulragerSwitchesEveryCreatureAndItsBoonSwitchesTwelveEntrants(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	old := effectstest.B12Creature(g, me.ID, "Old Bear", "Creature — Bear", 3, 1)
	effectstest.CastAndResolveCreature(t, g, "Mangled Soulrager", "Creature — Spirit", f094MangledSoul)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.PowerOf(t, g, old); p != 1 {
		t.Errorf("the old bear has power %d, want 1 (3/1 switched)", p)
	}
	for i := 0; i < 12; i++ {
		f094Cast(t, g, me, "Bear", 3, 1)
	}
	var switched, plain int
	for _, c := range g.Battlefield.Cards {
		if c.Name != "Bear" {
			continue
		}
		if effectstest.PowerOf(t, g, c.InstanceID) == 1 {
			switched++
		} else {
			plain++
		}
	}
	if switched != 12 || plain != 0 {
		t.Fatalf("after twelve entrants: %d switched, %d not", switched, plain)
	}
	f094Cast(t, g, me, "Bear", 3, 1)
	var after int
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Bear" && effectstest.PowerOf(t, g, c.InstanceID) == 3 {
			after++
		}
	}
	if after != 1 {
		t.Errorf("the thirteenth creature kept 3 power: %d, want 1 (the boon is spent after twelve)", after)
	}
}

func TestF094HarrowingSwarmMakesFaceDownCreaturesCheaperAndGrowWhenTurnedUp(t *testing.T) {
	g, me, top, _ := effectstest.DreadTable(t)
	effectstest.CastCatalogSpell(t, g, "Harrowing Swarm", "Sorcery", f094HarrowingSwarm, nil)
	effectstest.AnswerDread(t, g, me, top)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.RequireManifested(t, g, me, top)
	// Top Bear's mana cost is {1}{G}; {2} less leaves {G}.
	g.WithWriteLock(func() { me.ManaPool.AddMana(effectstest.ManaTokens("G")...) })
	if err := g.PerformSpecialAction(me.ID, top, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up for {G}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindBattlefieldCardForTest(g, top)
	if c == nil || c.FaceDown {
		t.Fatal("the permanent is not face up on the battlefield")
	}
	if c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("+1/+1 counters = %d, want 1", c.Counters[game.CounterPlusOne])
	}
}

func TestF094CraterousStompDamagesOneAndMakesTheOthersCowardsThatCantBlockGiants(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Big Ogre", "Creature — Ogre", 4, 5)
	other := effectstest.B12Creature(g, opp.ID, "Small Ogre", "Creature — Ogre", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Craterous Stomp", "Kindred Instant — Giant", f094CraterousStomp, effectstest.CardRefs(victim))
	effectstest.PassPriorityAroundTable(t, g)
	if d := effectstest.DamageMarkedOn(g, victim); d != 3 {
		t.Errorf("the target has %d damage, want 3", d)
	}
	var coward, victimCoward bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ := g.LookupCardForEffect(other)
		coward = c.HasSubtype("Coward")
		v, _ := g.LookupCardForEffect(victim)
		victimCoward = v.HasSubtype("Coward")
	})
	if !coward {
		t.Error("the other creature did not become a Coward")
	}
	if victimCoward {
		t.Error("the target became a Coward: only each OTHER creature does")
	}
	// The granted rule: the Coward can't block a Giant (or a Warrior), but
	// can block anything else.
	me := g.Seats[0]
	giant := effectstest.B12Creature(g, me.ID, "Hill Giant", "Creature — Giant", 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(giant, opp.ID); err != nil {
		t.Fatalf("declare the Giant: %v", err)
	}
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("declare the Bear: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(other, giant); err == nil {
		t.Error("a Coward blocked a Giant")
	}
	if err := g.DeclareBlocker(other, bear); err != nil {
		t.Errorf("a Coward could not block a Bear: %v", err)
	}
}

func TestF094BenalishKnightCounselorBoonGivesTheNextCreatureSpellACounterOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	knight := effectstest.B12Push(g, me.ID, "Benalish Knight-Counselor", "Creature — Human Knight", f094KnightCounselor, 2, 1)
	elk := effectstest.B12Creature(g, me.ID, "Elk", "Creature — Elk", 3, 3)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttackerDeclWith(game.AttackDeclaration{Attacker: knight, Target: opp.ID, Enlist: elk}, game.DeclareAttackersParams{}); err != nil {
		t.Fatalf("declare with enlist: %v", err)
	}
	g.RunStateChecksForTest()
	for i := 0; i < 32 && !effectstest.StackFullyEmpty(g); i++ {
		if c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceTriggerOrder); c != nil {
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
			continue
		}
		if err := g.PassPriority(); err != nil {
			break
		}
	}
	if n := len(me.Emblems.Cards); n != 1 {
		t.Fatalf("emblem zone holds %d boons, want 1", n)
	}
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	f094Cast(t, g, me, "Bear", 3, 1)
	var withCounter int
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Bear" {
			withCounter += effectstest.CountersOn(g, c.InstanceID, game.CounterPlusOne)
		}
	}
	if withCounter != 1 {
		t.Errorf("the creature spell's creature has %d +1/+1 counters, want 1", withCounter)
	}
	if n := len(me.Emblems.Cards); n != 0 {
		t.Errorf("the boon is still there after it triggered: %d", n)
	}
}
