package testscr

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// discard_cost_forms_cards_test.go — the S82 seam discard-cost-forms
// (#5458): Sonic Burst and Flowstone Flood (#5626, a random discard),
// Kaervek's Spite (#5631, discard your hand) and Dralnu's Pet (#5615, a
// kicker that discards a creature card, read at entry).

const (
	dcfSonicOracle     = "144d42b8-5c44-4a36-9028-75229047e56c"
	dcfFlowstoneOracle = "7f77de5d-1088-42d0-8f68-5633aeab0d74"
	dcfKaervekOracle   = "7d69be1e-701a-4bcb-a83e-38b4174f7828"
	dcfDralnuOracle    = "ee626bd3-c18b-4d26-a9bd-8c23bdc02090"
)

func TestDiscardCostFormCardsAreRegisteredAndWhole(t *testing.T) {
	for _, id := range []string{dcfSonicOracle, dcfFlowstoneOracle, dcfKaervekOracle, dcfDralnuOracle} {
		spec, ok := effects.Lookup(id)
		if !ok {
			t.Fatalf("%s not registered", id)
		}
		if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: Completeness = %v, Caveats = %v", spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// dcfTable is a catalog game in the active seat's main phase with an
// empty hand.
func dcfTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	return g, me, opp
}

func dcfInGraveyard(p *game.Player, id uuid.UUID) bool { return p.Graveyard.Contains(id) }

// CR 701.9b, 601.2h: one of the two other cards is discarded at random,
// with no discard_ids sent, and the damage is dealt.
func TestSonicBurstDiscardsACardAtRandom(t *testing.T) {
	g, me, opp := dcfTable(t)
	burst := effectstest.HandCardOf(g, me, "Sonic Burst", "Instant", "{1}{R}", dcfSonicOracle)
	a := effectstest.HandCardOf(g, me, "Card A", "Sorcery", "{1}", "")
	b := effectstest.HandCardOf(g, me, "Card B", "Sorcery", "{1}", "")
	life := opp.Life
	effectstest.FloatMana(t, g, me, "{R}{C}")
	if err := g.CastSpell(me.ID, burst, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}, Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	gone := 0
	for _, id := range []uuid.UUID{a, b} {
		if dcfInGraveyard(me, id) {
			gone++
		}
	}
	if gone != 1 || me.Hand.Size() != 1 {
		t.Fatalf("%d cards discarded, hand %d; want exactly one discarded at random as the cast is paid", gone, me.Hand.Size())
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-4 {
		t.Errorf("life %d, want %d", opp.Life, life-4)
	}
}

// CR 118.3: with no other card in hand the cost can't be paid, and the
// caster can't choose the card a random discard takes.
func TestSonicBurstNeedsAnotherCardAndTakesNoChoice(t *testing.T) {
	g, me, opp := dcfTable(t)
	burst := effectstest.HandCardOf(g, me, "Sonic Burst", "Instant", "{1}{R}", dcfSonicOracle)
	target := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	effectstest.FloatMana(t, g, me, "{R}{C}")
	if err := g.CastSpell(me.ID, burst, game.CastSpellParams{Targets: target, Strict: true}); err == nil {
		t.Fatal("cast with nothing to discard")
	}
	a := effectstest.HandCardOf(g, me, "Card A", "Sorcery", "{1}", "")
	if err := g.CastSpell(me.ID, burst, game.CastSpellParams{Targets: target, DiscardIDs: []uuid.UUID{a}, Strict: true}); err == nil {
		t.Fatal("the caster named the card a random discard takes")
	}
}

// CR 702.27a: the buyback's 3 life and random discard are paid, the land
// is destroyed and the card goes back to hand.
func TestFlowstoneFloodBuybackPaysLifeAndARandomDiscard(t *testing.T) {
	g, me, opp := dcfTable(t)
	flood := effectstest.HandCardOf(g, me, "Flowstone Flood", "Sorcery", "{3}{R}", dcfFlowstoneOracle)
	other := effectstest.HandCardOf(g, me, "Other", "Sorcery", "{1}", "")
	land := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Their Land", TypeLine: "Land"})
	life := me.Life
	effectstest.FloatMana(t, g, me, "{R}{C}{C}{C}")
	if err := g.CastSpell(me.ID, flood, game.CastSpellParams{
		Targets: effectstest.CardRefs(land), OptionalCosts: []int{0}, Strict: true}); err != nil {
		t.Fatalf("cast with buyback: %v", err)
	}
	if me.Life != life-3 || !dcfInGraveyard(me, other) {
		t.Fatalf("life %d (want %d), other card discarded %v", me.Life, life-3, dcfInGraveyard(me, other))
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land) {
		t.Error("the land was not destroyed")
	}
	if !me.Hand.Contains(flood) {
		t.Error("buyback did not return Flowstone Flood to hand")
	}
}

// With no other card the buyback can't be announced; without it, nothing
// is discarded and the card goes to the graveyard.
func TestFlowstoneFloodBuybackNeedsACardToDiscard(t *testing.T) {
	g, me, opp := dcfTable(t)
	flood := effectstest.HandCardOf(g, me, "Flowstone Flood", "Sorcery", "{3}{R}", dcfFlowstoneOracle)
	land := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Their Land", TypeLine: "Land"})
	effectstest.FloatMana(t, g, me, "{R}{C}{C}{C}")
	if err := g.CastSpell(me.ID, flood, game.CastSpellParams{
		Targets: effectstest.CardRefs(land), OptionalCosts: []int{0}, Strict: true}); err == nil {
		t.Fatal("buyback announced with nothing to discard")
	}
	life := me.Life
	if err := g.CastSpell(me.ID, flood, game.CastSpellParams{Targets: effectstest.CardRefs(land), Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life || !dcfInGraveyard(me, flood) {
		t.Errorf("life %d (want %d), in graveyard %v", me.Life, life, dcfInGraveyard(me, flood))
	}
}

// Kaervek's Spite: every permanent sacrificed, the hand discarded, and
// the target loses 5.
func TestKaerveksSpiteSacrificesAllAndDiscardsTheHand(t *testing.T) {
	g, me, opp := dcfTable(t)
	spite := effectstest.HandCardOf(g, me, "Kaervek's Spite", "Instant", "{B}{B}{B}", dcfKaervekOracle)
	a := effectstest.HandCardOf(g, me, "Card A", "Sorcery", "{1}", "")
	b := effectstest.HandCardOf(g, me, "Card B", "Sorcery", "{1}", "")
	land := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "My Land", TypeLine: "Land"})
	bear := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("My Bear", "", 2, 2))
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("Their Bear", "", 2, 2))
	life := opp.Life
	effectstest.FloatMana(t, g, me, "{B}{B}{B}")
	if err := g.CastSpell(me.ID, spite, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}, Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	for _, id := range []uuid.UUID{land, bear} {
		if g.Battlefield.Contains(id) {
			t.Error("a permanent the caster controls was not sacrificed")
		}
	}
	if !g.Battlefield.Contains(theirs) {
		t.Error("an opponent's permanent was sacrificed")
	}
	if me.Hand.Size() != 0 || !dcfInGraveyard(me, a) || !dcfInGraveyard(me, b) {
		t.Errorf("hand %d; want every card discarded", me.Hand.Size())
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-5 {
		t.Errorf("life %d, want %d", opp.Life, life-5)
	}
}

// An empty board and an empty hand pay it (CR 118.3); a payload naming
// a discard is refused (nothing is chosen).
func TestKaerveksSpiteWithNothingToGive(t *testing.T) {
	g, me, opp := dcfTable(t)
	spite := effectstest.HandCardOf(g, me, "Kaervek's Spite", "Instant", "{B}{B}{B}", dcfKaervekOracle)
	life := opp.Life
	effectstest.FloatMana(t, g, me, "{B}{B}{B}")
	if err := g.CastSpell(me.ID, spite, game.CastSpellParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}, Strict: true}); err != nil {
		t.Fatalf("cast with nothing to give: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-5 {
		t.Errorf("life %d, want %d", opp.Life, life-5)
	}
}

