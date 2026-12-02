package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d034_test.go — gap batch d034 (S82 OLD, #5609, Legions). Every card is
// the real catalog entry played through the engine.

const (
	d034Firebug    = "ee337677-d898-40a5-9453-405d07ec12b1"
	d034Lookout    = "e4ac0c25-cdfa-49a4-9b2c-b848f50c604d"
	d034Specter    = "797aed94-c409-4441-88c1-baba7e212696"
	d034Hundroog   = "ade82acb-80c0-4033-aa02-4fa3d69aad69"
	d034Hunter     = "f28b2ebe-49ef-4585-9bf2-7340abf3f0d3"
	d034Caretaker  = "bd310727-1091-4474-8d9e-ce56f7dac7c1"
	d034Keeneye    = "86b7ff68-0bd9-4fc9-9803-fde2d4a2f59b"
	d034Keeper     = "39c4357b-6093-486b-8131-041a3f89af75"
	d034Vorine     = "ddb95c3a-b383-4987-ba24-72e95f8e33bf"
	d034LavabornMu = "2825ff5a-5340-4494-bfde-80f6f5bce5a2"
)

func TestS82OldD034EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d034Firebug: "Goblin Firebug", d034Lookout: "Goblin Lookout", d034Specter: "Hollow Specter",
		d034Hundroog: "Hundroog", d034Hunter: "Hunter Sliver", d034Caretaker: "Infernal Caretaker",
		d034Keeneye: "Keeneye Aven", d034Keeper: "Keeper of the Nine Gales", d034Vorine: "Krosan Vorine",
		d034LavabornMu: "Lavaborn Muse",
	} {
		effectstest.CmdrB21AssertFull(t, oracle, name)
	}
}

func TestS82OldD034GoblinFirebugSacrificesALandWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bug := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Firebug", "Creature — Goblin", d034Firebug, false)
	land1 := effectstest.SeedLandOnBattlefield(g, me.ID, "Forest", "Basic Land — Forest")
	land2 := effectstest.SeedLandOnBattlefield(g, me.ID, "Island", "Basic Land — Island")
	effectstest.KillCreature(t, g, me.ID, bug)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, land1)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(land1) || !g.Battlefield.Contains(land2) {
		t.Error("the chosen land was not the only one sacrificed")
	}
}

func TestS82OldD034GoblinFirebugExiledStillSacrificesAndNoLandIsFine(t *testing.T) {
	for _, withLand := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		bug := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Firebug", "Creature — Goblin", d034Firebug, false)
		if withLand {
			effectstest.SeedLandOnBattlefield(g, me.ID, "Forest", "Basic Land — Forest")
		}
		effectstest.ExileCreature(t, g, bug)
		g.RunStateChecksForTest()
		effectstest.PassPriorityAroundTable(t, g)
		asked := effectstest.LatestChoiceOfKind(g, game.PendingChoiceChooseCards) != nil || effectstest.SacrificeChoiceFor(g, me.ID) != nil
		if withLand {
			// One land only: the engine may not ask, but it must be gone.
			if n := effectstest.NamedOnBattlefield(g, "Forest", me.ID); n != 0 && !asked {
				t.Error("an exiled Goblin Firebug did not make its controller sacrifice the only land")
			}
		} else if asked {
			t.Error("asked to sacrifice a land with none on the battlefield")
		}
	}
}

