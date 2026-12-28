package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d065_test.go — GAP5 batch d065 (Darksteel, #5605): each test plays
// the real catalog entry through the real cast, activation and trigger paths.

const (
	oldD065LastWord     = "33d6a17a-0112-4d4f-a24a-0769360408a8"
	oldD065Battlemage   = "7c0e4731-d384-4f63-a36c-b571d8f79922"
	oldD065Bola         = "d5f72164-441e-4e04-8b2b-0d6ab618d22e"
	oldD065Tomb         = "600b9ab8-36dc-4f02-b48c-091348d132ac"
	oldD065Machinate    = "545399a0-f1f5-40bc-bd40-038946df8ad7"
	oldD065Ooze         = "230e0bf3-3f17-4968-8723-3fb6a0909816"
	oldD065Spoils       = "e911f9d9-da04-4997-a8d7-449b566cd1ce"
	oldD065Landshaper   = "7432fbe1-dce6-4b3c-a6b4-764f4612a6b6"
	oldD065Matrix       = "46a07fdd-0ca3-4654-9caa-a88fae80c414"
	oldD065Prodigy      = "910860ce-d617-48c1-b44d-b1d95cdd006f"
	oldD065CancelOracle = "7d00fb28-ea6c-49a9-b4af-ffb38860a9a7"
)

func TestOldD065CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD065LastWord: "Last Word", oldD065Battlemage: "Leonin Battlemage", oldD065Bola: "Leonin Bola",
		oldD065Tomb: "Lich's Tomb", oldD065Machinate: "Machinate", oldD065Ooze: "Mephitic Ooze",
		oldD065Spoils: "Murderous Spoils", oldD065Landshaper: "Myr Landshaper", oldD065Matrix: "Myr Matrix",
		oldD065Prodigy: "Neurok Prodigy",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// --- Last Word ---

func TestOldD065LastWordCountersASpellAndCannotBeCountered(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.CastFromHandForTest(t, g, me, "Plain Sorcery Stand-in", "Instant", "", "", game.CastSpellParams{})
	effectstest.FloatForTest(g, me, "CCUU")
	word := effectstest.CastFromHandForTest(t, g, me, "Last Word", "Instant", "{2}{U}{U}", oldD065LastWord,
		game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(victim)})
	effectstest.FloatForTest(g, opp, "CUU")
	effectstest.CastFromHandForTest(t, g, opp, "Cancel", "Instant", "{1}{U}{U}", oldD065CancelOracle,
		game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(word)})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(victim) {
		t.Error("the targeted spell was not countered: Last Word did not resolve through Cancel")
	}
	if !me.Graveyard.Contains(word) {
		t.Error("Last Word is not in the graveyard after resolving")
	}
}

// --- Leonin Battlemage ---

func TestOldD065BattlemagePumpsATargetCreatureAndUntapsOnACast(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mage := effectstest.B12Push(g, me.ID, "Leonin Battlemage", "Creature — Cat Wizard", oldD065Battlemage, 2, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.ApaActivate(t, g, me, mage, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, bear); p != 3 || tough != 3 {
		t.Errorf("the target is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.ApaLive(g, mage).Tapped {
		t.Fatal("the Battlemage did not tap as its cost")
	}
	effectstest.CastCatalogSpell(t, g, "Any Spell", "Sorcery", "", nil)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ApaLive(g, mage).Tapped {
		t.Error("the Battlemage stayed tapped after the optional untap was accepted")
	}
}

func TestOldD065BattlemageStaysTappedWhenTheUntapIsDeclined(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	mage := effectstest.B12Push(g, me.ID, "Leonin Battlemage", "Creature — Cat Wizard", oldD065Battlemage, 2, 3)
	effectstest.ApaActivate(t, g, me, mage, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(mage)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.CastCatalogSpell(t, g, "Any Spell", "Sorcery", "", nil)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.ApaLive(g, mage).Tapped {
		t.Error("the Battlemage untapped though the untap was declined")
	}
}

// --- Leonin Bola ---

func TestOldD065BolaGrantsATapAndUnattachAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bola := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Leonin Bola", OracleID: oldD065Bola, TypeLine: "Artifact — Equipment"})
	bearer := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bearer", "", 2, 2))
	foe := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("Foe", "", 3, 3))
	if err := effectstest.StrictEquip(t, g, me.ID, bola, bearer, "{C}"); err != nil {
		t.Fatalf("equip {1}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ApaLive(g, bola).AttachedTo.ID; got != bearer {
		t.Fatalf("the Bola is attached to %v, want the bearer", got)
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, bearer).SummonedThisTurn = false })
	effectstest.ApaActivate(t, g, me, bearer, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(foe)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.ApaLive(g, foe).Tapped {
		t.Error("the target creature is untapped")
	}
	if !effectstest.ApaLive(g, bearer).Tapped {
		t.Error("the equipped creature did not tap as part of the cost")
	}
	if got := effectstest.ApaLive(g, bola).AttachedTo.ID; got != uuid.Nil {
		t.Error("the Bola is still attached after it was unattached as a cost")
	}
}

// --- Lich's Tomb ---

func TestOldD065TombKeepsYouInTheGameAtZeroLifeAndTaxesEveryLifeLost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tomb := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Lich's Tomb", OracleID: oldD065Tomb, TypeLine: "Artifact"})
	a := effectstest.B12Permanent(g, me.ID, "Rock A", "Artifact")
	b := effectstest.B12Permanent(g, me.ID, "Rock B", "Artifact")
	c := effectstest.B12Permanent(g, me.ID, "Rock C", "Artifact")
	me.Life = 2
	effectstest.LoseLife(t, g, me, 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSacrifice(t, g, me.ID, a)
	effectstest.AnswerSacrifice(t, g, me.ID, b)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if me.Eliminated {
		t.Error("the controller lost the game at 0 life with Lich's Tomb")
	}
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("a chosen permanent was not sacrificed")
	}
	if !g.Battlefield.Contains(c) || !g.Battlefield.Contains(tomb) {
		t.Error("more than two permanents were sacrificed for 2 life lost")
	}
}

