package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f053_test.go — Unknown Event, S82 gap7 batch f053 (#6479). Each
// test plays the real catalog entry.

const (
	f053BramOracle     = "dca99e27-9581-41f0-8769-03e37641febe"
	f053FalconOracle   = "4739459e-b0b0-42bd-a7be-7a27185011d9"
	f053BringerOracle  = "4128e107-34b3-4636-ab52-0c69fd6cad14"
	f053BurnOracle     = "24c90595-e5e9-4e27-acd0-661b27afad88"
	f053CGIOracle      = "14ddc8a6-479e-46db-804b-9849b309eb65"
	f053CallUpOracle   = "2f55eccf-39d6-471f-805a-f4206fecc4e8"
	f053CatOvenOracle  = "6b30e368-a22b-46c8-8b81-8b2bf1718e1f"
	f053CatchUpOracle  = "2246853a-4626-4d2e-bb18-88277f8c9b69"
	f053ChancellorOrcl = "1260e17d-0a78-47e3-b1a6-5c1abe2a456a"
	f053CharDogOracle  = "660ef596-8a2d-4c66-a9d5-264401980244"
	f053GameBallOracle = "876c9620-216c-45dd-b8a6-b9e0cba63e3d"
	f053EmrakulOracle  = "4e7a8817-1a66-45c3-ade9-eac79b40b89f"
)

func TestF053EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f053BramOracle: "Bram, Baguette Brawler", f053FalconOracle: "Brave Falconhawk",
		f053BringerOracle: "Bringer of Green Zenith's Twilight", f053BurnOracle: "Burn the Phyresis",
		f053CGIOracle: "CGI Fight Sequence", f053CallUpOracle: "Call Up Emrakul to Help",
		f053CatOvenOracle: "Cat Oven", f053CatchUpOracle: "Catch-Up Mechanic",
		f053ChancellorOrcl: "Chancellor of the Mulligan", f053CharDogOracle: "Char-Dog",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// f053Cast puts a card in the seat's hand and casts it.
func f053Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func f053Counters(t *testing.T, g *game.Game, id uuid.UUID, kind string) int {
	t.Helper()
	return effectstest.GaLayered(t, g, id).Counters[kind]
}

// --- Char-Dog ---------------------------------------------------------------

func TestF053CharDogDealsFourToATargetAndTwoToYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "R", "R", "R")
	before, mine := effectstest.LifeOf(g, opp.ID), effectstest.LifeOf(g, me.ID)
	id := f053Cast(t, g, me, game.Card{Name: "Char-Dog", TypeLine: "Artifact Creature — Dog Food", ManaCost: "{2}{R}", OracleID: f053CharDogOracle, Power: 1, Toughness: 1}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != before-4 {
		t.Errorf("target's life = %d, want %d", got, before-4)
	}
	if got := effectstest.LifeOf(g, me.ID); got != mine-2 {
		t.Errorf("your life = %d, want %d", got, mine-2)
	}
	if !g.Battlefield.Contains(id) {
		t.Error("Char-Dog did not stay on the battlefield")
	}
}

func TestF053CharDogSacrificesItselfToGainThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	dog := effectstest.B12Push(g, me.ID, "Char-Dog", "Artifact Creature — Dog Food", f053CharDogOracle, 1, 1)
	if err := g.ActivateCatalogAbility(me.ID, dog, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated without {G}")
	}
	effectstest.B10AddMana(me, "G")
	before := effectstest.LifeOf(g, me.ID)
	if err := g.ActivateCatalogAbility(me.ID, dog, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(dog) {
		t.Error("Char-Dog was not sacrificed")
	}
	if got := effectstest.LifeOf(g, me.ID); got != before+3 {
		t.Errorf("life = %d, want %d", got, before+3)
	}
}

// --- Cat Oven ---------------------------------------------------------------

