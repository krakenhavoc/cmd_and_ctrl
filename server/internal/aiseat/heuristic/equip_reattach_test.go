package heuristic

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// equip_reattach_test.go covers #7301: Config.EquipStaysOnAttacker
// (equip_reattach.go).

// treasurerOf is the battlefield card named Rose Room Treasurer in the
// judged30 window.
func treasurerOf(t *testing.T, in *aiseat.Input) int {
	t.Helper()
	for i := range in.View.Battlefield.Cards {
		if in.View.Battlefield.Cards[i].Name == "Rose Room Treasurer" {
			return i
		}
	}
	t.Fatal("no Rose Room Treasurer on the battlefield")
	return -1
}

// TestEquipStaysOnTheAttacker pins judged-9ea977e1-1215-s0: in the bot's
// own precombat main a Squirrel enters, and Sword of the Squeak asks to
// move off Rose Room Treasurer, a hasty 10/9 about to attack.
func TestEquipStaysOnTheAttacker(t *testing.T) {
	in := loadStrengthPosition(t, "judged-9ea977e1-1215-s0")
	if got := topLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, ": no") {
		t.Errorf("on: chose %q, want the decline", got)
	}
	off := DefaultConfig()
	off.EquipStaysOnAttacker = false
	if got := topLabel(t, off, in); !strings.HasSuffix(got, ": yes") {
		t.Errorf("off: chose %q, want the old yes", got)
	}
}

// TestEquipMovesOffAHostThatCannotAttack is the guard: with the
// Treasurer tapped it cannot attack this turn, so the Sword may move.
func TestEquipMovesOffAHostThatCannotAttack(t *testing.T) {
	in := loadStrengthPosition(t, "judged-9ea977e1-1215-s0")
	in.View.Battlefield.Cards[treasurerOf(t, &in)].Tapped = true
	if got := topLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, ": yes") {
		t.Errorf("tapped host: chose %q, want the yes", got)
	}
}

// TestEquipMovesAfterCombat is the second guard: in the postcombat main
// the attack is over, so the move costs nothing this turn.
func TestEquipMovesAfterCombat(t *testing.T) {
	in := loadStrengthPosition(t, "judged-9ea977e1-1215-s0")
	in.View.Turn.Step = "postcombat_main"
	in.View.Turn.Phase = "postcombat_main"
	if got := topLabel(t, DefaultConfig(), in); !strings.HasSuffix(got, ": yes") {
		t.Errorf("postcombat: chose %q, want the yes", got)
	}
}

func TestEquipStaysOnAttackerIsOnOnlyInDefaultConfig(t *testing.T) {
	if !DefaultConfig().EquipStaysOnAttacker {
		t.Error("DefaultConfig: EquipStaysOnAttacker is off")
	}
	if BaselineConfig().EquipStaysOnAttacker {
		t.Error("BaselineConfig: EquipStaysOnAttacker is on")
	}
}