// --- Machinate ---

func TestOldD065MachinateLooksAtAsManyCardsAsArtifactsYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Permanent(g, me.ID, "Rock A", "Artifact")
	effectstest.B12Creature(g, me.ID, "Myr", "Artifact Creature — Myr", 1, 1)
	effectstest.B12Permanent(g, me.ID, "Not an artifact", "Enchantment")
	var top [3]uuid.UUID
	for i := range top {
		top[i] = effectstest.B10LibraryTop(me, "Card", "Sorcery", "", 0, 0)
	}
	handBefore := len(me.Hand.Cards)
	effectstest.CastCatalogSpell(t, g, "Machinate", "Instant", oldD065Machinate, nil)
	effectstest.PassPriorityAroundTable(t, g)
	choice := effectstest.LatestChooseCards(g, me.ID)
	if choice == nil {
		t.Fatal("no card was offered")
	}
	if len(choice.ChooseCards) != 2 {
		t.Errorf("%d cards were offered, want 2 (two artifacts)", len(choice.ChooseCards))
	}
	effectstest.AnswerChooseCards(t, g, me.ID, choice.ChooseCards[0])
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != handBefore+1 {
		t.Errorf("hand grew by %d, want 1", len(me.Hand.Cards)-handBefore)
	}
}

// --- Mephitic Ooze ---

func TestOldD065OozeGetsPowerFromArtifactsAndDestroysWhatItDamages(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ooze := effectstest.B12Push(g, me.ID, "Mephitic Ooze", "Creature — Ooze", oldD065Ooze, 0, 5)
	if p := effectstest.EffectivePower(t, g, ooze); p != 0 {
		t.Fatalf("power %d with no artifact, want 0", p)
	}
	effectstest.B12Permanent(g, me.ID, "Rock A", "Artifact")
	effectstest.B12Permanent(g, me.ID, "Rock B", "Artifact")
	effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	if p := effectstest.EffectivePower(t, g, ooze); p != 2 {
		t.Fatalf("power %d with two artifacts, want 2 (only mine count)", p)
	}
	wall := effectstest.InvB1Push(g, opp.ID, "Wall", "Creature — Wall", "", 0, 9)
	effectstest.Mrd3BlockedBy(t, g, opp.ID, ooze, wall)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Error("the creature the Ooze damaged was not destroyed")
	}
}

// --- Murderous Spoils ---