func TestF053CatOvenMakesAFoodThenTurnsFoodIntoACatAndADrain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "R")
	oven := f053Cast(t, g, me, game.Card{Name: "Cat Oven", TypeLine: "Artifact", ManaCost: "{1}", OracleID: f053CatOvenOracle}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	var foods []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.HasSubtype("Food") {
			foods = append(foods, c.InstanceID)
		}
	}
	if len(foods) != 1 {
		t.Fatalf("Foods after entering = %d, want 1", len(foods))
	}
	// Refused without a Food to sacrifice.
	if err := g.ActivateCatalogAbility(me.ID, oven, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated without sacrificing a Food")
	}
	oppLife, myLife := effectstest.LifeOf(g, opp.ID), effectstest.LifeOf(g, me.ID)
	if err := g.ActivateCatalogAbility(me.ID, oven, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: foods}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(foods[0]) {
		t.Error("the Food was not sacrificed")
	}
	cats := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.HasSubtype("Cat") && c.IsToken() {
			cats++
		}
	}
	if cats != 1 {
		t.Errorf("Cat tokens = %d, want 1", cats)
	}
	if got := effectstest.LifeOf(g, opp.ID); got != oppLife-1 {
		t.Errorf("opponent life = %d, want %d", got, oppLife-1)
	}
	if got := effectstest.LifeOf(g, me.ID); got != myLife+1 {
		t.Errorf("your life = %d, want %d", got, myLife+1)
	}
}

// --- Burn the Phyresis and Poison Tolerance ---------------------------------

func TestF053BurnThePhyresisDealsThreeAndRaisesThePoisonLimit(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "R", "R", "R")
	before := effectstest.LifeOf(g, opp.ID)
	f053Cast(t, g, me, game.Card{Name: "Burn the Phyresis", TypeLine: "Enchantment", ManaCost: "{2}{R}", OracleID: f053BurnOracle}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != before-3 {
		t.Errorf("life = %d, want %d", got, before-3)
	}
	// Eleven poison counters is survivable with +2; twelve is not.
	if err := g.AddPlayerCounter(me.ID, game.CounterPoison, 11); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if me.Eliminated {
		t.Fatal("lost at 11 poison counters with Poison Tolerance +2")
	}
	if err := g.AddPlayerCounter(me.ID, game.CounterPoison, 1); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if !me.Eliminated {
		t.Error("still alive at 12 poison counters with Poison Tolerance +2")
	}
	// The opponent has no tolerance: ten is lethal for them.
	if err := g.AddPlayerCounter(opp.ID, game.CounterPoison, 10); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if !opp.Eliminated {
		t.Error("an opponent without Poison Tolerance survived ten poison counters")
	}
}

// --- Bringer of Green Zenith's Twilight -------------------------------------

func TestF053BringerEntersWithXCountersAndDoublesFromFive(t *testing.T) {
	for _, tc := range []struct {
		x, want int
	}{{2, 2}, {4, 4}, {5, 10}, {6, 12}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		mana := []string{"G", "G"}
		for i := 0; i < tc.x; i++ {
			mana = append(mana, "G")
		}
		effectstest.B10AddMana(me, mana...)
		id := f053Cast(t, g, me, game.Card{Name: "Bringer of Green Zenith's Twilight", TypeLine: "Creature — Phyrexian Bringer", ManaCost: "{X}{G}{G}", OracleID: f053BringerOracle, Power: 2, Toughness: 2},
			game.CastSpellParams{Strict: true, XValue: tc.x})
		effectstest.PassPriorityAroundTable(t, g)
		if got := f053Counters(t, g, id, game.CounterPlusOne); got != tc.want {
			t.Errorf("X=%d: +1/+1 counters = %d, want %d", tc.x, got, tc.want)
		}
	}
}

