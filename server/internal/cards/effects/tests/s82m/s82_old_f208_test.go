package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f208_test.go — S82 gap7 batch f208 (#6479): spellbook cards on
// the S7-18 seam. Each test plays the real catalog entry; f210Draft and
// f210ConjuredIn are in s82_old_f210_test.go.

const (
	f208SkyforgeOracle  = "8f2edf05-2783-450b-9a64-1f012de200b1"
	f208ArrayOracle     = "ac50acc1-b1dd-45a0-905b-785562488d38"
	f208DjinnOracle     = "873f362b-1307-4464-980d-8f064b9382f0"
	f208SlimefootOracle = "71186adb-cb2a-489d-aef8-b4e60942b9fe"
	f208HoarderOracle   = "a7536283-e209-4add-a640-e52b072b2cd7"
	f208DemonOracle     = "5bacbb8c-80d2-4127-93fe-e4d71e27a21d"
	f208ArmorerOracle   = "2c4a0410-0dfc-461f-8dd5-2a91cf85ffef"
	f208EngineOracle    = "b9e5f1dc-359f-4767-9d71-90766d2420b4"
	f208SpritesOracle   = "62d11a21-849c-46f4-9cdb-d92be00082a9"
)

func TestF208SlimefootDraftsWhenASwampOrForestEntersButNotOtherLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Slimefoot, Thallid Transplant", "Legendary Creature — Fungus", f208SlimefootOracle, false)
	effectstest.EnterFromHand(t, g, me.ID, "Plains", "Basic Land — Plains", "")
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a Plains drafted")
	}
	effectstest.EnterFromHand(t, g, me.ID, "Swamp", "Basic Land — Swamp", "")
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Slimefoot, Thallid Transplant", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("conjured %v, want %q", got, took)
	}
}

func TestF208SkywriterDjinnConjuresUntilTheHandMatchesTheDomainCount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	for _, land := range []struct{ name, typ string }{{"Island", "Basic Land — Island"}, {"Swamp", "Basic Land — Swamp"}, {"Forest", "Basic Land — Forest"}} {
		effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, land.name, land.typ, "", false)
	}
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.EnterFromHand(t, g, me.ID, "Skywriter Djinn", "Creature — Djinn", f208DjinnOracle)
	effectstest.PassPriorityAroundTable(t, g)
	got := f210ConjuredIn(g, func() *game.Zone { return me.Hand })
	if len(got) != 3 {
		t.Fatalf("conjured %v, want three cards for three basic land types", got)
	}
	for _, n := range got {
		if !slices.Contains(effects.Spellbook("Skywriter Djinn"), n) {
			t.Errorf("%q is not in the spellbook", n)
		}
	}
}

func TestF208GoblinInfluxArrayConjuresAtYourEndStepAndCutsGoblinSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Goblin Influx Array", "Enchantment", f208ArrayOracle, false)
	effectstest.AdvanceToStepOf(t, g, 0, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	got := f210ConjuredIn(g, func() *game.Zone { return me.Hand })
	if len(got) != 1 || !slices.Contains(effects.Spellbook("Goblin Influx Array"), got[0]) {
		t.Fatalf("conjured %v, want one card of the spellbook", got)
	}
	spec, ok := effects.Lookup(f208ArrayOracle)
	if !ok || len(spec.CostModifiers) != 1 || spec.CostModifiers[0].Unit == nil || spec.CostModifiers[0].UnitColorsOnly {
		t.Fatalf("cost modifiers %+v, want one {R} reduction that may fall back on generic mana", spec.CostModifiers)
	}
}

func TestF208GlimmerHoarderLosesLifeDraftsAndTheCardPerpetuallyBecomesAnEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Glimmer Hoarder", "Creature — Human Survivor", f208HoarderOracle, false)
	// Untapped: nothing at the second main phase.
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("an untapped Glimmer Hoarder drafted")
	}
	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	effectstest.AdvanceTo(t, g2, game.StepPrecombatMain)
	h2 := effectstest.PushCatalogPermanentWithID(g2, uuid.New(), me2.ID, "Glimmer Hoarder", "Creature — Human Survivor", f208HoarderOracle, false)
	g2.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g2, h2).Tapped = true })
	life := me2.Life
	effectstest.AdvanceTo(t, g2, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g2)
	_, took := f210Draft(t, g2, me2.ID, "Glimmer Hoarder", 0)
	if me2.Life != life-1 {
		t.Errorf("life %d, want %d", me2.Life, life-1)
	}
	c, ok := effectstest.HandCardNamed(me2, took)
	if !ok || !c.HasCardType("enchantment") {
		t.Fatalf("the drafted %q is not an enchantment in hand: %+v", took, c.TypeLine)
	}
}

