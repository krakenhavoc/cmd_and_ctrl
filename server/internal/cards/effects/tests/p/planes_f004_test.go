package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_f004_test.go — March of the Machine Commander planes, S82 gap7
// batch f004 (#6479). Every test plays the real entry on a Planechase table
// (effectstest.NewPlaneGame): the active player is the planar controller.

var (
	f004Flues   = effectstest.PlaneFixture{Oracle: "8eb442a9-5e61-4e2e-983d-b49b04be2575", Name: "The Aether Flues", TypeLine: "Plane — Iquatana"}
	f004Caldaia = effectstest.PlaneFixture{Oracle: "86534917-5d51-4eba-9bf5-f9fc93c83c80", Name: "The Caldaia", TypeLine: "Plane — Capenna"}
	f004Orazca  = effectstest.PlaneFixture{Oracle: "3c200cc0-02b1-4a32-a910-5cd3c4d716b7", Name: "The Golden City of Orazca", TypeLine: "Plane — Ixalan"}
	f004Aerie   = effectstest.PlaneFixture{Oracle: "00f00001-bd84-4dbf-a707-f4b1549100d4", Name: "The Great Aerie", TypeLine: "Plane — Tarkir"}
	f004Forest  = effectstest.PlaneFixture{Oracle: "8c56bb41-a8d8-4b0f-bbb7-be8466dc9ed1", Name: "The Great Forest", TypeLine: "Plane — Lorwyn"}
	f004Pit     = effectstest.PlaneFixture{Oracle: "b60e8617-fc35-4c8a-beb0-4688b88484c4", Name: "The Pit", TypeLine: "Plane — The Abyss"}
	f004Cloud   = effectstest.PlaneFixture{Oracle: "4abae901-eb47-4318-bf64-322a893c2833", Name: "The Western Cloud", TypeLine: "Plane — Gobakhan"}
	f004Wilds   = effectstest.PlaneFixture{Oracle: "cb7ae16a-9982-4782-9e20-07bb771d0601", Name: "The Wilds", TypeLine: "Plane — Eldraine"}
	f004Towashi = effectstest.PlaneFixture{Oracle: "0c1cb8e2-8ed4-4a0e-926b-4df5466c607c", Name: "Towashi", TypeLine: "Plane — Kamigawa"}
)

func TestF004PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, f004Flues, f004Caldaia, f004Orazca, f004Aerie, f004Forest, f004Pit, f004Cloud, f004Wilds, f004Towashi)
}