func TestF053BringerWUBRGFixesXAtFive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "W", "U", "B", "R", "G")
	// Whatever X the caster announces, the alternative cost makes it 5.
	id := f053Cast(t, g, me, game.Card{Name: "Bringer of Green Zenith's Twilight", TypeLine: "Creature — Phyrexian Bringer", ManaCost: "{X}{G}{G}", OracleID: f053BringerOracle, Power: 2, Toughness: 2},
		game.CastSpellParams{Strict: true, AlternativeCost: "wubrg", XValue: 0})
	effectstest.PassPriorityAroundTable(t, g)
	if got := f053Counters(t, g, id, game.CounterPlusOne); got != 10 {
		t.Errorf("+1/+1 counters = %d, want 10 (X is 5, twice as many)", got)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("mana left = %d, want 0", me.ManaPool.Total())
	}
}

func TestF053BringerShufflesItselfIntoItsOwnersLibraryWhenItDies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12Push(g, me.ID, "Bringer of Green Zenith's Twilight", "Creature — Phyrexian Bringer", f053BringerOracle, 2, 2)
	libBefore := me.Library.Size()
	effectstest.KillCreature(t, g, me.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.CardInZone(me.Graveyard, id); ok {
		t.Error("Bringer is still in the graveyard")
	}
	if _, ok := effectstest.CardInZone(me.Library, id); !ok {
		t.Error("Bringer was not shuffled into its owner's library")
	}
	if me.Library.Size() != libBefore+1 {
		t.Errorf("library = %d, want %d", me.Library.Size(), libBefore+1)
	}
}

// --- Bram, Baguette Brawler -------------------------------------------------

func TestF053BramMakesNoncreatureFoodsEquipment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "W", "W")
	f053Cast(t, g, me, game.Card{Name: "Bram, Baguette Brawler", TypeLine: "Legendary Creature — Human Peasant", ManaCost: "{1}{W}", OracleID: f053BramOracle, Power: 2, Toughness: 2}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	var food uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.HasSubtype("Food") {
			food = c.InstanceID
		}
	}
	if food == uuid.Nil {
		t.Fatal("Bram made no Food")
	}
	if !effectstest.GaLayered(t, g, food).HasSubtype("Equipment") {
		t.Error("the Food is not an Equipment")
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { effectstest.FillPool(me, 1) })
	effectstest.BeEquip(t, g, me.ID, food, bear, "Equip {1}")
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("equipped Bear is %d/%d, want 3/3", p, tough)
	}
	// An opponent's Food is not an Equipment.
	theirs := effectstest.B12Permanent(g, opp.ID, "Food", "Artifact — Food")
	if effectstest.GaLayered(t, g, theirs).HasSubtype("Equipment") {
		t.Error("an opponent's Food became an Equipment")
	}
	// A Food that is a creature is left alone.
	animated := effectstest.B12Push(g, me.ID, "Food Golem", "Artifact Creature — Food Golem", "", 1, 1)
	if effectstest.GaLayered(t, g, animated).HasSubtype("Equipment") {
		t.Error("a Food creature became an Equipment")
	}
}

// --- Brave Falconhawk -------------------------------------------------------

func f053Balls(g *game.Game, owner uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.OracleID == f053GameBallOracle {
			out = append(out, c)
		}
	}
	return out
}

func TestF053FalconhawkMakesAContestedGameBallTokenAndGrowsByItsPointCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "W", "W", "W", "W")
	hawk := f053Cast(t, g, me, game.Card{Name: "Brave Falconhawk", TypeLine: "Creature — Bird", ManaCost: "{3}{W}", OracleID: f053FalconOracle, Power: 3, Toughness: 3}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	balls := f053Balls(g, me.ID)
	if len(balls) != 1 || !balls[0].IsToken() {
		t.Fatalf("Contested Game Balls = %+v, want one token", balls)
	}
	// The token is the card's own: it carries the catalog's abilities.
	if _, ok := effects.Lookup(balls[0].OracleID); !ok {
		t.Error("the token has no catalog entry")
	}
	// Two point counters on the Ball, then attack: two +1/+1 counters.
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(balls[0].InstanceID, "point", 2); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.Unsick(g, hawk)
	effectstest.DeclareAttack(t, g, opp.ID, hawk)
	effectstest.PassPriorityAroundTable(t, g)
	if got := f053Counters(t, g, hawk, game.CounterPlusOne); got != 2 {
		t.Errorf("+1/+1 counters = %d, want 2", got)
	}
}

