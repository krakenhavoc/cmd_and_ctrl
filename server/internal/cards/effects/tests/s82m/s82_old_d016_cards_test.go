package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 older sets, gap batch d016 (Odyssey, #5613).

const (
	oldD016LifeBurst  = "dc10544f-dd30-4d4a-b6e6-bbed7d1ed4a7"
	oldD016Lithatog   = "4c08b7e3-ebac-485d-9e79-fcc2599e219b"
	oldD016MadDog     = "097bce84-22b1-4d7b-b566-e7c23eb626b9"
	oldD016MagmaVein  = "9ae2bf71-c443-4814-b7c3-b3b82d595983"
	oldD016Magnivore  = "882da1c6-7b86-4de0-9161-ce7c50f9c90c"
	oldD016Awakening  = "522fc178-d11a-4919-83b0-e58453e3a160"
	oldD016Apothecary = "067b54e4-18f3-48e3-b824-3aba7fcf2408"
	oldD016MindBurst  = "efc32c4a-ad84-400d-b79f-5861a3e4fa2f"
	oldD016MineLayer  = "7cf29c48-ba07-4af3-b846-7f81046f4059"
	oldD016LiquidFire = "867d603d-3aa4-4160-9112-a18f795f3d53"
)

func TestOldD016CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD016LifeBurst: "Life Burst", oldD016Lithatog: "Lithatog", oldD016MadDog: "Mad Dog",
		oldD016MagmaVein: "Magma Vein", oldD016Magnivore: "Magnivore", oldD016Awakening: "Malevolent Awakening",
		oldD016Apothecary: "Master Apothecary", oldD016MindBurst: "Mind Burst", oldD016MineLayer: "Mine Layer",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", name, spec)
		}
	}
	// Liquid Fire is skipped: it needs a cast-time chosen number the client cannot ask for.
	if _, ok := effects.Lookup(oldD016LiquidFire); ok {
		t.Error("Liquid Fire is registered, but its batch skipped it")
	}
}

func oldD016Table(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	return g, me, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func oldD016Give(g *game.Game, p *game.Player, colors ...string) {
	g.WithWriteLock(func() { p.ManaPool.AddMana(effectstest.ManaTokens(colors...)...) })
}

func oldD016SetPT(g *game.Game, id uuid.UUID, power, toughness int) {
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, id)
		c.Power, c.Toughness = power, toughness
	})
}

// oldD016Bin puts a card into the player's graveyard through a real move, so the layers are told.
func oldD016Bin(t *testing.T, g *game.Game, p *game.Player, name, typeLine string) {
	t.Helper()
	id := effectstest.PushLibraryCardForTest(p, game.Card{Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneLibrary, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: p.ID}, id); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
}

// --- Life Burst -------------------------------------------------------------

func TestOldD016LifeBurstGainsFourPlusFourForEachCopyInAGraveyard(t *testing.T) {
	for _, copies := range []int{0, 1, 3} {
		g, me, opp := oldD016Table(t)
		for i := 0; i < copies; i++ {
			owner := me
			if i%2 == 1 {
				owner = opp
			}
			effectstest.PushCatalogGraveyardCard(owner, "Life Burst", "Instant", oldD016LifeBurst, 0, 0)
		}
		life := opp.Life
		effectstest.CastCatalogSpell(t, g, "Life Burst", "Instant", oldD016LifeBurst, effectstest.PlayerRefs(opp.ID))
		effectstest.PassPriorityAroundTable(t, g)
		if want := life + 4 + 4*copies; opp.Life != want {
			t.Errorf("%d copies in graveyards: life %d, want %d", copies, opp.Life, want)
		}
	}
}

// --- Mind Burst -------------------------------------------------------------

func TestOldD016MindBurstDiscardsOnePlusTheCopiesInGraveyards(t *testing.T) {
	for _, copies := range []int{0, 2} {
		g, me, opp := oldD016Table(t)
		g.WithWriteLock(func() { opp.Hand.Cards = nil })
		var hand []uuid.UUID
		for i := 0; i < 5; i++ {
			hand = append(hand, effectstest.HandSpell(opp, "Card", "Sorcery", ""))
		}
		for i := 0; i < copies; i++ {
			effectstest.PushCatalogGraveyardCard(me, "Mind Burst", "Sorcery", oldD016MindBurst, 0, 0)
		}
		effectstest.CastCatalogSpell(t, g, "Mind Burst", "Sorcery", oldD016MindBurst, effectstest.PlayerRefs(opp.ID))
		effectstest.PassPriorityAroundTable(t, g)
		want := 1 + copies
		effectstest.AnswerDiscard(t, g, opp.ID, hand[:want]...)
		effectstest.PassPriorityAroundTable(t, g)
		if got := opp.Hand.Size(); got != 5-want {
			t.Errorf("%d copies in graveyards: hand %d, want %d", copies, got, 5-want)
		}
	}
}

