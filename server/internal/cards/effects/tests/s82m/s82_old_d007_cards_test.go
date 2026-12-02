package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d007_cards_test.go — Torment, gap batch d007 (#5612, S82 OLD).
// Every test plays the real catalog entry through the engine.

const (
	oldD007Swarm     = "7807122e-917f-4a79-876e-d1c10f7a38ed"
	oldD007Sickening = "728d2e30-2f36-4054-81db-29b01e376a82"
	oldD007Skull     = "b52788ff-9956-400a-bf26-17e58f673af0"
	oldD007Skywing   = "afc3a65e-7a7a-4bd9-bca4-aa762b9bbbcb"
	oldD007Sonic     = "f43c68f1-97ac-47a4-82d3-a41277259388"
	oldD007Scourge   = "d66e89a3-d582-4867-899c-f560b8a5b973"
	oldD007Judge     = "b4fbf91c-8eed-49d5-91fa-9ae1c03966b7"
	oldD007Insanity  = "4f9c66f9-f5d4-499d-9325-e779e6612bca"
	oldD007Vanguard  = "32b0fc43-b5ce-4869-a780-946289305e5a"
	oldD007Turbulent = "83134570-debe-4bc0-9656-2a16801a3592"
)

func TestOldD007CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD007Swarm: "Shambling Swarm", oldD007Sickening: "Sickening Dreams", oldD007Skull: "Skullscorch",
		oldD007Skywing: "Skywing Aven", oldD007Sonic: "Sonic Seizure", oldD007Scourge: "Soul Scourge",
		oldD007Judge: "Stern Judge", oldD007Insanity: "Temporary Insanity", oldD007Vanguard: "Teroh's Vanguard",
		oldD007Turbulent: "Turbulent Dreams",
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

func oldD007Main(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func oldD007Cast(t *testing.T, g *game.Game, me *game.Player, name, typeLine, oracle, cost string, params game.CastSpellParams) (uuid.UUID, error) {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle, Owner: me.ID, Controller: me.ID})
	})
	params.Strict = true
	return id, g.CastSpell(me.ID, id, params)
}

func TestOldD007ShamblingSwarmDistributesCountersThatLeaveAtTheEndStep(t *testing.T) {
	g, me, opp := oldD007Main(t)
	swarm := effectstest.PushCatalogPermanent(g, me.ID, "Shambling Swarm", "Creature — Horror", oldD007Swarm, false)
	g.WithWriteLock(func() { c := effectstest.FindBattlefieldCardForTest(g, swarm); c.Power, c.Toughness = 3, 3 })
	a := effectstest.B12Creature(g, opp.ID, "Big Bear", "Creature — Bear", 5, 5)
	b := effectstest.B12Creature(g, opp.ID, "Other Bear", "Creature — Bear", 5, 5)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(swarm) })
	g.RunStateChecksForTest()
	effectstest.B17PickCardsDivided(t, g, me.ID, map[uuid.UUID]int{a: 2, b: 1}, a, b)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, a); p != 3 || th != 3 {
		t.Errorf("first target %d/%d, want 3/3", p, th)
	}
	if p, th := effectstest.PtOf(t, g, b); p != 4 || th != 4 {
		t.Errorf("second target %d/%d, want 4/4", p, th)
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.PtOf(t, g, a); p != 5 || th != 5 {
		t.Errorf("first target at the end step %d/%d, want 5/5", p, th)
	}
	if p, th := effectstest.PtOf(t, g, b); p != 5 || th != 5 {
		t.Errorf("second target at the end step %d/%d, want 5/5", p, th)
	}
}

func TestOldD007SickeningDreamsDamagesEverythingForTheCardsDiscarded(t *testing.T) {
	g, me, opp := oldD007Main(t)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 3, 3)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	fodder := []uuid.UUID{effectstest.HandCard(me, "Fodder", "Sorcery"), effectstest.HandCard(me, "Fodder", "Sorcery")}
	myLife, theirLife := me.Life, opp.Life
	if _, err := oldD007Cast(t, g, me, "Sickening Dreams", "Sorcery", oldD007Sickening, "{0}", game.CastSpellParams{XValue: 2, DiscardIDs: fodder[:1]}); err == nil {
		t.Fatal("cast with X = 2 and one discard")
	}
	if _, err := oldD007Cast(t, g, me, "Sickening Dreams", "Sorcery", oldD007Sickening, "{0}", game.CastSpellParams{XValue: 2, DiscardIDs: fodder}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()
	if me.Life != myLife-2 || opp.Life != theirLife-2 {
		t.Errorf("life %d→%d and %d→%d, want 2 damage each", myLife, me.Life, theirLife, opp.Life)
	}
	if g.Battlefield.Contains(theirs) || !g.Battlefield.Contains(mine) {
		t.Error("the 2/2 should have died and the 3/3 survived")
	}
}