func TestF053FalconhawkDoesNothingWithoutAContestedGameBall(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	hawk := effectstest.B12Push(g, me.ID, "Brave Falconhawk", "Creature — Bird", f053FalconOracle, 3, 3)
	effectstest.DeclareAttack(t, g, opp.ID, hawk)
	if n := effectstest.TriggersOnStackFrom(g, hawk); n != 0 {
		t.Errorf("triggers on the stack = %d, want 0 (no Contested Game Ball)", n)
	}
}

// --- CGI Fight Sequence -----------------------------------------------------

func TestF053CGIFightsACreatureOfTheDefendingPlayerOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Permanent(g, me.ID, "CGI Fight Sequence", "Enchantment")
	g.WithWriteLock(func() {
		g.Battlefield.Cards[len(g.Battlefield.Cards)-1].OracleID = f053CGIOracle
	})
	brute := effectstest.B12Creature(g, me.ID, "Brute", "Creature — Ogre", 4, 4)
	defender := effectstest.B12Creature(g, opp.ID, "Defender", "Creature — Wall", 0, 3)
	bystander := effectstest.B12Creature(g, third.ID, "Bystander", "Creature — Wall", 0, 3)
	effectstest.DeclareAttack(t, g, opp.ID, brute)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no target prompt for the attack trigger")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: brute, Slot: 0}); err != nil {
		t.Fatalf("the attacking creature: %v", err)
	}
	pick = effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt for the second target")
	}
	// A creature of a player who is not being attacked is refused.
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: bystander, Slot: 1}); err == nil {
		t.Fatal("a creature of a player who is not defending was accepted")
	}
	if err := g.ResolvePickTarget(pick.ID, me.ID, game.TargetRef{Kind: game.TargetCard, ID: defender, Slot: 1}); err != nil {
		t.Fatalf("the defending player's creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(defender) {
		t.Error("the defending player's Wall survived a 4-power fight")
	}
	if !g.Battlefield.Contains(bystander) {
		t.Error("the bystander's creature was affected")
	}
}

func TestF053CGISacrificesItselfUnlessYouSacrificeATreasureToken(t *testing.T) {
	for _, withTreasure := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		cgi := effectstest.B12Push(g, me.ID, "CGI Fight Sequence", "Enchantment", f053CGIOracle, 0, 0)
		var treasure uuid.UUID
		if withTreasure {
			g.WithWriteLock(func() { _ = g.CreateTokenForEffect(me.ID, effects.TreasureToken(), 1) })
			for _, c := range g.Battlefield.Cards {
				if c.Controller == me.ID && c.HasSubtype("Treasure") {
					treasure = c.InstanceID
				}
			}
		}
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		if withTreasure {
			effectstest.AnswerOptionPick(t, g, me.ID, 0)
			effectstest.AnswerChooseCards(t, g, me.ID, treasure)
			effectstest.PassPriorityAroundTable(t, g)
			if !g.Battlefield.Contains(cgi) {
				t.Error("CGI Fight Sequence was sacrificed after paying a Treasure")
			}
			if g.Battlefield.Contains(treasure) {
				t.Error("the Treasure token was not sacrificed")
			}
		} else if g.Battlefield.Contains(cgi) {
			t.Error("CGI Fight Sequence survived with no Treasure token to sacrifice")
		}
	}
}

// --- Call Up Emrakul to Help ------------------------------------------------

