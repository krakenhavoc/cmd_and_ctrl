package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_object_delayed_8214_test.go — #8214: a delayed
// sacrifice that names its creature in Params.Object (Sneak Attack,
// Through the Breach, Incandescent Soulstoke's reanimations) declares its
// footprint (BodyRef.FootprintOfObject), so it is compared with the rest
// of its batch instead of always asking.

const sneakAttack8214Oracle = "e7aee670-e6ac-4b3a-b3d1-7b7013db8f3d"

// scheduleObjectAtEndStep queues body for the next end step about the
// object id, as Sneak Attack's tail does, with extra params besides.
func scheduleObjectAtEndStep(g *game.Game, controller uuid.UUID, label string, body game.BodyRef, id uuid.UUID, extra game.EffectParams) {
	g.WithWriteLock(func() {
		c, _ := g.LookupCardForEffect(id)
		extra.Object = game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{At: game.StepEnd, Controller: controller, Label: label, Body: body, Params: extra})
	})
}

// The issue's repro, end to end: Sneak Attack puts a vanilla creature in,
// and at the end step its sacrifice goes on the stack beside God-Pharaoh's
// Statue's drain with no prompt. The creature is gone and the opponent
// lost 1.
func TestSneakAttackSacrificeBesideStatueDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	pushStatue(g, me.ID)
	attack := effectstest.PushCatalogPermanent(g, me.ID, "Sneak Attack", "Enchantment", sneakAttack8214Oracle, false)
	big := effectstest.RfdHandCard(me, "Big", "Creature — Giant", "", "", 9, 9)
	effectstest.FloatForTest(g, me, "R")
	if err := g.ActivateCatalogAbility(me.ID, attack, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, big)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(big) {
		t.Fatal("the creature did not enter")
	}
	life := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if g.Battlefield.Contains(big) {
		t.Error("the sneaked creature is still on the battlefield")
	}
	if opp.Life != life-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-1)
	}
}

// Incandescent Soulstoke's body, and Sneak Attack's beside a different
// delayed trigger, give no prompt either.
func TestObjectKeyedSacrificesThatCannotShowDoNotAsk(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"Soulstoke's sacrifice beside the Statue", func(g *game.Game, me *game.Player) {
			pushStatue(g, me.ID)
			b := effectstest.PushBattlefieldCreature(g, me.ID)
			scheduleObjectAtEndStep(g, me.ID, "Incandescent Soulstoke — sacrifice the creature", effects.Cmdr2S12SoulstokeSacrifice, b, game.EffectParams{})
		}},
		{"Sneak Attack's sacrifice beside an unearth exile", func(g *game.Game, me *game.Player) {
			b := effectstest.PushBattlefieldCreature(g, me.ID)
			scheduleObjectAtEndStep(g, me.ID, "Sneak Attack — sacrifice the creature", effects.StdB66MeekAttackSacrifice, b, game.EffectParams{})
			scheduleAtEndStep(g, me.ID, "Unearth — exile the returned creature", effects.ExileListedCardsBody, effectstest.PushBattlefieldCreature(g, me.ID))
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		c.setup(g, me)
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Errorf("%s: asked for an order: %q", c.name, ch.TriggerOrderWhy)
		}
	}
}

// What can show keeps the prompt: a death watcher sees the creature die,
// the same creature removed twice, and an item whose Params carry more
// than the object.
func TestObjectKeyedSacrificeStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"Zulaport Cutthroat sees the creature die", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
			pushStatue(g, me.ID)
			scheduleObjectAtEndStep(g, me.ID, "Sneak Attack — sacrifice the creature", effects.StdB66MeekAttackSacrifice, effectstest.PushBattlefieldCreature(g, me.ID), game.EffectParams{})
		}},
		{"an exile and a sacrifice of one creature", func(g *game.Game, me *game.Player) {
			b := effectstest.PushBattlefieldCreature(g, me.ID)
			scheduleObjectAtEndStep(g, me.ID, "Sneak Attack — sacrifice the creature", effects.StdB66MeekAttackSacrifice, b, game.EffectParams{})
			scheduleAtEndStep(g, me.ID, "Unearth — exile the returned creature", effects.ExileListedCardsBody, b)
		}},
		{"Params with more than the object", func(g *game.Game, me *game.Player) {
			pushStatue(g, me.ID)
			scheduleObjectAtEndStep(g, me.ID, "Sneak Attack — sacrifice the creature", effects.StdB66MeekAttackSacrifice, effectstest.PushBattlefieldCreature(g, me.ID), game.EffectParams{Amount: 1})
		}},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		c.setup(g, me)
		effectstest.AdvanceTo(t, g, game.StepEnd)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
			t.Errorf("%s: no prompt, want one", c.name)
		} else {
			t.Logf("%s: %q", c.name, ch.TriggerOrderWhy)
		}
	}
}