func TestS82OldD034GoblinLookoutSacrificesAGoblinToPumpGoblins(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lookout := effectstest.PushCatalogPermanent(g, me.ID, "Goblin Lookout", "Creature — Goblin", d034Lookout, false)
	fodder := effectstest.B12Creature(g, me.ID, "Fodder", "Creature — Goblin Warrior", 1, 1)
	mine := effectstest.B12Creature(g, me.ID, "My Goblin", "Creature — Goblin", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Goblin", "Creature — Goblin", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, lookout, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("a Bear was accepted as the sacrificed Goblin")
	}
	if err := g.ActivateCatalogAbility(me.ID, lookout, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{fodder}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(fodder) {
		t.Error("the Goblin was not sacrificed")
	}
	for id, want := range map[uuid.UUID]int{mine: 3, theirs: 3, lookout: 3, bear: 2} {
		if p := effectstest.EffectivePower(t, g, id); p != want {
			t.Errorf("power %d, want %d", p, want)
		}
	}
	if tt := effectstest.EffectiveToughness(t, g, mine); tt != 1 {
		t.Errorf("toughness %d, want 1 (+2/+0 only)", tt)
	}
}

func TestS82OldD034CyclersAndFlyers(t *testing.T) {
	for _, tc := range []struct {
		oracle, name, typeLine, mana string
	}{
		{d034Hundroog, "Hundroog", "Creature — Beast", "{C}{C}{C}"},
		{d034Keeneye, "Keeneye Aven", "Creature — Bird Soldier", "{C}{C}"},
	} {
		g := effectstest.NewCatalogGame(t)
		handBefore := g.Seats[g.Turn.ActiveSeat].Hand.Size()
		id := d033CycleHelper(t, g, tc.name, tc.typeLine, tc.oracle, tc.mana)
		me := g.Seats[g.Turn.ActiveSeat]
		if !me.Graveyard.Contains(id) {
			t.Errorf("%s was not cycled", tc.name)
		}
		if me.Hand.Size() != handBefore+1 {
			t.Errorf("%s: hand %d after cycling, want %d (the card left, one was drawn, the card itself was added then discarded)", tc.name, me.Hand.Size(), handBefore+1)
		}
	}
	spec, _ := effects.Lookup(d034Keeneye)
	if len(spec.PrintedKeywords) != 1 || spec.PrintedKeywords[0] != "flying" {
		t.Errorf("Keeneye Aven keywords %v", spec.PrintedKeywords)
	}
}

func d033CycleHelper(t *testing.T, g *game.Game, name, typeLine, oracle, mana string) uuid.UUID {
	t.Helper()
	id, _ := effectstest.CycleFromHand(t, g, name, typeLine, oracle, mana)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestS82OldD034LavabornMuseBurnsAnOpponentWithTwoOrFewerCards(t *testing.T) {
	for _, tc := range []struct {
		hand int
		dmg  int
	}{{0, 3}, {2, 3}, {3, 0}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushCatalogPermanent(g, me.ID, "Lavaborn Muse", "Creature — Spirit", d034LavabornMu, false)
		g.WithWriteLock(func() { opp.Hand.Cards = nil })
		for i := 0; i < tc.hand; i++ {
			effectstest.HandCard(opp, "Card", "Creature — Bear")
		}
		// The opponent's draw step is after their upkeep, so the hand is as set.
		before := opp.Life
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		if got := before - opp.Life; got != tc.dmg {
			t.Errorf("hand %d: took %d, want %d", tc.hand, got, tc.dmg)
		}
	}
}

func TestS82OldD034LavabornMuseIgnoresItsControllersOwnUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Lavaborn Muse", "Creature — Spirit", d034LavabornMu, false)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	before := me.Life
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != before {
		t.Errorf("the controller lost %d life on their own upkeep", before-me.Life)
	}
}

func TestS82OldD034HollowSpecterMakesTheVictimRevealXAndDiscardsOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	specter := effectstest.PushCatalogPermanent(g, me.ID, "Hollow Specter", "Creature — Specter", d034Specter, false)
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	var hand []uuid.UUID
	for _, n := range []string{"A", "B", "C"} {
		hand = append(hand, effectstest.HandCard(opp, n, "Creature — Bear"))
	}
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 3)
	effectstest.DealCombatDamageToPlayer(g, specter, opp.ID, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	pa := effectstest.AnswerNumber(t, g, me.ID, 2)
	if pa.Max != 3 {
		t.Errorf("X prompt max = %d, want the 3 cards in their hand", pa.Max)
	}
	pay := effectstest.PayUnlessFor(g, me.ID)
	if pay == nil || pay.PayCost != "{2}" {
		t.Fatalf("payment prompt = %+v, want {2}", pay)
	}
	if err := g.ResolvePayUnless(pay.ID, me.ID, true); err != nil {
		t.Fatalf("pay: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, opp.ID, hand[0], hand[1])
	rp := effectstest.RevealPickFor(g, me.ID)
	if rp == nil {
		t.Fatal("no pick among the revealed cards")
	}
	if err := g.ResolveRevealPick(rp.ID, me.ID, []uuid.UUID{hand[1]}); err != nil {
		t.Fatalf("ResolveRevealPick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(hand[1]) || !opp.Hand.Contains(hand[0]) || !opp.Hand.Contains(hand[2]) {
		t.Error("only the chosen revealed card should have been discarded")
	}
}

func TestS82OldD034HollowSpecterNeedsNoPaymentToDecline(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	specter := effectstest.PushCatalogPermanent(g, me.ID, "Hollow Specter", "Creature — Specter", d034Specter, false)
	card := effectstest.HandCard(opp, "A", "Creature — Bear")
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPool(me, 1)
	effectstest.DealCombatDamageToPlayer(g, specter, opp.ID, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerNumber(t, g, me.ID, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(card) {
		t.Error("a card was discarded without paying")
	}
}

func TestS82OldD034InfernalCaretakerReturnsEveryZombieCardWhenTurnedUp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.PushGraveyardPermanent(me, "My Zombie", "Creature — Zombie", "")
	theirs := effectstest.PushGraveyardPermanent(opp, "Their Zombie", "Creature — Zombie Wizard", "")
	bear := effectstest.PushGraveyardPermanent(opp, "Bear", "Creature — Bear", "")
	id := effectstest.S36CastFaceDown(t, g, "Infernal Caretaker", "Creature — Human Cleric", d034Caretaker, "morph", 2, 2)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	effectstest.MkmMPTurnFaceUp(t, g, me, id, "B", "C", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(mine) || !opp.Hand.Contains(theirs) {
		t.Error("a Zombie card did not return to its owner's hand")
	}
	if !opp.Graveyard.Contains(bear) {
		t.Error("a non-Zombie card left the graveyard")
	}
}

func TestS82OldD034HunterSliverGivesEverySliverProvoke(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	hunter := effectstest.ReqCreature(g, me.ID, "Hunter Sliver", d034Hunter, 1, 1, "haste")
	_ = hunter
	sliver := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Plain Sliver", TypeLine: "Creature — Sliver", Power: 1, Toughness: 1,
		Owner: me.ID, Controller: me.ID, Keywords: []string{"haste"},
	})
	bear := effectstest.ReqCreature(g, me.ID, "Bear", "", 2, 2, "haste")
	victim := effectstest.ReqCreature(g, opp.ID, "Their Bear", "", 2, 2)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(victim) })
	effectstest.AttackAndTrigger(t, g, sliver, bear)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, victim); c.Tapped {
		t.Fatal("provoke did not untap the target")
	}
	recs := effectstest.BlocksAttackerRecords(g)
	if len(recs) != 1 || recs[0].Objects[0].ID != sliver {
		t.Fatalf("records = %+v, want one naming the Sliver (and none for the Bear)", recs)
	}
}

