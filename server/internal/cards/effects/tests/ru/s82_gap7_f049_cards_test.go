package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f049_cards_test.go — S82 gap batch f049 (#6479). Every test plays
// the real catalog entry through the engine.

const (
	f049RockLobster = "ebed673b-c332-4afa-b9ad-31ff9da5839b"
	f049Timmy       = "c32f282f-c9c6-48f2-b226-f0f9e851c69c"
	f049Who         = "adfe1b07-dd82-4c39-a7a6-ded0b1c39761"
	f049Eel         = "8c56530b-098a-4afd-9022-76bfaa1f6a7c"
	f049Embiggen    = "8b7335e2-0e79-4406-84c1-d6b707cb72c3"
	f049Fluros      = "1862716c-02b9-4f0f-8d47-5ac8c86c32d4"
	f049Planet      = "19d34126-8266-4da1-b7ef-67ecfa2dbbee"
	f049Band        = "eeaa03c9-533f-4067-a2c8-86f3b9e58583"
	f049Starlight   = "5c4e9401-537c-4bf6-bd07-d2abc43612c9"
)

func TestF049EveryCardIsRegisteredFull(t *testing.T) {
	for id, name := range map[string]string{
		f049RockLobster: "Rock Lobster", f049Timmy: "Timmy, Power Gamer", f049Who: "Who", f049Who + "#1": "What",
		f049Who + "#2": "When", f049Who + "#3": "Where", f049Who + "#4": "Why", f049Eel: "Eelectrocute",
		f049Embiggen: "Embiggen", f049Fluros: "Fluros of Myra's Marvels", f049Planet: "Nearby Planet",
		f049Band: "One-Clown Band", f049Starlight: "Starlight Spectacular",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v as %q (%v, caveats %v)", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF049RockLobsterStopsCreaturesNamedScissorsLizard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Rock Lobster", "Artifact Creature — Lobster", f049RockLobster, false)
	lizard := effectstest.B12Creature(g, me.ID, "Scissors Lizard", "Creature — Lizard", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(lizard, opp.ID); err == nil {
		t.Error("a Scissors Lizard attacked under Rock Lobster")
	}
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Errorf("another creature could not attack: %v", err)
	}
}

func TestF049TimmyPutsACreatureCardFromHandOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	timmy := effectstest.PushCatalogPermanent(g, me.ID, "Timmy, Power Gamer", "Legendary Creature — Human Gamer", f049Timmy, false)
	bear := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: bear, Name: "Hand Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, timmy, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with no mana")
	}
	effectstest.FloatForTest(g, me, "CCCC")
	if err := g.ActivateCatalogAbility(me.ID, timmy, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if p == nil {
		t.Fatal("no put offered")
	}
	if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.OnBattlefieldByID(g, bear) {
		t.Error("the creature card is not on the battlefield")
	}
}

func TestF049OneClownBandPumpsATargetRobotOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	band := effectstest.PushCatalogPermanent(g, me.ID, "One-Clown Band", "Artifact Creature — Clown Robot Bard", f049Band, false)
	robot := effectstest.B12Creature(g, me.ID, "Robo", "Artifact Creature — Robot", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatForTest(g, me, "CCR")
	if err := g.ActivateCatalogAbility(me.ID, band, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("targeted a non-Robot")
	}
	if err := g.ActivateCatalogAbility(me.ID, band, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(robot)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, robot); p != 3 {
		t.Errorf("Robot power = %d, want 3", p)
	}
}

func f049Split(p *game.Player) uuid.UUID {
	face := func(name, cost, text string, colors ...string) game.Face {
		return game.Face{Name: name, TypeLine: "Instant", ManaCost: cost, Colors: colors, OracleText: text}
	}
	return effectstest.S39Split(p, f049Who, "hand",
		face("Who", "{X}{W}", "Target player gains X life.", "W"),
		face("What", "{2}{R}", "Destroy target artifact.", "R"),
		face("When", "{2}{U}", "Counter target creature spell.", "U"),
		face("Where", "{3}{B}", "Destroy target land.", "B"),
		face("Why", "{1}{G}", "Destroy target enchantment.", "G"),
	)
}

func TestF049WhoWhatWhenWhereWhyIsOneCardOfFiveHalves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := f049Split(me)
	c, ok := effectstest.HandCardByID(g, me, id)
	if !ok || !game.IsSplitCard(c) {
		t.Fatal("not a split card in hand")
	}
	if faces := c.CastableFaces(); len(faces) != 5 {
		t.Errorf("castable faces %v, want all five", faces)
	}
}

func TestF049WhoGainsXLifeAndWhatDestroysAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	life := effectstest.LifeOf(g, me.ID)
	id := f049Split(me)
	effectstest.FloatForTest(g, me, "WWW")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Face: 0, XValue: 2, Targets: []game.TargetRef{effectstest.PlayerTarget(me.ID)}}); err != nil {
		t.Fatalf("cast Who: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life+2 {
		t.Errorf("life %d → %d, want +2", life, got)
	}
	art := effectstest.PushCatalogPermanent(g, opp.ID, "Rock", "Artifact", "", false)
	id2 := f049Split(me)
	effectstest.FloatForTest(g, me, "RRR")
	if err := g.CastSpell(me.ID, id2, game.CastSpellParams{Strict: true, Face: 1, Targets: effectstest.CardRefs(art)}); err != nil {
		t.Fatalf("cast What: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.OnBattlefieldByID(g, art) {
		t.Error("What did not destroy the artifact")
	}
}

func TestF049EmbiggenCountsSupertypesTypesAndSubtypes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	// Legendary + Artifact + Creature + Golem + Soldier = 5.
	target := effectstest.B12Creature(g, me.ID, "Big Guy", "Legendary Artifact Creature — Golem Soldier", 1, 1)
	if err := effectstest.CastCatalogSpellErr(t, g, "Embiggen", "Instant", f049Embiggen, effectstest.CardRefs(target)); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, target); p != 6 || tough != 6 {
		t.Errorf("Big Guy is %d/%d, want 6/6", p, tough)
	}
}

