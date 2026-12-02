package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d020_test.go — Odyssey, gap batch d020 (#5613). Each test plays the
// real catalog entry.

const (
	d020Initiation = "77aa591d-efb5-48b5-98aa-5c8912ede11b"
	d020Refusal    = "f88e7647-49dc-4d55-99f6-2f153854e5c0"
	d020Spring     = "a7f682ce-3d1f-425c-b65a-11a15791aa9e"
	d020Giant      = "09bf80cc-1112-4f4c-9431-92d741bf2230"
	d020SacredRite = "860a0e32-135b-4972-a1af-ebac60cae08f"
	d020Deadfall   = "42c77495-5cdb-4140-827c-b1e017640c3d"
	d020Sarcatog   = "e5afc145-1fc3-4d87-b175-0dcd9a81ae7c"
	d020Firecat    = "084e11d9-dd1d-4e8e-afc1-9be4ee04a510"
	d020Screams    = "831bb507-aaf0-4e6a-98d9-f010f96aff96"
	d020Seton      = "48d9747f-f9eb-4f71-93c9-e5151a7ff3ea"
)

func TestOldD020EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d020Initiation: "Rites of Initiation", d020Refusal: "Rites of Refusal", d020Spring: "Rites of Spring",
		d020Giant: "Rotting Giant", d020SacredRite: "Sacred Rites", d020Deadfall: "Sandstone Deadfall",
		d020Sarcatog: "Sarcatog", d020Firecat: "Savage Firecat", d020Screams: "Screams of the Damned",
		d020Seton: "Seton, Krosan Protector",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v; want Full with none", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func d020Hand(p *game.Player, n int) []uuid.UUID {
	var ids []uuid.UUID
	for i := 0; i < n; i++ {
		ids = append(ids, effectstest.HandCardFull(p, "Spare", "Instant", "{U}", "", []string{"U"}))
	}
	return ids
}

func TestOldD020RitesOfInitiationDiscardsTheChosenNumberAtRandomForPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ToMainForCost(t, g)
	d020Hand(me, 3)
	effectstest.CastCatalogSpell(t, g, "Rites of Initiation", "Instant", d020Initiation, nil)
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand-2 {
		t.Errorf("hand %d → %d, want two discarded at random", hand, me.Hand.Size())
	}
	if p, tough := effectstest.PtOf(t, g, bear); p != 4 || tough != 2 {
		t.Errorf("the Bear is %d/%d, want 4/2", p, tough)
	}
}

func TestOldD020SacredRitesDiscardsChosenCardsForToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ToMainForCost(t, g)
	spares := d020Hand(me, 2)
	effectstest.CastCatalogSpell(t, g, "Sacred Rites", "Instant", d020SacredRite, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, spares...)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 4 {
		t.Errorf("the Bear is %d/%d, want 2/4", p, tough)
	}
	for _, id := range spares {
		if me.Hand.Contains(id) {
			t.Error("a chosen card was not discarded")
		}
	}
}

func TestOldD020RitesOfSpringFetchesAsManyBasicsAsCardsDiscarded(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	var forests []uuid.UUID
	for i := 0; i < 3; i++ {
		forests = append(forests, effectstest.B07LibraryLand(me, "Forest", "Basic Land — Forest"))
	}
	effectstest.ToMainForCost(t, g)
	spares := d020Hand(me, 2)
	effectstest.CastCatalogSpell(t, g, "Rites of Spring", "Sorcery", d020Spring, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, spares...)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, forests[:2]...)
	got := 0
	for _, id := range forests {
		if me.Hand.Contains(id) {
			got++
		}
	}
	if got != 2 {
		t.Errorf("%d Forests in hand, want 2", got)
	}
}