// --- Lithatog ---------------------------------------------------------------

func TestOldD016LithatogSacrificesAnArtifactOrALandForPlusOnePlusOne(t *testing.T) {
	g, me, _ := oldD016Table(t)
	atog := effectstest.PushCatalogPermanent(g, me.ID, "Lithatog", "Creature — Atog", oldD016Lithatog, false)
	oldD016SetPT(g, atog, 1, 2)
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	if err := g.ActivateCatalogAbility(me.ID, atog, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{land}}); err == nil {
		t.Fatal("a land paid the artifact row")
	}
	if err := g.ActivateCatalogAbility(me.ID, atog, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{rock}}); err != nil {
		t.Fatalf("artifact row: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(me.ID, atog, 1, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{land}}); err != nil {
		t.Fatalf("land row: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, atog); p != 3 || tough != 4 {
		t.Errorf("the Lithatog is %d/%d, want 3/4", p, tough)
	}
	if g.Battlefield.Contains(rock) || g.Battlefield.Contains(land) {
		t.Error("a sacrificed permanent is still on the battlefield")
	}
}

// --- Mad Dog ----------------------------------------------------------------

func TestOldD016MadDogIsSacrificedUnlessItAttackedOrArrivedThisTurn(t *testing.T) {
	for _, tc := range []struct {
		name       string
		arrived    bool
		attacks    bool
		wantStayed bool
	}{
		{"arrived this turn", true, false, true},
		{"attacked", false, true, true},
		{"neither", false, false, false},
	} {
		g, me, opp := oldD016Table(t)
		dog := effectstest.PushCatalogPermanent(g, me.ID, "Mad Dog", "Creature — Dog", oldD016MadDog, tc.arrived)
		oldD016SetPT(g, dog, 2, 2)
		if tc.attacks {
			effectstest.DeclareAttack(t, g, opp.ID, dog)
		}
		effectstest.AdvanceToEndStep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if stayed := g.Battlefield.Contains(dog); stayed != tc.wantStayed {
			t.Errorf("%s: the Dog stayed on the battlefield = %v, want %v", tc.name, stayed, tc.wantStayed)
		}
	}
}

func TestOldD016MadDogThatArrivedLastTurnIsSacrificedOnTheNext(t *testing.T) {
	g, me, _ := oldD016Table(t)
	seat := g.Turn.ActiveSeat
	dog := effectstest.PushCatalogPermanent(g, me.ID, "Mad Dog", "Creature — Dog", oldD016MadDog, true)
	oldD016SetPT(g, dog, 2, 2)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(dog) {
		t.Fatal("the Dog was sacrificed the turn it arrived")
	}
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	effectstest.AdvanceToEndStepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(dog) {
		t.Error("the Dog survived a whole turn without attacking")
	}
}

// --- Magma Vein -------------------------------------------------------------

func TestOldD016MagmaVeinHitsOnlyCreaturesWithoutFlying(t *testing.T) {
	g, me, opp := oldD016Table(t)
	vein := effectstest.PushCatalogPermanent(g, me.ID, "Magma Vein", "Enchantment", oldD016MagmaVein, false)
	flier := effectstest.B12Creature(g, opp.ID, "Flier", "Creature — Bird", 1, 9)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, flier).Keywords = []string{"flying"} })
	walker := effectstest.B12Creature(g, opp.ID, "Walker", "Creature — Bear", 2, 9)
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	oldD016Give(g, me, "R")
	if err := g.ActivateCatalogAbility(me.ID, vein, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{land}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.E2Card(t, g, walker).DamageMarked; got != 1 {
		t.Errorf("the walker has %d damage, want 1", got)
	}
	if got := effectstest.E2Card(t, g, flier).DamageMarked; got != 0 {
		t.Errorf("the flier has %d damage, want 0", got)
	}
	if g.Battlefield.Contains(land) {
		t.Error("the land was not sacrificed")
	}
}

// --- Magnivore --------------------------------------------------------------