func TestS82OldD034KrosanVorineProvokesAndCantBeBlockedByTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	vorine := effectstest.PushCatalogPermanent(g, me.ID, "Krosan Vorine", "Creature — Cat Beast", d034Vorine, false)
	victim := effectstest.ReqCreature(g, opp.ID, "Their Bear", "", 2, 2)
	other := effectstest.ReqCreature(g, opp.ID, "Other Bear", "", 2, 2)
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(victim) })
	effectstest.AttackAndTrigger(t, g, vorine)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, victim); c.Tapped {
		t.Fatal("provoke did not untap the target")
	}
	effectstest.OnToBlockers(t, g)
	if err := effectstest.ReqBlock(t, g, vorine, victim, other); err == nil {
		t.Error("two creatures were allowed to block the Vorine")
	}
	if err := effectstest.ReqBlock(t, g, vorine, victim); err != nil {
		t.Errorf("the single provoked block was refused: %v", err)
	}
}

func TestS82OldD034KeeperOfTheNineGalesTapsTwoOtherBirdsToBounce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	keeper := effectstest.PushCatalogPermanent(g, me.ID, "Keeper of the Nine Gales", "Creature — Bird Wizard", d034Keeper, false)
	birdA := effectstest.B12Creature(g, me.ID, "Bird A", "Creature — Bird", 1, 1)
	birdB := effectstest.B12Creature(g, me.ID, "Bird B", "Creature — Bird", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	target := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	tgt := []game.TargetRef{effectstest.PbCard(target)}
	if err := g.ActivateCatalogAbility(me.ID, keeper, 0, game.ActivateAbilityParams{Strict: true, Targets: tgt, TapIDs: []uuid.UUID{birdA, bear}}); err == nil {
		t.Fatal("a Bear was accepted as a Bird to tap")
	}
	if err := g.ActivateCatalogAbility(me.ID, keeper, 0, game.ActivateAbilityParams{Strict: true, Targets: tgt, TapIDs: []uuid.UUID{birdA, birdB}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(target) || !opp.Hand.Contains(target) {
		t.Error("the target was not returned to its owner's hand")
	}
	for _, id := range []uuid.UUID{keeper, birdA, birdB} {
		if c, _ := effectstest.BattlefieldCard(g, id); !c.Tapped {
			t.Errorf("%s is untapped after paying", c.Name)
		}
	}
}