// f004Seats is the active player (the planar controller) and the next seat.
func f004Seats(g *game.Game) (me, opp *game.Player) {
	return g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// f004Settle puts pending triggers on the stack and resolves the stack,
// answering a trigger-order prompt in the order offered.
func f004Settle(t *testing.T, g *game.Game) {
	t.Helper()
	for range 24 {
		g.RunStateChecksForTest()
		if effectstest.TriggerOrderPrompt(g) != nil {
			effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingTriggers) == 0 {
			return
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
}

func f004NoChaosOnBlank(t *testing.T, g *game.Game, plane game.Card, me uuid.UUID) {
	t.Helper()
	rollBlank(t, g, me)
	g.RunStateChecksForTest()
	if n := effectstest.ItemsFromPlane(g, plane.InstanceID); n != 0 {
		t.Fatalf("a blank roll triggered %d abilities of %s", n, plane.Name)
	}
}

func f004PlaneswalkAway(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
}

func f004HandCard(g *game.Game, p *game.Player, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	return c.InstanceID
}

func f004TokensNamed(g *game.Game, p uuid.UUID, name string) int {
	n, _ := effectstest.CountTokensNamed(g, p, name)
	return n
}

func f004PayUnlessWith(t *testing.T, g *game.Game, chooser, card uuid.UUID) {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePayUnless && c.Chooser == chooser {
			if err := g.ResolvePayUnlessWithCards(c.ID, chooser, true, []uuid.UUID{card}); err != nil {
				t.Fatalf("ResolvePayUnlessWithCards: %v", err)
			}
			return
		}
	}
	t.Fatal("no sacrifice offer was open")
}

// --- The Aether Flues ----------------------------------------------------------

func TestF004AetherFluesSacrificeRevealsUntilACreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Flues)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	fodder := effectstest.PushVanillaCreature(g, me.ID, "Fodder", 1, 1)
	beast := uuid.New()
	land := uuid.New()
	g.WithWriteLock(func() {
		me.Library.PushTop(game.Card{InstanceID: beast, Name: "Library Beast", TypeLine: "Creature — Beast", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: land, Name: "Library Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	})
	planeswalkToPlane(t, g, f004Flues.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	f004PayUnlessWith(t, g, me.ID, fodder)
	f004Settle(t, g)
	if g.Battlefield.Contains(fodder) {
		t.Fatal("the creature was not sacrificed")
	}
	if !g.Battlefield.Contains(beast) {
		t.Fatal("the revealed creature card is not on the battlefield")
	}
	if effectstest.ZoneOf(g, land) != game.ZoneLibrary {
		t.Errorf("the other revealed card is in %q, want the library", effectstest.ZoneOf(g, land))
	}
}

func TestF004AetherFluesDecliningDoesNothing(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Flues)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	fodder := effectstest.PushVanillaCreature(g, me.ID, "Fodder", 1, 1)
	size := me.Library.Size()
	planeswalkToPlane(t, g, f004Flues.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	f004Settle(t, g)
	if !g.Battlefield.Contains(fodder) || me.Library.Size() != size {
		t.Error("declining the sacrifice still did something")
	}
}

func TestF004AetherFluesChaosPutsACreatureFromHand(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f004Flues)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	bear := f004HandCard(g, me, game.Card{Name: "Hand Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	f004NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	f004Settle(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the creature card is not on the battlefield")
	}
}

// --- The Caldaia -----------------------------------------------------------------

func TestF004CaldaiaGivesCreatureSpellsFromHandBlitzThree(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Caldaia)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	blitz := game.CastSpellParams{AlternativeCost: game.GrantedAltCostBlitzFixed, Strict: true}
	ogre := f004HandCard(g, me, game.Card{Name: "Caldaia Ogre", TypeLine: "Creature — Ogre", ManaCost: "{4}{G}{G}", Power: 5, Toughness: 5, Colors: []string{"G"}})
	sorcery := f004HandCard(g, me, game.Card{Name: "Caldaia Sorcery", TypeLine: "Sorcery", ManaCost: "{1}"})
	effectstest.FloatMana(t, g, me, "{G}{G}")
	if err := g.CastSpell(me.ID, sorcery, blitz); err == nil {
		t.Fatal("a sorcery was cast for blitz")
	}
	if err := g.CastSpell(me.ID, ogre, blitz); err == nil {
		t.Fatal("blitz {3} was paid with two mana")
	}
	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.CastSpell(me.ID, ogre, blitz); err != nil {
		t.Fatalf("cast for the granted blitz: %v", err)
	}
	f004Settle(t, g)
	if !g.Battlefield.Contains(ogre) {
		t.Fatal("the blitzed creature did not enter")
	}
	if !effectstest.HasEffectiveKeyword(t, g, ogre, "haste") {
		t.Error("the blitzed creature has no haste")
	}
	hand := me.Hand.Size()
	effectstest.EndTheTurn(t, g)
	if !me.Graveyard.Contains(ogre) {
		t.Error("the blitzed creature was not sacrificed at the beginning of the end step")
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand is %d, want %d: one card for the creature dying", got, hand+1)
	}
}

func TestF004CaldaiaBlitzNeedsThePlaneFaceUp(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Caldaia)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	f004PlaneswalkAway(t, g, me.ID)
	ogre := f004HandCard(g, me, game.Card{Name: "Caldaia Ogre", TypeLine: "Creature — Ogre", ManaCost: "{4}{G}{G}", Power: 5, Toughness: 5})
	effectstest.FloatMana(t, g, me, "{G}{G}{G}")
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{AlternativeCost: game.GrantedAltCostBlitzFixed, Strict: true}); err == nil {
		t.Fatal("blitz was offered with The Caldaia face down")
	}
}

func TestF004CaldaiaChaosReturnsACreatureCard(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f004Caldaia)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	dead := effectstest.PushGraveyardCardWithTypeLineID(me, "Dead Bear", "Creature — Bear")
	f004NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, dead)
	f004Settle(t, g)
	if !me.Hand.Contains(dead) {
		t.Fatal("the creature card did not return to hand")
	}
}

