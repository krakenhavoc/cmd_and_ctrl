package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f030_test.go — S82 gap7 batch f030 (#6479). Each test plays the
// real catalog entry.

const (
	f030WingsteedOracle   = "adc18cdb-fe35-4ca3-82c1-a723b17f8c6f"
	f030MeadowguardOracle = "d42922ba-73e2-459d-8d4e-02ca5759b108"
	f030LineUpOracle      = "cb892a6b-4c5d-49bc-95f9-8c36f7e344fe"
	f030BoneyardOracle    = "2afc161c-f627-4e9e-a70f-badc99415a0b"
	f030KioraOracle       = "6918a8b7-ced8-4f32-8780-69dfc8b9d11b"
	f030ScoutOracle       = "3c11111d-a651-4c7d-ad94-0688d63f6ebb"
	f030HarbingerOracle   = "eb2a99ea-057f-45db-a711-e1de64f501b8"
	f030ScholarOracle     = "97d573c9-e91d-438e-98e0-e0918f8d430c"
	f030CalimOracle       = "7021aaad-549d-48be-996a-f3b439f5c10b"
	f030DesertOracle      = "256b8c23-589e-429d-9e6e-433d55079eb4"
)

// f030Conjured counts the conjured cards named `name` in a zone.
func f030Conjured(z *game.Zone, name string) int {
	n := 0
	if z == nil {
		return 0
	}
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			n++
		}
	}
	return n
}

func TestF030WingsteedTrainerConjuresAPegasusWhenItEntersAndWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.EnterFromHand(t, g, me.ID, "Wingsteed Trainer", "Creature — Human", f030WingsteedOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := f030Conjured(me.Hand, "Stormfront Pegasus"); n != 1 {
		t.Fatalf("%d Pegasus in hand after entering, want 1", n)
	}
	// A second Trainer that has been here since the turn began can attack.
	id := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Wingsteed Trainer", "Creature — Human", f030WingsteedOracle, false)
	effectstest.AttackWith(t, g, opp.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if n := f030Conjured(me.Hand, "Stormfront Pegasus"); n != 2 {
		t.Fatalf("%d Pegasus in hand after attacking, want 2", n)
	}
}

func TestF030BraveMeadowguardConjuresMightOfTheMeekAndGrowsOnItsFirstTargetingEachTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.EnterFromHand(t, g, me.ID, "Brave Meadowguard", "Creature — Mouse Soldier", f030MeadowguardOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := f030Conjured(me.Hand, "Might of the Meek"); n != 1 {
		t.Fatalf("%d Might of the Meek in hand, want 1", n)
	}
	counters := func() int {
		n := 0
		g.ReadSnapshot(func() {
			if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
				n = c.Counters[game.CounterPlusOne]
			}
		})
		return n
	}
	// Valiant: the first time each turn a spell or ability you control targets it.
	for i := 0; i < 2; i++ {
		effectstest.CastCatalogSpell(t, g, "Target Bear", "Instant", "", []game.TargetRef{{Kind: game.TargetCard, ID: id}})
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := counters(); got != 1 {
		t.Fatalf("%d +1/+1 counters after two targetings in one turn, want 1", got)
	}
}

func TestF030YouLineUpTheShotModes(t *testing.T) {
	for mode, want := range map[int]string{0: "Plummet", 1: "Naturalize"} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.CastCatalogSpellWithModes(t, g, "You Line Up the Shot", "Instant", f030LineUpOracle, []int{mode})
		effectstest.PassPriorityAroundTable(t, g)
		if n := f030Conjured(me.Hand, want); n != 1 {
			t.Fatalf("mode %d: %d conjured %s in hand, want 1", mode, n, want)
		}
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hand := me.Hand.Size()
	effectstest.CastCatalogSpellWithModes(t, g, "You Line Up the Shot", "Instant", f030LineUpOracle, []int{2})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Fatalf("warning shot: hand %d -> %d, want a card drawn", hand, me.Hand.Size())
	}
}

