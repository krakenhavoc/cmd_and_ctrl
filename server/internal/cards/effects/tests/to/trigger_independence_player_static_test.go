package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_player_static_test.go — #8023. Any player static
// made the whole board opaque to the trigger-order check, so an
// opponent's Teferi, Time Raveler +1 ("until your next turn, you may cast
// sorcery spells as though they had flash") had every batch at the table
// ask. A static that only says when its player may cast or activate, or
// whom creatures can't attack, now leaves the board readable.

// upkeepBatchUnder is Phyrexian Arena beside Bitterblossom (#7779, both
// footprinted) at my upkeep, under a player static the next seat is
// granted on their own turn. It returns the prompt, if any, and the
// cards I drew.
func upkeepBatchUnder(t *testing.T, grant func(g *game.Game, me, opp *game.Player)) (*game.PendingChoice, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	opp := g.Seats[(seat+1)%len(g.Seats)]
	pushUpkeepCard(t, g, me, "Phyrexian Arena", "Enchantment")
	pushUpkeepCard(t, g, me, "Bitterblossom", "Kindred Enchantment — Faerie")
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.SettleWithoutPrompts(t, g)
	g.WithWriteLock(func() { grant(g, me, opp) })
	if len(opp.Statics) == 0 {
		t.Fatal("setup: no player static granted")
	}
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	if len(opp.Statics) == 0 {
		t.Fatal("setup: the player static was gone by my upkeep")
	}
	hand := me.Hand.Size()
	if ch := upkeepOrderPrompt(t, g); ch != nil {
		return ch, 0
	}
	effectstest.SettleWithoutPrompts(t, g)
	return nil, me.Hand.Size() - hand
}

// Teferi, Time Raveler's +1, as the card grants it.
func TestACastTimingPlayerStaticLeavesTheBoardReadable(t *testing.T) {
	ch, drew := upkeepBatchUnder(t, func(g *game.Game, _, opp *game.Player) {
		g.GrantCastTimingForEffect(opp.ID, game.CastTimingRule{Timing: game.TimingFlash, Filter: game.PermissionFilter{SorceryOnly: true}},
			"Teferi, Time Raveler — sorceries as though they had flash", opp.ID, g.UntilYourNextTurnDuration(opp.ID))
	})
	if ch != nil {
		t.Fatalf("a trigger-order prompt opened under a cast-timing static (why %q)", ch.TriggerOrderWhy)
	}
	if drew != 1 {
		t.Errorf("drew %d, want 1", drew)
	}
}

// "Can't attack you" granted to a player is an attack rule.
func TestACantAttackPlayerStaticLeavesTheBoardReadable(t *testing.T) {
	ch, _ := upkeepBatchUnder(t, func(g *game.Game, me, opp *game.Player) {
		g.GrantCantAttackPlayerForEffect(opp.ID, me.ID, "test — can't attack you", opp.ID)
	})
	if ch != nil {
		t.Fatalf("a trigger-order prompt opened under a can't-attack static (why %q)", ch.TriggerOrderWhy)
	}
}

// Any other player static still makes the board opaque: a hexproof.
func TestAHexproofPlayerStaticStillAsks(t *testing.T) {
	ch, _ := upkeepBatchUnder(t, func(g *game.Game, _, opp *game.Player) {
		g.GrantPlayerStaticForEffect(opp.ID, "hexproof", "test — you have hexproof", opp.ID, g.UntilYourNextTurnDuration(opp.ID))
	})
	if ch == nil {
		t.Fatal("no prompt under a hexproof player static: it must keep the board opaque")
	}
}

// A promise about the next spell its player casts (#8579): read only as a
// spell is cast, and no described step casts one.
func TestANextSpellPromiseLeavesTheBoardReadable(t *testing.T) {
	for name, promise := range map[string]game.NextSpellPromise{
		"Panoptic Projektor": {FaceDownOnly: true, Reduce: 3},
		"every rider": {
			Flash: true, Increase: 1, CantBeCountered: true, WithoutPayingManaCost: true, EveryMatchingSpell: true,
			CounterKind: "+1/+1", Counters: 1,
		},
	} {
		ch, drew := upkeepBatchUnder(t, func(g *game.Game, _, opp *game.Player) {
			g.GrantNextSpellPromiseForEffect(opp.ID, promise, name, opp.ID, g.UntilYourNextTurnDuration(opp.ID))
		})
		if ch != nil {
			t.Fatalf("%s: a trigger-order prompt opened under a next-spell promise (why %q)", name, ch.TriggerOrderWhy)
		}
		if drew != 1 {
			t.Errorf("%s: drew %d, want 1", name, drew)
		}
	}
}

// A next-spell promise beside a static the check can't read still asks.
func TestANextSpellPromiseBesideAHexproofStillAsks(t *testing.T) {
	ch, _ := upkeepBatchUnder(t, func(g *game.Game, _, opp *game.Player) {
		g.GrantNextSpellPromiseForEffect(opp.ID, game.NextSpellPromise{Reduce: 3}, "test — next spell", opp.ID, g.UntilYourNextTurnDuration(opp.ID))
		g.GrantPlayerStaticForEffect(opp.ID, "hexproof", "test — you have hexproof", opp.ID, g.UntilYourNextTurnDuration(opp.ID))
	})
	if ch == nil {
		t.Fatal("no prompt under a hexproof player static beside a next-spell promise")
	}
}