// --- The Golden City of Orazca ---------------------------------------------------

func TestF004OrazcaAscendGrantsTheBlessingAtTenPermanents(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Orazca)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	for range 9 {
		effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	}
	g.RunStateChecksForTest()
	if me.CitysBlessing {
		t.Fatal("the blessing came with nine permanents")
	}
	effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	g.RunStateChecksForTest()
	if !me.CitysBlessing {
		t.Fatal("no blessing with ten permanents and the plane face up")
	}
}

func TestF004OrazcaAscendNeedsThePlaneFaceUp(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Orazca)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	f004PlaneswalkAway(t, g, me.ID)
	for range 10 {
		effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	}
	g.RunStateChecksForTest()
	if me.CitysBlessing {
		t.Fatal("the blessing came with the plane face down")
	}
}

func TestF004OrazcaCombatDamageMakesATreasureAndDrawsWithTheBlessing(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Orazca)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)
	hand := me.Hand.Size()

	effectstest.DealCombatDamageToPlayer(g, theirs, me.ID, 2)
	f004Settle(t, g)
	if n := f004TokensNamed(g, me.ID, "Treasure") + f004TokensNamed(g, opp.ID, "Treasure"); n != 0 {
		t.Fatalf("an opponent's creature's combat damage made %d Treasures", n)
	}

	// Two creatures in one batch: one trigger, one Treasure, no draw.
	effectstest.DealCombatDamageToPlayer(g, a, opp.ID, 2)
	effectstest.DealCombatDamageToPlayer(g, b, opp.ID, 2)
	f004Settle(t, g)
	if n := f004TokensNamed(g, me.ID, "Treasure"); n != 1 {
		t.Fatalf("%d Treasures, want 1", n)
	}
	if me.Hand.Size() != hand {
		t.Fatal("drew without the city's blessing")
	}

	g.WithWriteLock(func() { me.CitysBlessing = true })
	effectstest.DealCombatDamageToPlayer(g, a, opp.ID, 2)
	f004Settle(t, g)
	if n := f004TokensNamed(g, me.ID, "Treasure"); n != 2 {
		t.Fatalf("%d Treasures, want 2", n)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand is %d, want %d with the blessing", me.Hand.Size(), hand+1)
	}
}

func TestF004OrazcaChaosPutsAPermanentCardTapped(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f004Orazca)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	rock := f004HandCard(g, me, game.Card{Name: "Hand Rock", TypeLine: "Artifact", ManaCost: "{5}"})
	f004NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, rock)
	f004Settle(t, g)
	if !g.Battlefield.Contains(rock) || !effectstest.IsTapped(g, rock) {
		t.Fatal("the permanent card is not on the battlefield tapped")
	}
}

// --- The Great Aerie -------------------------------------------------------------

func TestF004GreatAerieBolstersThreeOnPlaneswalkAndUpkeep(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Aerie)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	small := effectstest.PushVanillaCreature(g, me.ID, "Small", 2, 2)
	big := effectstest.PushVanillaCreature(g, me.ID, "Big", 3, 3)
	planeswalkToPlane(t, g, f004Aerie.Oracle)
	f004Settle(t, g)
	if got := effectstest.PlusOnes(g, small); got != 3 {
		t.Fatalf("the creature with the least toughness has %d counters, want 3", got)
	}
	if got := effectstest.PlusOnes(g, big); got != 0 {
		t.Errorf("the other creature has %d counters", got)
	}
}