func TestF208SupportSkyforgeMakesFourServosWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.EnterFromHand(t, g, me.ID, "Support Skyforge", "Artifact — Vehicle", f208SkyforgeOracle)
	effectstest.PassPriorityAroundTable(t, g)
	servos := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Name == "Servo" {
				servos++
			}
		}
	})
	if servos != 4 {
		t.Fatalf("%d Servo tokens, want 4", servos)
	}
}

func TestF208SupportSkyforgeDraftsAVehicleThatBecomesACreatureWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	sk := effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Support Skyforge", "Artifact — Vehicle", f208SkyforgeOracle, false)
	crew := effectstest.PushCrewerForTest(g, me.ID, "Crew Member", 4)
	effectstest.DftABCrew(t, g, me, sk, 0, crew)
	effectstest.DeclareAttack(t, g, opp.ID, sk)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Support Skyforge", 0)
	c, ok := effectstest.HandCardNamed(me, took)
	if !ok || !c.HasCardType("creature") || !c.HasCardType("artifact") {
		t.Fatalf("the drafted %q is %q in hand, want an artifact creature", took, c.TypeLine)
	}
}

func TestF208ThoughtstealSpritesDraftsThenDiscardsOncePerOpponentsTurn(t *testing.T) {
	spec, ok := effects.Lookup(f208SpritesOracle)
	if !ok || !slices.Contains(spec.PrintedKeywords, game.KeywordDoubleTeam) || !slices.Contains(spec.PrintedKeywords, "flying") {
		t.Fatalf("keywords %v, want flying and double team", spec.PrintedKeywords)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Thoughtsteal Sprites", "Creature — Faerie Rogue", f208SpritesOracle, false)
	effectstest.AdvanceToStepOf(t, g, 1, game.StepPrecombatMain)
	cast := func(name string) {
		spell := game.NewCard(name, me.ID)
		spell.TypeLine = "Instant"
		spell.ManaCost = "{0}"
		g.WithWriteLock(func() { me.Hand.PushTop(spell) })
		if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast %s: %v", name, err)
		}
	}
	cast("Test Flash One")
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, me.ID, "Thoughtsteal Sprites", 0)
	if effectstest.LatestChooseCardsFor(g, me.ID) == nil {
		t.Fatal("no discard after the draft")
	}
	_ = took
}

func TestF208ThoughtstealSpritesDoesNotDraftOnYourOwnTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanentWithID(g, uuid.New(), me.ID, "Thoughtsteal Sprites", "Creature — Faerie Rogue", f208SpritesOracle, false)
	spell := game.NewCard("Test Flash One", me.ID)
	spell.TypeLine = "Instant"
	spell.ManaCost = "{0}"
	g.WithWriteLock(func() { me.Hand.PushTop(spell) })
	if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a spell on the controller's own turn drafted")
	}
}

func TestF208AdaptiveArmorerDraftsAnEquipmentOntoTheBattlefieldAndAttachesItToATarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 2, 2)
	effectstest.EnterFromHand(t, g, me.ID, "Adaptive Armorer", "Creature — Giant Warrior", f208ArmorerOracle)
	effectstest.PassPriorityAroundTable(t, g)
	// Citizen's Crowbar re-attaches itself to its own Citizen token as it
	// enters, so it never stays on the target: take any other offer.
	index := 0
	if pick := effectstest.LatestOptionPickFor(g, me.ID); pick != nil {
		for i, o := range pick.PickOptions {
			if o.Label != "Citizen's Crowbar" {
				index = i
				break
			}
		}
	}
	_, took := f210Draft(t, g, me.ID, "Adaptive Armorer", index)
	effectstest.PassPriorityAroundTable(t, g)
	var eq uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Conjured && c.Name == took {
				eq = c.InstanceID
			}
		}
	})
	if eq == uuid.Nil {
		t.Fatalf("the drafted %q is not on the battlefield", took)
	}
	// The drafted Equipment can carry its own enters trigger that also
	// targets a creature (Maul of the Skyclaves), so answer every target
	// prompt with the bear until the stack settles. Two triggers of one
	// controller then wait on their order (CR 603.3b): keep the offered one.
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 3; i++ {
		effectstest.AnswerPickTargetIfOpen(t, g, bear)
		if order := effectstest.OpenTriggerOrder(g, me.ID); order != nil {
			if err := g.ResolveTriggerOrder(order.ID, me.ID, append([]uuid.UUID(nil), order.TriggerOrderIDs...)); err != nil {
				t.Fatalf("ResolveTriggerOrder: %v", err)
			}
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if effectstest.AttachedTo(t, g, eq, bear) {
		return
	}
	// An Equipment whose own enters trigger makes a token and attaches
	// itself to it (Citizen's Crowbar) resolves after the Armorer's
	// attach and moves on: then it rides that new token.
	var onToken bool
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == eq && c.AttachedTo.ID != uuid.Nil {
				for _, h := range g.Battlefield.Cards {
					if h.InstanceID == c.AttachedTo.ID && h.IsToken() {
						onToken = true
					}
				}
			}
		}
	})
	if !onToken {
		t.Fatalf("%q is not attached to the target", took)
	}
}

