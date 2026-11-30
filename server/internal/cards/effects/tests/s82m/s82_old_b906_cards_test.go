package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b906_cards_test.go — Limited Edition Alpha, batch 906 (#5642): each
// test plays the real catalog entry through the real engine paths.

const (
	o906Lifeforce  = "07ae1fe5-5c3e-4d94-b809-8defd2ef44e3"
	o906Deathgrip  = "20ae75a7-14ca-4366-af0a-3f3f02159f3f"
	o906KormusBell = "d2d477a5-f055-4d47-a852-26e8239f2a01"
	o906Sunglasses = "eea64b1f-d6a9-4f72-8612-efab4b124b63"
	o906SoulNet    = "6021c2d6-d098-4de2-9c7e-4c571f9238f6"
	o906Resurrect  = "837417d8-8260-486d-a3ed-3b5711eaf34a"
	o906TimeVault  = "99d4d99d-cf56-45aa-aa39-a250695612f2"
)

func TestS82OldB906EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		o906Lifeforce: "Lifeforce", o906Deathgrip: "Deathgrip", o906KormusBell: "Kormus Bell",
		o906Sunglasses: "Sunglasses of Urza", o906SoulNet: "Soul Net", o906Resurrect: "Resurrection",
		o906TimeVault: "Time Vault",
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

func TestS82OldB906LifeforceAndDeathgripCounterOnlyTheirColour(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, mana, hit, hitCost, miss, missCost string
	}{
		{"Lifeforce", o906Lifeforce, "GG", "Black Instant", "{B}", "Red Instant", "{R}"},
		{"Deathgrip", o906Deathgrip, "BB", "Green Instant", "{G}", "Red Instant", "{R}"},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		ench := effectstest.PushCatalogPermanent(g, me.ID, tc.name, "Enchantment", tc.oracle, false)
		wrong := effectstest.Batch01OpponentCasts(t, g, opp, tc.miss, "", tc.missCost, nil)
		if err := effectstest.UsgB2Activate(t, g, me, ench, tc.mana, effectstest.CardRefs(wrong)); err == nil {
			t.Errorf("%s targeted a %s spell", tc.name, tc.miss)
		}
		effectstest.PassPriorityAroundTable(t, g)
		g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
		right := effectstest.Batch01OpponentCasts(t, g, opp, tc.hit, "", tc.hitCost, nil)
		if err := effectstest.UsgB2Activate(t, g, me, ench, tc.mana[:1], effectstest.CardRefs(right)); err == nil {
			t.Errorf("%s activated for one mana", tc.name)
		}
		if err := effectstest.UsgB2Activate(t, g, me, ench, tc.mana[1:], effectstest.CardRefs(right)); err != nil {
			t.Fatalf("%s activate: %v", tc.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if g.Stack.Contains(right) || !opp.Graveyard.Contains(right) {
			t.Errorf("%s: the %s was not countered", tc.name, tc.hit)
		}
	}
}

func TestS82OldB906KormusBellMakesSwampsOneOneBlackCreaturesThatAreStillLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	swamp := effectstest.BlbB1Push(g, g.Seats[0].ID, "Swamp", "Basic Land — Swamp", "", 0, 0)
	theirs := effectstest.BlbB1Push(g, g.Seats[1].ID, "Swamp", "Basic Land — Swamp", "", 0, 0)
	forest := effectstest.BlbB1Push(g, g.Seats[0].ID, "Forest", "Basic Land — Forest", "", 0, 0)
	effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Kormus Bell", "Artifact", o906KormusBell, false)
	g.BumpLayerVersionForTest()
	for _, id := range []uuid.UUID{swamp, theirs} {
		c := effectstest.LayeredCard(t, g, id)
		if !c.IsCreature() || !c.IsLand() || c.CurrentPower() != 1 || c.CurrentToughness() != 1 || !c.HasColor("B") {
			t.Errorf("a Swamp is creature=%v land=%v %d/%d colours %v, want a black 1/1 creature land",
				c.IsCreature(), c.IsLand(), c.CurrentPower(), c.CurrentToughness(), c.Effective().Colors)
		}
	}
	if effectstest.LayeredCard(t, g, forest).IsCreature() {
		t.Error("a Forest became a creature")
	}
}

func TestS82OldB906SunglassesLetWhiteManaPayForRed(t *testing.T) {
	cast := func(withGlasses bool) error {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		if withGlasses {
			effectstest.PushCatalogPermanent(g, me.ID, "Sunglasses of Urza", "Artifact", o906Sunglasses, false)
		}
		g.BumpLayerVersionForTest()
		effectstest.AdvanceToMain(t, g)
		bolt := game.Card{InstanceID: uuid.New(), Name: "Goblin", TypeLine: "Creature — Goblin", ManaCost: "{R}", Colors: []string{"R"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID}
		me.Hand.PushTop(bolt)
		effectstest.B06AddMana(me, "W")
		return g.CastSpell(me.ID, bolt.InstanceID, game.CastSpellParams{Strict: true})
	}
	if err := cast(false); err == nil {
		t.Error("a {R} spell was paid with white mana without Sunglasses")
	}
	if err := cast(true); err != nil {
		t.Errorf("a {R} spell was not payable with white mana under Sunglasses: %v", err)
	}
}

func TestS82OldB906SoulNetGainsLifeOnlyWhenYouPay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Net", "Artifact", o906SoulNet, false)
	a := effectstest.B12Creature(g, opp.ID, "A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "B", "Creature — Bear", 2, 2)
	before := me.Life
	effectstest.KillCreature(t, g, opp.ID, a)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "C")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != before+1 {
		t.Fatalf("life %d -> %d after paying, want +1", before, me.Life)
	}
	effectstest.KillCreature(t, g, opp.ID, b)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != before+1 {
		t.Errorf("life %d after declining, want %d", me.Life, before+1)
	}
}

func TestS82OldB906ResurrectionReturnsOnlyYourOwnCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.Batch01GraveyardCard(me, "Grizzly Bears", "Creature — Bear")
	theirs := effectstest.Batch01GraveyardCard(opp, "Hill Giant", "Creature — Giant")
	if err := effectstest.CastCatalogSpellErr(t, g, "Resurrection", "Sorcery", o906Resurrect, effectstest.CardRefs(theirs)); err == nil {
		t.Error("an opponent's graveyard card was a legal target")
	}
	effectstest.CastCatalogSpell(t, g, "Resurrection", "Sorcery", o906Resurrect, effectstest.CardRefs(mine))
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(mine) {
		t.Error("the creature did not return to the battlefield")
	}
	if g.Battlefield.Contains(theirs) {
		t.Error("the opponent's creature returned")
	}
}