func TestOldD016MagnivoreCountsSorceryCardsInAllGraveyards(t *testing.T) {
	g, me, opp := oldD016Table(t)
	hore := effectstest.PushCatalogPermanent(g, me.ID, "Magnivore", "Creature — Lhurgoyf", oldD016Magnivore, false)
	if !effectstest.HasEffectiveKeyword(t, g, hore, "haste") {
		t.Error("Magnivore lacks haste")
	}
	if p, tough := effectstest.PtOf(t, g, hore); p != 0 || tough != 0 {
		t.Errorf("with no sorceries Magnivore is %d/%d, want 0/0", p, tough)
	}
	for i := 0; i < 2; i++ {
		oldD016Bin(t, g, me, "Sorc", "Sorcery")
	}
	oldD016Bin(t, g, opp, "Sorc", "Sorcery")
	oldD016Bin(t, g, opp, "Bolt", "Instant")
	if p, tough := effectstest.PtOf(t, g, hore); p != 3 || tough != 3 {
		t.Errorf("with three sorceries Magnivore is %d/%d, want 3/3", p, tough)
	}
}

// --- Malevolent Awakening ---------------------------------------------------

func TestOldD016AwakeningSacrificesACreatureToReturnACreatureCard(t *testing.T) {
	g, me, _ := oldD016Table(t)
	ench := effectstest.PushCatalogPermanent(g, me.ID, "Malevolent Awakening", "Enchantment", oldD016Awakening, false)
	dead := effectstest.PushCatalogGraveyardCard(me, "Dead Bear", "Creature — Bear", "", 2, 2)
	spell := effectstest.PushCatalogGraveyardCard(me, "Old Zap", "Instant", "", 0, 0)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Bear", 1, 1)
	oldD016Give(g, me, "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, ench, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(spell), SacrificeIDs: []uuid.UUID{fodder}}); err == nil {
		t.Fatal("a noncreature card was a legal target")
	}
	if err := g.ActivateCatalogAbility(me.ID, ench, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(dead), SacrificeIDs: []uuid.UUID{fodder}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOfCard(g, dead); got != game.ZoneHand {
		t.Errorf("the creature card is in %q, want the hand", got)
	}
	if got := effectstest.ZoneOfCard(g, fodder); got != game.ZoneGraveyard {
		t.Errorf("the sacrificed creature is in %q, want the graveyard", got)
	}
}

// --- Master Apothecary ------------------------------------------------------

func TestOldD016ApothecaryTapsAnyUntappedClericEvenItselfAndSick(t *testing.T) {
	g, me, _ := oldD016Table(t)
	apo := effectstest.PushCatalogPermanent(g, me.ID, "Master Apothecary", "Creature — Human Cleric", oldD016Apothecary, true)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, apo, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID), TapIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("a non-Cleric paid the tap cost")
	}
	if err := g.ActivateCatalogAbility(me.ID, apo, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID), TapIDs: []uuid.UUID{apo}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(uuid.New(), me.ID, 5) })
	if me.Life != life-3 {
		t.Errorf("life %d after 5 damage with a shield of 2, want %d", me.Life, life-3)
	}
}

// --- Mine Layer -------------------------------------------------------------

func TestOldD016MineLayerMinesALandAndDestroysItWhenTapped(t *testing.T) {
	g, me, opp := oldD016Table(t)
	layer := effectstest.PushCatalogPermanent(g, me.ID, "Mine Layer", "Creature — Dwarf", oldD016MineLayer, false)
	mined := effectstest.B12Permanent(g, opp.ID, "Mined", "Basic Land — Island")
	other := effectstest.B12Permanent(g, opp.ID, "Other", "Basic Land — Island")
	oldD016Give(g, me, "R", "R")
	if err := g.ActivateCatalogAbility(me.ID, layer, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(mined)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, mined, effects.OldD016MineCounter); got != 1 {
		t.Fatalf("mine counters on the land: %d, want 1", got)
	}
	// Tapping a land with no counter does nothing; tapping the mined one destroys it.
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(other) })
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(other) {
		t.Fatal("an unmined land was destroyed")
	}
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(mined) })
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mined) {
		t.Error("the mined land survived being tapped")
	}
}

func TestOldD016MineLayerLeavingRemovesEveryMineCounter(t *testing.T) {
	g, me, opp := oldD016Table(t)
	layer := effectstest.PushCatalogPermanent(g, me.ID, "Mine Layer", "Creature — Dwarf", oldD016MineLayer, false)
	a := effectstest.B12Permanent(g, opp.ID, "A", "Basic Land — Island")
	b := effectstest.B12Permanent(g, me.ID, "B", "Basic Land — Forest")
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, a).Counters = map[string]int{effects.OldD016MineCounter: 2}
		effectstest.FindBattlefieldCardForTest(g, b).Counters = map[string]int{effects.OldD016MineCounter: 1}
	})
	effectstest.P1Destroy(t, g, layer)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.CountersOn(g, a, effects.OldD016MineCounter) != 0 || effectstest.CountersOn(g, b, effects.OldD016MineCounter) != 0 {
		t.Error("mine counters remain after the Mine Layer left")
	}
}
