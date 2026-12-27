package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_skitterspike_8659_test.go — #8659 (data122, seed
// 12220000 round 11): Giggling Skitterspike's "it deals damage equal to its
// power to each opponent" is a declared step that reads its source's power,
// so beside another attack trigger that only damages players the batch goes
// on with no CR 603.3b prompt, and beside one that pumps the Skitterspike it
// still asks.

const (
	i8659Skitterspike = "ca02cb31-9850-48bf-bc8d-ed86a4d4d4f7"
	i8659Demolisher   = "17bdd827-2e89-4559-939a-fc5c153189ed"
)

func pushSkitterspike8659(g *game.Game, owner uuid.UUID, power int) uuid.UUID {
	return effectstest.B21Push(g, owner, "Giggling Skitterspike", "Artifact Creature — Toy", i8659Skitterspike, power, 1)
}

// Skitterspike (power 3) and Scorch Spitter attack: its damage to each
// opponent and the Spitter's ping touch nothing the other reads.
func TestSkitterspikeBesideScorchSpitterDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	other := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)]
	spike := pushSkitterspike8659(g, me.ID, 3)
	spitter := effectstest.B21Push(g, me.ID, "Scorch Spitter", "Creature — Elemental Lizard", i7754Spitter, 1, 1)
	theirLife, otherLife, myLife := opp.Life, other.Life, me.Life
	declareAt(t, g, map[uuid.UUID]uuid.UUID{spike: opp.ID, spitter: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Life != theirLife-4 || other.Life != otherLife-3 || me.Life != myLife {
		t.Errorf("life %d, %d, %d; want %d, %d, %d", opp.Life, other.Life, me.Life, theirLife-4, otherLife-3, myLife)
	}
}

// Demolisher Spawn's delirium pump gives the Skitterspike +4/+4 while both
// triggers wait: the damage is 1 or 5 by the order, so the batch asks.
func TestSkitterspikeBesideAPumpOfItStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	spike := pushSkitterspike8659(g, me.ID, 1)
	spawn := effectstest.B21Push(g, me.ID, "Demolisher Spawn", "Creature — Eldrazi", i8659Demolisher, 7, 7)
	for _, tl := range []string{"Artifact", "Enchantment", "Creature — Bear", "Land"} {
		effectstest.PushGraveyardPermanent(me, "Grave "+tl, tl, "{1}")
	}
	declareAt(t, g, map[uuid.UUID]uuid.UUID{spike: opp.ID, spawn: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c == nil {
		t.Fatal("no trigger-order prompt: the pump changes the Skitterspike's damage")
	}
}