func TestF030BoneyardAberrationExilesItselfAndConjuresThreeSkeletonsIntoTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Boneyard Aberration", "Creature — Skeleton Dog", f030BoneyardOracle, false)
	g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(id) })
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, id) {
		t.Fatalf("the Aberration is in %q, want exile", effectstest.ZoneOf(g, id))
	}
	if n := f030Conjured(me.Graveyard, "Reassembling Skeleton"); n != 3 {
		t.Fatalf("%d conjured Reassembling Skeletons in the graveyard, want 3", n)
	}
}

func f030Kiora(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	return g, me, opp, effectstest.PushWalkerForTest(g, me.ID, "Kiora, the Tide's Fury", f030KioraOracle, 4)
}

func TestF030KioraConjuresAKrakenHatchling(t *testing.T) {
	g, me, _, kiora := f030Kiora(t)
	if err := g.ActivateCatalogAbility(me.ID, kiora, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := f030Conjured(me.Hand, "Kraken Hatchling"); n != 1 {
		t.Fatalf("%d Kraken Hatchling in hand, want 1", n)
	}
	if got := effectstest.LoyaltyOf(g, kiora); got != 5 {
		t.Fatalf("loyalty %d, want 5", got)
	}
}

func TestF030KioraUntapsAndShieldsTheTargetBothWays(t *testing.T) {
	g, me, opp, kiora := f030Kiora(t)
	bear := effectstest.B12Push(g, opp.ID, "Bear", "Creature — Bear", "", 2, 2)
	other := effectstest.B12Push(g, opp.ID, "Ogre", "Creature — Ogre", "", 3, 3)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bear {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, kiora, 1, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	tapped := true
	g.ReadSnapshot(func() { tapped = effectstest.FindBattlefieldCardForTest(g, bear).Tapped })
	if tapped {
		t.Fatal("the Bear is still tapped")
	}
	// Damage to the shielded Bear is prevented; so is damage it would deal.
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(other, bear, 5) })
	g.WithWriteLock(func() { _ = g.DealDamageToCreatureForEffect(bear, other, 5) })
	g.RunStateChecksForTest()
	if effectstest.ZoneOf(g, bear) != game.ZoneBattlefield || effectstest.ZoneOf(g, other) != game.ZoneBattlefield {
		t.Fatalf("Bear in %q, Ogre in %q: the damage was not prevented both ways", effectstest.ZoneOf(g, bear), effectstest.ZoneOf(g, other))
	}
}

func TestF030KioraMinusThreeSacrificesAKrakenForAnEightEightToken(t *testing.T) {
	g, me, _, kiora := f030Kiora(t)
	kraken := effectstest.B12Push(g, me.ID, "Kraken Hatchling", "Creature — Kraken", "", 0, 4)
	if err := g.ActivateCatalogAbility(me.ID, kiora, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOwnPermanents(t, g, me.ID, kraken)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ZoneOf(g, kraken) == game.ZoneBattlefield {
		t.Fatal("the Kraken was not sacrificed")
	}
	found := false
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Name == "Kraken" && c.Power == 8 && c.Toughness == 8 {
				found = true
			}
		}
	})
	if !found {
		t.Fatal("no 8/8 Kraken token")
	}
}

func f030Power(g *game.Game, id uuid.UUID) int {
	p := -1
	g.ReadSnapshot(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
			p = c.CurrentPower()
		}
	})
	return p
}

func TestF030ShorelineScoutExilesALandToConjureATropicalIsland(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.HandCardForTest(me, "Test Plains", "Basic Land — Plains", "")
	effectstest.EnterFromHand(t, g, me.ID, "Shoreline Scout", "Creature — Merfolk Scout", f030ScoutOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, land)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, land) {
		t.Fatalf("the land is in %q, want exile", effectstest.ZoneOf(g, land))
	}
	if n := f030Conjured(me.Hand, "Tropical Island"); n != 1 {
		t.Fatalf("%d Tropical Island in hand, want 1", n)
	}
}

