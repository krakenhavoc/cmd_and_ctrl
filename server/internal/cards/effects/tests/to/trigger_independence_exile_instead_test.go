package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_exile_instead_test.go — #8093: unearth's "if it
// would leave the battlefield, exile it instead", a record pinned to its
// one creature, made the whole board opaque to the trigger-order check
// for as long as the creature was out.

// unearthed puts a Bear onto the battlefield under the record unearth
// leaves on it, and returns the Bear.
func unearthed(g *game.Game, controller uuid.UUID) uuid.UUID {
	bear := effectstest.PushCatalogPermanent(g, controller, "Unearthed Bear", "Creature — Bear", "", false)
	g.WithWriteLock(func() {
		if !g.ExileInsteadOfLeavingBattlefieldForEffect(uuid.Nil, bear, controller, "Unearth — exile it if it would leave") {
			panic("no record")
		}
	})
	return bear
}

func TestUnearthRecordLeavesTheBoardReadable(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"the Statue's drain and Bauble's draw beside an unearthed creature", func(g *game.Game, me *game.Player) {
			unearthed(g, me.ID)
			pushStatueExileInstead(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
		}},
		{"unearth's own exile beside the Statue", func(g *game.Game, me *game.Player) {
			pushStatueExileInstead(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Unearth — exile the returned creature", effects.ExileListedCardsBody, unearthed(g, me.ID))
		}},
		{"a sacrifice of the unearthed creature beside the Statue", func(g *game.Game, me *game.Player) {
			pushStatueExileInstead(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice it", effects.SacrificeListedCardsBody, unearthed(g, me.ID))
		}},
		{"Lava Coil's record on a creature beside the Statue and a draw", func(g *game.Game, me *game.Player) {
			bear := effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Coiled Bear", "Creature — Bear", "", false)
			g.WithWriteLock(func() {
				if !g.ExileIfItWouldDieThisTurnForEffect(uuid.Nil, bear, me.ID, "Lava Coil — exile it if it would die") {
					panic("no record")
				}
			})
			pushStatueExileInstead(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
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

// The unearthed creature exiled at the end step, as the record says,
// and the drain landed.
func TestUnearthRecordBesideTheStatueResolves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	pushStatueExileInstead(g, me.ID)
	bear := unearthed(g, me.ID)
	scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice it", effects.SacrificeListedCardsBody, bear)
	life := opp.Life
	effectstest.AdvanceTo(t, g, game.StepEnd)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if !effectstest.InExile(g, bear) {
		t.Error("the sacrificed unearthed creature is not in exile")
	}
	if opp.Life != life-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, life-1)
	}
}

// What can show keeps the prompt: a death watcher beside a sacrifice of
// the creature (reactor), Platoon Dispenser's "if" counting it
// (condition), and a record over a live set of creatures (Flaying
// Tendrils' "if a creature would die this turn"), which still makes the
// board opaque.
func TestUnearthRecordStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"Zulaport Cutthroat beside a sacrifice of the creature", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
			pushStatueExileInstead(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Kiki-Jiki, Mirror Breaker — sacrifice it", effects.SacrificeListedCardsBody, unearthed(g, me.ID))
		}},
		{"Platoon Dispenser's if counts the creature", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Platoon Dispenser", "Artifact Creature — Construct", platoonDispenserOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
			scheduleAtEndStep(g, me.ID, "Unearth — exile the returned creature", effects.ExileListedCardsBody, unearthed(g, me.ID))
		}},
		{"a live-set exile-if-it-would-die record", func(g *game.Game, me *game.Player) {
			g.WithWriteLock(func() {
				if !g.ExileIfCreaturesWouldDieThisTurnForEffect(uuid.Nil, me.ID, game.ScopeCreatures, "Flaying Tendrils — exile instead") {
					panic("no record")
				}
			})
			pushStatueExileInstead(g, me.ID)
			scheduleAtEndStep(g, me.ID, "Urza's Bauble — draw a card", effects.DrawOneBody)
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

func pushStatueExileInstead(g *game.Game, controller uuid.UUID) {
	effectstest.PushCatalogPermanent(g, controller, "God-Pharaoh's Statue", "Legendary Artifact", godPharaohsStatueOracle, false)
}
