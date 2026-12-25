package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_8000_test.go — #8000. Any scoped continuous
// effect made the whole board opaque to the trigger-order check, so
// Orzhov Advokist's accepted offer ("creatures that player controls
// can't attack you … until your next turn", a ScopeYourCreatures record
// of one cantAttackPlayer mod) had Howling Mine beside Rites of
// Flourishing ask for an order on every draw step. A scoped record made
// only of attack and block rules now leaves the board readable (ADR 0018,
// amendment of 2026-12-24, #8000), and so does a locked setTypes record.

// mineAndRitesUnder puts Howling Mine and Rites of Flourishing under
// `me`, lets `register` add a continuing effect, and returns the
// prompt an opponent's draw step raises (register takes the lock itself) and how many cards they drew.
func mineAndRitesUnder(t *testing.T, register func(g *game.Game, me, opp *game.Player)) (*game.PendingChoice, int) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushDrawStepCard(t, g, me, "Howling Mine")
	pushDrawStepCard(t, g, me, "Rites of Flourishing")
	effectstest.SettleWithoutPrompts(t, g)
	register(g, me, opp)
	if len(g.ScopedEffects) == 0 {
		t.Fatal("setup: no continuing effect registered")
	}
	hand := opp.Hand.Size()
	ch := beginDrawStep(t, g, opp)
	if ch != nil {
		return ch, 0
	}
	effectstest.SettleWithoutPrompts(t, g)
	return nil, opp.Hand.Size() - hand
}

// Orzhov Advokist's record, as its rider registers it: the opponent's
// creatures can't attack the Advokist's controller.
func TestAnAttackRestrictionLeavesTheBoardReadable(t *testing.T) {
	ch, drew := mineAndRitesUnder(t, func(g *game.Game, me, opp *game.Player) {
		g.WithWriteLock(func() {
			g.RegisterScopedRuleEffectForEffect(me.ID, game.ScopeYourCreatures, opp.ID,
				[]game.Mod{game.CantAttackPlayerMod(me.ID)}, g.UntilEndOfTurnDuration(),
				"test — creatures that player controls can't attack you")
		})
	})
	if ch != nil {
		t.Fatalf("a trigger-order prompt opened under an attack restriction (why %q)", ch.TriggerOrderWhy)
	}
	if drew != 2 {
		t.Errorf("drew %d, want 2", drew)
	}
}

// A scoped "can't block" (Falter's shape, ScopeCreaturesWithoutFlying)
// is a block rule too.
func TestABlockRestrictionLeavesTheBoardReadable(t *testing.T) {
	ch, _ := mineAndRitesUnder(t, func(g *game.Game, me, _ *game.Player) {
		g.WithWriteLock(func() {
			g.RegisterScopedRuleEffectForEffect(me.ID, game.ScopeYourCreatures, me.ID,
				[]game.Mod{{Kind: game.ModCantBeBlockedByTokens, Text: "can't be blocked by tokens"}}, g.UntilEndOfTurnDuration(),
				"test — creatures you control can't be blocked by tokens")
		})
	})
	if ch != nil {
		t.Fatalf("a trigger-order prompt opened under a block rule (why %q)", ch.TriggerOrderWhy)
	}
}

// A scoped record with anything beyond attack and block rules still
// makes the board opaque: "can't activate" rides in addRestrictions.
func TestAScopedRestrictionBeyondCombatStillAsks(t *testing.T) {
	ch, _ := mineAndRitesUnder(t, func(g *game.Game, me, opp *game.Player) {
		g.WithWriteLock(func() {
			g.RegisterScopedRuleEffectForEffect(me.ID, game.ScopeYourCreatures, opp.ID,
				[]game.Mod{game.CantAttackPlayerMod(me.ID), game.AddRestrictionsMod(game.CantActivate)}, g.UntilEndOfTurnDuration(),
				"test — can't attack you, and their abilities can't be activated")
		})
	})
	if ch == nil {
		t.Fatal("no prompt: a scoped record with a non-combat mod must keep the board opaque")
	}
}

// A locked setTypes record (Wrath of Oko's, Kitesail Larcenist's "becomes
// a Treasure artifact") is a layer-4 type change like addTypes.
func TestALockedSetTypesLeavesTheBoardReadable(t *testing.T) {
	ch, _ := mineAndRitesUnder(t, func(g *game.Game, me, _ *game.Player) {
		bear := effectstest.PushKeywordCreature(g, me.ID, "Bear")
		g.WithWriteLock(func() {
			c, _ := effectstest.BattlefieldCard(g, bear)
			g.RegisterScopedEffectForEffect(bear,
				[]game.AffectedObject{game.PinObject(bear, c.EnteredBattlefieldAt)},
				[]game.Mod{game.SetTypesMod([]string{"Artifact"}, []string{"Treasure"})}, g.UntilEndOfTurnDuration(),
				"test — becomes a Treasure artifact")
		})
	})
	if ch != nil {
		t.Fatalf("a trigger-order prompt opened under a locked setTypes record (why %q)", ch.TriggerOrderWhy)
	}
}
