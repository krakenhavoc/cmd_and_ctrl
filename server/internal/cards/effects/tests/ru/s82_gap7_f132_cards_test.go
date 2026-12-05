package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f132_cards_test.go — S82 GAP7 batch f132 (#6479): Alchemy cards
// built on seams S7-03 (seek) and S7-04 (perpetual changes).

const (
	f132ApprenticeOracle = "71724015-e313-46a0-a8bc-d4ad9b86c126"
	f132StrikeOracle     = "ea48640e-a135-4d06-9a24-f8c4a6dab78d"
	f132GrowOracle       = "b02ce2b7-9765-419d-a863-e5ea41576174"
	f132HeirOracle       = "533f08a6-a004-4848-a5da-2a4946e00137"
	f132PranksterOracle  = "06a76355-ed01-4dba-97fd-26451aae78b6"
	f132OverseerOracle   = "ca1a5d2a-e147-404e-bfff-e2476a85068a"
	f132PathsOracle      = "02600fd0-8538-4d38-aa9f-60b211366653"
	f132PigOracle        = "680cb2f5-8c1f-4129-a10d-4fcac83ca38c"
)

func TestF132EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f132ApprenticeOracle: "Accident-Prone Apprentice", f132ApprenticeOracle + "#1": "Amphibian Accident",
		f132StrikeOracle: "Territorial Strike", f132GrowOracle: "Grow Old Together", f132HeirOracle: "Heir to Dragonfire",
		f132PranksterOracle: "High Fae Prankster", f132OverseerOracle: "Jewel Mine Overseer",
		f132PathsOracle: "Paths of Tuinvale", f132PigOracle: "Second Little Pig",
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

func f132Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f132PT(g *game.Game, id uuid.UUID) (int, int) {
	c := f132Card(g, id)
	return c.CurrentPower(), c.CurrentToughness()
}

func f132Ref(id uuid.UUID) game.TargetRef { return game.TargetRef{Kind: game.TargetCard, ID: id} }

func f132Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	if z := g.FindCardZoneForEffect(id); z != nil {
		return z.Kind
	}
	return ""
}

// --- Accident-Prone Apprentice // Amphibian Accident ----------------------

func TestF132ApprenticeGrowsOnNoncreatureCastsOnTheBattlefieldAndInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	apprentice := effectstest.B27Push(g, me.ID, "Accident-Prone Apprentice", "Creature — Otter Wizard", f132ApprenticeOracle, "{1}{R}", 1, 1, "R")
	effectstest.P1g2Cast(t, g, "Shock", "Instant", "", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f132PT(g, apprentice); p != 2 || tt != 2 {
		t.Fatalf("after a noncreature cast it is %d/%d, want 2/2", p, tt)
	}
	// A creature spell does not trigger it.
	effectstest.P1g2Cast(t, g, "Bear", "Creature — Bear", "", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := f132PT(g, apprentice); p != 2 {
		t.Errorf("a creature spell changed it: power %d", p)
	}
	// In exile it still triggers, and keeps the change.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneExile}, apprentice); err != nil {
		t.Fatalf("exile: %v", err)
	}
	effectstest.P1g2Cast(t, g, "Shock", "Instant", "", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f132PT(g, apprentice); p != 3 || tt != 3 {
		t.Errorf("in exile after a noncreature cast it is %d/%d, want 3/3", p, tt)
	}
	// From the graveyard it does not.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneExile}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, apprentice); err != nil {
		t.Fatalf("graveyard: %v", err)
	}
	effectstest.P1g2Cast(t, g, "Shock", "Instant", "", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := f132PT(g, apprentice); p != 3 {
		t.Errorf("in a graveyard it triggered: power %d", p)
	}
}

func TestF132AmphibianAccidentTurnsTheTargetIntoAFrogForTheTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B27Push(g, opp.ID, "Ogre", "Creature — Ogre", "", "", 4, 4, "R")
	effectstest.CastCatalogSpell(t, g, "Amphibian Accident", "Instant", f132ApprenticeOracle+"#1", []game.TargetRef{f132Ref(ogre)})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, ogre)
	if c.CurrentPower() != 1 || c.CurrentToughness() != 1 || !c.HasSubtype("Frog") || c.HasSubtype("Ogre") {
		t.Errorf("the creature is %d/%d, Frog=%v Ogre=%v", c.CurrentPower(), c.CurrentToughness(), c.HasSubtype("Frog"), c.HasSubtype("Ogre"))
	}
}