func TestF004GreatAerieUpkeepBolsters(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Aerie)
	effectstest.AdvanceToMain(t, g)
	var next *game.Player
	_, opp := f004Seats(g)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 1, 1)
	next = effectstest.ToNextUpkeep(t, g)
	if next.ID != opp.ID {
		t.Fatalf("the next upkeep is not the next seat's")
	}
	f004Settle(t, g)
	if got := effectstest.PlusOnes(g, theirs); got != 3 {
		t.Fatalf("the planar controller's creature has %d counters at their upkeep, want 3", got)
	}
}

func TestF004GreatAerieChaosTradesToughnessDamage(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f004Aerie)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Wall", 1, 4)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Brute", 5, 3)
	f004NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, mine)
	if effectstest.LatestPickTarget(g, me.ID) == nil {
		t.Fatal("no prompt for the second clause")
	}
	effectstest.AnswerPickTarget(t, g, theirs)
	f004Settle(t, g)
	if g.Battlefield.Contains(theirs) {
		t.Error("the opponent's creature took 4 and survived")
	}
	if got := effectstest.DamageOn(t, g, mine); got != 3 {
		t.Errorf("my creature has %d damage, want 3 (the other's toughness)", got)
	}
}

func TestF004GreatAerieChaosWithOneTargetDealsNothing(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Aerie)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Wall", 1, 4)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Brute", 5, 3)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, mine)
	effectstest.B26DeclinePickTarget(t, g, me.ID)
	f004Settle(t, g)
	if effectstest.DamageOn(t, g, mine) != 0 || effectstest.DamageOn(t, g, theirs) != 0 {
		t.Error("damage was dealt with only one creature chosen")
	}
}

// --- The Great Forest ------------------------------------------------------------

func TestF004GreatForestEveryCreatureDealsDamageByToughness(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Forest)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 1, 4)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 1, 5)
	g.BumpLayerVersionForTest()
	for _, id := range []uuid.UUID{mine, theirs} {
		if !effectstest.LayeredCard(t, g, id).Effective().DamageByToughnessAlways {
			t.Errorf("%v does not assign combat damage by toughness", id)
		}
	}
	// A 5/1 attacking unblocked deals 1, its toughness, even though that
	// is the smaller number.
	brute := effectstest.PushVanillaCreature(g, me.ID, "Brute", 5, 1)
	g.BumpLayerVersionForTest()
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.AttackWith(t, g, opp.ID, brute)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	if got := effectstest.LifeOf(g, opp.ID); got != life-1 {
		t.Errorf("the defender lost %d life, want 1 (the attacker's toughness)", life-got)
	}
	f004PlaneswalkAway(t, g, me.ID)
	if effectstest.LayeredCard(t, g, mine).Effective().DamageByToughnessAlways {
		t.Error("damage by toughness outlasted the plane")
	}
}

func TestF004GreatForestChaosPumpsYourCreatures(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f004Forest)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)
	f004NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	f004Settle(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, mine); p != 2 || tough != 4 {
		t.Errorf("my creature is %d/%d, want 2/4", p, tough)
	}
	if !effectstest.HasEffectiveKeyword(t, g, mine, "trample") {
		t.Error("my creature has no trample")
	}
	if p, tough := effectstest.EffectivePTOf(t, g, theirs); p != 2 || tough != 2 || effectstest.HasEffectiveKeyword(t, g, theirs, "trample") {
		t.Error("an opponent's creature was pumped")
	}
	effectstest.EndTurn(t, g)
	if _, tough := effectstest.EffectivePTOf(t, g, mine); tough != 2 || effectstest.HasEffectiveKeyword(t, g, mine, "trample") {
		t.Error("the pump outlasted the turn")
	}
}

// --- The Pit -------------------------------------------------------------------