func TestF030ShorelineScoutMayDeclineAndOnlyOffersMerfolkAndLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.HandCardForTest(me, "Test Bear", "Creature — Bear", "")
	land := effectstest.HandCardForTest(me, "Test Island", "Basic Land — Island", "")
	effectstest.EnterFromHand(t, g, me.ID, "Shoreline Scout", "Creature — Merfolk Scout", f030ScoutOracle)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatal("not asked")
	}
	offered := map[uuid.UUID]bool{}
	for _, id := range c.ChooseCards {
		offered[id] = true
	}
	if offered[bear] || !offered[land] || c.ChooseMin != 0 || c.ChooseMax != 1 {
		t.Fatalf("offered %v min %d max %d: want the land only, up to one", c.ChooseCards, c.ChooseMin, c.ChooseMax)
	}
	effectstest.AnswerChooseCards(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.InExile(g, land) || f030Conjured(me.Hand, "Tropical Island") != 0 {
		t.Fatal("declining exiled a card or conjured an Island")
	}
}

func TestF030ShorelineScoutGetsPlusOneWhenAnotherMerfolkOrAnIslandEntered(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	scout := effectstest.EnterFromHand(t, g, me.ID, "Shoreline Scout", "Creature — Merfolk Scout", f030ScoutOracle)
	effectstest.PassPriorityAroundTable(t, g) // no Merfolk or land in hand: nothing to ask
	base := f030Power(g, scout)
	effectstest.EnterFromHand(t, g, me.ID, "Test Bear", "Creature — Bear", "")
	if got := f030Power(g, scout); got != base {
		t.Fatalf("power %d after a Bear entered, want %d", got, base)
	}
	effectstest.EnterFromHand(t, g, me.ID, "Test Island", "Basic Land — Island", "")
	if got := f030Power(g, scout); got != base+1 {
		t.Fatalf("power %d after an Island entered, want %d", got, base+1)
	}
}

func TestF030ShorelineScoutIsNotAnotherMerfolkForItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	scout := effectstest.EnterFromHand(t, g, me.ID, "Shoreline Scout", "Creature — Merfolk Scout", f030ScoutOracle)
	effectstest.PassPriorityAroundTable(t, g) // no Merfolk or land in hand: nothing to ask
	base := f030Power(g, scout)
	effectstest.EnterFromHand(t, g, me.ID, "Test Merfolk", "Creature — Merfolk", "")
	if got := f030Power(g, scout); got != base+1 {
		t.Fatalf("power %d after another Merfolk entered, want %d", got, base+1)
	}
}

func TestF030SandcloudHarbingerConjuresThreeDesertsIntoTheTopTenOfEveryLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.EnterFromHand(t, g, me.ID, "Sandcloud Harbinger", "Creature — Elemental Horse", f030HarbingerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p == nil || p.Library == nil {
			continue
		}
		n := p.Library.Size()
		if n < 10 {
			t.Fatalf("%s's library has %d cards, the test needs ten", p.ID, n)
		}
		found := 0
		for i := 0; i < 10; i++ {
			// The top of the library is the last card.
			if c := p.Library.Cards[n-1-i]; c.Conjured && c.Name == "Sunscorched Desert" && c.Owner == p.ID {
				found++
			}
		}
		if found != 3 || f030Conjured(p.Library, "Sunscorched Desert") != 3 {
			t.Fatalf("%s: %d of the top ten are conjured Deserts (%d in all), want 3", p.ID, found, f030Conjured(p.Library, "Sunscorched Desert"))
		}
	}
}

func TestF030SandcloudHarbingerPositionsVaryWithTheKey(t *testing.T) {
	seen := map[string]bool{}
	for k := 0; k < 12; k++ {
		g := effectstest.NewCatalogGame(t)
		g.SetRNGKeyForTest(effectstest.RandomModesKey(byte(k)))
		me := g.Seats[0]
		effectstest.EnterFromHand(t, g, me.ID, "Sandcloud Harbinger", "Creature — Elemental Horse", f030HarbingerOracle)
		effectstest.PassPriorityAroundTable(t, g)
		n := me.Library.Size()
		pos := ""
		for i := 0; i < 10; i++ {
			if me.Library.Cards[n-1-i].Conjured {
				pos += string(rune('a' + i))
			}
		}
		seen[pos] = true
	}
	if len(seen) < 3 {
		t.Fatalf("only %d distinct placements over 12 keys: %v", len(seen), seen)
	}
}

