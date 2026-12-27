package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_swords_8346_test.go — #8346, ADR 0018's
// forty-second amendment: Sword of Feast and Famine's "that player
// discards a card and you untap all lands you control" and Sword of Fire
// and Ice's "2 damage to any target and you draw a card" declare their
// footprints, so either beside Ohran Frostfang's draw doesn't ask for an
// order. Feast and Famine beside War and Peace still asks (#8325, the
// trig60 tests), and so does Fire and Ice aimed at a creature, or Feast
// and Famine when the damaged player's cards include one with madness.

const (
	t8346FireAndIceOracle   = "2ccdc60a-49a9-44b9-a7af-0ebf18b26785"
	t8346OhranOracle        = "b99ada26-9a61-4175-9fb8-15a106960220"
	t8346BaskingRootwalla   = "b2ec080f-ad5d-4274-91e3-bc6ac89fc3e4"
	t8346RootwallaTypeLine  = "Creature — Lizard"
	t8346FeastAndFamineName = "Sword of Feast and Famine"
)

func TestTheSwordsDeclareFootprints(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         []game.FootprintKind
	}{
		{t8346FeastAndFamineName, trig60FeastAndFamineOracle, []game.FootprintKind{game.FootprintDamagedPlayerDiscards, game.FootprintUntapLandsYouControl}},
		{"Sword of Fire and Ice", t8346FireAndIceOracle, []game.FootprintKind{game.FootprintDamageTargetPlayer, game.FootprintDraw}},
	} {
		rows := game.CatalogTriggers(c.oracle)
		if len(rows) != 1 || len(rows[0].Footprint) != len(c.want) {
			t.Errorf("%s: %d rows (first footprint %v), want one row with %v", c.name, len(rows), firstFootprint(rows), c.want)
			continue
		}
		for i, k := range c.want {
			if rows[0].Footprint[i].Kind != k {
				t.Errorf("%s: step %d is %q, want %q", c.name, i, rows[0].Footprint[i].Kind, k)
			}
		}
	}
}

// t8346Connect equips a 2/2 with the Sword, puts Ohran Frostfang and a
// tapped Island beside it, and attacks the next seat. It returns the
// knight and the land.
func t8346Connect(t *testing.T, g *game.Game, swordName, swordOracle string) (knight, land uuid.UUID) {
	t.Helper()
	me, opp := g.Seats[0], g.Seats[1]
	knight = effectstest.PushVanillaCreature(g, me.ID, "Knight", 2, 2)
	effectstest.NcdAttach(t, g, effectstest.SeedEquipment(g, me.ID, swordName, swordOracle), knight)
	effectstest.PushCatalogPermanent(g, me.ID, "Ohran Frostfang", "Legendary Creature — Snake", t8346OhranOracle, false)
	land = effectstest.PushLand(g, me.ID, "Island")
	g.WithWriteLock(func() {
		if err := g.TapTargetForEffect(land); err != nil {
			t.Fatalf("tapping the Island: %v", err)
		}
	})
	effectstest.DeclareAttack(t, g, opp.ID, knight)
	return knight, land
}

// t8346Settle passes priority until the stack is empty, aiming a pick
// prompt at target, answering a discard with the first card offered and
// an order prompt as offered, and returns the first order prompt.
func t8346Settle(t *testing.T, g *game.Game, target game.TargetRef) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 64; i++ {
		if p := effectstest.LatestPickTarget(g, g.Seats[0].ID); p != nil {
			if err := g.ResolvePickTarget(p.ID, g.Seats[0].ID, target); err != nil {
				t.Fatalf("pick: %v", err)
			}
			continue
		}
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if first == nil {
				cp := *c
				first = &cp
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		if c := trig60DiscardPrompt(g); c != nil {
			if err := g.ResolveChooseCards(c.ID, c.Chooser, c.ChooseCards[:1]); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && g.Turn.Step != game.StepCombatDamage && g.Turn.Step != game.StepDeclareAttackers &&
			g.Turn.Step != game.StepDeclareBlockers {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("combat did not settle")
	return nil
}

func t8346Tapped(g *game.Game, id uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == id {
			return c.Tapped
		}
	}
	return true
}

// The issue's board: the discard, the untap and Ohran's draw are the same
// in every order.
func TestFeastAndFamineBesideOhranFrostfangDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	_, land := t8346Connect(t, g, t8346FeastAndFamineName, trig60FeastAndFamineOracle)
	myHand, oppHand := len(me.Hand.Cards), len(opp.Hand.Cards)
	if ch := t8346Settle(t, g, game.TargetRef{}); ch != nil {
		t.Fatalf("Feast and Famine beside Ohran Frostfang asked: %q", ch.TriggerOrderWhy)
	}
	if got := len(opp.Hand.Cards); got != oppHand-1 {
		t.Errorf("the damaged player's hand %d → %d, want one discard", oppHand, got)
	}
	if got := len(me.Hand.Cards); got != myHand+1 {
		t.Errorf("my hand %d → %d, want Ohran's draw", myHand, got)
	}
	if t8346Tapped(g, land) {
		t.Error("the Island is still tapped: the untap didn't happen")
	}
}

// A card with madness in the damaged player's hand turns the discard into
// an exile and a cast offer that lands between the items: it asks.
func TestFeastAndFamineAsksWhenTheDamagedPlayerHoldsAMadnessCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	effectstest.PushCatalogHandCard(opp, "Basking Rootwalla", t8346RootwallaTypeLine, t8346BaskingRootwalla)
	t8346Connect(t, g, t8346FeastAndFamineName, trig60FeastAndFamineOracle)
	if ch := t8346Settle(t, g, game.TargetRef{}); ch == nil {
		t.Fatal("Feast and Famine beside Ohran Frostfang didn't ask with a madness card in the damaged player's hand")
	}
}

