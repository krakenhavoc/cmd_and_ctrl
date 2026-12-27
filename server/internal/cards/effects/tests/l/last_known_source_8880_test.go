package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8880: an ability that counts something on its own source uses the source
// as it last existed on the battlefield once it has gone (CR 608.2h). Each
// test puts the ability on the stack, returns the source to its owner's
// hand in response, and reads what the ability then did.

func lk8880Leave(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.BounceToHandForEffect(id); err != nil {
			t.Fatalf("bounce: %v", err)
		}
	})
	if effectstest.BattlefieldHas(g, id) {
		t.Fatal("the source is still on the battlefield")
	}
}

func lk8880Permanent(t *testing.T, g *game.Game, who uuid.UUID, name, oracle, typeLine, kind string, n int) uuid.UUID {
	t.Helper()
	id := effectstest.PushPermanentForTest(g, who, name, oracle, typeLine)
	if err := g.AddCounter(id, kind, n); err != nil {
		t.Fatalf("counters on %s: %v", name, err)
	}
	return id
}

// lk8880TopOfLibrary puts a card on top of a player's library.
func lk8880TopOfLibrary(p *game.Player, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
	p.Library.PushTop(c)
	return c.InstanceID
}

func lk8880Activate(t *testing.T, g *game.Game, who, id uuid.UUID, ability int, targets ...game.TargetRef) {
	t.Helper()
	if err := g.ActivateCatalogAbility(who, id, ability, game.ActivateAbilityParams{Targets: targets, Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
}

const (
	lk8880Ring       = "3aa83ed2-f48b-4ce6-a614-2c54ddf50538"
	lk8880Market     = "21338b71-37f5-4121-9b84-565025ebcd17"
	lk8880Smokestack = "fda61506-ed79-47fd-badd-639185297913"
	lk8880Thunder    = "b8020a8b-557b-465d-865d-b59fecd7abc1"
	lk8880Palantir   = "7798a4d9-1c1d-48e6-b9a2-ecd6aec1efa7"
	lk8880Velomachus = "43832745-5d7d-4957-8e30-2072ad012564"
	lk8880Nissa      = "fdb96b5c-ecac-4db3-8b9a-24f824149f91"
	lk8880Tyranno    = "9cfac390-4638-4654-8b50-65c0f0886b18"
	lk8880Gau        = "9e96d12b-8381-4706-8089-3521aa2b5422"
	lk8880Legolas    = "5e99497f-7c73-49ae-88b3-78d5d74ba9ea"
	lk8880Bess       = "df72b5d6-6f9e-4d6b-acf6-7dec4ff35468"
	lk8880Mott       = "5a970742-687f-49ed-8822-e2953f4530b6"
	lk8880Moment     = "8a5259cc-224d-4748-b764-63ad0e4e02f1"
	lk8880Scroll     = "f2c7adde-492b-4585-8385-42d7e0d6e914"
	lk8880Anax       = "eea6ba94-8755-45c0-94ea-cde68e4a1e7c"
	lk8880Alien      = "7c854a07-e031-458e-a335-9c31865020b8"
	lk8880Paradox    = "2fff8441-1f5a-423b-ab98-93016266f5c5"
)

func TestTheOneRingRemovedInResponseStillDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ring := lk8880Permanent(t, g, me.ID, "The One Ring", lk8880Ring, "Legendary Artifact", "burden", 2)
	lk8880Activate(t, g, me.ID, ring, 0)
	lk8880Leave(t, g, ring)
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want 2: one for each burden counter it had, and none added", got)
	}
}

func TestTheOneRingThatCameBackTakesNoCounterFromTheOldAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ring := lk8880Permanent(t, g, me.ID, "The One Ring", lk8880Ring, "Legendary Artifact", "burden", 2)
	lk8880Activate(t, g, me.ID, ring, 0)
	lk8880Leave(t, g, ring)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, ring); err != nil {
		t.Fatalf("return: %v", err)
	}
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
	if n := effectstest.CountersOn(g, ring, "burden"); n != 0 {
		t.Errorf("the new Ring has %d burden counters, want 0 (CR 400.7)", n)
	}
}

func TestTheOneRingRemovedInResponseStillCostsLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	ring := lk8880Permanent(t, g, me.ID, "The One Ring", lk8880Ring, "Legendary Artifact", "burden", 3)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	lk8880Leave(t, g, ring)
	life := me.Life
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - me.Life; got != 3 {
		t.Errorf("lost %d life, want 3", got)
	}
}

func TestBlackMarketRemovedInResponseStillAddsItsMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	market := lk8880Permanent(t, g, me.ID, "Black Market", lk8880Market, "Enchantment", game.CounterCharge, 3)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	lk8880Leave(t, g, market)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, m := range me.ManaPool {
		if m.Color == "B" {
			n += max(m.Count, 1)
		}
	}
	if n != 3 {
		t.Errorf("%d black mana, want 3", n)
	}
}