func TestF030SandcloudHarbingerDrawsForWhoeverPlaysADesertAndGainsItsControllerThreeLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	// The Harbinger is the opponent's; I play the Desert.
	effectstest.EnterFromHand(t, g, opp.ID, "Sandcloud Harbinger", "Creature — Elemental Horse", f030HarbingerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	myLife, theirLife := me.Life, opp.Life
	desert := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: desert, Name: "Test Desert", TypeLine: "Land — Desert", Owner: me.ID, Controller: me.ID})
	hand := me.Hand.Size() // with the Desert in it
	me.LandDropsPerTurn++
	if err := g.CastSpell(me.ID, desert, game.CastSpellParams{}); err != nil {
		t.Fatalf("play the Desert: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Fatalf("hand %d -> %d, want the Desert out and a card drawn (net unchanged)", hand, me.Hand.Size())
	}
	if opp.Life != theirLife+3 || me.Life != myLife {
		t.Fatalf("life: mine %d -> %d, the Harbinger's controller %d -> %d, want only theirs +3", myLife, me.Life, theirLife, opp.Life)
	}
	// A land that is not a Desert does nothing.
	theirLife = opp.Life
	plains := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: plains, Name: "Test Plains", TypeLine: "Basic Land — Plains", Owner: me.ID, Controller: me.ID})
	me.LandDropsPerTurn++
	if err := g.CastSpell(me.ID, plains, game.CastSpellParams{}); err != nil {
		t.Fatalf("play the Plains: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != theirLife {
		t.Fatalf("a Plains gained %d life", opp.Life-theirLife)
	}
}

func TestF030ShellfishScholarConjuresThinkTwiceForItselfAndOtherRatsYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.EnterFromHand(t, g, me.ID, "Shellfish Scholar", "Creature — Rat Wizard", f030ScholarOracle)
	effectstest.PassPriorityAroundTable(t, g)
	if n := f030Conjured(me.Graveyard, "Think Twice"); n != 1 {
		t.Fatalf("%d Think Twice after the Scholar entered, want 1", n)
	}
	effectstest.EnterFromHand(t, g, me.ID, "Test Rat", "Creature — Rat", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := f030Conjured(me.Graveyard, "Think Twice"); n != 2 {
		t.Fatalf("%d Think Twice after another Rat entered, want 2", n)
	}
	effectstest.EnterFromHand(t, g, me.ID, "Test Bear", "Creature — Bear", "")
	effectstest.EnterFromHand(t, g, opp.ID, "Their Rat", "Creature — Rat", "")
	effectstest.PassPriorityAroundTable(t, g)
	if n := f030Conjured(me.Graveyard, "Think Twice"); n != 2 {
		t.Fatalf("%d Think Twice after a Bear and an opponent's Rat, want still 2", n)
	}
}