func TestOldD007SkullscorchTakesFourOrDiscardsTwoAtRandom(t *testing.T) {
	for _, takes := range []bool{true, false} {
		g, me, opp := oldD007Main(t)
		for i := 0; i < 4; i++ {
			effectstest.HandCard(opp, "Spare", "Sorcery")
		}
		hand, life := opp.Hand.Size(), opp.Life
		if _, err := oldD007Cast(t, g, me, "Skullscorch", "Sorcery", oldD007Skull, "{0}", game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		var payers []uuid.UUID
		if takes {
			payers = []uuid.UUID{opp.ID}
		}
		asked := effectstest.AppAnswerOffer(t, g, payers...)
		if len(asked) != 1 || asked[0] != opp.ID {
			t.Fatalf("takes=%v: asked %v, want only the target", takes, asked)
		}
		if takes && (opp.Life != life-4 || opp.Hand.Size() != hand) {
			t.Errorf("took the damage: life %d→%d, hand %d→%d", life, opp.Life, hand, opp.Hand.Size())
		}
		if !takes && (opp.Life != life || opp.Hand.Size() != hand-2) {
			t.Errorf("declined: life %d→%d, hand %d→%d, want two cards gone", life, opp.Life, hand, opp.Hand.Size())
		}
	}
}

func TestOldD007SkywingAvenReturnsItselfForADiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, aven := effectstest.OdyB3Source(t, g, "Skywing Aven", "Creature — Bird Soldier", oldD007Skywing)
	if err := g.ActivateCatalogAbility(me.ID, aven, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("activated with nothing to discard")
	}
	spare := effectstest.HandCard(me, "Spare", "Sorcery")
	effectstest.B16Activate(t, g, me.ID, aven, 0, game.ActivateAbilityParams{DiscardIDs: []uuid.UUID{spare}})
	if g.Battlefield.Contains(aven) || !me.Hand.Contains(aven) {
		t.Error("the Aven did not return to its owner's hand")
	}
}

func TestOldD007SonicSeizureDiscardsAtRandomForThreeDamage(t *testing.T) {
	g, me, opp := oldD007Main(t)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	if _, err := oldD007Cast(t, g, me, "Sonic Seizure", "Instant", oldD007Sonic, "{0}", game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
		t.Fatal("cast with no other card to discard")
	}
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	effectstest.HandCard(me, "Spare", "Sorcery")
	life := opp.Life
	if _, err := oldD007Cast(t, g, me, "Sonic Seizure", "Instant", oldD007Sonic, "{0}", game.CastSpellParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("life %d → %d, want -3", life, opp.Life)
	}
	if me.Hand.Size() != 0 {
		t.Errorf("hand %d, want the spare discarded", me.Hand.Size())
	}
}

func TestOldD007SoulScourgeDrainsOnEntryAndOnlyThatPlayerGainsOnLeaving(t *testing.T) {
	g, me, opp := oldD007Main(t)
	third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	oppLife, thirdLife := opp.Life, third.Life
	scourge := effectstest.CastHoldCreature(t, g, "Soul Scourge", "Creature — Nightmare Horror", oldD007Scourge, 3, 2)
	effectstest.AssistCardSettle(t, g, me.ID, &game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}, true)
	if opp.Life != oppLife-3 {
		t.Fatalf("life %d → %d, want -3", oppLife, opp.Life)
	}
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(scourge) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife {
		t.Errorf("the drained player is at %d, want %d back", opp.Life, oppLife)
	}
	if third.Life != thirdLife {
		t.Errorf("another player gained life (%d → %d)", thirdLife, third.Life)
	}
}