func TestF004PitEachPlayerChoosesAToken(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Pit)
	effectstest.AdvanceToMain(t, g)
	me, _ := f004Seats(g)
	planeswalkToPlane(t, g, f004Pit.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	order := effects.SeatsStartingWith(g, me.ID)
	for i, p := range order {
		if effectstest.LatestOptionPickFor(g, p) == nil {
			t.Fatalf("seat %d was not asked (in turn order from the active player)", i)
		}
		// Nobody has a token before everyone has chosen.
		for _, q := range order {
			if f004TokensNamed(g, q, "Angel")+f004TokensNamed(g, q, "Demon") != 0 {
				t.Fatal("a token was created before every player chose")
			}
		}
		effectstest.AnswerOptionPick(t, g, p, i%2)
	}
	f004Settle(t, g)
	for i, p := range order {
		angel, demon := f004TokensNamed(g, p, "Angel"), f004TokensNamed(g, p, "Demon")
		if (i%2 == 0 && (angel != 1 || demon != 0)) || (i%2 == 1 && (angel != 0 || demon != 1)) {
			t.Errorf("seat %d has %d Angels and %d Demons", i, angel, demon)
		}
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Demon" && c.IsToken() {
			if c.Power != 6 || c.Toughness != 6 || !game.HasKeyword(&c, "trample") {
				t.Errorf("the Demon is %d/%d", c.Power, c.Toughness)
			}
		}
	}
}

func TestF004PitChaosEachPlayerSacrificesANonartifactCreature(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f004Pit)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	myBear := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	myGolem := effectstest.B12Creature(g, me.ID, "My Golem", "Artifact Creature — Golem", 2, 2)
	theirBear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	f004NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	f004Settle(t, g)
	if g.Battlefield.Contains(myBear) || g.Battlefield.Contains(theirBear) {
		t.Error("a nonartifact creature survived the edict")
	}
	if !g.Battlefield.Contains(myGolem) {
		t.Error("an artifact creature was sacrificed")
	}
}

// --- The Western Cloud -----------------------------------------------------------

func TestF004WesternCloudPreventsDamageToYourCreatures(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Cloud)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 4, 4)
	effectstest.Pr6Damage(t, g, theirs, mine, 3)
	if !g.Battlefield.Contains(mine) || effectstest.DamageOn(t, g, mine) != 0 {
		t.Fatal("damage to my creature was not prevented")
	}
	effectstest.Pr6Damage(t, g, mine, theirs, 1)
	if effectstest.DamageOn(t, g, theirs) != 1 {
		t.Fatal("damage to an opponent's creature was prevented")
	}
}

func TestF004WesternCloudChaosTreasuresDealDamage(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f004Cloud)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	mine := effectstest.PushVanillaCreature(g, me.ID, "Mine", 2, 2)
	small := effectstest.PushVanillaCreature(g, opp.ID, "Small", 2, 2)
	big := effectstest.PushVanillaCreature(g, opp.ID, "Big", 5, 5)
	walker := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Walker", TypeLine: "Legendary Planeswalker — Test",
		Owner: opp.ID, Controller: opp.ID, Counters: map[string]int{game.CounterLoyalty: 5}})
	f004NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	f004Settle(t, g)
	if n, tapped := effectstest.CountTokensNamed(g, me.ID, "Treasure"); n != 3 || tapped != 3 {
		t.Fatalf("%d Treasures (%d tapped), want 3 tapped", n, tapped)
	}
	if g.Battlefield.Contains(small) {
		t.Error("the 2/2 survived three damage")
	}
	if got := effectstest.DamageOn(t, g, big); got != 3 {
		t.Errorf("the 5/5 has %d damage, want 3", got)
	}
	if got := effectstest.CounterCount(g, walker, game.CounterLoyalty); got != 2 {
		t.Errorf("the planeswalker has %d loyalty, want 2", got)
	}
	if !g.Battlefield.Contains(mine) || effectstest.DamageOn(t, g, mine) != 0 {
		t.Error("my creature was not protected by the static")
	}
}

// --- The Wilds -------------------------------------------------------------------

func TestF004WildsMakesFoodOnPlaneswalkAndUpkeep(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Wilds)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	planeswalkToPlane(t, g, f004Wilds.Oracle)
	f004Settle(t, g)
	if n := f004TokensNamed(g, me.ID, "Food"); n != 1 {
		t.Fatalf("%d Food on planeswalking, want 1", n)
	}
	next := effectstest.ToNextUpkeep(t, g)
	if next.ID != opp.ID {
		t.Fatal("the next upkeep is not the next seat's")
	}
	f004Settle(t, g)
	if n := f004TokensNamed(g, opp.ID, "Food"); n != 1 {
		t.Fatalf("%d Food for the planar controller at their upkeep, want 1", n)
	}
}