func TestOldD020RitesOfRefusalCountersUnlessThreePerCardDiscarded(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.ToMainForCost(t, g)
		victim := effectstest.CastCatalogSpell(t, g, "Their Bear", "Creature — Bear", "", nil)
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
		spares := d020Hand(opp, 1)
		effectstest.CastFromSeat(t, g, opp, "Rites of Refusal", "Instant", d020Refusal, []game.TargetRef{{Kind: game.TargetCard, ID: victim}})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerDiscard(t, g, opp.ID, spares...)
		if pay {
			effectstest.B06AddMana(me, "C", "C", "C")
		}
		effectstest.PassUntilTaxed(t, g, me.ID)
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		_, resolved := effectstest.BattlefieldCard(g, victim)
		if pay && !resolved {
			t.Error("the spell was countered although its controller paid {3}")
		}
		if !pay && (resolved || !me.Graveyard.Contains(victim)) {
			t.Error("the spell was not countered")
		}
	}
}

func TestOldD020RottingGiantIsSacrificedUnlessYouExileAGraveyardCard(t *testing.T) {
	for _, exile := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		giant := effectstest.B12Push(g, me.ID, "Rotting Giant", "Creature — Zombie Giant", d020Giant, 3, 3)
		food := effectstest.PushGraveyardCardTyped(me, "Food", "Sorcery")
		effectstest.DeclareAttack(t, g, g.Seats[1].ID, giant)
		effectstest.PassPriorityAroundTable(t, g)
		answered := false
		for _, c := range g.PendingChoices {
			if c != nil && c.Kind == game.PendingChoicePayUnless && c.Chooser == me.ID {
				var picks []uuid.UUID
				if exile {
					picks = []uuid.UUID{food}
				}
				if err := g.ResolvePayUnlessWithCards(c.ID, me.ID, exile, picks); err != nil {
					t.Fatalf("ResolvePayUnlessWithCards: %v", err)
				}
				answered = true
				break
			}
		}
		if !answered {
			t.Fatal("no sacrifice-unless prompt")
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(giant) != exile {
			t.Errorf("exile=%v: on the battlefield = %v", exile, g.Battlefield.Contains(giant))
		}
		if exile && !effectstest.InExile(g, food) {
			t.Error("the graveyard card was not exiled")
		}
	}
}

func TestOldD020SandstoneDeadfallSacrificesTwoLandsAndItselfToDestroyAnAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fall := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Sandstone Deadfall", "Artifact", d020Deadfall)
	l1 := effectstest.PushLandFor(g, me.ID, "Mountain", "Basic Land — Mountain")
	l2 := effectstest.PushLandFor(g, me.ID, "Mountain", "Basic Land — Mountain")
	attacker := effectstest.B12Creature(g, opp.ID, "Attacker", "Creature — Bear", 2, 2)
	idle := effectstest.B12Creature(g, opp.ID, "Idle", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, me.ID, attacker)
	if err := g.ActivateCatalogAbility(me.ID, fall, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: idle}}, SacrificeIDs: []uuid.UUID{l1, l2}}); err == nil {
		t.Error("destroyed a creature that is not attacking")
	}
	effectstest.Pr7Activate(t, g, me.ID, fall, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: attacker}}, SacrificeIDs: []uuid.UUID{l1, l2}})
	if g.Battlefield.Contains(attacker) || g.Battlefield.Contains(fall) || g.Battlefield.Contains(l1) || g.Battlefield.Contains(l2) {
		t.Error("the attacker, the Deadfall and both lands should be gone")
	}
}

func TestOldD020SarcatogGrowsFromTwoGraveyardCardsOrAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tog := effectstest.B12Push(g, me.ID, "Sarcatog", "Creature — Atog", d020Sarcatog, 1, 2)
	x := effectstest.PushGraveyardCardTyped(me, "X", "Sorcery")
	y := effectstest.PushGraveyardCardTyped(me, "Y", "Sorcery")
	effectstest.Pr7Activate(t, g, me.ID, tog, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{x, y}})
	if p, tough := effectstest.PtOf(t, g, tog); p != 2 || tough != 3 {
		t.Fatalf("after exiling two it is %d/%d, want 2/3", p, tough)
	}
	rock := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rock", "Artifact", "")
	effectstest.Pr7Activate(t, g, me.ID, tog, 1, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{rock}})
	if p, tough := effectstest.PtOf(t, g, tog); p != 3 || tough != 4 {
		t.Errorf("after eating an artifact it is %d/%d, want 3/4", p, tough)
	}
}

