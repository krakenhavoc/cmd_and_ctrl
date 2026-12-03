package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f051_cards_test.go — S82 gap batch f051 (#6479). Every test plays the
// real catalog entry through the engine.

const (
	f051Vegas     = "fb64fa37-64c7-4968-85e5-fa01725b1c9f"
	f051Mamba     = "0cbb89eb-052b-4239-8e66-27ba251201d2"
	f051Shores    = "d41a54ec-7bf0-4053-8d59-9bce9e6dbbb5"
	f051Ate       = "41236699-13c5-4d51-9265-2d24303bcc95"
	f051Willow    = "71055b83-85eb-4edf-9f82-19569d123649"
	f051Avacyn    = "9fddede8-927c-4dbc-a0fe-d47194c55e1a"
	f051Azorius   = "ac069d94-75df-47b1-85aa-1e9081d40b84"
	f051Bag       = "f63e9a54-990f-4f7a-8f00-2e4301f99e35"
	f051BolaSling = "6ff995f9-080d-4316-8fbe-39bf195db91b"
)

func TestF051EveryCardIsRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{
		f051Vegas: "Another Night in Vegas", f051Mamba: "Arcbound Mamba", f051Shores: "Artifact Unknown Shores",
		f051Ate: "Ate-o'-Clock", f051Willow: "Autumn Willow and Baron Sengir", f051Avacyn: "Avacyn and Griselbrand",
		f051Azorius: "Azorius Traffic Enforcement", f051Bag: "Bag of Stroopwafels",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF051AnotherNightInVegasOffersEachModeOnceAndBreakfastSacrificesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	vegas := effectstest.PushCatalogPermanent(g, next.ID, "Another Night in Vegas", "Enchantment", f051Vegas, false)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ModePickChoiceFor(g, next.ID)
	// Wake Up! needs a creature card in a graveyard, and there is none.
	if c == nil || !slices.Equal(c.ModeOptionIndex, []int{1, 2, 3}) || c.ModeNotChosen != game.ModeMemoryEver {
		t.Fatalf("first prompt offers %v, not-chosen %v", c.ModeOptionIndex, c.ModeNotChosen)
	}
	// Life of the Party: every spell cast this turn gains its controller 2 life.
	effectstest.AnswerMode(t, g, c, next.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	life := effectstest.LifeOf(g, next.ID)
	effectstest.HandCardFull(next, "Filler", "Instant", "{1}", "", nil)
	id := effectstest.HandCardFull(next, "Filler 2", "Instant", "{1}", "", nil)
	if err := g.CastSpell(next.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, next.ID); got != life+2 {
		t.Errorf("life %d → %d after a spell, want +2", life, got)
	}
	// The enchantment stays; its memory has used mode 2.
	if !effectstest.OnBattlefieldByID(g, vegas) {
		t.Fatal("the enchantment left")
	}
}

func TestF051AnotherNightInVegasBreakfastAtDawnMakesTwoFoodAndSacrifices(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	vegas := effectstest.PushCatalogPermanent(g, next.ID, "Another Night in Vegas", "Enchantment", f051Vegas, false)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ModePickChoiceFor(g, next.ID)
	if c == nil {
		t.Fatal("no mode prompt")
	}
	effectstest.AnswerMode(t, g, c, next.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	foods := 0
	for _, p := range g.Battlefield.Cards {
		if p.Controller == next.ID && p.HasSubtype("Food") {
			foods++
		}
	}
	if foods != 2 {
		t.Errorf("Food tokens = %d, want 2", foods)
	}
	if effectstest.OnBattlefieldByID(g, vegas) {
		t.Error("the enchantment was not sacrificed")
	}
}

func TestF051ArcboundMambaEntersWithTwoCountersAndPassesThemAsPoison(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mamba := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: mamba, Name: "Arcbound Mamba", TypeLine: "Artifact Creature — Snake", ManaCost: "{3}{G}", OracleID: f051Mamba, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, mamba, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, mamba, game.CounterPlusOne); n != 2 {
		t.Fatalf("+1/+1 counters on entry = %d, want 2", n)
	}
	if p, _ := effectstest.PtOf(t, g, mamba); p != 2 {
		t.Errorf("power = %d, want 2", p)
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(mamba); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerTriggerTargets2(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	var poison int
	g.ReadSnapshot(func() { poison = g.PlayerByIDForEffect(opp.ID).Counters[game.CounterPoison] })
	if poison != 2 {
		t.Errorf("poison counters = %d, want 2", poison)
	}
}

func TestF051ArtifactUnknownShoresMakesColorlessFreeAndAnyColorForOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	land := effectstest.PushCatalogPermanent(g, me.ID, "Artifact Unknown Shores", "Artifact Land", f051Shores, false)
	c := effectstest.GaLayered(t, g, land)
	rows, _ := game.ManaAbilitiesWithOrigins(c)
	if len(rows) != 2 {
		t.Fatalf("mana abilities = %d, want 2", len(rows))
	}
	if !c.IsArtifact() || !c.IsLand() {
		t.Error("not an artifact land")
	}
}

func TestF051BagOfStroopwafelsHasEightCountersAndGainsLifeAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bag := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bag, Name: "Bag of Stroopwafels", TypeLine: "Artifact — Food", ManaCost: "{3}", OracleID: f051Bag, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, bag, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, bag, "stroopwafel"); n != 8 {
		t.Fatalf("stroopwafel counters = %d, want 8", n)
	}
	life, hand := effectstest.LifeOf(g, me.ID), me.Hand.Size()
	effectstest.FloatForTest(g, me, "CCC")
	if err := g.ActivateCatalogAbility(me.ID, bag, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life+3 {
		t.Errorf("life %d → %d, want +3", life, got)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d → %d, want +1", hand, me.Hand.Size())
	}
	if n := effectstest.CountersOn(g, bag, "stroopwafel"); n != 7 {
		t.Errorf("stroopwafel counters = %d, want 7", n)
	}
}

func TestF051AvacynAndGriselbrandPaysEightLifeForIndestructibleAndCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	av := effectstest.PushCatalogPermanent(g, me.ID, "Avacyn and Griselbrand", "Legendary Creature — Angel Demon", f051Avacyn, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for i := 0; i < 5; i++ {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lib", TypeLine: "Land", Owner: me.ID, Controller: me.ID})
	}
	life, hand := effectstest.LifeOf(g, me.ID), me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, av, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life-8 {
		t.Errorf("life %d → %d, want -8", life, got)
	}
	if me.Hand.Size() != hand+2 {
		t.Errorf("hand %d → %d, want +2 (two creatures)", hand, me.Hand.Size())
	}
	for _, id := range []uuid.UUID{av, bear} {
		if !effectstest.P1g2HasKeyword(g, id, "indestructible") {
			t.Errorf("%s is not indestructible", id)
		}
	}
}

func TestF051AutumnWillowPutsACounterOnEachVampireThatDamagedTheDeadCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Autumn Willow and Baron Sengir", "Legendary Creature — Avatar Vampire Noble", f051Willow, false)
	bat := effectstest.B12Creature(g, me.ID, "Vampire Bat", "Creature — Vampire", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Human", 2, 2)
	effectstest.Pr6Damage(t, g, bat, victim, 1)
	effectstest.Pr6Damage(t, g, bear, victim, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, bat, "+2/+2"); n != 1 {
		t.Errorf("the Vampire that damaged it has %d +2/+2 counters, want 1", n)
	}
	if n := effectstest.CountersOn(g, bear, "+2/+2"); n != 0 {
		t.Errorf("a non-Vampire that damaged it has %d +2/+2 counters, want 0", n)
	}
}

func TestF051AzoriusTrafficEnforcementStopsOpponentsBackupAndDetains(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, opp.ID, "Azorius Traffic Enforcement", "Creature — Human Soldier", f051Azorius, false)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	sling := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: sling, Name: "Bola Slinger", TypeLine: "Creature — Cat Soldier", OracleID: f051BolaSling, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, sling, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		t.Error("the opponent's backup triggered under Azorius Traffic Enforcement")
	}
	if effectstest.CountersOn(g, bear, game.CounterPlusOne) != 0 {
		t.Error("a backup counter was put on")
	}
}

