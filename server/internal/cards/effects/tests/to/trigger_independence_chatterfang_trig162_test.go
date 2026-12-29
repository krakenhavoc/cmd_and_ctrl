package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_chatterfang_trig162_test.go — #10130. Chatterfang,
// Squirrel General's replacement sees only tokens created under its
// controller, but its row declared only that it watches token creations,
// so every batch that made a token asked "Chatterfang watches tokens being
// created", whoever made them: 11 prompts across three seats of one
// Emperor game (trig162, seed 162651). A creature of mine dies beside my
// Pitiless Plunderer's Treasure and Zulaport Cutthroat's drain.

const t162ChatterfangOracle = "f15b3b76-d38a-48db-bb44-3296183c8641"

func t162ChatterfangBatch(t *testing.T, chatterfangMine bool, mode game.TriggerOrderMode) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = mode
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	owner := opp
	if chatterfangMine {
		owner = me
	}
	effectstest.PushCatalogPermanent(g, owner.ID, "Chatterfang, Squirrel General", "Legendary Creature — Squirrel Warrior", t162ChatterfangOracle, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	effectstest.ToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, bear)
	return g, me, opp
}

func t162Count(g *game.Game, p *game.Player, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID && c.Name == name {
			n++
		}
	}
	return n
}

func TestAnOpponentsChatterfangBesideATreasureAndADrainDoesNotAskTrig162(t *testing.T) {
	g, me, opp := t162ChatterfangBatch(t, false, game.TriggerOrderWhenItMatters)
	life := opp.Life
	if ch := t61Settle(t, g); ch != nil {
		t.Fatalf("an opponent's Chatterfang beside Pitiless Plunderer and Zulaport Cutthroat asked: %q", ch.TriggerOrderWhy)
	}
	if n := t162Count(g, me, "Treasure"); n != 1 {
		t.Errorf("%d Treasures, want 1", n)
	}
	if n := t162Count(g, me, "Squirrel") + t162Count(g, opp, "Squirrel"); n != 0 {
		t.Errorf("%d Squirrels: an opponent's Chatterfang added to my Treasure", n)
	}
	if opp.Life != life-1 {
		t.Errorf("opponent's life %d → %d, want -1", life, opp.Life)
	}
}

// Under its creator's control Chatterfang adds a Squirrel to the Treasure,
// and its row is still read as watching that creation: the batch asks.
func TestMyChatterfangBesideMyTreasureStillAsksTrig162(t *testing.T) {
	g, me, _ := t162ChatterfangBatch(t, true, game.TriggerOrderWhenItMatters)
	ch := t61Settle(t, g)
	if ch == nil {
		t.Fatal("my own Chatterfang beside my Treasure maker didn't ask")
	}
	if ch.TriggerOrderWhy != "Chatterfang watches tokens being created." {
		t.Errorf("sentence %q", ch.TriggerOrderWhy)
	}
	if n := t162Count(g, me, "Squirrel"); n != 1 {
		t.Errorf("%d Squirrels, want 1 beside the Treasure", n)
	}
}
