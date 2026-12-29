package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_dealt_to_self_9896_test.go — #9896 (trig132's
// audit, seed 13401 turn 10): Brash Taunter's "whenever this creature is
// dealt damage" watches EventDealDamage, so the reactor rule read it as
// reacting to Spiteful Visions' 1 damage to the drawer and asked "Brash
// Taunter watches damage." A row that sees only damage dealt to its own
// object (DamageWatch.DealtToSelfOnly) is set aside when every item of
// the batch damages only players.

// taunterProbe9896 is Brash Taunter's damage row without the declaration.
const taunterProbe9896 = "test-9896-undeclared-taunter"

func TestBrashTaunterDeclaresItSeesOnlyDamageToItself(t *testing.T) {
	found := false
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Brash Taunter")) {
		found = found || r.DamageWatch.DealtToSelfOnly
	}
	if !found {
		t.Error("Brash Taunter: no row declares DamageWatch.DealtToSelfOnly")
	}
}

// Every catalog row that declares DealtToSelfOnly matches no damage dealt
// to a player or to another permanent, and at least one matches damage
// dealt to its own object, or the probe proves nothing.
func TestDealtToSelfDamageRowsMatchOnlyTheirObject(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	other := effectstest.PushCatalogPermanent(g, opp.ID, "Bystander", "Creature — Human", "", false)
	seen, matchedSelf := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.DamageWatch.DealtToSelfOnly {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: a damage watch with no AppliesTo matches everything", key, i)
				continue
			}
			self := effectstest.PushCatalogPermanent(g, me.ID, key, "Creature — Goblin", key, false)
			card, _ := g.LookupCardForEffect(self)
			applies := func(target uuid.UUID, combat bool) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventDealDamage, Source: other, Target: target,
						Actor: opp.ID, Amount: 3, Combat: combat}, &card, game.Characteristic{}, g)
				})
				return out
			}
			for _, target := range []uuid.UUID{me.ID, opp.ID, other} {
				for _, combat := range []bool{false, true} {
					if applies(target, combat) {
						t.Errorf("%s row %d declares DealtToSelfOnly but matches damage to %v (combat %v)", key, i, target, combat)
					}
				}
			}
			if applies(self, false) {
				matchedSelf++
			}
		}
	}
	if seen == 0 {
		t.Fatal("no catalog row declares DealtToSelfOnly, want Brash Taunter's")
	}
	if matchedSelf == 0 {
		t.Fatal("no DealtToSelfOnly row matched damage to its own object: the probe's events are wrong")
	}
}

// The audit's batch: an opponent's draw step under my Spiteful Visions,
// with my Brash Taunter in play. The drawer draws two and takes 1 damage
// for each, nothing asks, and the Taunter is dealt nothing.
func TestSpitefulVisionsBesideBrashTaunterDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	drawer := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushDrawStepCard(t, g, me, "Spiteful Visions")
	effectstest.PushCatalogPermanent(g, me.ID, "Brash Taunter", "Creature — Goblin", effectstest.OracleByName("Brash Taunter"), false)
	effectstest.SettleWithoutPrompts(t, g)
	hand, life, myLife := drawer.Hand.Size(), drawer.Life, me.Life
	if ch := spitefulDrawStep(t, g, drawer); ch != nil {
		t.Fatalf("a trigger-order prompt opened (why %q)", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := drawer.Hand.Size() - hand; got != 2 {
		t.Errorf("the drawer drew %d, want 2", got)
	}
	if got := life - drawer.Life; got != 2 {
		t.Errorf("the drawer took %d, want 2", got)
	}
	if me.Life != myLife {
		t.Errorf("my life %d → %d, want unchanged", myLife, me.Life)
	}
}

// The same batch beside a copy of the Taunter's row that declares
// nothing still asks, counted under reactor: the declaration is what sets
// it aside.
func TestSpitefulVisionsBesideAnUndeclaredDamageWatcherStillAsks(t *testing.T) {
	var row game.TriggeredAbility
	for _, r := range game.CatalogTriggers(effectstest.OracleByName("Brash Taunter")) {
		if r.DamageWatch.DealtToSelfOnly {
			row = r
		}
	}
	if row.AppliesTo == nil {
		t.Fatal("Brash Taunter has no declared damage row")
	}
	row.DamageWatch = game.DamageWatch{}
	effectstest.RegisterForTest(t, effects.Spec{OracleID: taunterProbe9896, Name: "Undeclared Taunter", Triggered: []game.TriggeredAbility{row}})
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	drawer := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushDrawStepCard(t, g, me, "Spiteful Visions")
	effectstest.PushCatalogPermanent(g, me.ID, "Undeclared Taunter", "Creature — Goblin", taunterProbe9896, false)
	effectstest.SettleWithoutPrompts(t, g)
	before := promptsByReason(t, game.TriggerOrderReasonReactor)
	if ch := spitefulDrawStep(t, g, drawer); ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
		t.Errorf("counted %v under reactor, want 1", got)
	}
}
