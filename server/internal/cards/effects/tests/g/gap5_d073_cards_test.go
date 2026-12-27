package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// gap5_d073_cards_test.go — Dissension, S82 gap batch d073 (#5598). Every
// test plays the real catalog entry through the engine.

const (
	d073Novijen    = "6d7f3139-9776-43bb-ae12-12ed4f5c3a51"
	d073OcularHalo = "e649614a-ff23-4234-92f4-6f564cbfe648"
	d073Odds       = "82922f3a-a444-49cf-b136-f30a3c85f791"
	d073Omnibian   = "590a4c09-2d19-40db-8d0d-7765f3b63e38"
	d073Overrule   = "fa43d688-99de-4774-ac2d-2d01866eef58"
	d073PainMag    = "659c749d-2852-4cce-9eba-7ea962f7af6d"
	d073Paladin    = "cd30de8a-87ad-4870-a89f-5745d57ada0a"
	d073Palliation = "b3eb4527-dd8b-4aff-922a-7a4bff72f6be"
	d073Plumes     = "5526dcae-90e8-4102-808d-56c89027898c"
	d073Pride      = "7d595158-73a8-4ebf-aac5-0b5193cef9b7"
)

func TestGap5D073EveryCardIsRegisteredFull(t *testing.T) {
	for _, oracle := range []string{
		d073Novijen, d073OcularHalo, d073Odds, d073Odds + "#1", d073Omnibian, d073Overrule,
		d073PainMag, d073Paladin, d073Palliation, d073Plumes, d073Pride,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", oracle)
			continue
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: completeness %v with %d caveats, want Full with none", spec.Name, spec.Completeness, len(spec.Caveats))
		}
	}
}

func TestGap5D073NovijenSagesGraftsAndDrawsForTwoCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.CastCatalogSpell(t, g, "Novijen Sages", "Creature — Human Advisor Mutant", d073Novijen, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, id, game.CounterPlusOne); got != 4 {
		t.Fatalf("%d +1/+1 counters, want 4", got)
	}
	hand := len(me.Hand.Cards)
	effectstest.FloatForTest(g, me, "C")
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{
		CounterSourceIDs: []uuid.UUID{id}, CounterCounts: []int{2}, Strict: true,
	})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, id, game.CounterPlusOne); got != 2 {
		t.Errorf("%d counters left, want 2", got)
	}
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d → %d, want +1", hand, len(me.Hand.Cards))
	}
}

func TestGap5D073OcularHaloGrantsTapDrawAndGivesVigilance(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	host := effectstest.AuraBear(g, me.ID)
	effectstest.AdvanceToMain(t, g)
	aura := effectstest.AuraCast(t, g, "Ocular Halo", d073OcularHalo, host)
	if !effectstest.AttachedTo(t, g, aura, host) {
		t.Fatal("the Aura did not attach")
	}
	hand := len(me.Hand.Cards)
	effectstest.B16Activate(t, g, me.ID, host, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("the granted ability: hand %d → %d, want +1", hand, len(me.Hand.Cards))
	}
	if !effectstest.B16Tapped(t, g, host) {
		t.Error("the creature did not tap for it")
	}
	if effectstest.HasEffectiveKeyword(t, g, host, "vigilance") {
		t.Fatal("vigilance before the ability")
	}
	effectstest.ApaMana(me, "W")
	effectstest.ApaActivate(t, g, me, aura, 0, game.ActivateAbilityParams{})
	if !effectstest.HasEffectiveKeyword(t, g, host, "vigilance") {
		t.Error("the enchanted creature has no vigilance")
	}
}

func TestGap5D073OddsFlipsToCounterOrCopy(t *testing.T) {
	var counters, copies int
	for i := 0; i < 40 && (counters == 0 || copies == 0); i++ {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		before := opp.Life
		bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
			[]game.TargetRef{effectstest.PlayerTarget(opp.ID)})
		card := game.Card{
			InstanceID: uuid.New(), OracleID: d073Odds, Layout: game.LayoutSplit, Owner: me.ID, Controller: me.ID,
			Faces: []game.Face{{Name: "Odds", TypeLine: "Instant", ManaCost: "{0}"}, {Name: "Ends", TypeLine: "Instant", ManaCost: "{0}"}},
		}
		card.SetFace(0)
		me.Hand.PushTop(card)
		if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Face: 0, Targets: effectstest.CardTarget(bolt)}); err != nil {
			t.Fatalf("cast Odds: %v", err)
		}
		if p := effectstest.PassUntilPickTarget(t, g, me.ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, me.ID, effectstest.PlayerTarget(opp.ID)); err != nil {
				t.Fatalf("ResolvePickTarget: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			copies++
			if opp.Life != before-6 {
				t.Errorf("tails: life %d → %d, want -6 (the Bolt and its copy)", before, opp.Life)
			}
			continue
		}
		counters++
		if opp.Life != before {
			t.Errorf("heads: life %d → %d, want unchanged (the Bolt was countered)", before, opp.Life)
		}
	}
	if counters == 0 || copies == 0 {
		t.Errorf("40 flips gave %d counters and %d copies, want both", counters, copies)
	}
}

