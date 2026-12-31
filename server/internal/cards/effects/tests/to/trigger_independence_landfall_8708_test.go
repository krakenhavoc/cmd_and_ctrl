package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_landfall_8708_test.go — #8708 (the trig101 audit
// of landfall and ETB trigger order). Scute Swarm's and Omnath, Locus of
// Creation's landfall rows were closures, so a land drop beside any
// other landfall trigger asked "The game can't yet compare …". Scute
// Swarm is now an IfElse on the land count, and Omnath's first two
// resolutions are a life gain and mana under its per-turn count.

func t8708Game(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		effectstest.AuraSeedLibrary(p, 10)
	}
	return g, g.Seats[g.Turn.ActiveSeat]
}

func t8708Forests(g *game.Game, me *game.Player, n int) {
	for i := 0; i < n; i++ {
		effectstest.B21Push(g, me.ID, "Forest", "Basic Land — Forest", effectstest.OracleByName("Forest"), 0, 0)
	}
}

// t8708Tokens counts the tokens named name that me controls.
func t8708Tokens(g *game.Game, me *game.Player, name string) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.Name == name {
			n++
		}
	}
	return n
}

// t8708Land plays a Forest, with an extra land drop so a test can play
// more than one in a turn, and returns the first order prompt.
func t8708Land(t *testing.T, g *game.Game, me *game.Player) *game.PendingChoice {
	t.Helper()
	me.LandDropsPerTurn++
	playAForest(t, g)
	return t8616Settle(t, g)
}

func TestScuteSwarmAndOmnathRowsDeclareFootprints(t *testing.T) {
	for _, name := range []string{"Scute Swarm", "Omnath, Locus of Creation"} {
		rows := game.CatalogTriggers(effectstest.OracleByName(name))
		var landfall bool
		for _, r := range rows {
			if len(r.Footprint) > 0 && len(r.Watches) == 1 && r.Watches[0] == game.EventETB && !r.Enters {
				landfall = true
			}
		}
		if !landfall {
			t.Errorf("%s's landfall row declares no footprint", name)
		}
	}
}

// Scute Swarm beside Tireless Tracker at three lands, and at six: an
// Insect or a copy of the Swarm, and a Clue, in either order.
func TestScuteSwarmBesideTirelessTrackerDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		lands       int
		insects     int
		scuteCopies int
	}{{2, 1, 0}, {5, 0, 1}} {
		g, me := t8708Game(t)
		pushLandfallCard(t, g, me, "Scute Swarm", "Creature — Insect")
		pushLandfallCard(t, g, me, "Tireless Tracker", "Creature — Human Scout")
		t8708Forests(g, me, tc.lands)
		effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
		effectstest.SettleWithoutPrompts(t, g)
		if ch := t8708Land(t, g, me); ch != nil {
			t.Fatalf("%d lands: Scute Swarm beside Tireless Tracker asked: %q", tc.lands+1, ch.TriggerOrderWhy)
		}
		if n := countTokensNamed(g, me.ID, "Clue"); n != 1 {
			t.Errorf("%d lands: %d Clues, want 1", tc.lands+1, n)
		}
		if n := t8708Tokens(g, me, "Insect"); n != tc.insects {
			t.Errorf("%d lands: %d Insects, want %d", tc.lands+1, n, tc.insects)
		}
		if n := t8708Tokens(g, me, "Scute Swarm"); n != tc.scuteCopies {
			t.Errorf("%d lands: %d token copies of Scute Swarm, want %d", tc.lands+1, n, tc.scuteCopies)
		}
	}
}

// Two Scute Swarms at six lands: each copies itself, in either order.
func TestTwoScuteSwarmsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	g, me := t8708Game(t)
	pushLandfallCard(t, g, me, "Scute Swarm", "Creature — Insect")
	pushLandfallCard(t, g, me, "Scute Swarm", "Creature — Insect")
	t8708Forests(g, me, 5)
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	if ch := t8708Land(t, g, me); ch != nil {
		t.Fatalf("two Scute Swarms asked: %q", ch.TriggerOrderWhy)
	}
	if n := t8708Tokens(g, me, "Scute Swarm"); n != 2 {
		t.Errorf("%d token copies of Scute Swarm, want 2", n)
	}
}

// Omnath's first and second landfall each turn beside Tatyova: 4 life,
// then {R}{G}{W}{U}, beside a life gain and a draw.
func TestOmnathFirstAndSecondLandfallBesideTatyovaDoNotAsk(t *testing.T) {
	g, me := t8708Game(t)
	pushLandfallCard(t, g, me, "Omnath, Locus of Creation", "Legendary Creature — Elemental")
	pushLandfallCard(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	life, hand := effectstest.LifeOf(g, me.ID), me.Hand.Size()
	if ch := t8708Land(t, g, me); ch != nil {
		t.Fatalf("Omnath's first landfall beside Tatyova asked: %q", ch.TriggerOrderWhy)
	}
	if got := effectstest.LifeOf(g, me.ID) - life; got != 5 {
		t.Errorf("gained %d life, want 5 (Omnath's 4 and Tatyova's 1)", got)
	}
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d, want 1", got)
	}
	life = effectstest.LifeOf(g, me.ID)
	if ch := t8708Land(t, g, me); ch != nil {
		t.Fatalf("Omnath's second landfall beside Tatyova asked: %q", ch.TriggerOrderWhy)
	}
	if got := effectstest.LifeOf(g, me.ID) - life; got != 1 {
		t.Errorf("gained %d life on the second land, want 1 (Tatyova's)", got)
	}
	if got := me.ManaPool.Total(); got != 4 {
		t.Errorf("%d mana in the pool, want 4 ({R}{G}{W}{U})", got)
	}
}

// The third resolution deals damage, which is still a closure: beside
// Tatyova the batch that can reach it asks.
func TestOmnathThirdLandfallStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	g, me := t8708Game(t)
	pushLandfallCard(t, g, me, "Omnath, Locus of Creation", "Legendary Creature — Elemental")
	pushLandfallCard(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	for i := 0; i < 2; i++ {
		if ch := t8708Land(t, g, me); ch != nil {
			t.Fatalf("landfall %d asked: %q", i+1, ch.TriggerOrderWhy)
		}
	}
	if ch := t8708Land(t, g, me); ch == nil {
		t.Fatal("Omnath's third landfall beside Tatyova did not ask")
	}
}