func TestOldD007SternJudgeCostsEachPlayerPerTheirOwnSwamps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, judge := effectstest.OdyB3Source(t, g, "Stern Judge", "Creature — Human Cleric", oldD007Judge)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	third := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	effectstest.B12Creature(g, me.ID, "Swamp", "Basic Land — Swamp", 0, 0)
	effectstest.B12Creature(g, opp.ID, "Swamp", "Basic Land — Swamp", 0, 0)
	effectstest.B12Creature(g, opp.ID, "Swamp", "Basic Land — Swamp", 0, 0)
	effectstest.B12Creature(g, opp.ID, "Island", "Basic Land — Island", 0, 0)
	mine, theirs, thirds := me.Life, opp.Life, third.Life
	effectstest.B16Activate(t, g, me.ID, judge, 0, game.ActivateAbilityParams{})
	if me.Life != mine-1 || opp.Life != theirs-2 || third.Life != thirds {
		t.Errorf("life: me %d→%d, opp %d→%d, third %d→%d; want -1, -2, 0", mine, me.Life, theirs, opp.Life, thirds, third.Life)
	}
}

func TestOldD007TemporaryInsanityStealsOnlyALowPowerCreature(t *testing.T) {
	g, me, opp := oldD007Main(t)
	for i := 0; i < 3; i++ {
		effectstest.PushGraveyardCardTyped(me, "Old Card", "Sorcery")
	}
	small := effectstest.B12Creature(g, opp.ID, "Small Bear", "Creature — Bear", 2, 2)
	big := effectstest.B12Creature(g, opp.ID, "Big Bear", "Creature — Bear", 3, 3)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, small).Tapped = true })
	if _, err := oldD007Cast(t, g, me, "Temporary Insanity", "Instant", oldD007Insanity, "{0}", game.CastSpellParams{Targets: effectstest.CardTargets(big)}); err == nil {
		t.Fatal("targeted a creature whose power is not less than the graveyard")
	}
	if _, err := oldD007Cast(t, g, me, "Temporary Insanity", "Instant", oldD007Insanity, "{0}", game.CastSpellParams{Targets: effectstest.CardTargets(small)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindBattlefieldCardForTest(g, small)
	if c == nil || c.Controller != me.ID {
		t.Fatal("did not gain control")
	}
	if c.Tapped {
		t.Error("the creature is still tapped")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, small, "haste") {
		t.Error("no haste")
	}
}

func TestOldD007TerohsVanguardProtectsFromBlackOnlyAtThreshold(t *testing.T) {
	for _, tc := range []struct {
		cards int
		want  bool
	}{{6, false}, {7, true}} {
		g, me, _ := oldD007Main(t)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		for i := 0; i < tc.cards; i++ {
			effectstest.PushGraveyardCardTyped(me, "Old Card", "Sorcery")
		}
		vanguard := effectstest.DftABCast(t, g, me, game.Card{Name: "Teroh's Vanguard", TypeLine: "Creature — Human Nomad", OracleID: oldD007Vanguard, Power: 2, Toughness: 3})
		effectstest.PassPriorityAroundTable(t, g)
		for _, id := range []uuid.UUID{bear, vanguard} {
			if got := effectstest.HasKeywordOnBattlefield(t, g, id, game.ProtectionFromColor("B")); got != tc.want {
				t.Errorf("%d cards: protection from black = %v, want %v", tc.cards, got, tc.want)
			}
		}
	}
}

func TestOldD007TurbulentDreamsDiscardsXAndBouncesXNonlandPermanents(t *testing.T) {
	g, me, opp := oldD007Main(t)
	a := effectstest.B12Creature(g, opp.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	land := effectstest.B12Creature(g, opp.ID, "Island", "Basic Land — Island", 0, 0)
	fodder := []uuid.UUID{effectstest.HandCard(me, "Fodder", "Sorcery"), effectstest.HandCard(me, "Fodder", "Sorcery")}
	if _, err := oldD007Cast(t, g, me, "Turbulent Dreams", "Sorcery", oldD007Turbulent, "{0}", game.CastSpellParams{XValue: 2, DiscardIDs: fodder, Targets: effectstest.CardTargets(a, land)}); err == nil {
		t.Fatal("targeted a land")
	}
	if _, err := oldD007Cast(t, g, me, "Turbulent Dreams", "Sorcery", oldD007Turbulent, "{0}", game.CastSpellParams{XValue: 2, DiscardIDs: fodder, Targets: effectstest.CardTargets(a, b)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) || !opp.Hand.Contains(a) || !me.Hand.Contains(b) {
		t.Error("the two permanents did not return to their owners' hands")
	}
	if !g.Battlefield.Contains(land) {
		t.Error("the land moved")
	}
}