func TestOldD020SavageFirecatEntersBigAndShrinksWhenYouTapLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	id := effectstest.CastCatalogSpell(t, g, "Savage Firecat", "Creature — Elemental Cat", d020Firecat, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Fatal("the Firecat did not enter")
	}
	if got := effectstest.CountersOn(g, id, game.CounterPlusOne); got != 7 {
		t.Fatalf("it entered with %d counters, want 7", got)
	}
	land := effectstest.PushLandFor(g, me.ID, "Mountain", "Basic Land — Mountain")
	if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the land: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, id, game.CounterPlusOne); got != 6 {
		t.Errorf("after tapping a land it has %d counters, want 6", got)
	}
}

func TestOldD020ScreamsOfTheDamnedDamagesEveryCreatureAndPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	scr := effectstest.B12Push(g, me.ID, "Screams of the Damned", "Enchantment", d020Screams, 0, 0)
	small := effectstest.B12Creature(g, opp.ID, "Small", "Creature — Bear", 1, 1)
	big := effectstest.B12Creature(g, opp.ID, "Big", "Creature — Bear", 3, 3)
	food := effectstest.PushGraveyardCardTyped(me, "Food", "Sorcery")
	effectstest.B06AddMana(me, "B", "B")
	life := []int{me.Life, opp.Life}
	effectstest.Pr7Activate(t, g, me.ID, scr, 0, game.ActivateAbilityParams{ExileIDs: []uuid.UUID{food}})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(small) || !g.Battlefield.Contains(big) {
		t.Errorf("small alive=%v big alive=%v; want only the 1/1 dead", g.Battlefield.Contains(small), g.Battlefield.Contains(big))
	}
	if me.Life != life[0]-1 || opp.Life != life[1]-1 {
		t.Errorf("life %d,%d → %d,%d; want 1 lost each", life[0], life[1], me.Life, opp.Life)
	}
	if !effectstest.InExile(g, food) {
		t.Error("the graveyard card was not exiled")
	}
}

func TestOldD020SetonTapsAnUntappedDruidForGreen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	seton := effectstest.B12Push(g, me.ID, "Seton, Krosan Protector", "Legendary Creature — Centaur Druid", d020Seton, 2, 2)
	druid := effectstest.B12Creature(g, me.ID, "Test Druid", "Creature — Elf Druid", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Test Bear", "Creature — Bear", 1, 1)
	if err := g.ActivateManaAbility(me.ID, seton, 0, game.ManaAbilityParams{TapIDs: []uuid.UUID{bear}}); err == nil {
		t.Error("tapped a non-Druid to pay")
	}
	if err := g.ActivateManaAbility(me.ID, seton, 0, game.ManaAbilityParams{TapIDs: []uuid.UUID{druid}}); err != nil {
		t.Fatalf("tap another Druid: %v", err)
	}
	if !effectstest.PermanentTapped(g, druid) || effectstest.PermanentTapped(g, seton) {
		t.Error("the other Druid should be tapped and Seton untapped")
	}
	if err := g.ActivateManaAbility(me.ID, seton, 0, game.ManaAbilityParams{TapIDs: []uuid.UUID{seton}}); err != nil {
		t.Fatalf("tap Seton herself: %v", err)
	}
	g1 := 0
	for _, m := range me.ManaPool {
		if m.Color == "G" {
			g1 += m.N()
		}
	}
	if g1 != 2 {
		t.Errorf("pool %v holds %d green, want 2", me.ManaPool, g1)
	}
}