func TestF053CallUpEmrakulExilesAndMakesAScion(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	effectstest.B10AddMana(me, "C", "C", "C", "C", "C", "C", "C")
	f053Cast(t, g, me, game.Card{Name: "Call Up Emrakul to Help", TypeLine: "Instant", ManaCost: "{7}", OracleID: f053CallUpOracle},
		game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(victim)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the target was not exiled")
	}
	scions := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.HasSubtype("Eldrazi") && c.HasSubtype("Scion") && c.IsToken() {
			scions++
		}
		if c.OracleID == f053EmrakulOracle {
			t.Error("an unkicked cast made Emrakul")
		}
	}
	if scions != 1 {
		t.Errorf("Eldrazi Scion tokens = %d, want 1", scions)
	}
}

func TestF053CallUpEmrakulKickedMakesATokenCopyOfEmrakulInstead(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	mana := make([]string, 13)
	for i := range mana {
		mana[i] = "C"
	}
	effectstest.B10AddMana(me, mana...)
	f053Cast(t, g, me, game.Card{Name: "Call Up Emrakul to Help", TypeLine: "Instant", ManaCost: "{7}", OracleID: f053CallUpOracle},
		game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(victim), OptionalCosts: []int{0}})
	effectstest.PassPriorityAroundTable(t, g)
	var emrakul *game.Card
	for i := range g.Battlefield.Cards {
		c := g.Battlefield.Cards[i]
		if c.Controller == me.ID && c.OracleID == f053EmrakulOracle {
			emrakul = &c
		}
		if c.Controller == me.ID && c.HasSubtype("Scion") {
			t.Error("a kicked cast also made a Scion")
		}
	}
	if emrakul == nil || !emrakul.IsToken() {
		t.Fatalf("no token copy of Emrakul, the Promised End: %+v", emrakul)
	}
	if p, tough := effectstest.EffectivePTOf(t, g, emrakul.InstanceID); p != 13 || tough != 13 {
		t.Errorf("the copy is %d/%d, want 13/13", p, tough)
	}
}

// --- Catch-Up Mechanic ------------------------------------------------------

