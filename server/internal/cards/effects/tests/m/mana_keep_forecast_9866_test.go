package testsm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #9866: the pool view forecasts which mana survives the end of the
// current step. The forecast must agree with the sweep that then runs, at
// every boundary of a turn, for marked mana, a colour a static keeps, and
// mana that empties.
func TestKeptAtStepEndForecastMatchesTheSweep(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(g *game.Game, me *game.Player)
	}{
		{"no statics", func(*game.Game, *game.Player) {}},
		{"Leyline Tyrant", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Leyline Tyrant", "Creature — Dragon", effectstest.MkTyrantOracle, false)
		}},
		{"Kruphix", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Kruphix, God of Horizons", "Legendary Enchantment Creature — God", effectstest.MkKruphixOracle, false)
		}},
		{"Upwelling", func(g *game.Game, me *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Upwelling", "Enchantment", effectstest.MkUpwellingOracle, false)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			effectstest.AdvanceToMain(t, g)
			tc.setup(g, me)
			start := g.Turn.Seq
			boundaries := 0
			for g.Turn.Seq == start {
				effectstest.MkAdd(t, g, me, "{R}{G}", game.AddManaOptions{})
				effectstest.MkAdd(t, g, me, "{B}", game.AddManaOptions{Riders: []game.ManaSpendRider{effects.KeepManaUntilEndOfTurn()}})
				effectstest.MkAdd(t, g, me, "{U}", game.AddManaOptions{Riders: []game.ManaSpendRider{effects.KeepManaUntilEndOfCombat()}})
				want := 0
				var kept []bool
				g.WithWriteLock(func() { kept = g.ManaKeptAtStepEndLocked(me.ID) })
				if len(kept) != len(me.ManaPool) {
					t.Fatalf("%s: forecast has %d entries for %d runs", g.Turn.Step, len(kept), len(me.ManaPool))
				}
				for i, tok := range me.ManaPool {
					if kept[i] {
						want += tok.N()
					}
				}
				from := g.Turn.Step
				effectstest.MkAdvance(t, g)
				boundaries++
				if got := me.ManaPool.Total(); got != want {
					t.Fatalf("leaving %s for %s: the sweep kept %d mana, the forecast said %d", from, g.Turn.Step, got, want)
				}
			}
			if boundaries < 4 {
				t.Fatalf("walked %d boundaries, want the rest of a turn", boundaries)
			}
		})
	}
}

// The view marks the kept runs, and never folds kept mana into a run of
// the same colour that empties.
func TestPoolViewMarksKeptRuns(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.MkAdd(t, g, me, "{R}", game.AddManaOptions{})
	effectstest.MkAdd(t, g, me, "{R}{R}", game.AddManaOptions{Riders: []game.ManaSpendRider{effects.KeepManaUntilEndOfTurn()}})
	effectstest.MkAdd(t, g, me, "{G}", game.AddManaOptions{})
	view := protocol.ViewOfGame(g)
	var got []protocol.ManaPoolRun
	for _, s := range view.Seats {
		if s.ID == me.ID.String() {
			got = s.ManaPool
		}
	}
	want := []protocol.ManaPoolRun{{Color: "R", Count: 1}, {Color: "R", Count: 2, Keeps: true}, {Color: "G", Count: 1}}
	if len(got) != len(want) {
		t.Fatalf("runs = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i].Color != want[i].Color || got[i].Count != want[i].Count || got[i].Keeps != want[i].Keeps {
			t.Fatalf("runs = %+v, want %+v", got, want)
		}
	}

	// Leyline Tyrant keeps red: every red run is marked, the green isn't.
	effectstest.PushCatalogPermanent(g, me.ID, "Leyline Tyrant", "Creature — Dragon", effectstest.MkTyrantOracle, false)
	view = protocol.ViewOfGame(g)
	for _, s := range view.Seats {
		if s.ID != me.ID.String() {
			continue
		}
		for _, r := range s.ManaPool {
			if r.Keeps != (r.Color == "R") {
				t.Fatalf("under Leyline Tyrant, runs = %+v", s.ManaPool)
			}
		}
	}
}