func TestGap5D073EndsMakesThemSacrificeTwoAttackers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a := effectstest.B12Creature(g, me.ID, "Attacker A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Attacker B", "Creature — Bear", 2, 2)
	c := effectstest.B12Creature(g, me.ID, "Attacker C", "Creature — Bear", 2, 2)
	effectstest.BrAttack(t, g, a, b, c)
	card := game.Card{
		InstanceID: uuid.New(), OracleID: d073Odds, Layout: game.LayoutSplit, Owner: me.ID, Controller: me.ID,
		Faces: []game.Face{{Name: "Odds", TypeLine: "Instant", ManaCost: "{0}"}, {Name: "Ends", TypeLine: "Instant", ManaCost: "{0}"}},
	}
	card.SetFace(0)
	me.Hand.PushTop(card)
	if err := g.CastSpell(me.ID, card.InstanceID, game.CastSpellParams{Face: 1, Targets: []game.TargetRef{effectstest.PlayerTarget(me.ID)}}); err != nil {
		t.Fatalf("cast Ends: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, me.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, me.ID, b)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !g.Battlefield.Contains(c) {
		t.Errorf("after Ends: A on battlefield %v, B %v, C %v; want only C", g.Battlefield.Contains(a), g.Battlefield.Contains(b), g.Battlefield.Contains(c))
	}
}

func TestGap5D073OmnibianMakesAFrogOfBaseThreeThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	omni := effectstest.B12Push(g, me.ID, "Omnibian", "Creature — Frog", d073Omnibian, 3, 3)
	big := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	small := effectstest.B12Creature(g, opp.ID, "Mouse", "Creature — Mouse", 1, 1)
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, omni, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(big)})
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.EffectivePower(t, g, big); p != 3 {
		t.Errorf("the Ogre has power %d, want 3", p)
	}
	if got := effectstest.EffectiveSubtypes(t, g, big); len(got) != 1 || got[0] != "Frog" {
		t.Errorf("the Ogre's creature types are %v, want [Frog]", got)
	}
	if p := effectstest.EffectivePower(t, g, small); p != 1 {
		t.Errorf("the untargeted Mouse has power %d, want 1", p)
	}
}

func TestGap5D073OverruleCountersUnlessPaidAndGainsX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	// The opponent's spell, then Overrule for X=2 with the opponent unable to pay.
	bolt := effectstest.B10OpponentCastsBolt(t, g, opp, effectstest.PlayerTarget(me.ID))
	life := me.Life
	effectstest.CastXSpell(t, g, "Overrule", "Instant", d073Overrule, "{X}{W}{U}", 2, effectstest.CardTarget(bolt))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, opp.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+2 {
		t.Errorf("life %d → %d, want +2 (the Bolt countered, X life gained)", life, me.Life)
	}
}

func TestGap5D073PainMagnificationDiscardsOnThreeFromOneSource(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Pain Magnification", "Enchantment", d073PainMag, false)
	src := effectstest.B12Creature(g, me.ID, "Source", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	hand := len(opp.Hand.Cards)
	effectstest.EmitNoncombatDamage(g, src, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.DiscardChoiceFor(g, opp.ID) != nil {
		t.Fatal("2 damage from one source asked for a discard")
	}
	effectstest.EmitNoncombatDamage(g, src, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.DiscardOwed(g, opp.ID); n != 1 {
		t.Fatalf("3 damage: the opponent owes %d discards, want 1", n)
	}
	if effectstest.DiscardChoiceFor(g, me.ID) != nil {
		t.Error("the enchantment's controller was asked to discard")
	}
	effectstest.DiscardFromHand(t, g, opp.ID)
	if len(opp.Hand.Cards) != hand-1 {
		t.Errorf("hand %d → %d, want -1", hand, len(opp.Hand.Cards))
	}
}

func TestGap5D073PaladinOfPrahvGainsLifeAndForecasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	paladin := effectstest.B12Push(g, me.ID, "Paladin of Prahv", "Creature — Human Knight", d073Paladin, 3, 4)
	effectstest.AdvanceToMain(t, g)
	life := me.Life
	effectstest.EmitNoncombatDamage(g, paladin, opp.ID, 3)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d → %d, want +3", life, me.Life)
	}

	// Forecast: only in my upkeep, once, the card stays in hand, and the
	// target's damage this turn gains that much.
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	card := effectstest.HandCardFull(me2, "Paladin of Prahv", "Creature — Human Knight", "{4}{W}{W}", d073Paladin, []string{"W"})
	ogre := effectstest.B12Creature(g2, me2.ID, "Ogre", "Creature — Ogre", 4, 4)
	effectstest.AdvanceToMain(t, g2)
	effectstest.FillPoolColored(me2, "W", 1)
	effectstest.FillPool(me2, 1)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(ogre)}); err == nil {
		t.Error("forecast was activated outside the upkeep")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g2)
	effectstest.AdvanceToUpkeepOf(t, g2, 0)
	effectstest.FillPoolColored(me2, "W", 1)
	effectstest.FillPool(me2, 1)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(ogre)}); err != nil {
		t.Fatalf("forecast in my upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if !effectstest.HandHasID(me2, card) {
		t.Error("the forecast card left the hand")
	}
	life2 := me2.Life
	effectstest.EmitNoncombatDamage(g2, ogre, opp2.ID, 4)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g2)
	if me2.Life != life2+4 {
		t.Errorf("forecast: life %d → %d, want +4", life2, me2.Life)
	}
	effectstest.FillPoolColored(me2, "W", 1)
	effectstest.FillPool(me2, 1)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(ogre)}); err == nil {
		t.Error("forecast was activated twice in one turn")
	}
}