func f053CastCatchUp(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.B10AddMana(me, "W", "W", "W", "W", "W")
	f053Cast(t, g, me, game.Card{Name: "Catch-Up Mechanic", TypeLine: "Creature — Human Artificer", ManaCost: "{4}{W}", OracleID: f053CatchUpOracle, Power: 4, Toughness: 4}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF053CatchUpMechanicChoosesOneWhenLifeIsClose(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	// An artifact in the top five.
	var artifact uuid.UUID
	g.WithWriteLock(func() {
		artifact = effectstest.SeedTopOfLibrary(me, game.Card{Name: "Rock", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	})
	libBefore := me.Library.Size()
	f053CastCatchUp(t, g, me)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt")
	}
	if c.ModeMin != 1 || c.ModeMax != 1 {
		t.Errorf("modes to choose = %d..%d, want exactly one", c.ModeMin, c.ModeMax)
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{2}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if ch := effectstest.ChooseCardsChoiceFor(g, me.ID); ch != nil {
		effectstest.AnswerChooseCards(t, g, me.ID, artifact)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if !me.Hand.Contains(artifact) {
		t.Error("the artifact from the top five did not reach the hand")
	}
	if me.Library.Size() != libBefore-1 {
		t.Errorf("library = %d, want %d", me.Library.Size(), libBefore-1)
	}
}

func TestF053CatchUpMechanicChoosesAnyNumberWhenAnOpponentLeadsByFive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	rock := effectstest.PushGraveyardPermanent(me, "Rock", "Artifact", "{1}")
	g.WithWriteLock(func() { opp.Life = me.Life + 5 })
	f053CastCatchUp(t, g, me)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt")
	}
	if c.ModeMax != 3 {
		t.Fatalf("modes to choose up to = %d, want 3", c.ModeMax)
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{0, 1}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	for _, target := range []game.TargetRef{
		{Kind: game.TargetCard, ID: bear, Mode: 0},
		{Kind: game.TargetCard, ID: rock, Mode: 1},
	} {
		pick := effectstest.LatestPickTarget(g, me.ID)
		if pick == nil {
			t.Fatalf("no target prompt for mode %d", target.Mode)
		}
		if err := g.ResolvePickTarget(pick.ID, me.ID, target); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := f053Counters(t, g, bear, game.CounterPlusOne); got != 2 {
		t.Errorf("Bear's +1/+1 counters = %d, want 2", got)
	}
	if !me.Hand.Contains(rock) {
		t.Error("the artifact card was not returned to hand")
	}
}

// --- Chancellor of the Mulligan ---------------------------------------------

func TestF053ChancellorDrawsThreeThenTargetPlayersMulligan(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B10AddMana(me, "C", "C", "C", "C", "C", "C", "C")
	myHand := me.Hand.Size()
	oppHand, oppLib := opp.Hand.Size(), opp.Library.Size()
	f053Cast(t, g, me, game.Card{Name: "Chancellor of the Mulligan", TypeLine: "Artifact Creature — Phyrexian Construct", ManaCost: "{7}", OracleID: f053ChancellorOrcl, Power: 7, Toughness: 7}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size(); got != myHand+3 {
		t.Fatalf("hand after the draw = %d, want %d", got, myHand+3)
	}
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt for the mulligan's targets")
	}
	if err := g.ResolvePickTargets(pick.ID, me.ID, []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.ChooseCardsChoiceFor(g, opp.ID)
	if ch == nil {
		t.Fatal("the mulliganing player was not asked for a card to put on the bottom")
	}
	effectstest.AnswerChooseCards(t, g, opp.ID, ch.ChooseCards[0])
	effectstest.PassPriorityAroundTable(t, g)
	if got := opp.Hand.Size(); got != oppHand-1 {
		t.Errorf("the target's hand = %d, want %d", got, oppHand-1)
	}
	if got := opp.Library.Size(); got != oppLib+1 {
		t.Errorf("the target's library = %d, want %d", got, oppLib+1)
	}
	if got := me.Hand.Size(); got != myHand+3 {
		t.Errorf("an untargeted player's hand changed: %d, want %d", got, myHand+3)
	}
}

func TestF053ChancellorRevealedInTheOpeningHandShufflesItselfAwayAtTheFirstUpkeep(t *testing.T) {
	g := effectstest.OpeningTable(t)
	starter := g.Seats[g.StartingSeat]
	ids := effectstest.HandWith(g, g.StartingSeat,
		game.Card{Name: "Chancellor of the Mulligan", TypeLine: "Artifact Creature — Phyrexian Construct", ManaCost: "{7}", OracleID: f053ChancellorOrcl, Power: 7, Toughness: 7},
		effectstest.FillerCard("Spare"))
	effectstest.KeepAll(t, g)
	var offer *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoiceConfirm && c.Chooser == starter.ID {
			offer = c
		}
	}
	if offer == nil {
		t.Fatal("the Chancellor's owner was not offered the reveal")
	}
	if err := g.ResolveConfirm(offer.ID, starter.ID, true); err != nil {
		t.Fatalf("reveal: %v", err)
	}
	hand, lib := starter.Hand.Size(), starter.Library.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if starter.Hand.Contains(ids[0]) {
		t.Error("the Chancellor is still in hand")
	}
	if _, ok := effectstest.CardInZone(starter.Library, ids[0]); !ok {
		t.Error("the Chancellor was not shuffled into its owner's library")
	}
	// One card went into the library and one came out of it.
	if starter.Hand.Size() != hand {
		t.Errorf("hand = %d, want %d (one out, one drawn)", starter.Hand.Size(), hand)
	}
	if starter.Library.Size() != lib {
		t.Errorf("library = %d, want %d", starter.Library.Size(), lib)
	}
}
