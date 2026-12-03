package testscm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// contraption_f151_cards_test.go pins Wrench-Rigger (S82 GAP7 f151, #6479).

const f151WrenchRigger = "d5444ebd-11e0-4301-88b5-e5d72d85cfb2"

func TestF151WrenchRiggerIsFull(t *testing.T) {
	spec, ok := effects.Lookup(f151WrenchRigger)
	if !ok || spec.Name != "Wrench-Rigger" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("%+v", spec)
	}
}

func TestF151WrenchRiggerAssemblesOnEntering(t *testing.T) {
	for _, boss := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		deck := c2GiveDeck(g, me, 4)
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		if boss {
			effectstest.PushCatalogPermanent(g, me.ID, "Steamflogger Boss", "Creature — Goblin Rigger", c2SteamfloggerBoss, false)
		}
		before := len(g.Events)
		effectstest.CastAndResolveCreature(t, g, "Wrench-Rigger", "Creature — Goblin Rigger", f151WrenchRigger)
		c2Settle(t, g, &c2Answers{sprockets: []int{2, 3}})
		ids, _ := c2Assembled(g, me.ID, before)
		want := 1
		if boss {
			want = 2
		}
		if len(ids) != want || ids[0] != deck[3].InstanceID {
			t.Fatalf("boss %v: assembled %v, want %d from the top", boss, ids, want)
		}
	}
}
