package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
)

// TestHeldWipeKeepsItsManaPosition10228 pins judged149's window (Two-Headed
// Giant seed 14910802, turn 6, seq 637) for held_wipe_hold.go: Starstorm
// for X=4 (+13.84), held for an opponent's turn, kills all six of the
// opponents' creatures, and a Basilisk Collar equip (+0.90) would leave it
// X=2. The bot keeps the wipe's mana; with HoldRemovalMana off it equips,
// as the logged game did.
func TestHeldWipeKeepsItsManaPosition10228(t *testing.T) {
	pos := issue7652Position(t, "judged-152296ea-637-s0")
	const equip = "Basilisk Collar: Equip {2} targeting Bello, Bard of the Brambles"
	r := Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(heuristic.DefaultConfig()), RunOptions{}).Results[0]
	if r.Label != "Pass priority" && r.Label != "Cast Starstorm for X=4" {
		t.Errorf("chose %s (%s), want the wipe's mana kept", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.HoldRemovalMana = false
	r = Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]
	if r.Label != equip {
		t.Errorf("HoldRemovalMana off: chose %s (%s), want %s", r.Label, r.Reason, equip)
	}
	// The guard, five windows earlier (seq 632): seven untapped lands, so
	// Skullclamp ({1}) leaves the six that X=4 needs. The Collar is still
	// not equipped.
	pos = issue7652Position(t, "judged-152296ea-632-s0")
	r = Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(heuristic.DefaultConfig()), RunOptions{}).Results[0]
	if r.Label != "Cast Skullclamp" && r.Label != "Pass priority" {
		t.Errorf("seq 632: chose %s (%s), want Skullclamp or a pass", r.Label, r.Reason)
	}
}
