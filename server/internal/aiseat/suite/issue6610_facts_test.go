package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestKills6610WithTheirRowsStamped pins three of #6610's windows whose
// frozen views predated the declaration each needs. bot163 stamped those
// rows onto the frozen files (additively), so they now pass in the suite;
// stamping again here is a no-op. With the rows the server sends now: Blood Pact kills
// through Spiteful Visions, the Dinosaurs attack through Wrathful Raptors,
// and Aurelia's fifth-attacker damage kills the seat on 3, so the Dragons
// go elsewhere. Each is missed with its switch off, and Blood Pact with
// either of its two.
func TestKills6610WithTheirRowsStamped(t *testing.T) {
	// Each position's rows by card name and index.
	type stamp map[string]map[int]protocol.PurposeView
	for id, c := range map[string]struct {
		rows stamp
		off  []func(*heuristic.Config)
	}{
		"judged-a0655c2f-1574-s0": {
			stamp{"Spiteful Visions": {1: {Fires: "opponent_draw", DrawerLosesLife: 1, DrawerAnyPlayer: true}}},
			[]func(*heuristic.Config){
				func(c *heuristic.Config) { c.ForcedDrawKills = false },
				func(c *heuristic.Config) { c.SpellKillFirst = false },
			},
		},
		"judged-1b6d3b51-2405-s2": {
			stamp{"Wrathful Raptors": {0: {ReflectsDamageOf: "dinosaur"}}},
			[]func(*heuristic.Config){func(c *heuristic.Config) { c.ReflectedDamageKills = false }},
		},
		"judged-c2e81d24-1541-s0": {
			stamp{"Aurelia, the Law Above": {
				0: {Fires: "player_attacks", AttackersAtLeast: 3, Draws: 1},
				1: {Fires: "player_attacks", AttackersAtLeast: 5, DamageEachOpponent: 3, LifeGain: 3},
			}},
			[]func(*heuristic.Config){func(c *heuristic.Config) { c.PunisherKillsSeat = false }},
		},
	} {
		// A private copy: loadStrength's positions are shared.
		pos, err := LoadFile(loadIDs(t, id)[0].path)
		if err != nil {
			t.Fatal(err)
		}
		stamped := 0
		cards := pos.Input.View.Battlefield.Cards
		for i := range cards {
			for j, pp := range c.rows[cards[i].Name] {
				cards[i].AbilityRows[j].Purpose = &pp
				stamped++
			}
		}
		if stamped == 0 {
			t.Fatalf("%s: no row to stamp", id)
		}
		for _, r := range Run(context.Background(), []Position{pos}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", id, r.Label, r.Reason)
			}
		}
		for i, sw := range c.off {
			cfg := heuristic.DefaultConfig()
			sw(&cfg)
			for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
				if r.Outcome == OutcomeAgree {
					t.Errorf("%s: with switch %d off it still agrees; the switch is not what fixes it", id, i)
				}
			}
		}
	}
}