func TestS82OldB906TimeVaultEntersTappedStaysTappedAndTakesAnExtraTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	c := game.NewCard("Time Vault", me.ID)
	c.TypeLine, c.OracleID = "Artifact", o906TimeVault
	me.Hand.PushTop(c)
	var vault uuid.UUID
	g.WithWriteLock(func() {
		var err error
		vault, err = g.PutFromHandOntoBattlefieldForEffect(c.InstanceID, game.HandEntryOptions{Controller: me.ID})
		if err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	if !effectstest.FindBattlefieldCardForTest(g, vault).Tapped {
		t.Fatal("the Vault did not enter tapped")
	}
	// It does not untap in its controller's untap step.
	for seat := 1; seat <= 3; seat++ {
		effectstest.AdvanceToUpkeepOfSeat(t, g, seat)
	}
	if err := g.PassTurn(); err != nil {
		t.Fatal(err)
	}
	for _, pc := range g.PendingChoices { // the turn-skip offer: take the turn
		if pc != nil && pc.Kind == game.PendingChoiceConfirm && pc.Chooser == me.ID {
			if err := g.ResolveConfirm(pc.ID, me.ID, false); err != nil {
				t.Fatalf("ResolveConfirm: %v", err)
			}
			break
		}
	}
	if g.Turn.ActiveSeat != 0 {
		t.Fatalf("active seat %d, want my turn to have begun", g.Turn.ActiveSeat)
	}
	if !effectstest.FindBattlefieldCardForTest(g, vault).Tapped {
		t.Error("the Vault untapped during its controller's untap step")
	}
	// Untapped by hand, its {T} ability queues an extra turn.
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, vault).Tapped = false })
	effectstest.AdvanceToMain(t, g)
	before := len(g.ExtraTurns)
	if err := g.ActivateCatalogAbility(me.ID, vault, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.ExtraTurns) != before+1 {
		t.Errorf("%d extra turns queued, want %d", len(g.ExtraTurns), before+1)
	}
	if !effectstest.FindBattlefieldCardForTest(g, vault).Tapped {
		t.Error("the Vault did not tap for its ability")
	}
}

func TestS82OldB906TimeVaultOffersToSkipYourTurnAndUntaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	vault := effectstest.PushCatalogPermanent(g, opp.ID, "Time Vault", "Artifact", o906TimeVault, false)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, vault).Tapped = true })
	if err := g.PassTurn(); err != nil {
		t.Fatal(err)
	}
	var offer *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceConfirm && c.Chooser == opp.ID {
			offer = c
		}
	}
	if offer == nil {
		t.Fatalf("no turn-skip offer was made to the Vault's controller: %+v", g.PendingChoices)
	}
	if err := g.ResolveConfirm(offer.ID, opp.ID, true); err != nil {
		t.Fatalf("ResolveConfirm: %v", err)
	}
	if effectstest.FindBattlefieldCardForTest(g, vault).Tapped {
		t.Error("the Vault stayed tapped after its controller skipped the turn")
	}
	if g.Turn.ActiveSeat == 1 {
		t.Error("the Vault controller's turn began despite the skip")
	}
}