// --- Territorial Strike -----------------------------------------------------

func TestF132TerritorialStrikeGivesTheBeheldDragonPlusTwoPlusTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dragon := effectstest.B12Creature(g, me.ID, "Test Dragon", "Creature — Dragon", 4, 4)
	handDragon := effectstest.HandCard(me, "Hand Dragon", "Creature — Dragon")
	victim := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	// Without the behold nothing is pumped.
	effectstest.CastCatalogSpell(t, g, "Territorial Strike", "Sorcery", f132StrikeOracle, []game.TargetRef{f132Ref(victim)})
	effectstest.PassPriorityAroundTable(t, g)
	if f132Zone(g, victim) != game.ZoneGraveyard {
		t.Fatalf("the target is in %q, want the graveyard", f132Zone(g, victim))
	}
	if p, _ := f132PT(g, dragon); p != 4 {
		t.Errorf("an unbeheld Dragon changed: power %d", p)
	}
	// Beholding a permanent.
	victim2 := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Territorial Strike", TypeLine: "Sorcery", OracleID: f132StrikeOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{effectstest.BeholdOfferIdx}, RevealIDs: []uuid.UUID{dragon}, Targets: []game.TargetRef{f132Ref(victim2)}}); err != nil {
		t.Fatalf("cast beholding a permanent: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f132PT(g, dragon); p != 6 || tt != 6 {
		t.Errorf("the beheld Dragon is %d/%d, want 6/6", p, tt)
	}
	// Beholding a card in hand: the card in hand gets the change.
	victim3 := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	id = uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Territorial Strike", TypeLine: "Sorcery", OracleID: f132StrikeOracle, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{effectstest.BeholdOfferIdx}, RevealIDs: []uuid.UUID{handDragon}, Targets: []game.TargetRef{f132Ref(victim3)}}); err != nil {
		t.Fatalf("cast beholding a card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := f132Card(g, handDragon).Effective().Power; p != 2 {
		t.Errorf("the beheld Dragon card has power %d, want 2 (0 + 2)", p)
	}
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Territorial Strike", "Sorcery", f132StrikeOracle,
		[]game.TargetRef{f132Ref(effectstest.B12Permanent(g, opp.ID, "Plains", "Basic Land — Plains"))}); err == nil {
		t.Error("Territorial Strike targeted a land")
	}
}

// --- Grow Old Together -------------------------------------------------------