func TestSmokestackRemovedInResponseStillAsksForItsSacrifices(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	stack := lk8880Permanent(t, g, g.Seats[0].ID, "Smokestack", lk8880Smokestack, "Artifact", "soot", 2)
	for range 4 {
		effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	lk8880Leave(t, g, stack)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCards(g, opp.ID)
	if p == nil {
		t.Fatal("the upkeep player was not asked to sacrifice")
	}
	if p.Count != 2 {
		t.Errorf("asked for %d, want 2", p.Count)
	}
}

func TestThreefoldThunderhulkRemovedInResponseStillMakesItsGnomes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hulk := effectstest.PushDiesCreatureForTest(g, me.ID, "Threefold Thunderhulk", lk8880Thunder, "Artifact Creature — Gnome", 0, 0)
	if err := g.AddCounter(hulk, game.CounterPlusOne, 3); err != nil {
		t.Fatal(err)
	}
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, hulk)
	lk8880Leave(t, g, hulk)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountTokensControlled(g, me.ID, "Gnome"); n != 3 {
		t.Errorf("%d Gnomes, want 3 (the 2023-11-10 ruling)", n)
	}
}

func TestPalantirRemovedInResponseStillMills(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedLibrary(me, "A", "B", "C", "D")
	orb := lk8880Permanent(t, g, me.ID, "Palantír of Orthanc", lk8880Palantir, "Legendary Artifact", "influence", 2)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target asked")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); err != nil {
		t.Fatal(err)
	}
	lk8880Leave(t, g, orb)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerScryKeepAll(t, g, me.ID)
	ask := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceConfirm, opp.ID)
	if ask == nil {
		t.Fatal("the opponent was not asked")
	}
	yard := me.Graveyard.Size()
	if err := g.ResolveConfirm(ask.ID, opp.ID, false); err != nil {
		t.Fatal(err)
	}
	if got := me.Graveyard.Size() - yard; got != 2 {
		t.Errorf("milled %d, want 2", got)
	}
}

func TestVelomachusRemovedInResponseStillOffersASpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dragon := effectstest.PushDiesCreatureForTest(g, me.ID, "Velomachus Lorehold", lk8880Velomachus, "Legendary Creature — Elder Dragon", 5, 5)
	spell := lk8880TopOfLibrary(me, game.Card{Name: "Six Drop", TypeLine: "Sorcery", ManaCost: "{4}{R}{R}"})
	if err := g.AddCounter(dragon, game.CounterPlusOne, 1); err != nil {
		t.Fatal(err)
	}
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, dragon)
	lk8880Leave(t, g, dragon)
	effectstest.PassPriorityAroundTable(t, g)
	// Mana value 6: legal only for the power 6 it had with its counter.
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, spell)
}

func TestNissaRemovedInResponseStillPutsACreatureOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	nissa := effectstest.PushWalkerForTest(g, me.ID, "Nissa, Steward of Elements", lk8880Nissa, 4)
	bear := lk8880TopOfLibrary(me, game.Card{Name: "Three Bear", TypeLine: "Creature — Bear", ManaCost: "{2}{G}", Power: 3, Toughness: 3})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	lk8880Activate(t, g, me.ID, nissa, 1)
	lk8880Leave(t, g, nissa)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCards(g, me.ID)
	if p == nil || !effectstest.HasID(p.ChooseCards, bear) {
		t.Errorf("a mana value 3 creature was not offered by a Nissa that had 4 loyalty: %+v", p)
	}
}

func TestRavenousTyrannosaurusRemovedInResponseStillDealsDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rex := effectstest.PushDiesCreatureForTest(g, me.ID, "Ravenous Tyrannosaurus", lk8880Tyranno, "Creature — Dinosaur", 6, 6)
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
	if err := g.AddCounter(rex, game.CounterPlusOne, 3); err != nil {
		t.Fatal(err)
	}
	effectstest.DeclareAttack(t, g, opp.ID, rex)
	effectstest.PickCard(t, g, me.ID, victim)
	lk8880Leave(t, g, rex)
	life := opp.Life
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, victim) {
		t.Error("the target survived")
	}
	if got := life - opp.Life; got != 7 {
		t.Errorf("its controller took %d excess damage, want 7 of its power 9", got)
	}
}

func TestGauRemovedInResponseStillDealsDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gau := effectstest.PushDiesCreatureForTest(g, me.ID, "Gau, Feral Youth", lk8880Gau, "Legendary Creature — Human Berserker", 2, 2)
	if err := g.AddCounter(gau, game.CounterPlusOne, 1); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	dead := effectstest.PushGraveyardCardForTest(me, "Dead")
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, dead); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	lk8880Leave(t, g, gau)
	life := opp.Life
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - opp.Life; got != 3 {
		t.Errorf("each opponent took %d, want 3", got)
	}
}

func TestLegolasRemovedInResponseStillDealsDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	legolas := effectstest.PushDiesCreatureForTest(g, me.ID, "Legolas, Master Archer", lk8880Legolas, "Legendary Creature — Elf Archer", 2, 4)
	aimed := effectstest.PushVanillaCreature(g, opp.ID, "Aimed At", 5, 5)
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, []game.TargetRef{{Kind: game.TargetCard, ID: aimed}})
	effectstest.PickCard(t, g, me.ID, victim)
	lk8880Leave(t, g, legolas)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, victim) {
		t.Error("Legolas's trigger dealt no damage once he had gone")
	}
}

func TestBessRemovedInResponseStillPumps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bess := effectstest.PushDiesCreatureForTest(g, me.ID, "Bess, Soul Nourisher", lk8880Bess, "Legendary Creature — Human Citizen", 1, 1)
	small := effectstest.PushVanillaCreature(g, me.ID, "Small", 1, 1)
	if err := g.AddCounter(bess, game.CounterPlusOne, 3); err != nil {
		t.Fatal(err)
	}
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, bess)
	lk8880Leave(t, g, bess)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, small); p != 4 || tough != 4 {
		t.Errorf("the 1/1 is %d/%d, want 4/4", p, tough)
	}
}

func TestWilfredMottRemovedInResponseStillLooks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	mott := lk8880Permanent(t, g, me.ID, "Wilfred Mott", lk8880Mott, "Creature — Human Soldier", game.CounterTime, 2)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, mott).Toughness = 4 })
	bear := lk8880TopOfLibrary(me, game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	lk8880Leave(t, g, mott)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChooseCards(g, me.ID)
	if p == nil || !effectstest.HasID(p.ChooseCards, bear) {
		t.Errorf("the top cards were not looked at: %+v", p)
	}
}

func TestTheMomentRemovedInResponseStillDestroys(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	moment := lk8880Permanent(t, g, me.ID, "The Moment", lk8880Moment, "Legendary Artifact", game.CounterTime, 2)
	small := effectstest.PushCatalogPermanent(g, opp.ID, "Two Drop", "Artifact", "", false)
	big := effectstest.PushCatalogPermanent(g, opp.ID, "Three Drop", "Artifact", "", false)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, small).ManaCost = "{2}"
		effectstest.FindBattlefieldCardForTest(g, big).ManaCost = "{3}"
	})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	lk8880Activate(t, g, me.ID, moment, 1)
	lk8880Leave(t, g, moment)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.BattlefieldHas(g, small) {
		t.Error("the mana value 2 artifact survived a Moment that had two counters")
	}
	if !effectstest.BattlefieldHas(g, big) {
		t.Error("the mana value 3 artifact was destroyed")
	}
}

func TestScrollOfTheMastersRemovedInResponseStillPumps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	scroll := lk8880Permanent(t, g, me.ID, "Scroll of the Masters", lk8880Scroll, "Artifact", game.CounterLore, 3)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	lk8880Activate(t, g, me.ID, scroll, 0, game.TargetRef{Kind: game.TargetCard, ID: bear})
	lk8880Leave(t, g, scroll)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 5 || tough != 5 {
		t.Errorf("the Bear is %d/%d, want 5/5", p, tough)
	}
}

func TestTriumphOfAnaxRemovedInResponseStillPumps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	saga := effectstest.CastCatalogSpell(t, g, "The Triumph of Anax", "Enchantment — Saga", lk8880Anax, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickCard(t, g, me.ID, bear)
	lk8880Leave(t, g, saga)
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, bear); p != 3 {
		t.Errorf("the Bear has power %d, want 3 from a Saga that had one lore counter", p)
	}
}

func TestAlienInvasionRemovedInResponseStillGrowsTheAlien(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	inv := lk8880Permanent(t, g, me.ID, "Alien Invasion", lk8880Alien, "Enchantment", "invasion", 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	lk8880Leave(t, g, inv)
	effectstest.PassPriorityAroundTable(t, g)
	aliens := effectstest.TokensNamed(g, "Alien")
	if len(aliens) != 1 {
		t.Fatalf("%d Aliens, want 1", len(aliens))
	}
	if n := aliens[0].Counters[game.CounterPlusOne]; n != 2 {
		t.Errorf("the Alien has %d counters, want 2", n)
	}
}

func TestParadoxZoneRemovedInResponseStillGrowsTheFractal(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	zone := lk8880Permanent(t, g, me.ID, "Paradox Zone", lk8880Paradox, "Enchantment", "growth", 3)
	effectstest.AdvanceToEndStepOf(t, g, 0)
	lk8880Leave(t, g, zone)
	effectstest.PassPriorityAroundTable(t, g)
	fractals := effectstest.TokensNamed(g, "Fractal")
	if len(fractals) != 1 {
		t.Fatalf("%d Fractals, want 1 (a 0/0 with no counters dies)", len(fractals))
	}
	if n := fractals[0].Counters[game.CounterPlusOne]; n != 3 {
		t.Errorf("the Fractal has %d counters, want 3: a Zone that has gone can't be doubled", n)
	}
}
