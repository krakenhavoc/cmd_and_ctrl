package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b900_cards_test.go — Limited Edition Alpha, batch 900 (S82 OLD,
// #5642): damage. Every test plays the real catalog entry through the engine.

const (
	oldB900IllusionaryMask  = "05ac866d-0405-4d25-986a-c10fcfc097e6"
	oldB900PowerSurge       = "156b2228-f7b2-4816-b894-c4953a32c05f"
	oldB900CopperTablet     = "16d1023b-2162-4010-8bf4-218dbe7c99a0"
	oldB900VolcanicEruption = "4c15889e-3172-413b-b805-a2b7ad05f636"
	oldB900AnkhOfMishra     = "63c1eda1-3e6f-4e9c-adf3-a43164df98bb"
	oldB900PsionicBlast     = "7f221ad6-7ec4-483d-a6b5-1456c95c1cad"
	oldB900Fastbond         = "e27193b7-1a47-4555-865d-b1fd4c6d597f"
	oldB900ForceOfNature    = "e3c4c27d-f263-4c69-a4fe-2928136ff68b"
	oldB900Bear             = "Creature — Bear"
)

func TestOldB900EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB900IllusionaryMask: "Illusionary Mask", oldB900PowerSurge: "Power Surge", oldB900CopperTablet: "Copper Tablet",
		oldB900VolcanicEruption: "Volcanic Eruption", oldB900AnkhOfMishra: "Ankh of Mishra", oldB900PsionicBlast: "Psionic Blast",
		oldB900Fastbond: "Fastbond", oldB900ForceOfNature: "Force of Nature",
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

func TestOldB900CopperTabletDamagesEachPlayerAtTheirOwnUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Copper Tablet", "Artifact", oldB900CopperTablet, false)
	mine, theirs := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != theirs-1 {
		t.Errorf("the opponent has %d life, want %d", got, theirs-1)
	}
	if got := effectstest.LifeOf(g, me.ID); got != mine {
		t.Errorf("the Tablet's controller lost life in another player's upkeep: %d, want %d", got, mine)
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != mine-1 {
		t.Errorf("the controller has %d life, want %d", got, mine-1)
	}
}

func TestOldB900PowerSurgeCountsLandsThatWereUntappedAsTheTurnBegan(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Power Surge", "Enchantment", oldB900PowerSurge, false)
	effectstest.PushLandFor(g, opp.ID, "Forest", "Basic Land — Forest")
	effectstest.PushLandFor(g, opp.ID, "Forest", "Basic Land — Forest")
	tapped := effectstest.PushLandFor(g, opp.ID, "Forest", "Basic Land — Forest")
	effectstest.TapForTest(t, g, tapped)
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	// Two lands were untapped as the turn began; the untap step untapped the third.
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("the opponent has %d life, want %d (two untapped lands as the turn began)", got, life-2)
	}
}

func TestOldB900AnkhOfMishraDamagesTheControllerOfAnyEnteringLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Ankh of Mishra", "Artifact", oldB900AnkhOfMishra, false)
	effectstest.AdvanceToMain(t, g)
	mine, theirs := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID)
	land := effectstest.PushLandFor(g, opp.ID, "Forest", "Basic Land — Forest")
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventETB, CardID: land, Actor: opp.ID}) })
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != theirs-2 {
		t.Errorf("the land's controller has %d life, want %d", got, theirs-2)
	}
	if got := effectstest.LifeOf(g, me.ID); got != mine {
		t.Errorf("the Ankh's controller lost life: %d, want %d", got, mine)
	}
	effectstest.B12PlayFromHand(t, g, "Forest", "Basic Land — Forest", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != mine-2 {
		t.Errorf("after playing a land the Ankh's controller has %d life, want %d", got, mine-2)
	}
}