func TestF132GrowOldTogetherSeeksTwoCreaturesFromTheTopTenThenPumpsTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	me.Library.Cards = nil
	deep := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: deep, Name: "Deep Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	for i := 0; i < 9; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	}
	top := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	for _, id := range top {
		me.Library.PushTop(game.Card{InstanceID: id, Name: "Top Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	}
	// Only the top ten are looked at: 3 bears + 7 lands; the deep bear is 11th...
	held := effectstest.HandCard(me, "Held Bear", "Creature — Bear")
	handBefore := len(me.Hand.Cards)
	effectstest.CastCatalogSpell(t, g, "Grow Old Together", "Instant", f132GrowOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	got := 0
	for _, c := range me.Hand.Cards {
		for _, id := range top {
			if c.InstanceID == id {
				got++
			}
		}
		if c.InstanceID == deep {
			t.Error("the creature below the top ten was sought")
		}
	}
	if got != 2 {
		t.Errorf("%d of the top creature cards were sought, want 2 (hand grew by %d)", got, len(me.Hand.Cards)-handBefore)
	}
	for _, c := range me.Hand.Cards {
		if c.IsCreature() && c.Effective().Power != c.Power+1 {
			t.Errorf("%s in the hand has power %d, want %d", c.Name, c.Effective().Power, c.Power+1)
		}
	}
	_ = held
}

// --- Heir to Dragonfire ------------------------------------------------------

func TestF132HeirToDragonfireBecomesADragonFromTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	heir := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: heir, Name: "Heir to Dragonfire", TypeLine: "Creature — Human Warlock", OracleID: f132HeirOracle,
		ManaCost: "{1}{R}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.FillPoolColored(me, "R", 3)
	if err := g.ActivateCatalogAbility(me.ID, heir, 1, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate from the hand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := f132Card(g, heir)
	eff := c.Effective()
	if eff.Power != 5 || eff.Toughness != 5 {
		t.Errorf("in the hand it is %d/%d, want 5/5", eff.Power, eff.Toughness)
	}
	if len(eff.Subtypes) != 1 || eff.Subtypes[0] != "Dragon" {
		t.Errorf("creature types %v, want only Dragon", eff.Subtypes)
	}
	if !slices.Contains(eff.Abilities, "flying") {
		t.Errorf("no flying: %v", eff.Abilities)
	}
	// On the battlefield it is still the 5/5 flying Dragon.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, heir); err != nil {
		t.Fatalf("to the battlefield: %v", err)
	}
	bc := effectstest.LayeredCard(t, g, heir)
	if bc.CurrentPower() != 5 || !bc.HasSubtype("Dragon") || bc.HasSubtype("Human") || !game.HasKeyword(&bc, "flying") {
		t.Errorf("on the battlefield: %d/%d types %v", bc.CurrentPower(), bc.CurrentToughness(), bc.Effective().Subtypes)
	}
}

// --- Jewel Mine Overseer -----------------------------------------------------

func TestF132JewelMineOverseerConjuresSevenDwarvesThatDrawOnEntering(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	before := len(me.Library.Cards)
	effectstest.EnterFromHand(t, g, me.ID, "Jewel Mine Overseer", "Creature — Human Noble", f132OverseerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	var dwarves []uuid.UUID
	for _, c := range me.Library.Cards {
		if c.Name == "Seven Dwarves" {
			dwarves = append(dwarves, c.InstanceID)
		}
	}
	if len(dwarves) != 7 || len(me.Library.Cards) != before+7 {
		t.Fatalf("%d Seven Dwarves conjured, library %d -> %d", len(dwarves), before, len(me.Library.Cards))
	}
	// One enters: it draws a card.
	handBefore := len(me.Hand.Cards)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, dwarves[0]); err != nil {
		t.Fatalf("enter: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - handBefore; got != 1 {
		t.Errorf("a conjured Seven Dwarves drew %d cards on entering, want 1", got)
	}
}

// --- Paths of Tuinvale -------------------------------------------------------

func TestF132PathsOfTuinvaleBouncesBothAndPricesThemPerpetually(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.B27Push(g, me.ID, "Bear", "Creature — Bear", "", "{3}{G}", 2, 2, "G")
	theirs := effectstest.B27Push(g, opp.ID, "Ogre", "Creature — Ogre", "", "{3}{R}", 3, 3, "R")
	effectstest.P1g3CastModal(t, g, "Paths of Tuinvale", "Instant", f132PathsOracle, []int{0, 1}, f132Ref(mine), f132Ref(theirs))
	effectstest.PassPriorityAroundTable(t, g)
	if f132Zone(g, mine) != game.ZoneHand || f132Zone(g, theirs) != game.ZoneHand {
		t.Fatalf("zones %q and %q, want both in hands", f132Zone(g, mine), f132Zone(g, theirs))
	}
	for id, want := range map[uuid.UUID]int{mine: -1, theirs: +1} {
		c := f132Card(g, id)
		mods := game.SelfCostModifiersFor(c)
		if len(mods) != 1 {
			t.Fatalf("%s has %d granted cost changes, want 1", c.Name, len(mods))
		}
		if (want < 0) != (mods[0].Kind == game.CostReduction) {
			t.Errorf("%s: cost modifier kind %v, want a change of %d", c.Name, mods[0].Kind, want)
		}
	}
}

// --- Second Little Pig -------------------------------------------------------

func TestF132SecondLittlePigBecomesABoarSpiritOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	pig := effectstest.B27Push(g, me.ID, "Second Little Pig", "Creature — Boar", f132PigOracle, "{1}{W/B}", 2, 3, "W", "B")
	effectstest.FillPool(me, 5)
	if err := g.ActivateCatalogAbility(me.ID, pig, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, pig)
	if c.CurrentPower() != 4 || c.CurrentToughness() != 4 || !c.HasSubtype("Spirit") || !c.HasSubtype("Boar") || !game.HasKeyword(&c, "flying") {
		t.Errorf("after: %d/%d types %v abilities %v", c.CurrentPower(), c.CurrentToughness(), c.Effective().Subtypes, c.Effective().Abilities)
	}
	effectstest.FillPool(me, 5)
	if err := g.ActivateCatalogAbility(me.ID, pig, 0, game.ActivateAbilityParams{}); err == nil {
		t.Error("a Spirit Pig activated the ability again")
	}
}

// --- High Fae Prankster ------------------------------------------------------

func TestF132HighFaePranksterExchangesBasePowerOrBecomesFourOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	big := effectstest.B12Creature(g, me.ID, "Giant", "Creature — Giant", 5, 5)
	small := effectstest.B12Creature(g, me.ID, "Mouse", "Creature — Mouse", 1, 1)
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(small, game.CounterPlusOne, 2) })
	effectstest.CastCatalogSpell(t, g, "High Fae Prankster", "Creature — Faerie Rogue", f132PranksterOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, me.ID), me.ID, 0)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, big)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, small)
	effectstest.PassPriorityAroundTable(t, g)
	// The Giant's base power is the Mouse's 1; the Mouse's is the Giant's 5
	// and its two +1/+1 counters still add: 7.
	if p, tt := f132PT(g, big); p != 1 || tt != 5 {
		t.Errorf("the Giant is %d/%d, want 1/5", p, tt)
	}
	if p, tt := f132PT(g, small); p != 7 || tt != 3 {
		t.Errorf("the Mouse is %d/%d, want 7/3", p, tt)
	}
	// The change is the card's: it stays in a graveyard.
	effectstest.KillCreature(t, g, me.ID, big)
	if p := f132Card(g, big).Effective().Power; p != 1 {
		t.Errorf("in the graveyard the Giant has power %d, want 1", p)
	}
}

func TestF132HighFaePranksterBecomesFourOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "High Fae Prankster", "Creature — Faerie Rogue", f132PranksterOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, me.ID), me.ID, 1)
	effectstest.PassPriorityAroundTable(t, g)
	var id uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Name == "High Fae Prankster" {
			id = c.InstanceID
		}
	}
	if id == uuid.Nil {
		t.Fatal("the Prankster is not on the battlefield")
	}
	if p, tt := f132PT(g, id); p != 4 || tt != 1 {
		t.Errorf("the Prankster is %d/%d, want 4/1", p, tt)
	}
}

// --- Hex, Kellan's Companion -------------------------------------------------

const f132HexOracle = "744bee19-7c44-4968-b82a-3f4101f08d58"

func TestF132HexGrowsAndFetchesItselfFromTheBattlefieldOnAnAdventure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	hex := effectstest.B27Push(g, me.ID, "Hex, Kellan's Companion", "Legendary Creature — Dog", f132HexOracle, "{1}{G}", 1, 1, "G")
	target := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	adv := game.Card{InstanceID: uuid.New(), Name: "Amphibian Accident", TypeLine: "Instant — Adventure", Layout: game.LayoutAdventure,
		OracleID: f132ApprenticeOracle + "#1", ManaCost: "{1}{U}", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(adv)
	effectstest.FillPoolColored(me, "U", 2)
	if err := g.CastSpell(me.ID, adv.InstanceID, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{f132Ref(target)}}); err != nil {
		t.Fatalf("cast the Adventure: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f132Zone(g, hex) != game.ZoneExile {
		t.Fatalf("Hex is in %q, want exile", f132Zone(g, hex))
	}
	c := f132Card(g, hex)
	if c.Counters["fetch"] != 1 {
		t.Errorf("Hex has %d fetch counters, want 1", c.Counters["fetch"])
	}
	if p, tt := f132PT(g, hex); p != 2 || tt != 2 {
		t.Errorf("Hex is %d/%d, want 2/2", p, tt)
	}
}

func TestF132HexComesBackWhenYouCastASpellFromExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	hex := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: hex, Name: "Hex, Kellan's Companion", TypeLine: "Legendary Creature — Dog", OracleID: f132HexOracle,
			ManaCost: "{1}{G}", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneExile}, hex); err != nil {
		t.Fatalf("exile: %v", err)
	}
	g.WithWriteLock(func() { _ = g.AddCounterForEffect(hex, "fetch", 1) })
	// A spell cast from exile: an Adventure creature on its Adventure.
	cheap := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: cheap, Name: "Exiled Bear", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 2, Toughness: 2,
		Owner: me.ID, Controller: me.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneExile}, cheap); err != nil {
		t.Fatalf("exile the bear: %v", err)
	}
	g.WithWriteLock(func() {
		g.GrantCastPermissionOverCardForEffect(cheap, game.CastPermission{Player: me.ID, CastOnly: true, Duration: game.WhileInZoneDuration()})
	})
	effectstest.FillPool(me, 1)
	if err := g.CastSpell(me.ID, cheap, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast from exile: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if f132Zone(g, hex) == game.ZoneExile {
		t.Error("Hex stayed in exile after a spell was cast from exile")
	}
}
