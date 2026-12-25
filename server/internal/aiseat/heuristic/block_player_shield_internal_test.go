package heuristic

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_player_shield_internal_test.go pins #7728's
// Config.BlockReadsPlayerShields on judged-e1855174-1447-s3: at 9 life
// facing 20, the bot's Selfless Squire has already prevented all damage
// to it this turn, and the view (stamped) says so.

const squireWindow = "judged-e1855174-1447-s3"

func shieldChose(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return in.Moves[d.Index].Label
}

func TestNoChumpUnderMyOwnShield(t *testing.T) {
	in := loadStrengthPosition(t, squireWindow)
	if got := shieldChose(t, DefaultConfig(), in); got != "No blocks" {
		t.Errorf("chose %q, want No blocks: the Squire's shield already prevents all of it", got)
	}
	off := DefaultConfig()
	off.BlockReadsPlayerShields = false
	if got := shieldChose(t, off, in); got == "No blocks" {
		t.Errorf("switch off: chose No blocks; the test no longer shows the chump")
	}
}

// The guards: the same board with the shield on another player, with no
// shield, or under "damage can't be prevented" still chumps at 9 facing
// 20.
func TestAShieldThatDoesNotCoverMeStillChumps(t *testing.T) {
	for name, change := range map[string]func(*aiseat.Input){
		"another player's shield": func(in *aiseat.Input) {
			in.View.PlayerShields = []protocol.PlayerShieldView{{Player: in.View.Seats[0].ID}}
		},
		"no whole shield (one against a source)": func(in *aiseat.Input) {
			in.View.PlayerShields = nil
		},
		"damage can't be prevented": func(in *aiseat.Input) {
			in.View.DamageCantBePrevented = []string{"Skullcrack"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			in := loadStrengthPosition(t, squireWindow)
			if in.View.Seats[0].ID == in.Seat.String() {
				t.Fatal("seat 0 is the bot; pick another player")
			}
			change(&in)
			if got := shieldChose(t, DefaultConfig(), in); got == "No blocks" {
				t.Errorf("chose No blocks at 9 facing 20 with no shield on the bot")
			}
		})
	}
}

// A Fog already cast (every player, combat only) covers the bot too.
func TestAFogAlreadyCastCoversMe(t *testing.T) {
	in := loadStrengthPosition(t, squireWindow)
	in.View.PlayerShields = []protocol.PlayerShieldView{{CombatOnly: true}}
	if got := shieldChose(t, DefaultConfig(), in); got != "No blocks" {
		t.Errorf("chose %q under a cast Fog, want No blocks", got)
	}
}
