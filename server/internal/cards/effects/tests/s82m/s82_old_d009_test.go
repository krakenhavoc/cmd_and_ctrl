package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d009_test.go — Odyssey, gap batch d009 (#5613, S82).

const (
	d009AboshansDesire = "95db05eb-2c25-43f2-8e18-dfc64f490634"
	d009Aboshan        = "d4d44264-b276-4bd7-8fbe-6af292b08773"
	d009AcceptableLoss = "2b6d95b5-0680-43ae-9ff3-8e287a9eb837"
	d009AetherBurst    = "1e33f39b-a61a-4a09-a541-16cc1bd53d02"
	d009Afflict        = "471f6ad3-cf01-42dd-a519-ea8e13039fea"
	d009Amugaba        = "73a1552e-bbfa-445e-8306-b347354c0364"
	d009AncestralTrib  = "380ea3b6-8eb4-466a-8680-ce5cfed9b8c4"
	d009AnimalBoneyard = "6fa9debf-c60e-432d-86c8-aed16556c532"
	d009AshenFirebeast = "7246e3a0-f8b7-4c1b-ae75-a1eb8990a728"
	d009Atogatog       = "b9fdb740-e5d7-4464-b378-2e0514ca28d8"
)

func TestOldD009CardsAreRegisteredFull(t *testing.T) {
	for name, oracle := range map[string]string{
		"Aboshan's Desire": d009AboshansDesire, "Aboshan, Cephalid Emperor": d009Aboshan,
		"Acceptable Losses": d009AcceptableLoss, "Aether Burst": d009AetherBurst, "Afflict": d009Afflict,
		"Amugaba": d009Amugaba, "Ancestral Tribute": d009AncestralTrib, "Animal Boneyard": d009AnimalBoneyard,
		"Ashen Firebeast": d009AshenFirebeast, "Atogatog": d009Atogatog,
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered as %q, %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD009AboshansDesireGivesFlyingAndThresholdShroud(t *testing.T) {
	for _, tc := range []struct {
		graveyard int
		shroud    bool
	}{{0, false}, {6, false}, {7, true}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AcGraveyardCards(me, tc.graveyard)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.Enchant(t, g, "Aboshan's Desire", d009AboshansDesire, bear)
		if !effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
			t.Errorf("%d cards: enchanted creature should have flying", tc.graveyard)
		}
		if got := effectstest.HasKeywordOnBattlefield(t, g, bear, "shroud"); got != tc.shroud {
			t.Errorf("%d cards in the graveyard: shroud = %v, want %v", tc.graveyard, got, tc.shroud)
		}
	}
}

func TestOldD009AboshanTapsAPermanentByTappingAnOctopus(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	aboshan := effectstest.B12Push(g, me.ID, "Aboshan, Cephalid Emperor", "Legendary Creature — Octopus Noble", d009Aboshan, 3, 3)
	octo := effectstest.B12Creature(g, me.ID, "Octo", "Creature — Octopus", 1, 1)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, aboshan, 0, game.ActivateAbilityParams{
		TapIDs:  []uuid.UUID{octo},
		Targets: effectstest.CardTarget(victim),
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AlliTapped(t, g, victim) {
		t.Error("the target should be tapped")
	}
	if !effectstest.AlliTapped(t, g, octo) {
		t.Error("the Octopus should have been tapped as the cost")
	}
	if effectstest.AlliTapped(t, g, aboshan) {
		t.Error("Aboshan was not the one tapped")
	}
}

func TestOldD009AboshanCannotPayWithANonOctopus(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	// A non-Octopus and no Aboshan-as-Octopus untapped: tap Aboshan first.
	aboshan := effectstest.B12Push(g, me.ID, "Aboshan, Cephalid Emperor", "Legendary Creature — Octopus Noble", d009Aboshan, 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	err := g.ActivateCatalogAbility(me.ID, aboshan, 0, game.ActivateAbilityParams{
		TapIDs:  []uuid.UUID{bear},
		Targets: effectstest.CardTarget(victim),
	})
	if err == nil {
		t.Fatal("tapping a Bear should not pay for an Octopus cost")
	}
}

func TestOldD009AboshanTapsEveryCreatureWithoutFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	aboshan := effectstest.B12Push(g, me.ID, "Aboshan, Cephalid Emperor", "Legendary Creature — Octopus Noble", d009Aboshan, 3, 3)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	bird := effectstest.Pr7bCreature(g, opp.ID, "Bird", 1, "", nil, "flying")
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{U}{U}{U}")
	if err := g.ActivateCatalogAbility(me.ID, aboshan, 1, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AlliTapped(t, g, bear) || !effectstest.AlliTapped(t, g, aboshan) {
		t.Error("the creatures without flying should be tapped")
	}
	if effectstest.AlliTapped(t, g, bird) {
		t.Error("the flier should stay untapped")
	}
}

func TestOldD009AcceptableLossesDiscardsAtRandomAndDealsFive(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	spell := effectstest.HandCardOf(g, me, "Acceptable Losses", "Sorcery", "{3}{R}", d009AcceptableLoss)
	other := effectstest.HandCardOf(g, me, "Other", "Sorcery", "{1}", "")
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Ox", 5, 5)
	effectstest.FloatMana(t, g, me, "{R}{C}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: effectstest.CardTarget(big), Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	if !me.Graveyard.Contains(other) {
		t.Error("the only other card is discarded at random as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, big); ok {
		t.Error("5 damage kills the 5/5")
	}
}

func TestOldD009AcceptableLossesNeedsAnotherCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	spell := effectstest.HandCardOf(g, me, "Acceptable Losses", "Sorcery", "{3}{R}", d009AcceptableLoss)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Ox", 5, 5)
	effectstest.FloatMana(t, g, me, "{R}{C}{C}{C}")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Targets: effectstest.CardTarget(big), Strict: true}); err == nil {
		t.Fatal("with no other card to discard the cost can't be paid")
	}
}

func TestOldD009AetherBurstBouncesOnePlusTheGraveyardCopies(t *testing.T) {
	for _, copies := range []int{0, 2} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		for i := 0; i < copies; i++ {
			effectstest.PushGraveyardCardForTest(opp, "Aether Burst")
		}
		var ids []uuid.UUID
		for i := 0; i < 4; i++ {
			ids = append(ids, effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2))
		}
		// One more than the ceiling is refused at announce.
		tooMany := effectstest.CardTargets(ids[:copies+2]...)
		if err := effectstest.CastCatalogSpellErrStrict(t, g, "Aether Burst", "Instant", d009AetherBurst, tooMany); err == nil {
			t.Errorf("%d copies: %d targets should exceed X=%d", copies, copies+2, copies+1)
		}
		g2 := effectstest.NewCatalogGame(t)
		opp2 := g2.Seats[(g2.Turn.ActiveSeat+1)%len(g2.Seats)]
		for i := 0; i < copies; i++ {
			effectstest.PushGraveyardCardForTest(opp2, "Aether Burst")
		}
		var ids2 []uuid.UUID
		for i := 0; i < 4; i++ {
			ids2 = append(ids2, effectstest.B12Creature(g2, opp2.ID, "Bear", "Creature — Bear", 2, 2))
		}
		hand0 := opp2.Hand.Size()
		effectstest.CastCatalogSpell(t, g2, "Aether Burst", "Instant", d009AetherBurst, effectstest.CardTargets(ids2[:copies+1]...))
		effectstest.PassPriorityAroundTable(t, g2)
		for i, id := range ids2 {
			_, onBF := effectstest.BattlefieldCard(g2, id)
			if want := i >= copies+1; onBF != want {
				t.Errorf("%d copies: creature %d on battlefield = %v, want %v", copies, i, onBF, want)
			}
		}
		if got := opp2.Hand.Size() - hand0; got != copies+1 {
			t.Errorf("%d copies: owner got %d cards in hand, want %d", copies, got, copies+1)
		}
		_ = me
	}
}

