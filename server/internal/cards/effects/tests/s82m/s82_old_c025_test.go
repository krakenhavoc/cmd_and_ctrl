package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c025_test.go — S82 OLD gap batch c025 (Scrivener, Gallantry, Meddle,
// Elven Riders), through the real engine.

const (
	oldC025Scrivener = "27c37a8d-777a-400d-b096-bde195228ea8"
	oldC025Gallantry = "e8cd7d7c-71b7-4924-bf9c-5e6fd91447f0"
	oldC025Meddle    = "67d6fbcb-2df7-4b5a-8464-158f6b720a2e"
	oldC025Riders    = "9a6ff511-3c8f-446e-8cad-b8997a753958"
)

func TestOldC025CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC025Scrivener: "Scrivener", oldC025Gallantry: "Gallantry",
		oldC025Meddle: "Meddle", oldC025Riders: "Elven Riders",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func TestOldC025ScrivenerReturnsOnlyAnInstantCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	instant := effectstest.GraveyardCardOf(g, me, "Shock", "Instant", "{R}", "")
	sorcery := effectstest.GraveyardCardOf(g, me, "Bolt Sorcery", "Sorcery", "{R}", "")
	effectstest.CastHoldCreature(t, g, "Scrivener", "Creature — Human Wizard", oldC025Scrivener, 2, 2)
	effectstest.B04WaitForPick(t, g, me.ID)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil && effectstest.HasID(p.PickTargetCards, sorcery) {
		t.Error("a sorcery card is offered")
	}
	effectstest.PickCard(t, g, me.ID, instant)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(instant) {
		t.Error("the instant card did not return to hand")
	}
	if me.Hand.Contains(sorcery) {
		t.Error("the sorcery card returned")
	}
}

func TestOldC025GallantryPumpsAnyBlockerAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CrtBlock(g, blocker, attacker, opp.ID)
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Gallantry", "Instant", oldC025Gallantry, effectstest.B16TargetCard(blocker))
	effectstest.PassPriorityAroundTable(t, g)
	if pw, tg := effectstest.EffectivePTOf(t, g, blocker); pw != 6 || tg != 6 {
		t.Errorf("blocker is %d/%d, want 6/6", pw, tg)
	}
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d -> %d, want one card drawn", hand, got)
	}
}

func TestOldC025GallantryRefusesANonBlocker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	idle := effectstest.B12Creature(g, opp.ID, "Idle Bear", "Creature — Bear", 2, 2)
	_ = me
	effectstest.ToMainForCost(t, g)
	card := effectstest.VisibleHandCard(g.Seats[0], "Gallantry", "Instant", "{1}{W}", oldC025Gallantry, []string{"W"})
	if err := g.CastSpell(g.Seats[0].ID, card, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(idle)}); err == nil {
		t.Error("Gallantry targeted a creature that is not blocking")
	}
}

func TestOldC025MeddleMovesASingleCreatureTargetToAnotherCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, opp.ID, "Other", "Creature — Bear", 2, 2)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(victim))
	effectstest.CastCatalogSpell(t, g, "Meddle", "Instant", oldC025Meddle, effectstest.B16TargetCard(bolt))
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestRetarget(g, me.ID)
	if p == nil {
		t.Fatal("Meddle opened no retarget prompt")
	}
	if len(p.PickTargetPlayers) != 0 || len(p.PickTargetCards) != 1 || p.PickTargetCards[0] != other {
		t.Fatalf("offered players %v cards %v, want only the other creature", p.PickTargetPlayers, p.PickTargetCards)
	}
	if err := g.ResolveRetarget(p.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: other}}); err != nil {
		t.Fatalf("choosing the other creature: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(victim) || g.Battlefield.Contains(other) {
		t.Error("the Bolt did not hit the new target")
	}
}

func TestOldC025MeddleLeavesAPlayerTargetAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.CastCatalogSpell(t, g, "Meddle", "Instant", oldC025Meddle, effectstest.B16TargetCard(bolt))
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestRetarget(g, me.ID); p != nil {
		t.Fatal("Meddle offered a change for a spell that targets a player")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != 37 {
		t.Errorf("the player's life = %d, want 37", got)
	}
}

func TestOldC025ElvenRidersOnlyWallsAndFliersMayBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	riders := oldB746Push(g, me.ID, "Elven Riders", "Creature — Elf", oldC025Riders, 3, 3)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4)
	flier := oldB746Push(g, opp.ID, "Bird", "Creature — Bird", "", 1, 1)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == flier {
				g.Battlefield.Cards[i].Keywords = []string{"flying"}
			}
		}
	})
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	oldB746CanBlock(t, g, riders, wall, true)
	oldB746CanBlock(t, g, riders, flier, true)
	oldB746CanBlock(t, g, riders, bear, false)
}