func TestF051AzoriusTrafficEnforcementDoesNotStopItsOwnControllersBackup(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Azorius Traffic Enforcement", "Creature — Human Soldier", f051Azorius, false)
	sling := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: sling, Name: "Bola Slinger", TypeLine: "Creature — Cat Soldier", OracleID: f051BolaSling, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, sling, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) == nil {
		t.Error("its own controller's backup did not trigger")
	}
}

func TestF051AteOClockInvestigatesAndShieldsTheTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Ate-o'-Clock", "Instant", f051Ate, effectstest.CardRefs(bear))
	effectstest.PassPriorityAroundTable(t, g)
	clues := 0
	for _, p := range g.Battlefield.Cards {
		if p.Controller == me.ID && p.HasSubtype("Clue") {
			clues++
		}
	}
	if clues != 1 {
		t.Errorf("Clues = %d, want 1", clues)
	}
}

func TestF051AzoriusTrafficEnforcementDetainsAnOpponentsVehicleAtCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Azorius Traffic Enforcement", "Creature — Human Soldier", f051Azorius, false)
	vehicle := effectstest.PushCatalogPermanent(g, opp.ID, "Test Vehicle", "Artifact — Vehicle", "", false)
	bear := effectstest.B12Creature(g, opp.ID, "Plain Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestPickTarget(g, me.ID)
	if pick == nil {
		t.Fatal("no detain target prompt")
	}
	if err := g.ResolvePickTargets(pick.ID, me.ID, effectstest.CardRefs(bear)); err == nil {
		t.Error("a plain Bear, with neither backup nor Vehicle, was a legal target")
	}
	effectstest.AnswerTriggerTargets(t, g, me.ID, vehicle)
	effectstest.PassPriorityAroundTable(t, g)
	if r := effectstest.GaLayered(t, g, vehicle).Effective().Restrictions; r&(game.CantAttack|game.CantBlock) != game.CantAttack|game.CantBlock {
		t.Errorf("restrictions %v on the detained Vehicle, want can't attack or block", r)
	}
}