func TestOldD009AfflictShrinksAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.Mm2Library(me, effectstest.Mm2Spell("Top"))
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Afflict", "Instant", d009Afflict, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.Mrd2Size(t, g, bear); p != 1 || tough != 1 {
		t.Errorf("bear is %d/%d, want 1/1", p, tough)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
}

func TestOldD009AfflictKillsAOneToughnessCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.Mm2Library(me, effectstest.Mm2Spell("Top"))
	mouse := effectstest.B12Creature(g, opp.ID, "Mouse", "Creature — Mouse", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Afflict", "Instant", d009Afflict, effectstest.CardTarget(mouse))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Settle(t, g)
	if _, ok := effectstest.BattlefieldCard(g, mouse); ok {
		t.Error("the 1/1 should die")
	}
}

func TestOldD009AmugabaReturnsItselfForADiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	amugaba := effectstest.B12Push(g, me.ID, "Amugaba", "Creature — Illusion", d009Amugaba, 6, 6)
	effectstest.AdvanceToMain(t, g)
	extra := effectstest.HandCardOf(g, me, "Extra", "Sorcery", "{1}", "")
	effectstest.FloatMana(t, g, me, "{U}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, amugaba, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{extra}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, amugaba); ok {
		t.Error("Amugaba should have returned to hand")
	}
	if !me.Graveyard.Contains(extra) {
		t.Error("the discarded card is in the graveyard")
	}
}

func TestOldD009AmugabaRefusesWithNothingToDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	amugaba := effectstest.B12Push(g, me.ID, "Amugaba", "Creature — Illusion", d009Amugaba, 6, 6)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.FloatMana(t, g, me, "{U}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, amugaba, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("an empty hand can't pay the discard")
	}
}

func TestOldD009AncestralTributeGainsTwoPerCardAndHasFlashback(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AcGraveyardCards(me, 5)
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Ancestral Tribute", "Sorcery", d009AncestralTrib, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+10 {
		t.Errorf("life %d, want %d", me.Life, life+10)
	}
	spec, _ := effects.Lookup(d009AncestralTrib)
	if len(spec.AlternativeCosts) != 1 || spec.AlternativeCosts[0].ManaCost != "{9}{W}{W}{W}" {
		t.Error("flashback {9}{W}{W}{W}")
	}
}

func TestOldD009AnimalBoneyardGrantsTheSacrificeForLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	ox := effectstest.B12Creature(g, me.ID, "Ox", "Creature — Ox", 1, 4)
	effectstest.Enchant(t, g, "Animal Boneyard", d009AnimalBoneyard, land)
	effectstest.AdvanceToMain(t, g)
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{ox}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+4 {
		t.Errorf("life %d, want %d", me.Life, life+4)
	}
}

func TestOldD009AshenFirebeastHitsEachCreatureWithoutFlying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	beast := effectstest.B12Push(g, me.ID, "Ashen Firebeast", "Creature — Elemental Beast", d009AshenFirebeast, 6, 6)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 1)
	bird := effectstest.Pr7bCreature(g, opp.ID, "Bird", 1, "", nil, "flying")
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{R}{C}")
	if err := g.ActivateCatalogAbility(me.ID, beast, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Settle(t, g)
	if _, ok := effectstest.BattlefieldCard(g, bear); ok {
		t.Error("the 2/1 without flying should die")
	}
	effectstest.P1g2WantDamage(t, g, bird, 0, "the flier")
	effectstest.P1g2WantDamage(t, g, beast, 1, "the Firebeast (it hits itself)")
}

func TestOldD009AtogatogPumpsByTheSacrificedAtogsPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	atogatog := effectstest.B12Push(g, me.ID, "Atogatog", "Legendary Creature — Atog", d009Atogatog, 5, 5)
	atog := effectstest.B12Creature(g, me.ID, "Atog", "Creature — Atog", 3, 3)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, atogatog, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{atog}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.Mrd2Size(t, g, atogatog); p != 8 || tough != 8 {
		t.Errorf("Atogatog is %d/%d, want 8/8", p, tough)
	}
}

func TestOldD009AtogatogRefusesANonAtog(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	atogatog := effectstest.B12Push(g, me.ID, "Atogatog", "Legendary Creature — Atog", d009Atogatog, 5, 5)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, atogatog, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("a Bear is not an Atog")
	}
}