func TestF208RazorDemonMakesTheTargetOpponentDraftAndMayCastItFree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastCatalogSpell(t, g, "Razor Demon", "Creature — Demon", f208DemonOracle, nil)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("the Demon's controller was asked to draft")
	}
	_, took := f210Draft(t, g, opp.ID, "Razor Demon", 0)
	if got := f210ConjuredIn(g, func() *game.Zone { return opp.Hand }); len(got) != 1 || got[0] != took {
		t.Fatalf("the opponent's hand holds %v, want the drafted %q", got, took)
	}
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 0 {
		t.Fatalf("the controller's hand holds %v", got)
	}
	card, ok := effectstest.HandCardNamed(opp, took)
	if !ok {
		t.Fatalf("%q is not in the opponent's hand", took)
	}
	effectstest.MustResolutionCastOffer(t, g, opp.ID, game.MayCastKeywordFreeCast, card.InstanceID)
	if effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
		t.Fatal("the Demon's controller was offered the free cast")
	}
	effectstest.DeclineResolutionCast(t, g, opp.ID)
	if _, still := effectstest.HandCardNamed(opp, took); !still {
		t.Fatal("declining the free cast took the card out of the opponent's hand")
	}
}

func TestF208RazorDemonsOpponentCanCastTheDraftedCardForFree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.CastCatalogSpell(t, g, "Razor Demon", "Creature — Demon", f208DemonOracle, nil)
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	_, took := f210Draft(t, g, opp.ID, "Razor Demon", 0)
	card, _ := effectstest.HandCardNamed(opp, took)
	effectstest.MustResolutionCastOffer(t, g, opp.ID, game.MayCastKeywordFreeCast, card.InstanceID)
	if err := effectstest.CastThroughResolutionCast(t, g, opp.ID, card.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("casting the drafted %q free: %v", took, err)
	}
	if _, still := effectstest.HandCardNamed(opp, took); still {
		t.Fatalf("%q is still in the opponent's hand after being cast", took)
	}
	_ = me
}

func TestF208ProteanWarEngineDraftsAsItEntersAndCrewedBecomesACopyOfTheExiledCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	eng := effectstest.EnterFromHand(t, g, me.ID, "Protean War Engine", "Artifact — Vehicle", f208EngineOracle)
	_, took := f210Draft(t, g, me.ID, "Protean War Engine", 1)
	if got := f210ConjuredIn(g, func() *game.Zone { return me.Hand }); len(got) != 0 {
		t.Fatalf("the drafted card stayed in hand: %v", got)
	}
	exiled := f210ConjuredIn(g, func() *game.Zone { return g.Exile })
	if len(exiled) != 1 || exiled[0] != took {
		t.Fatalf("exiled %v, want %q", exiled, took)
	}
	crew := effectstest.PushCrewerForTest(g, me.ID, "Crew Member", 3)
	effectstest.DftABCrew(t, g, me, eng, 0, crew)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, eng)
	if !ok {
		t.Fatal("the Engine left the battlefield")
	}
	if c.Name != took {
		t.Fatalf("the crewed Engine is %q, want a copy of %q", c.Name, took)
	}
	if !c.HasCardType("artifact") || !c.HasSubtype("Vehicle") {
		t.Errorf("the copy is %q, want a Vehicle artifact", c.TypeLine)
	}
}
