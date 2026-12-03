package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f119_cards_test.go — S82 GAP7 batch f119 (#6479): perpetual
// changes (seam S7-04): Alchemy cards of The Brothers' War, Dominaria United
// and Aetherdrift.

const (
	f119RichlauOracle   = "71be14da-e907-4316-9e74-f085f37d3e6a"
	f119PhoenixOracle   = "ee853994-e3e6-4b9c-84fd-7c5cb9a8db88"
	f119NaktamunOracle  = "79b6af53-e6bc-402f-ad93-e12dea2cea1e"
	f119EscapeOracle    = "d9e3d52a-4b5f-499b-90e3-dd0712d13feb"
	f119ArvadOracle     = "67e8800b-9b74-4010-af04-d619cafedaa6"
	f119TalismanOracle  = "761c1f3d-e5e0-43cc-8c27-c4ced68b381b"
	f119ConstructOracle = "35ec9885-0a2c-428d-a98c-9695127f5665"
	f119WhelpOracle     = "84aefd30-87fd-4b33-8192-5eb8bc0ada08"
)

func TestF119EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f119RichlauOracle: "Richlau, Headmaster", f119PhoenixOracle: "Tomakul Phoenix",
		f119NaktamunOracle: "Naktamun Shines Again", f119EscapeOracle: "Turbocharged Escape",
		f119ArvadOracle: "Arvad, Weatherlight Smuggler", f119TalismanOracle: "Bloodsprout Talisman",
		f119ConstructOracle: "Coalition Construct", f119WhelpOracle: "Darigaaz's Whelp",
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

func f119Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f119HasCostLess(c game.Card, n int) bool {
	for _, p := range c.Perpetual {
		if p.Mod.Kind == game.ModPerpetualCostLess && p.Mod.Amount == n {
			return true
		}
	}
	return false
}

func f119Hand(me *game.Player) {
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
}

func TestF119BloodsproutTalismanLowersTheCostOfAHandCardForOneLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f119Hand(me)
	talisman := effectstest.B12Push(g, me.ID, "Bloodsprout Talisman", "Artifact", f119TalismanOracle, 0, 0)
	effectstest.HandCard(me, "Forest", "Basic Land — Forest")
	spell := effectstest.HandCard(me, "Divination", "Sorcery")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, talisman, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if me.Life != life-1 {
		t.Errorf("life %d, want %d (a cost)", me.Life, life-1)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if pick := effectstest.ChooseCardsChoiceFor(g, me.ID); pick != nil {
		if len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != spell {
			t.Fatalf("offered %v, want only the nonland card", pick.ChooseCards)
		}
		effectstest.AnswerChooseCards(t, g, me.ID, spell)
	}
	if !f119HasCostLess(f119Card(g, spell), 1) {
		t.Errorf("the chosen card has perpetual changes %+v, want a {1} cost reduction", f119Card(g, spell).Perpetual)
	}
	if err := g.ActivateCatalogAbility(me.ID, talisman, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the Talisman activated while tapped")
	}
}

func TestF119BloodsproutTalismanEntersTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.CastCatalogSpell(t, g, "Bloodsprout Talisman", "Artifact", f119TalismanOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	tapped, ok := effectstest.BattlefieldCardTapped(g, id)
	if !ok || !tapped {
		t.Errorf("on battlefield %v, tapped %v, want entered tapped", ok, tapped)
	}
	_ = me
}

func TestF119RichlauMovesAnArtifactSecondFromTheTopWithACostCut(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Richlau, Headmaster", "Legendary Creature — Human Advisor", f119RichlauOracle, 2, 4)
	golem := uuid.New()
	rock := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: golem, Name: "Golem", TypeLine: "Artifact Creature — Golem", ManaCost: "{4}", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: rock, Name: "Rock", TypeLine: "Artifact", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "C")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, golem)
	effectstest.PassPriorityAroundTable(t, g)
	c := f119Card(g, golem)
	if !f119HasCostLess(c, 1) {
		t.Errorf("perpetual changes %+v, want a {1} cost reduction", c.Perpetual)
	}
	if dp, dt := c.PerpetualPTDelta(); dp != 2 || dt != 2 {
		t.Errorf("a creature card got %+d/%+d, want +2/+2", dp, dt)
	}
	if me.Graveyard.Contains(golem) || !me.Library.Contains(golem) {
		t.Fatal("the Golem did not leave the graveyard for the library")
	}
	if me.Library.Cards[1].InstanceID != golem && me.Library.Cards[len(me.Library.Cards)-2].InstanceID != golem {
		t.Errorf("the Golem is not second from the top")
	}
	if !me.Graveyard.Contains(rock) {
		t.Error("the other artifact card left the graveyard")
	}
}

func TestF119RichlauDoesNothingUnpaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Richlau, Headmaster", "Legendary Creature — Human Advisor", f119RichlauOracle, 2, 4)
	rock := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: rock, Name: "Rock", TypeLine: "Artifact", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "C")
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(rock) || len(f119Card(g, rock).Perpetual) != 0 {
		t.Error("the artifact card changed although {1} was not paid")
	}
}

func TestF119TurbochargedEscapeDestroysNonVehiclesAndMakesAVehicleACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 4)
	wagon := effectstest.B12Push(g, me.ID, "Wagon", "Artifact — Vehicle", "", 3, 3)
	effectstest.CastCatalogSpell(t, g, "Turbocharged Escape", "Sorcery", f119EscapeOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{bear, ogre} {
		if _, alive := effectstest.BattlefieldCard(g, id); alive {
			t.Errorf("a non-Vehicle creature survived")
		}
	}
	c := f119Card(g, wagon)
	if !c.IsCreature() || !c.IsArtifact() {
		t.Fatalf("the Vehicle is %q, want an artifact creature", c.Effective().Types)
	}
	// It stays one in a hand.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, wagon); err != nil {
		t.Fatal(err)
	}
	if c := f119Card(g, wagon); !slices.Contains(c.Effective().Types, "Creature") {
		t.Errorf("in hand its types are %v, want Creature kept", c.Effective().Types)
	}
}

func TestF119ArvadGrowsByTheCreaturesThatDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	arvad := effectstest.PushAnnCatalogCreature(g, me.ID, "Arvad, Weatherlight Smuggler", f119ArvadOracle, 1, 1)
	a := effectstest.B12Creature(g, opp.ID, "Imp", "Creature — Imp", 1, 1)
	b := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 2, 2)
	effectstest.StDestroy(t, g, a)
	effectstest.StDestroy(t, g, b)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f119Card(g, arvad).PerpetualPTDelta(); dp != 2 || dt != 2 {
		t.Errorf("Arvad got %+d/%+d, want +2/+2 (two creatures died)", dp, dt)
	}
}

func TestF119ArvadDoesNothingWhenNothingDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	arvad := effectstest.PushAnnCatalogCreature(g, me.ID, "Arvad, Weatherlight Smuggler", f119ArvadOracle, 1, 1)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, _ := f119Card(g, arvad).PerpetualPTDelta(); dp != 0 {
		t.Errorf("Arvad changed (%+d) although no creature died", dp)
	}
}

func TestF119ArvadTriggersFromTheGraveyardToo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	arvad := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: arvad, Name: "Arvad, Weatherlight Smuggler", TypeLine: "Legendary Creature — Vampire Knight", OracleID: f119ArvadOracle, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	imp := effectstest.B12Creature(g, opp.ID, "Imp", "Creature — Imp", 1, 1)
	effectstest.StDestroy(t, g, imp)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f119Card(g, arvad).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("Arvad in the graveyard got %+d/%+d, want +1/+1", dp, dt)
	}
}

func TestF119TomakulPhoenixGrowsWhenItDiesAndComesBackForItsPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	phoenix := effectstest.PushAnnCatalogCreature(g, me.ID, "Tomakul Phoenix", f119PhoenixOracle, 2, 2)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(phoenix) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(phoenix) {
		t.Fatal("the Phoenix is not in the graveyard")
	}
	if dp, dt := f119Card(g, phoenix).PerpetualPTDelta(); dp != 2 || dt != 2 {
		t.Fatalf("the dead Phoenix got %+d/%+d, want +2/+2", dp, dt)
	}
	// Its power is now 4: it costs {4}{R}, with only {3}{R} it stays.
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "C", "C", "C", "R")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(phoenix) {
		t.Error("the Phoenix returned although {4}{R} could not be paid")
	}
}

func TestF119TomakulPhoenixReturnsWhenPaid(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	phoenix := effectstest.PushAnnCatalogCreature(g, me.ID, "Tomakul Phoenix", f119PhoenixOracle, 2, 2)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(phoenix) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "C", "C", "C", "C", "R")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, phoenix); !ok {
		t.Fatal("the Phoenix did not return")
	}
	if p := f119Card(g, phoenix).CurrentPower(); p != 4 {
		t.Errorf("the returned Phoenix has power %d, want 4 (2 + the perpetual 2)", p)
	}
}

