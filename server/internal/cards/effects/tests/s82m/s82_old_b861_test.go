package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b861_test.go — The Dark, "Other creatures, +1/+1 and other
// counters", batch 861 (#5638). Every test plays the real catalog entry
// through the engine.

const (
	o861BogRats    = "035d61a9-5ca2-4275-b8df-fcfa9f5c1b31"
	o861Istvan     = "44e855a4-95f9-4515-a868-a8ad7a2db751"
	o861Lurker     = "4aedbbaf-b6ae-4bf0-84eb-31b0b28cfdfa"
	o861People     = "66e7a760-2b2f-4af9-983c-300c657beaaf"
	o861Slug       = "77af5e31-ac4d-4112-9138-e12abb5ce144"
	o861Fasting    = "0d787c6b-ab82-42c5-b840-8f3a09af30ac"
	o861Armor      = "7a32b0d1-d9dc-4d24-ae60-3f3a0e18ec03"
	o861Necropolis = "c84adca4-19dd-432d-a363-e98d3b699af8"
)

func TestS82OldB861EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{o861BogRats, o861Istvan, o861Lurker, o861People, o861Slug, o861Fasting, o861Armor, o861Necropolis} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func TestS82OldB861BogRatsCantBeBlockedByWalls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rats := effectstest.B12Push(g, me.ID, "Bog Rats", "Creature — Rat", o861BogRats, 1, 1)
	wall := effectstest.B12Creature(g, opp.ID, "Their Wall", "Creature — Wall", 0, 4)
	if err := effectstest.PorBlock(t, g, rats, opp.ID, wall); err == nil {
		t.Error("a Wall blocked Bog Rats")
	}
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	rats = effectstest.B12Push(g, me.ID, "Bog Rats", "Creature — Rat", o861BogRats, 1, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	if err := effectstest.PorBlock(t, g, rats, opp.ID, bear); err != nil {
		t.Errorf("a non-Wall couldn't block Bog Rats: %v", err)
	}
}

func TestS82OldB861UncleIstvanTakesNoDamageFromCreaturesOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	uncle := effectstest.B12Push(g, me.ID, "Uncle Istvan", "Creature — Human", o861Istvan, 1, 3)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	effectstest.Pr6Damage(t, g, ogre, uncle, 5)
	if !g.Battlefield.Contains(uncle) || effectstest.Pr6Marked(g, uncle) != 0 {
		t.Errorf("creature damage was not prevented (marked %d)", effectstest.Pr6Marked(g, uncle))
	}
	bolt := effectstest.B12Permanent(g, opp.ID, "Pit Trap", "Artifact")
	effectstest.Pr6Damage(t, g, bolt, uncle, 3)
	if g.Battlefield.Contains(uncle) {
		t.Error("damage from a noncreature source was prevented too")
	}
}

func TestS82OldB861PeopleOfTheWoodsToughnessIsYourForests(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	people := effectstest.B12Push(g, me.ID, "People of the Woods", "Creature — Human", o861People, 1, 0)
	if p, tough := effectstest.PtOf(t, g, people); p != 1 || tough != 0 {
		t.Fatalf("with no Forests it is %d/%d, want 1/0", p, tough)
	}
}

func TestS82OldB861PeopleOfTheWoodsCountsOnlyYourForests(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	people := effectstest.B12Push(g, me.ID, "People of the Woods", "Creature — Human", o861People, 1, 1)
	for range 3 {
		effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	}
	effectstest.B12Permanent(g, me.ID, "Island", "Basic Land — Island")
	effectstest.B12Permanent(g, opp.ID, "Forest", "Basic Land — Forest")
	if p, tough := effectstest.PtOf(t, g, people); p != 1 || tough != 3 {
		t.Errorf("with three of my Forests it is %d/%d, want 1/3", p, tough)
	}
}

func TestS82OldB861LurkerIsBarredToSpellsUntilItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1-g.Turn.ActiveSeat]
	lurker := effectstest.B12Push(g, me.ID, "Lurker", "Creature — Beast", o861Lurker, 2, 3)
	bolt := func() error {
		id := uuid.New()
		opp.Hand.PushTop(game.Card{InstanceID: id, Name: "Lightning Bolt", TypeLine: "Instant", OracleID: effectstest.LightningBoltOracle,
			ManaCost: "{R}", Owner: opp.ID, Controller: opp.ID})
		effectstest.FloatForTest(g, opp, "R")
		return g.CastSpell(opp.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(lurker)})
	}
	if err := bolt(); err == nil {
		t.Fatal("a spell targeted a Lurker that has not attacked or blocked")
	}
	effectstest.DeclareAttack(t, g, opp.ID, lurker)
	if err := bolt(); err != nil {
		t.Errorf("a spell could not target a Lurker that attacked: %v", err)
	}
}

func TestS82OldB861LivingArmorPutsItsTargetsManaValueInToughnessCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	armor := effectstest.B12Push(g, me.ID, "Living Armor", "Artifact", o861Armor, 0, 0)
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Big Bear", TypeLine: "Creature — Bear", ManaCost: "{3}{G}",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	effectstest.ApaActivate(t, g, me, armor, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(armor) {
		t.Error("Living Armor was not sacrificed")
	}
	if n := effectstest.CounterOn(g, bear, "+0/+1"); n != 4 {
		t.Errorf("the creature has %d +0/+1 counters, want 4 (its mana value)", n)
	}
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 6 {
		t.Errorf("the creature is %d/%d, want 2/6", p, tough)
	}
}

