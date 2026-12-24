package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7754_test.go — #7754: Hellrider's "1 damage to the
// player or planeswalker it's attacking" is a footprinted step, so beside
// another attack trigger that only moves life (Sanctum Seeker's drain,
// Scorch Spitter's ping) the batch goes on with no CR 603.3b prompt. It
// still asks when an attack is at a planeswalker. Damage that could take
// the defender out is the check's elimination rule, as for any other
// loss of life: more loss for the same player is the same either way.

const (
	i7754Hellrider = "f02557b0-f422-48cb-875e-2c814c39967d"
	i7754Seeker    = "afb71560-0fc9-4ea5-9d52-d93c17d72519"
	i7754Spitter   = "4cdc2120-7051-45b8-b877-87ffaf396ee7"
)

// hellriderTable seats Hellrider and Sanctum Seeker (a Vampire, so it
// drains for its own attack) for me, the active player, and returns the
// next seat as the one they attack.
func hellriderTable(t *testing.T) (g *game.Game, me, opp *game.Player, hellrider, seeker uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	opp = g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	hellrider = effectstest.B21Push(g, me.ID, "Hellrider", "Creature — Devil", i7754Hellrider, 3, 3)
	seeker = effectstest.B21Push(g, me.ID, "Sanctum Seeker", "Creature — Vampire Knight", i7754Seeker, 3, 4)
	return g, me, opp, hellrider, seeker
}

func declareAt(t *testing.T, g *game.Game, attacks map[uuid.UUID]uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for attacker, at := range attacks {
		if err := g.DeclareAttacker(attacker, at); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
}

func TestHellriderBesideSanctumSeekerDoesNotAsk(t *testing.T) {
	g, me, opp, hellrider, seeker := hellriderTable(t)
	myLife, theirLife := me.Life, opp.Life
	declareAt(t, g, map[uuid.UUID]uuid.UUID{hellrider: opp.ID, seeker: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	// Two pings and one drain, the same in every order.
	if opp.Life != theirLife-3 || me.Life != myLife+1 {
		t.Errorf("life %d and %d, want %d and %d", me.Life, opp.Life, myLife+1, theirLife-3)
	}
}

func TestHellriderBesideScorchSpitterDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	hellrider := effectstest.B21Push(g, me.ID, "Hellrider", "Creature — Devil", i7754Hellrider, 3, 3)
	spitter := effectstest.B21Push(g, me.ID, "Scorch Spitter", "Creature — Elemental Lizard", i7754Spitter, 1, 1)
	theirLife := opp.Life
	declareAt(t, g, map[uuid.UUID]uuid.UUID{hellrider: opp.ID, spitter: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Life != theirLife-3 {
		t.Errorf("the defender is at %d, want %d", opp.Life, theirLife-3)
	}
}

// An attack at a planeswalker: Hellrider's ping for it damages the
// planeswalker, which the step doesn't describe, so the batch asks.
func TestHellriderAttackingAPlaneswalkerStillAsks(t *testing.T) {
	g, me, opp, hellrider, seeker := hellriderTable(t)
	walker := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Ral, Crackling Wit", OracleID: i7455Ral,
		TypeLine: "Legendary Planeswalker — Ral", Owner: opp.ID, Controller: opp.ID,
		Counters: map[string]int{game.CounterLoyalty: 4},
	})
	declareAt(t, g, map[uuid.UUID]uuid.UUID{hellrider: walker, seeker: opp.ID})
	if effectstest.TriggerOrderPromptFor(g, me.ID) == nil {
		t.Fatal("no trigger-order prompt, want one: a ping goes to a planeswalker")
	}
}
