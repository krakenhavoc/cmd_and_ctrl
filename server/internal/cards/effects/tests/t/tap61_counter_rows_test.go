package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tap61_counter_rows_test.go — #8484 (tap61): the auto-tapper spends a
// charge counter only where no row that costs just a tap pays the same
// pips. A Vivid land's or Tendo Ice Bridge's "{T}, Remove a charge counter:
// Add one mana of any color" used to rank like a free row, so it was
// booked over Truga Jungle's grant on the same land, over a basic Eloren
// Wilds doubles and over Reflecting Pool (CR 106.7). Ordering only (#1212).

type tap61Source struct {
	name, typeLine, oracle string
	counters               map[string]int
}

var (
	tap61Truga  = effectstest.PlaneFixture{Oracle: "d858e6db-9842-41d1-8006-574c8dcd98ed", Name: "Truga Jungle", TypeLine: "Plane — Ergamon"}
	tap61Eloren = effectstest.PlaneFixture{Oracle: "23fe1c21-c396-4ebf-a8b0-22d697952b34", Name: "Eloren Wilds", TypeLine: "Plane — Shandalar"}
	tap61None   = effectstest.PlaneFixture{Oracle: uuid.NewSHA1(uuid.NameSpaceOID, []byte("tap61 no plane")).String(), Name: "Nowhere", TypeLine: "Plane — Testworld"}

	tap61Tendo  = tap61Source{"Tendo Ice Bridge", "Land", "9e006a4b-8dde-4416-8cb4-8401562d0fd5", map[string]int{game.CounterCharge: 1}}
	tap61Grove  = tap61Source{"Vivid Grove", "Land", "b7a68899-c0d3-49e0-854b-19268ae9b89d", map[string]int{game.CounterCharge: 2}}
	tap61Creek  = tap61Source{"Vivid Creek", "Land", "2da7c49f-cc1e-45d9-9cbf-067e92b0daef", map[string]int{game.CounterCharge: 2}}
	tap61Pool   = tap61Source{"Reflecting Pool", "Land", "67f43ac6-2a58-4b53-b5d7-0330e2a252e2", nil}
	tap61Island = tap61Source{"Island", "Basic Land — Island", "", nil}
	tap61Bayou  = tap61Source{"Bayou", "Land — Swamp Forest", "", nil}
	tap61Savan  = tap61Source{"Savannah", "Land — Forest Plains", "", nil}
)

func TestTap61AutoTapSparesChargeCounters(t *testing.T) {
	cases := []struct {
		name  string
		plane effectstest.PlaneFixture
		board []tap61Source
		cost  string
		want  []string
	}{
		{"Truga Jungle's grant on Tendo Ice Bridge", tap61Truga, []tap61Source{tap61Tendo}, "{G}", []string{"Tendo Ice Bridge"}},
		{"Truga Jungle's grant on Vivid Grove", tap61Truga, []tap61Source{tap61Grove}, "{U}", []string{"Vivid Grove"}},
		{"an Island under Eloren Wilds", tap61Eloren, []tap61Source{tap61Tendo, tap61Island}, "{U}{U}", []string{"Island"}},
		{"Bayou under Eloren Wilds", tap61Eloren, []tap61Source{tap61Creek, tap61Bayou}, "{B}{B}", []string{"Bayou"}},
		{"Reflecting Pool reading Tendo Ice Bridge", tap61None, []tap61Source{tap61Pool, tap61Tendo}, "{U}", []string{"Reflecting Pool"}},
		{"Reflecting Pool beside Savannah", tap61None, []tap61Source{tap61Pool, tap61Tendo, tap61Savan}, "{G}{W}", []string{"Reflecting Pool", "Savannah"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, _ := effectstest.NewPlaneGame(t, tc.plane)
			effectstest.AdvanceToMain(t, g)
			me := g.Seats[g.Turn.ActiveSeat]
			// Exotic Orchard and Reflecting Pool read lands; an opposing
			// Forest is on every board, as in the audit.
			opp := effectstest.OpponentOf(g)
			g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: opp.ID, Controller: opp.ID})
			ids := make([]uuid.UUID, len(tc.board))
			for i, s := range tc.board {
				ids[i] = uuid.New()
				c := game.Card{InstanceID: ids[i], Name: s.name, TypeLine: s.typeLine, OracleID: s.oracle, Owner: me.ID, Controller: me.ID}
				if s.counters != nil {
					c.Counters = map[string]int{}
					for k, v := range s.counters {
						c.Counters[k] = v
					}
				}
				g.Battlefield.PushTop(c)
			}
			g.BumpLayerVersionForTest()
			spell := effectstest.PushHandCardWithManaCost(me, "Probe Instant", "Instant", tc.cost)
			if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true}); err != nil {
				t.Fatalf("auto-tapped cast of %s: %v", tc.cost, err)
			}
			tapped := map[string]bool{}
			for _, c := range g.Battlefield.Cards {
				for i, id := range ids {
					if c.InstanceID != id {
						continue
					}
					if c.Tapped {
						tapped[tc.board[i].name] = true
					}
					for k, v := range tc.board[i].counters {
						if c.Counters[k] != v {
							t.Errorf("%s lost a %s counter (%d left of %d): a row that costs only a tap pays %s", c.Name, k, c.Counters[k], v, tc.cost)
						}
					}
				}
			}
			if len(tapped) != len(tc.want) {
				t.Errorf("tapped %v, want %v", tapped, tc.want)
			}
			for _, w := range tc.want {
				if !tapped[w] {
					t.Errorf("tapped %v, want %v", tapped, tc.want)
				}
			}
		})
	}
}