func TestOldB900PsionicBlastHitsTheTargetForFourAndYouForTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine, theirs := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID)
	effectstest.CastCatalogSpell(t, g, "Psionic Blast", "Instant", oldB900PsionicBlast, effectstest.PlayerRefs(opp.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != theirs-4 {
		t.Errorf("the target has %d life, want %d", got, theirs-4)
	}
	if got := effectstest.LifeOf(g, me.ID); got != mine-2 {
		t.Errorf("the caster has %d life, want %d", got, mine-2)
	}
}

func TestOldB900FastbondAllowsAnyNumberOfLandsAndHurtsAfterTheFirst(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Fastbond", "Enchantment", oldB900Fastbond, false)
	effectstest.AdvanceToMain(t, g)
	life := effectstest.LifeOf(g, me.ID)
	for i := 1; i <= 3; i++ {
		effectstest.B12PlayFromHand(t, g, "Forest", "Basic Land — Forest", "", game.CastSpellParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
		if want := life - (i - 1); effectstest.LifeOf(g, me.ID) != want {
			t.Fatalf("after land %d the player has %d life, want %d", i, effectstest.LifeOf(g, me.ID), want)
		}
	}
}

func TestOldB900ForceOfNatureHitsForEightUnlessYouPayFourGreen(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		id := effectstest.PushCatalogPermanent(g, me.ID, "Force of Nature", "Creature — Elemental", oldB900ForceOfNature, false)
		if !effectstest.HasEffectiveKeyword(t, g, id, "trample") {
			t.Fatal("Force of Nature lacks trample")
		}
		life := effectstest.LifeOf(g, me.ID)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
		if pay {
			effectstest.FloatMana(t, g, me, "{G}{G}{G}{G}")
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		want := life
		if !pay {
			want = life - 8
		}
		if got := effectstest.LifeOf(g, me.ID); got != want {
			t.Errorf("paid=%v: life %d, want %d", pay, got, want)
		}
	}
}

func TestOldB900VolcanicEruptionDestroysXMountainsAndDamagesEveryoneByHowManyDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	m1 := effectstest.PushLandFor(g, opp.ID, "Mountain", "Basic Land — Mountain")
	m2 := effectstest.PushLandFor(g, me.ID, "Mountain", "Basic Land — Mountain")
	forest := effectstest.PushLandFor(g, opp.ID, "Forest", "Basic Land — Forest")
	bear := effectstest.B12Creature(g, opp.ID, "Bear", oldB900Bear, 2, 2)
	tough := effectstest.B12Creature(g, opp.ID, "Tough", oldB900Bear, 2, 3)
	if _, err := effectstest.AssistCardCastXErr(t, g, "Volcanic Eruption", "Sorcery", oldB900VolcanicEruption, "{X}{U}{U}{U}",
		[]string{"U", "U", "U", "U", "U"}, 2, []game.TargetRef{effectstest.Pr7aCard(m1), effectstest.Pr7aCard(forest)}); err == nil {
		t.Fatal("Volcanic Eruption targeted a Forest")
	}
	mine, theirs := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID)
	effectstest.AssistCardCastX(t, g, "Volcanic Eruption", "Sorcery", oldB900VolcanicEruption, "{X}{U}{U}{U}",
		[]string{"U", "U", "U", "U", "U"}, 2, []game.TargetRef{effectstest.Pr7aCard(m1), effectstest.Pr7aCard(m2)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(m1) || g.Battlefield.Contains(m2) {
		t.Error("a targeted Mountain survived")
	}
	if !g.Battlefield.Contains(forest) {
		t.Error("the Forest was destroyed")
	}
	if g.Battlefield.Contains(bear) {
		t.Error("the 2/2 survived 2 damage")
	}
	if !g.Battlefield.Contains(tough) {
		t.Error("the 2/3 died to 2 damage")
	}
	if got := effectstest.LifeOf(g, opp.ID); got != theirs-2 {
		t.Errorf("the opponent has %d life, want %d", got, theirs-2)
	}
	if got := effectstest.LifeOf(g, me.ID); got != mine-2 {
		t.Errorf("the caster has %d life, want %d", got, mine-2)
	}
}

func TestOldB900IllusionaryMaskOffersTheCreatureCardsTheSpentManaCouldPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mask := effectstest.PushCatalogPermanent(g, me.ID, "Illusionary Mask", "Artifact", oldB900IllusionaryMask, false)
	cheap := effectstest.PushCatalogHandCard(me, "Cheap", "Creature — Bear", "")
	big := effectstest.PushCatalogHandCard(me, "Big", "Creature — Giant", "")
	g.WithWriteLock(func() {
		for i := range me.Hand.Cards {
			switch me.Hand.Cards[i].InstanceID {
			case cheap:
				me.Hand.Cards[i].ManaCost, me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = "{1}{G}", 2, 2
			case big:
				me.Hand.Cards[i].ManaCost, me.Hand.Cards[i].Power, me.Hand.Cards[i].Toughness = "{4}{G}{G}", 5, 5
			}
		}
	})
	effectstest.FloatMana(t, g, me, "{G}{C}")
	if err := g.ActivateCatalogAbility(me.ID, mask, 0, game.ActivateAbilityParams{XValue: 2, Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	var offer *game.PendingChoice
	for i := 0; i < 8 && offer == nil; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoiceResolutionCast {
				offer = c
			}
		}
	}
	if offer == nil {
		t.Fatal("the Mask offered no face-down cast")
	}
	if !slices.Contains(offer.DiscardOptions, cheap) || slices.Contains(offer.DiscardOptions, big) {
		t.Fatalf("the offer %v should hold the {1}{G} creature and not the six-drop", offer.DiscardOptions)
	}
	if err := g.CastForResolutionChoice(me.ID, offer.ID, cheap, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast it face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var faceDown bool
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == cheap {
				faceDown = c.FaceDown && c.FaceDownKind == game.FaceDownMasked
			}
		}
	})
	if !faceDown {
		t.Error("the creature did not enter face down and masked")
	}
}

func TestOldB900IllusionaryMaskIsASorceryOnlyAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mask := effectstest.PushCatalogPermanent(g, me.ID, "Illusionary Mask", "Artifact", oldB900IllusionaryMask, false)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, mask, 0, game.ActivateAbilityParams{XValue: 2, Strict: true}); err == nil {
		t.Error("the Mask was activated outside a main phase")
	}
}

var _ = uuid.Nil