func TestS82OldB861NecropolisGrowsByTheExiledCardsManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	necro := effectstest.B12Push(g, me.ID, "Necropolis", "Artifact Creature — Wall", o861Necropolis, 0, 1)
	dead := effectstest.GraveyardCardOf(g, me, "Dead Giant", "Creature — Giant", "{4}{R}", "")
	effectstest.GraveyardCardOf(g, me, "Dead Spell", "Sorcery", "{2}", "")
	effectstest.ApaActivate(t, g, me, necro, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{dead}})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterOn(g, necro, "+0/+1"); n != 5 {
		t.Errorf("Necropolis has %d +0/+1 counters, want 5", n)
	}
	if p, tough := effectstest.PtOf(t, g, necro); p != 0 || tough != 6 {
		t.Errorf("Necropolis is %d/%d, want 0/6", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, necro, "defender") {
		t.Error("Necropolis lost defender")
	}
}

func o861SlugBlocks(t *testing.T, pay bool) (g *game.Game, slug, bear uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	slug = effectstest.B12Push(g, opp.ID, "Spitting Slug", "Creature — Slug", o861Slug, 2, 4)
	bear = effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(slug, bear); err != nil {
		t.Fatalf("block: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassUntilChoice(t, g, game.PendingChoicePayUnless)
	effectstest.FloatForTest(g, opp, "GG")
	effectstest.AnswerPayUnless(t, g, opp.ID, pay)
	effectstest.PassPriorityAroundTable(t, g)
	return g, slug, bear
}

func TestS82OldB861SpittingSlugPaidKeepsFirstStrikeForItself(t *testing.T) {
	g, slug, bear := o861SlugBlocks(t, true)
	if !effectstest.HasEffectiveKeyword(t, g, slug, "first strike") {
		t.Error("the Slug did not gain first strike after the payment")
	}
	if effectstest.HasEffectiveKeyword(t, g, bear, "first strike") {
		t.Error("the attacker gained first strike although the cost was paid")
	}
}

func TestS82OldB861SpittingSlugUnpaidGivesFirstStrikeToItsOpponent(t *testing.T) {
	g, slug, bear := o861SlugBlocks(t, false)
	if effectstest.HasEffectiveKeyword(t, g, slug, "first strike") {
		t.Error("the Slug gained first strike without paying")
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "first strike") {
		t.Error("the creature blocked by the Slug did not gain first strike")
	}
}

func o861UpkeepWithFasting(t *testing.T, hunger int) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	fasting := effectstest.B12Push(g, me.ID, "Fasting", "Enchantment", o861Fasting, 0, 0)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == fasting {
				g.Battlefield.Cards[i].Counters = map[string]int{"hunger": hunger}
			}
		}
	})
	effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, fasting
}

func TestS82OldB861FastingAddsAHungerCounterEachUpkeep(t *testing.T) {
	g, _, fasting := o861UpkeepWithFasting(t, 2)
	if n := effectstest.CounterOn(g, fasting, "hunger"); n != 3 || !g.Battlefield.Contains(fasting) {
		t.Errorf("hunger counters = %d, on battlefield = %v; want 3 and still here", n, g.Battlefield.Contains(fasting))
	}
}

func TestS82OldB861FastingDestroysItselfWithTheFifthCounter(t *testing.T) {
	g, _, fasting := o861UpkeepWithFasting(t, 4)
	if g.Battlefield.Contains(fasting) {
		t.Error("Fasting survived its fifth hunger counter")
	}
}

func TestS82OldB861FastingMayBeSkippedForTwoLife(t *testing.T) {
	for _, skip := range []bool{true, false} {
		g, me, fasting := o861UpkeepWithFasting(t, 0)
		life, hand := me.Life, me.Hand.Size()
		for i := 0; i < 6 && g.Turn.Step != game.StepPrecombatMain; i++ {
			if c := effectstest.PendingOfKind(g, game.PendingChoiceOptionalReplacement); c != nil {
				if err := g.ResolveOptionalReplacement(c.ID, c.Chooser, skip); err != nil {
					t.Fatal(err)
				}
				continue
			}
			if _, err := g.AdvanceStep(); err != nil {
				t.Fatal(err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
		if skip {
			if me.Hand.Size() != hand || me.Life != life+2 || !g.Battlefield.Contains(fasting) {
				t.Errorf("skip: hand %d→%d life %d→%d on battlefield %v", hand, me.Hand.Size(), life, me.Life, g.Battlefield.Contains(fasting))
			}
		} else if me.Hand.Size() != hand+1 || me.Life != life || g.Battlefield.Contains(fasting) {
			t.Errorf("decline: hand %d→%d life %d→%d on battlefield %v; drawing must destroy Fasting", hand, me.Hand.Size(), life, me.Life, g.Battlefield.Contains(fasting))
		}
	}
}