func dcfDralnu(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, me, _ := dcfTable(t)
	pet := effectstest.HandCardOf(g, me, "Dralnu's Pet", "Creature — Shapeshifter", "{1}{U}{U}", dcfDralnuOracle)
	return g, me, pet
}

// CR 702.33a, 614.1c: kicked by discarding a mana value 4 creature card,
// it enters with flying and four +1/+1 counters.
func TestDralnusPetKickedEntersWithFlyingAndTheDiscardedManaValue(t *testing.T) {
	g, me, pet := dcfDralnu(t)
	fodder := effectstest.HandCardOf(g, me, "Fodder", "Creature — Beast", "{2}{G}{G}", "")
	effectstest.FloatMana(t, g, me, "{U}{U}{B}{C}{C}{C}")
	if err := g.CastSpell(me.ID, pet, game.CastSpellParams{OptionalCosts: []int{0}, DiscardIDs: []uuid.UUID{fodder}, Strict: true}); err != nil {
		t.Fatalf("kicked cast: %v", err)
	}
	if !dcfInGraveyard(me, fodder) {
		t.Fatal("the creature card was not discarded")
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if n := effectstest.CountersOn(g, pet, game.CounterPlusOne); n != 4 {
		t.Errorf("%d +1/+1 counters, want 4", n)
	}
	c, ok := effectstest.BattlefieldCard(g, pet)
	if !ok || !game.HasKeyword(&c, "flying") {
		t.Error("the kicked Pet has no flying")
	}
}

// The kicker's discard must be a creature card; unkicked, the Pet is a
// plain 2/2.
func TestDralnusPetKickerNeedsACreatureCard(t *testing.T) {
	g, me, pet := dcfDralnu(t)
	spell := effectstest.HandCardOf(g, me, "Not A Creature", "Sorcery", "{3}", "")
	effectstest.FloatMana(t, g, me, "{U}{U}{B}{C}{C}{C}")
	if err := g.CastSpell(me.ID, pet, game.CastSpellParams{OptionalCosts: []int{0}, DiscardIDs: []uuid.UUID{spell}, Strict: true}); err == nil {
		t.Fatal("kicked by discarding a sorcery card")
	}
	if err := g.CastSpell(me.ID, pet, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("unkicked cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if n := effectstest.CountersOn(g, pet, game.CounterPlusOne); n != 0 {
		t.Errorf("%d counters unkicked, want 0", n)
	}
	c, _ := effectstest.BattlefieldCard(g, pet)
	if game.HasKeyword(&c, "flying") {
		t.Error("the unkicked Pet has flying")
	}
	if me.Hand.Size() != 1 {
		t.Error("an unkicked cast discarded a card")
	}
}