// The same card in the library: the hand and library are read together,
// so the prompt says nothing about which of them holds it.
func TestFeastAndFamineAsksWhenTheMadnessCardIsInTheLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	opp.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Basking Rootwalla", TypeLine: t8346RootwallaTypeLine,
		OracleID: t8346BaskingRootwalla, Owner: opp.ID, Controller: opp.ID})
	t8346Connect(t, g, t8346FeastAndFamineName, trig60FeastAndFamineOracle)
	if ch := t8346Settle(t, g, game.TargetRef{}); ch == nil {
		t.Fatal("Feast and Famine beside Ohran Frostfang didn't ask with a madness card in the damaged player's library")
	}
}

// Fire and Ice at the damaged player: the damage and two draws are the
// same in every order.
func TestFireAndIceAtAPlayerBesideOhranFrostfangDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	t8346Connect(t, g, "Sword of Fire and Ice", t8346FireAndIceOracle)
	myHand, oppLife := len(me.Hand.Cards), opp.Life
	if ch := t8346Settle(t, g, game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}); ch != nil {
		t.Fatalf("Fire and Ice at a player beside Ohran Frostfang asked: %q", ch.TriggerOrderWhy)
	}
	// The knight's 4 (2/2 with +2/+2) and the Sword's 2.
	if opp.Life != oppLife-6 {
		t.Errorf("life %d → %d, want 6 damage", oppLife, opp.Life)
	}
	if got := len(me.Hand.Cards); got != myHand+2 {
		t.Errorf("my hand %d → %d, want two draws", myHand, got)
	}
}

// Fire and Ice at a creature that dies of it (#8838): nothing on the board
// sees the death, and the draws don't see the creature.
func TestFireAndIceAtACreatureBesideOhranFrostfangDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.PushVanillaCreature(g, g.Seats[2].ID, "Bear", 2, 2)
	t8346Connect(t, g, "Sword of Fire and Ice", t8346FireAndIceOracle)
	myHand := len(me.Hand.Cards)
	if ch := t8346Settle(t, g, game.TargetRef{Kind: game.TargetCard, ID: bear}); ch != nil {
		t.Fatalf("Fire and Ice at a creature beside Ohran Frostfang asked: %q", ch.TriggerOrderWhy)
	}
	if z := g.FindCardZoneForEffect(bear); z == nil || z.Kind != game.ZoneGraveyard {
		t.Errorf("the Bear is in %v, want its owner's graveyard", z)
	}
	if got := len(me.Hand.Cards); got != myHand+2 {
		t.Errorf("my hand %d → %d, want two draws", myHand, got)
	}
}

// With Massacre Wurm out, its trigger on that death would go on the stack
// between the two.
func TestFireAndIceAtACreatureStillAsksBesideADeathWatcher(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.PushVanillaCreature(g, g.Seats[2].ID, "Bear", 2, 2)
	effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Massacre Wurm", "Creature — Phyrexian Wurm", effectstest.OracleByName("Massacre Wurm"), false)
	t8346Connect(t, g, "Sword of Fire and Ice", t8346FireAndIceOracle)
	if ch := t8346Settle(t, g, game.TargetRef{Kind: game.TargetCard, ID: bear}); ch == nil {
		t.Fatal("no order prompt with Massacre Wurm watching the creature die")
	}
}

func firstFootprint(rows []game.TriggeredAbility) []game.FootprintStep {
	if len(rows) == 0 {
		return nil
	}
	return rows[0].Footprint
}
