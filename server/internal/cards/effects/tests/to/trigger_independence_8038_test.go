package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_8038_test.go — #8038: a delayed trigger's body
// declares its footprint, so "sacrifice it / exile it at the beginning of
// the next end step" and a delayed "draw a card" are compared with the
// rest of their batch instead of always asking.

const (
	godPharaohsStatueOracle = "183954d2-7b40-4c7e-adfa-d80191ab5ad6"
	platoonDispenserOracle  = "339c39d9-7e10-458e-b602-4f0550840436"
	kikiJiki8038Oracle      = "a34b7416-cfe3-4a1e-a8c1-a3056b747519"
)

// scheduleAtEndStep queues a delayed trigger for the next end step, as a
// resolving effect does (ScheduleDelayedTrigger).
func scheduleAtEndStep(g *game.Game, controller uuid.UUID, label string, body game.BodyRef, cards ...uuid.UUID) {
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{At: game.StepEnd, Controller: controller, Label: label, Cards: cards, Body: body})
	})
}

func vanillaToken(g *game.Game, controller uuid.UUID) uuid.UUID {
	return effectstest.PushToken(g, controller, game.Card{Name: "Copy", TypeLine: "Token Creature — Bear", Power: 2, Toughness: 2})
}

// The issue's repro, end to end: Kiki-Jiki copies a vanilla creature, and
// at the end step its "sacrifice it" goes on the stack beside God-Pharaoh's
// Statue's drain with no prompt. The token is gone and the opponent lost 1.
func TestKikiJikiTokenSacrificeBesideStatueDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
	kiki := effectstest.PushCatalogPermanent(g, me.ID, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", kikiJiki8038Oracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	if err := effectstest.HobB4Activate(t, g, me.ID, kiki, 0, "", effectstest.CardRefs(bear)); err != nil {
		t.Fatalf("activate Kiki-Jiki: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	bears := effectstest.BattlefieldIDsNamed(g, "Bear")
	if len(bears) != 2 {
		t.Fatalf("%d Bears after Kiki-Jiki, want the Bear and its copy", len(bears))
	}
	life := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.BattlefieldIDsNamed(g, "Bear"); len(got) != 1 || got[0] != bear {
		t.Errorf("Bears at the end step's close: %v, want only the original", got)
	}
	if opp.Life != life-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-1)
	}
}

// An unearth's exile and Urza's Bauble's delayed draw beside the Statue,
// and two removals of two different tokens.
func TestDelayedRemovalsAndDrawBesideOtherTriggersDoNotAsk(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"unearth exile beside the Statue", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
			b := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
			scheduleAtEndStep(g, me.ID, "Unearth — exile the returned creature", effects.ExileListedCardsBody, b)
		}},
		{"Bauble's draw beside the Statue", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
			scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
		}},
		{"a sacrifice and an exile of two tokens", func(g *game.Game, me *game.Player) {
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice the token", effects.SacrificeListedCardsBody, vanillaToken(g, me.ID))
			scheduleAtEndStep(g, me.ID, "Splinter Twin — exile the token", effects.ExileListedCardsBody, vanillaToken(g, me.ID))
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

// What can show keeps the prompt: a death watcher sees the sacrificed
// token (reactor), Platoon Dispenser's "if you control two or more other
// creatures" is checked again after a sacrifice of one of them
// (condition), and two removals of one token (a tie on the object).
func TestDelayedRemovalStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"Zulaport Cutthroat sees the token die", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice the token", effects.SacrificeListedCardsBody, vanillaToken(g, me.ID))
		}},
		{"Platoon Dispenser's if counts the token", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Platoon Dispenser", "Artifact Creature — Construct", platoonDispenserOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice the token", effects.SacrificeListedCardsBody, vanillaToken(g, me.ID))
		}},
		{"two removals of one token", func(g *game.Game, me *game.Player) {
			tok := vanillaToken(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice the token", effects.SacrificeListedCardsBody, tok)
			scheduleAtEndStep(g, me.ID, "Splinter Twin — exile the token", effects.ExileListedCardsBody, tok)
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

// The declaration is read only for an item exactly as the delayed trigger
// makes it: one that carries a Params the body could read is refused.
func TestDelayedRemovalWithParamsIsNotDescribed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
	tok := vanillaToken(g, me.ID)
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
			At: game.StepEnd, Controller: me.ID, Label: "Kiki-Jiki, Mirror Breaker — sacrifice the token",
			Cards: []uuid.UUID{tok}, Body: effects.SacrificeListedCardsBody, Params: game.EffectParams{Amount: 1},
		})
	})
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Error("an item with Params was described by the body's declaration")
	}
}