func TestGap5D073PalliationAccordCountsOpposingTapsAndPrevents(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	accord := effectstest.PushCatalogPermanent(g, me.ID, "Palliation Accord", "Enchantment", d073Palliation, false)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, mine)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, accord, "palliation"); got != 0 {
		t.Fatalf("my own creature tapping gave %d counters", got)
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	life := me.Life
	effectstest.DeclareAttack(t, g, me.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, accord, "palliation"); got != 1 {
		t.Fatalf("their creature tapping gave %d counters, want 1", got)
	}
	effectstest.B16Activate(t, g, me.ID, accord, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, accord, "palliation"); got != 0 {
		t.Errorf("%d counters left, want 0", got)
	}
	effectstest.B10OpponentCastsBolt(t, g, opp, effectstest.PlayerTarget(me.ID))
	effectstest.PassPriorityAroundTable(t, g)
	// Their 2/2 hit me for 2 in combat; the Bolt's 3 was cut to 2.
	if me.Life != life-4 {
		t.Errorf("combat 2 and a Bolt of 3 with 1 prevented: life %d → %d, want -4", life, me.Life)
	}
}

func TestGap5D073PlumesOfPeaceKeepsItTappedAndForecastTaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	host := effectstest.AuraBear(g, me.ID)
	effectstest.AdvanceToMain(t, g)
	effectstest.AuraCast(t, g, "Plumes of Peace", d073Plumes, host)
	effectstest.TapCard(g, host)
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if !effectstest.B16Tapped(t, g, host) {
		t.Error("the enchanted creature untapped")
	}

	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	card := effectstest.HandCardFull(me2, "Plumes of Peace", "Enchantment — Aura", "{1}{W}{U}", d073Plumes, []string{"W", "U"})
	target := effectstest.B12Creature(g2, g2.Seats[1].ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToNextSeatsTurn(t, g2)
	effectstest.AdvanceToUpkeepOf(t, g2, 0)
	effectstest.FillPoolColored(me2, "W", 1)
	effectstest.FillPoolColored(me2, "U", 1)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardTarget(target)}); err != nil {
		t.Fatalf("forecast in my upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if !effectstest.B16Tapped(t, g2, target) {
		t.Error("the forecast did not tap the target")
	}
	if !effectstest.HandHasID(me2, card) {
		t.Error("the forecast card left the hand")
	}
}

func TestGap5D073PrideOfTheCloudsGrowsWithFlyersAndForecastsABird(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pride := effectstest.B12Push(g, me.ID, "Pride of the Clouds", "Creature — Elemental Cat", d073Pride, 1, 1)
	effectstest.AdvanceToMain(t, g)
	if p := effectstest.EffectivePower(t, g, pride); p != 1 {
		t.Fatalf("alone it is %d power, want 1", p)
	}
	effectstest.B30Flyer(g, opp.ID, "Their Bird", "Creature — Bird", 1, 1)
	effectstest.B30Flyer(g, me.ID, "My Bird", "Creature — Bird", 1, 1)
	if p := effectstest.EffectivePower(t, g, pride); p != 3 {
		t.Errorf("with two other flyers it is %d power, want 3", p)
	}

	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	card := effectstest.HandCardFull(me2, "Pride of the Clouds", "Creature — Elemental Cat", "{W}{U}", d073Pride, []string{"W", "U"})
	effectstest.AdvanceToNextSeatsTurn(t, g2)
	effectstest.AdvanceToUpkeepOf(t, g2, 0)
	effectstest.FillPoolColored(me2, "W", 1)
	effectstest.FillPoolColored(me2, "U", 1)
	effectstest.FillPool(me2, 2)
	if err := g2.ActivateCatalogAbility(me2.ID, card, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("forecast in my upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g2)
	if n := effectstest.B30TokensNamed(g2, me2.ID, "Bird"); n != 1 {
		t.Errorf("%d Bird tokens, want 1", n)
	}
	if !effectstest.HandHasID(me2, card) {
		t.Error("the forecast card left the hand")
	}
}
