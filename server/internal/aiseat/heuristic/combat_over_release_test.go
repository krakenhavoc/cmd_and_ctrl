package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// combat_over_release_test.go is #10061's Config.CombatOverHoldsRemoval:
// an attacker whose combat damage is dealt no longer releases held
// instant removal.

func ogreAttacksMe(v *protocol.GameView) {
	for i := range v.Battlefield.Cards {
		if v.Battlefield.Cards[i].Name == "Ogre" {
			v.Battlefield.Cards[i].AttackingTarget = seatID(0).String()
			v.Battlefield.Cards[i].AttackingTargetKind = "player"
		}
	}
}

func TestAnAttackerWhoseDamageIsDealtReleasesNothing(t *testing.T) {
	for _, tc := range []struct {
		name string
		step string
		opts []func(*protocol.GameView)
		hold bool
	}{
		{"declare blockers, its damage to come", "declare_blockers", nil, false},
		{"first-strike damage, regular damage to come", "first_strike_damage", []func(*protocol.GameView){withUpcoming("combat_damage", "end_combat")}, false},
		{"combat damage, a last-strike step to come", "combat_damage", []func(*protocol.GameView){withUpcoming("last_strike_damage", "end_combat")}, false},
		{"combat damage dealt", "combat_damage", []func(*protocol.GameView){withUpcoming("end_combat", "postcombat_main")}, true},
		{"end of combat", "end_combat", []func(*protocol.GameView){withUpcoming("postcombat_main")}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := holdTable(t, 1, tc.step, append([]func(*protocol.GameView){ogreAttacksMe}, tc.opts...)...)
			off := heuristic.DefaultConfig()
			off.CombatOverHoldsRemoval = false
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != label {
				t.Fatalf("with the switch off the heuristic chose %q, want %q: the test shows nothing", got, label)
			}
			d := decide(t, heuristic.New(), in)
			got := chose(t, in, d)
			if tc.hold {
				if got != "Pass priority" || !strings.HasPrefix(d.Reason, "hold for an opponent's turn") {
					t.Errorf("chose %q (%q), want a pass that holds the removal", got, d.Reason)
				}
				return
			}
			if got != label {
				t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
			}
		})
	}
}
