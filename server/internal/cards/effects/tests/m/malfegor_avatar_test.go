package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// malfegor_avatar_test.go — S9-14: "if it was unearthed" read off the
// mark unearth stamps, on entry and on the card in exile.

const (
	malfegorAvatarOracle = "a7c26c12-ea89-4938-ad15-9f7b817ac518"
	malfegorScourgeDevil = "3ee65210-547f-4375-8f9a-3484d963339f"
)

// malfegorResolve resolves everything, ordering simultaneous triggers.
func malfegorResolve(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	for i := 0; i < 8; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID) {
			return
		}
	}
}

// malfegorUnearth puts Scourge Devil (3/3, unearth {2}{R}) in me's graveyard
// and activates its unearth, resolving everything.
func malfegorUnearth(t *testing.T, g *game.Game, me *game.Player) uuid.UUID {
	t.Helper()
	gy := effectstest.PushCatalogGraveyardCard(me, "Scourge Devil", "Creature — Devil", malfegorScourgeDevil, 3, 3)
	idx := -1
	for i, ab := range game.ActivatedAbilitiesForCard(game.Card{OracleID: malfegorScourgeDevil}) {
		if game.AbilityFunctionsFromZone(ab, game.ZoneGraveyard) {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no unearth")
	}
	effectstest.FloatForTest(g, me, "CCR")
	if err := g.ActivateCatalogAbility(me.ID, gy, idx, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("unearth: %v", err)
	}
	malfegorResolve(t, g, me)
	return gy
}

func malfegorTable(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ToMainForCost(t, g)
	effectstest.GiveVanguard(t, g, me, malfegorAvatarOracle, 2, -2)
	return g, me
}

func TestMalfegorAvatarUnearthedCreatureGetsPlusThree(t *testing.T) {
	g, me := malfegorTable(t)
	devil := malfegorUnearth(t, g, me)
	if !g.Battlefield.Contains(devil) {
		t.Fatal("the Devil was not unearthed")
	}
	// 3 printed, +1 from its own enters trigger, +3 from the avatar.
	if p, _ := effectstest.PtOf(t, g, devil); p != 7 {
		t.Fatalf("power %d, want 7", p)
	}
}

func TestMalfegorAvatarReanimatedCreatureIsNotUnearthed(t *testing.T) {
	g, me := malfegorTable(t)
	gy := effectstest.PushCatalogGraveyardCard(me, "Scourge Devil", "Creature — Devil", malfegorScourgeDevil, 3, 3)
	g.WithWriteLock(func() { _ = g.ReturnFromGraveyardForEffect(gy, game.ZoneBattlefield) })
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := effectstest.PtOf(t, g, gy); p != 4 {
		t.Fatalf("power %d, want 4 (no +3/+0)", p)
	}
}

func TestMalfegorAvatarShufflesTheUnearthedCardFromExile(t *testing.T) {
	g, me := malfegorTable(t)
	devil := malfegorUnearth(t, g, me)
	// Bounced: unearth exiles it instead, and the avatar shuffles it in.
	g.WithWriteLock(func() { _ = g.BounceToHandForEffect(devil) })
	malfegorResolve(t, g, me)
	if g.Exile.Contains(devil) || me.Hand.Contains(devil) {
		t.Fatal("the unearthed Devil was not shuffled away")
	}
	if !me.Library.Contains(devil) {
		t.Fatal("the unearthed Devil is not in its owner's library")
	}
}

func TestMalfegorAvatarLeavesAnExiledCreatureThatWasNotUnearthed(t *testing.T) {
	g, me := malfegorTable(t)
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(bear) })
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bear) {
		t.Fatal("a creature that was not unearthed left exile")
	}
}

// An unearthed creature's mark does not outlive the exile: returned from
// exile, it is a new object that was not unearthed (CR 400.7).
func TestMalfegorAvatarMarkEndsWhenTheCardLeavesExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.ToMainForCost(t, g)
	devil := malfegorUnearth(t, g, me)
	g.WithWriteLock(func() { _ = g.ExileCardForEffect(devil) })
	g.WithWriteLock(func() {
		if !g.Exile.Contains(devil) || !g.WasUnearthedForEffect(devil) {
			t.Fatal("the unearthed Devil is not marked in exile")
		}
	})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneExile}, game.ZoneRef{Kind: game.ZoneBattlefield}, devil); err != nil {
		t.Fatalf("move: %v", err)
	}
	g.WithWriteLock(func() {
		if !g.Battlefield.Contains(devil) || g.WasUnearthedForEffect(devil) {
			t.Fatal("the mark survived the card leaving exile")
		}
	})
}