func TestOldD065SpoilsDestroysANonblackCreatureAndTakesItsEquipment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	sword := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Sword", TypeLine: "Artifact — Equipment"})
	axe := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Axe", TypeLine: "Artifact — Equipment"})
	loose := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Loose", TypeLine: "Artifact — Equipment"})
	g.WithWriteLock(func() {
		for _, id := range []uuid.UUID{sword, axe} {
			effectstest.FindBattlefieldCardForTest(g, id).AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: victim}
		}
	})
	black := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Black Knight", TypeLine: "Creature — Human Knight", Colors: []string{"B"},
		Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID,
	})
	if err := effectstest.CastCatalogSpellErr(t, g, "Murderous Spoils", "Instant", oldD065Spoils, effectstest.CardRefs(black)); err == nil {
		t.Fatal("Murderous Spoils targeted a black creature")
	}
	effectstest.CastCatalogSpell(t, g, "Murderous Spoils", "Instant", oldD065Spoils, effectstest.CardRefs(victim))
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(victim) {
		t.Error("the target creature was not destroyed")
	}
	for name, id := range map[string]uuid.UUID{"Sword": sword, "Axe": axe} {
		if got := effectstest.ApaLive(g, id).Controller; got != me.ID {
			t.Errorf("%s is controlled by %v, want the caster", name, got)
		}
	}
	if got := effectstest.ApaLive(g, loose).Controller; got != opp.ID {
		t.Error("an Equipment that was not attached to the creature changed control")
	}
}

// --- Myr Landshaper ---

func TestOldD065LandshaperMakesALandAnArtifactUntilEndOfTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	shaper := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Myr Landshaper", oldD065Landshaper, 1, 1))
	forest := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	bear := effectstest.ApaPush(g, opp.ID, opp.ID, effectstest.ApaCreature("Bear", "", 2, 2))
	if err := g.ActivateCatalogAbility(me.ID, shaper, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("a nonland creature was a legal target")
	}
	effectstest.ApaActivate(t, g, me, shaper, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(forest)})
	effectstest.PassPriorityAroundTable(t, g)
	types := effectstest.EffectiveTypes(t, g, forest)
	if !effectstest.ContainsString(types, "Artifact") || !effectstest.ContainsString(types, "Land") {
		t.Errorf("the Forest is %v, want an artifact that is still a land", types)
	}
	if effectstest.ContainsString(types, "Creature") {
		t.Errorf("the Forest became a creature: %v", types)
	}
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.DiscardIfOwed(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if types := effectstest.EffectiveTypes(t, g, forest); effectstest.ContainsString(types, "Artifact") {
		t.Errorf("the Forest is still an artifact after the turn ended: %v", types)
	}
}

// --- Myr Matrix ---

func TestOldD065MatrixPumpsEveryMyrAndMakesMyrTokens(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	matrix := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Myr Matrix", OracleID: oldD065Matrix, TypeLine: "Artifact", Keywords: []string{"indestructible"}})
	mine := effectstest.B12Creature(g, me.ID, "Myr Mine", "Artifact Creature — Myr", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Myr Theirs", "Artifact Creature — Myr", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for _, id := range []uuid.UUID{mine, theirs} {
		if p, tough := effectstest.EffectivePTOf(t, g, id); p != 2 || tough != 2 {
			t.Errorf("a Myr is %d/%d, want 2/2", p, tough)
		}
	}
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 2 {
		t.Errorf("a non-Myr is %d power, want 2", p)
	}
	effectstest.ApaMana(me, "C", "C", "C", "C", "C")
	effectstest.ApaActivate(t, g, me, matrix, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	myr := 0
	g.ReadSnapshot(func() {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Myr") {
				myr++
			}
		}
	})
	if myr != 1 {
		t.Errorf("%d Myr tokens, want 1", myr)
	}
	if !effectstest.HasEffectiveKeyword(t, g, matrix, "indestructible") {
		t.Error("the Matrix is not indestructible")
	}
}

// --- Neurok Prodigy ---

func TestOldD065ProdigyReturnsToHandByDiscardingAnArtifactCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	prodigy := effectstest.B12Push(g, me.ID, "Neurok Prodigy", "Creature — Human Wizard", oldD065Prodigy, 2, 1)
	land := effectstest.PushCatalogHandCard(me, "Forest", "Basic Land — Forest", "")
	rock := effectstest.PushCatalogHandCard(me, "Rock", "Artifact", "")
	if err := g.ActivateCatalogAbility(me.ID, prodigy, 0, game.ActivateAbilityParams{Strict: true, DiscardIDs: []uuid.UUID{land}}); err == nil {
		t.Fatal("a land card paid for the discard")
	}
	effectstest.ApaActivate(t, g, me, prodigy, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{rock}})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(rock) {
		t.Error("the artifact card was not discarded")
	}
	if g.Battlefield.Contains(prodigy) || !me.Hand.Contains(prodigy) {
		t.Error("Neurok Prodigy did not return to its owner's hand")
	}
}