func TestF049EmbiggenCantTargetABrushwagg(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	wagg := effectstest.B12Creature(g, me.ID, "Wagg", "Creature — Brushwagg", 1, 1)
	if err := effectstest.CastCatalogSpellErr(t, g, "Embiggen", "Instant", f049Embiggen, effectstest.CardRefs(wagg)); err == nil {
		t.Error("Embiggen targeted a Brushwagg")
	}
}

func TestF049NearbyPlanetIsEveryLandTypeEverywhere(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	hand := effectstest.HandCardFull(me, "Nearby Planet", "Land", "", f049Planet, nil)
	c, _ := effectstest.HandCardByID(g, me, hand)
	for _, st := range []string{"Plains", "Island", "Swamp", "Mountain", "Forest", "Desert", "Gate", "Lair", "Locus", "Urza's", "Power-Plant"} {
		if !c.HasSubtype(st) {
			t.Errorf("in hand it is not a %s", st)
		}
	}
	bf := effectstest.PushCatalogPermanent(g, me.ID, "Nearby Planet", "Land", f049Planet, false)
	bc := effectstest.GaLayered(t, g, bf)
	for _, st := range []string{"Plains", "Island", "Swamp", "Mountain", "Forest", "Town", "Sphere"} {
		if !bc.HasSubtype(st) {
			t.Errorf("on the battlefield it is not a %s", st)
		}
	}
}

func TestF049EelectrocuteDamagesAndIsCastableFromTheGraveyardAfterRollingASix(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	card := uuid.New()
	me.Graveyard.PushTop(game.Card{InstanceID: card, Name: "Eelectrocute", TypeLine: "Instant", ManaCost: "{1}{R}", OracleID: f049Eel, Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
	effectstest.FloatForTest(g, me, "RR")
	cast := func() error {
		return g.CastSpell(me.ID, card, game.CastSpellParams{
			Strict: true, FromZone: string(game.ZoneGraveyard), AlternativeCost: "eelectrocute-graveyard",
			Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)},
		})
	}
	if err := cast(); err == nil {
		t.Fatal("cast from the graveyard before rolling a 6")
	}
	src := uuid.New()
	key := effectstest.D5681Key(t, src, 6, 1, func(r []int) bool { return r[0] == 6 })
	g.SetRNGKeyForTest(key)
	effectstest.PushCatalogPermanentWithID(g, src, me.ID, "Roller", "Creature — Bear", "", false)
	effectstest.D5681Roll(t, g, me.ID, src, 6, 1, 0)
	if err := cast(); err != nil {
		t.Fatalf("cast from the graveyard after rolling a 6: %v", err)
	}
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("life %d → %d, want -2", life, got)
	}
	if me.Graveyard.Contains(card) {
		t.Error("the card went back to the graveyard instead of exile")
	}
}

func TestF049FlurosAnimatesAnyArtifactOrCreatureOnAMatchingCast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	fl := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: fl, Name: "Fluros of Myra's Marvels", TypeLine: "Legendary Creature — Merfolk Performer", ManaCost: "{2}{U}{U}", OracleID: f049Fluros, Power: 3, Toughness: 4, Owner: me.ID, Controller: me.ID})
	effectstest.FloatForTest(g, me, "UUUU")
	if err := g.CastSpell(me.ID, fl, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast Fluros: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 5)
	effectstest.PassPriorityAroundTable(t, g)
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	// A 5/1 creature spell has power 5: the trigger goes on the stack with a target.
	spell := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: spell, Name: "Five Power", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 5, Toughness: 1, Owner: me.ID, Controller: me.ID})
	effectstest.FloatForTest(g, me, "C")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the 5-power spell: %v", err)
	}
	effectstest.AnswerTriggerTargets(t, g, me.ID, rock)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, rock); p != 5 || tough != 5 {
		t.Errorf("the Rock is %d/%d, want 5/5", p, tough)
	}
	if c, ok := effectstest.CardOnBattlefield(g, rock); !ok || !c.IsCreature() {
		t.Error("the Rock is not a creature")
	}
	// A spell with power 4 is not the chosen 5: nothing triggers.
	other := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: other, Name: "Four Power", TypeLine: "Creature — Bear", ManaCost: "{1}", Power: 4, Toughness: 4, Owner: me.ID, Controller: me.ID})
	effectstest.FloatForTest(g, me, "C")
	if err := g.CastSpell(me.ID, other, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast the 4-power spell: %v", err)
	}
	if len(g.PendingTriggers) != 0 {
		t.Error("Fluros triggered for the wrong number")
	}
}

func TestF049StarlightSpectacularLinesCreaturesUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Starlight Spectacular", "Enchantment", f049Starlight, false)
	a := effectstest.B12Creature(g, me.ID, "A", "Creature — Bear", 1, 1)
	b := effectstest.B12Creature(g, me.ID, "B", "Creature — Bear", 1, 1)
	c := effectstest.B12Creature(g, me.ID, "C", "Creature — Bear", 1, 1)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	pick := func(id uuid.UUID) {
		t.Helper()
		p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
		if p == nil {
			t.Fatal("no line-up prompt")
		}
		if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{id}); err != nil {
			t.Fatalf("ResolveChooseCards: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	pick(b)
	pick(a)
	for id, want := range map[uuid.UUID]int{b: 1, a: 2, c: 3} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("power = %d, want %d", p, want)
		}
	}
}