func TestF030ShellfishScholarThresholdDiscountsSpellsCastFromTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	scholar := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Shellfish Scholar", "Creature — Rat Wizard", f030ScholarOracle, false)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	if err := g.ActivateCatalogAbility(me.ID, scholar, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with fewer than seven cards in the graveyard")
	}
	for i := 0; i < 7; i++ {
		effectstest.GraveyardCardOf(g, me, "Filler", "Sorcery", "{1}", "")
	}
	spell := game.Card{Name: "Test Spell", TypeLine: "Sorcery", ManaCost: "{3}{U}", Owner: me.ID, Controller: me.ID}
	price := func(from game.ZoneKind) int {
		base, err := game.ParseCost(spell.ManaCost)
		if err != nil {
			t.Fatal(err)
		}
		out, err := g.ApplyCostModifiers(base, game.CostQuery{Card: spell, Controller: me.ID, FromZone: from})
		if err != nil {
			t.Fatal(err)
		}
		return out.Generic
	}
	if got := price(game.ZoneGraveyard); got != 3 {
		t.Fatalf("before activating: {%d} generic, want 3", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, scholar, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate with seven cards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := price(game.ZoneGraveyard); got != 1 {
		t.Fatalf("from the graveyard: {%d} generic, want 1", got)
	}
	if got := price(game.ZoneHand); got != 3 {
		t.Fatalf("from the hand: {%d} generic, want 3", got)
	}
}

func TestF030CalimBreathTapsDrawsAndReturnsItselfByExilingTwoOthers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	calim := effectstest.HandCardForTest(me, "Calim, Djinn Emperor", "Legendary Creature — Djinn Noble", f030CalimOracle)
	other1 := effectstest.GraveyardCardOf(g, me, "Calim, Djinn Emperor", "Legendary Creature — Djinn Noble", "{3}{U}{U}{U}", f030CalimOracle)
	other2 := effectstest.GraveyardCardOf(g, me, "Calim, Djinn Emperor", "Legendary Creature — Djinn Noble", "{3}{U}{U}{U}", f030CalimOracle)
	bear := effectstest.B12Push(g, opp.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.PayMana(t, g, me, "{U}{U}")
	hand := me.Hand.Size()
	lib := me.Library.Size()
	if err := g.ActivateCatalogAbility(me.ID, calim, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("activate from the hand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, other1, other2)
	effectstest.PassPriorityAroundTable(t, g)
	tapped := false
	g.ReadSnapshot(func() { tapped = effectstest.FindBattlefieldCardForTest(g, bear).Tapped })
	if !tapped {
		t.Fatal("the Bear was not tapped")
	}
	if !effectstest.InExile(g, other1) || !effectstest.InExile(g, other2) {
		t.Fatal("the two other Calims were not exiled")
	}
	if got := effectstest.ZoneOf(g, calim); got != game.ZoneBattlefield {
		t.Fatalf("Calim is in %q, want the battlefield", got)
	}
	g.ReadSnapshot(func() {
		if c := effectstest.FindBattlefieldCardForTest(g, calim); c == nil || !c.Tapped {
			t.Error("Calim did not return tapped")
		}
	})
	// -1 (discarded) +1 draw, and the discard conjured one into the library.
	if me.Hand.Size() != hand-1+1 {
		t.Fatalf("hand %d -> %d, want the discard and a draw", hand, me.Hand.Size())
	}
	if me.Library.Size() != lib-1+1 {
		t.Fatalf("library %d -> %d, want one drawn and one conjured", lib, me.Library.Size())
	}
}

func TestF030CalimDiscardConjuresACopySeventhFromTheTopAndDecliningLeavesItInTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	calim := effectstest.HandCardForTest(me, "Calim, Djinn Emperor", "Legendary Creature — Djinn Noble", f030CalimOracle)
	effectstest.GraveyardCardOf(g, me, "Calim, Djinn Emperor", "Legendary Creature — Djinn Noble", "{3}{U}{U}{U}", f030CalimOracle)
	effectstest.PayMana(t, g, me, "{U}{U}")
	if err := g.ActivateCatalogAbility(me.ID, calim, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate from the hand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// Only one other Calim: no offer, so Calim stays in the graveyard.
	if got := effectstest.ZoneOf(g, calim); got != game.ZoneGraveyard {
		t.Fatalf("Calim is in %q, want the graveyard", got)
	}
	n := me.Library.Size()
	conjuredAt := -1
	for i, c := range me.Library.Cards {
		if c.Conjured && c.Name == "Calim, Djinn Emperor" {
			conjuredAt = n - 1 - i // zero-based from the top
		}
	}
	// The discard trigger resolves first and conjures it seventh from the top
	// (six cards above it); the ability then draws, so it is sixth by now.
	if conjuredAt != 5 {
		t.Fatalf("the conjured Calim has %d cards above it, want 5 (seventh from the top, then one drawn)", conjuredAt)
	}
}