func TestF004WildsChaosFoodByToughness(t *testing.T) {
	for _, tc := range []struct {
		toughness, food int
	}{{2, 1}, {4, 2}} {
		g, plane := effectstest.NewPlaneGame(t, f004Wilds)
		effectstest.AdvanceToMain(t, g)
		me, opp := f004Seats(g)
		victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 1, tc.toughness)
		f004NoChaosOnBlank(t, g, plane, me.ID)
		rollChaos(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
		f004Settle(t, g)
		effectstest.AnswerSacrifice(t, g, opp.ID, victim)
		f004Settle(t, g)
		if g.Battlefield.Contains(victim) {
			t.Fatal("the target player did not sacrifice")
		}
		if n := f004TokensNamed(g, me.ID, "Food"); n != tc.food {
			t.Errorf("toughness %d: %d Food, want %d", tc.toughness, n, tc.food)
		}
	}
}

func TestF004WildsChaosNoSacrificeNoFood(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Wilds)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	f004Settle(t, g)
	if n := f004TokensNamed(g, me.ID, "Food"); n != 0 {
		t.Errorf("%d Food with nothing sacrificed", n)
	}
}

// --- Towashi -------------------------------------------------------------------

func TestF004TowashiGivesModifiedCreaturesTrampleAndADraw(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, f004Towashi)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	modified := effectstest.PushVanillaCreature(g, me.ID, "Modified", 2, 2)
	plain := effectstest.PushVanillaCreature(g, me.ID, "Plain", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)
	effectstest.PutCounters(t, g, modified, game.CounterPlusOne, 1)
	effectstest.PutCounters(t, g, theirs, game.CounterPlusOne, 1)
	g.BumpLayerVersionForTest()
	if !effectstest.HasEffectiveKeyword(t, g, modified, "trample") || effectstest.GrantedTriggerCount(g, modified) != 1 {
		t.Fatal("the modified creature lacks trample or the draw")
	}
	if effectstest.HasEffectiveKeyword(t, g, plain, "trample") || effectstest.GrantedTriggerCount(g, plain) != 0 {
		t.Error("an unmodified creature got the grant")
	}
	if effectstest.HasEffectiveKeyword(t, g, theirs, "trample") || effectstest.GrantedTriggerCount(g, theirs) != 0 {
		t.Error("an opponent's modified creature got the grant")
	}
	hand := me.Hand.Size()
	effectstest.DealCombatDamageToPlayer(g, modified, opp.ID, 3)
	f004Settle(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand is %d, want %d after the modified creature's combat damage", me.Hand.Size(), hand+1)
	}
}

func TestF004TowashiChaosDistributesThreeCounters(t *testing.T) {
	g, plane := effectstest.NewPlaneGame(t, f004Towashi)
	effectstest.AdvanceToMain(t, g)
	me, opp := f004Seats(g)
	a := effectstest.PushVanillaCreature(g, me.ID, "A", 2, 2)
	b := effectstest.PushVanillaCreature(g, me.ID, "B", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Theirs", 2, 2)
	f004NoChaosOnBlank(t, g, plane, me.ID)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt")
	}
	if err := g.ResolvePickTargetsDivided(p.ID, me.ID, effectstest.CardRefs(a, theirs), map[uuid.UUID]int{a: 2, theirs: 1}); err == nil {
		t.Fatal("an opponent's creature was accepted as a target")
	}
	effectstest.B17PickCardsDivided(t, g, me.ID, map[uuid.UUID]int{a: 2, b: 1}, a, b)
	f004Settle(t, g)
	if effectstest.PlusOnes(g, a) != 2 || effectstest.PlusOnes(g, b) != 1 {
		t.Errorf("counters %d and %d, want 2 and 1", effectstest.PlusOnes(g, a), effectstest.PlusOnes(g, b))
	}
}