func TestF119NaktamunShinesAgainChapterOneGrowsSmallCreatureCardsYouOwn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	f119Hand(me)
	small := effectstest.HandCardFull(me, "Cub", "Creature — Bear", "{1}", "", nil)
	big := effectstest.HandCardFull(me, "Bruin", "Creature — Bear", "{3}", "", nil)
	spell := effectstest.HandCardFull(me, "Shock", "Instant", "{1}", "", nil)
	grave := uuid.New()
	lib := uuid.New()
	theirs := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: grave, Name: "Dead Cub", TypeLine: "Creature — Bear", ManaCost: "{2}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: lib, Name: "Lib Cub", TypeLine: "Creature — Bear", ManaCost: "{R}", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	opp.Graveyard.PushTop(game.Card{InstanceID: theirs, Name: "Their Cub", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 1, Toughness: 1, Owner: opp.ID, Controller: opp.ID})
	onBF := effectstest.B12Creature(g, me.ID, "Field Cub", "Creature — Bear", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Naktamun Shines Again", "Enchantment — Saga", f119NaktamunOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"hand cub": small, "graveyard cub": grave, "library cub": lib} {
		if dp, dt := f119Card(g, id).PerpetualPTDelta(); dp != 1 || dt != 0 {
			t.Errorf("%s got %+d/%+d, want +1/+0", name, dp, dt)
		}
	}
	for name, id := range map[string]uuid.UUID{"mana value 3": big, "a spell": spell, "an opponent's card": theirs, "a permanent": onBF} {
		if dp, _ := f119Card(g, id).PerpetualPTDelta(); dp != 0 {
			t.Errorf("%s changed (%+d)", name, dp)
		}
	}
}

func TestF119NaktamunShinesAgainChapterTwoSeeksASmallCreatureOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	cubs := []uuid.UUID{uuid.New(), uuid.New()}
	for _, id := range cubs {
		me.Library.PushTop(game.Card{InstanceID: id, Name: "Lib Cub", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	}
	effectstest.CastCatalogSpell(t, g, "Naktamun Shines Again", "Enchantment — Saga", f119NaktamunOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToPrecombatMainOf(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	n := 0
	for _, id := range cubs {
		if _, ok := effectstest.BattlefieldCard(g, id); ok {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d Cubs on the battlefield, want the one sought (the other was drawn)", n)
	}
}

func TestF119CoalitionConstructGrowsOthersOfTheChosenType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMainForCost(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f119Hand(me)
	bearField := effectstest.B12Creature(g, me.ID, "Field Bear", "Creature — Bear", 2, 2)
	ogreField := effectstest.B12Creature(g, me.ID, "Field Ogre", "Creature — Ogre", 2, 2)
	bearHand := effectstest.HandCardFull(me, "Hand Bear", "Creature — Bear", "{2}", "", nil)
	ogreHand := effectstest.HandCardFull(me, "Hand Ogre", "Creature — Ogre", "{2}", "", nil)
	effectstest.CastCatalogSpell(t, g, "Coalition Construct", "Artifact Creature — Construct", f119ConstructOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Bear")
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"battlefield Bear": bearField, "hand Bear": bearHand} {
		if dp, dt := f119Card(g, id).PerpetualPTDelta(); dp != 1 || dt != 1 {
			t.Errorf("%s got %+d/%+d, want +1/+1", name, dp, dt)
		}
	}
	for name, id := range map[string]uuid.UUID{"battlefield Ogre": ogreField, "hand Ogre": ogreHand} {
		if dp, _ := f119Card(g, id).PerpetualPTDelta(); dp != 0 {
			t.Errorf("%s changed (%+d)", name, dp)
		}
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Coalition Construct" {
			if !f119Card(g, c.InstanceID).HasSubtype("Bear") {
				t.Error("the Construct is not a Bear")
			}
			if dp, _ := f119Card(g, c.InstanceID).PerpetualPTDelta(); dp != 0 {
				t.Error("the Construct changed itself")
			}
		}
	}
}

func TestF119DarigaazsWhelpPumpsADrawnDragon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Darigaaz's Whelp", "Creature — Dragon", f119WhelpOracle, 2, 1)
	dragon := uuid.New()
	other := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: other, Name: "Rock", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	me.Library.PushTop(game.Card{InstanceID: dragon, Name: "Whelp Two", TypeLine: "Creature — Dragon", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if dp, dt := f119Card(g, dragon).PerpetualPTDelta(); dp != 1 || dt != 1 {
		t.Errorf("the drawn Dragon got %+d/%+d, want +1/+1", dp, dt)
	}
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if dp, _ := f119Card(g, other).PerpetualPTDelta(); dp != 0 {
		t.Error("a non-Dragon card was changed")
	}
}
