package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_haste_test.go covers #7150's two free plays:
// Config.FreeArtifactTeamCounters (free_activation.go) and
// Config.EquipHasteToFresh (equip_haste.go).

func decidedLabel(t *testing.T, cfg Config, in aiseat.Input) string {
	t.Helper()
	d, err := NewWithConfig(cfg).Decide(context.Background(), in)
	if err != nil || d.Index < 0 {
		return "decline"
	}
	return in.Moves[d.Index].Label
}

// TestSteelOverseerTapsAtTheEndStepBeforeItsTurn pins
// judged-13db76d1-3546-s3: an opponent's end step, the bot's turn next,
// Steel Overseer untapped beside a dozen artifact creatures.
func TestSteelOverseerTapsAtTheEndStepBeforeItsTurn(t *testing.T) {
	in := loadStrengthPosition(t, "judged-13db76d1-3546-s3")
	if got := decidedLabel(t, DefaultConfig(), in); !strings.HasPrefix(got, "Steel Overseer") {
		t.Errorf("on: chose %q, want Steel Overseer's counters", got)
	}
	off := DefaultConfig()
	off.FreeArtifactTeamCounters = false
	if got := decidedLabel(t, off, in); strings.HasPrefix(got, "Steel Overseer") {
		t.Errorf("off: chose %q, want the old pass", got)
	}
}

// TestSteelOverseerKeepsItsTapOnTheBotsOwnTurn is the guard: on the
// bot's own turn the tap is not free (tapIsFree), so the row keeps its
// old price.
func TestSteelOverseerKeepsItsTapOnTheBotsOwnTurn(t *testing.T) {
	in := loadStrengthPosition(t, "judged-13db76d1-3546-s3")
	p := New()
	st := p.newState(in)
	st.myTurn = true
	st.beforeMyUntap = false
	if st.tapIsFree() {
		t.Fatal("the tap reads as free on the bot's own turn")
	}
}

// TestGreavesMovesToTheFreshAttacker pins judged-c442010a-1551-s2:
// Greaves' equip {0} moves from Ureni, which attacks without it, to the
// summoning-sick Teval.
func TestGreavesMovesToTheFreshAttacker(t *testing.T) {
	in := loadStrengthPosition(t, "judged-c442010a-1551-s2")
	if got := decidedLabel(t, DefaultConfig(), in); got != "Lightning Greaves: Equip {0} targeting Teval, Arbiter of Virtue" {
		t.Errorf("on: chose %q, want the equip onto Teval", got)
	}
	off := DefaultConfig()
	off.EquipHasteToFresh = false
	if got := decidedLabel(t, off, in); strings.HasPrefix(got, "Lightning Greaves") {
		t.Errorf("off: chose %q, want the old pass", got)
	}
}

// TestGreavesStaysOnAHostThatNeedsTheHaste is the guard: a host that
// is itself summoning-sick under the Greaves keeps them.
func TestGreavesStaysOnAHostThatNeedsTheHaste(t *testing.T) {
	in := loadStrengthPosition(t, "judged-c442010a-1551-s2")
	turn := in.View.Turn.Seq
	in.View.Log = append(in.View.Log, protocol.LogEvent{Turn: turn, CardID: "c4d3c469-d9bf-4cd9-b56d-74fd6230be06", NewZone: "battlefield"})
	if got := decidedLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Lightning Greaves") {
		t.Errorf("chose %q, want Greaves left on Ureni, cast this turn", got)
	}
}

func TestIdleFreeValueSwitchesAreOnOnlyInDefaultConfig(t *testing.T) {
	on, off := DefaultConfig(), BaselineConfig()
	if !on.FreeArtifactTeamCounters || !on.EquipHasteToFresh {
		t.Error("DefaultConfig: a #7150 switch is off")
	}
	if off.FreeArtifactTeamCounters || off.EquipHasteToFresh {
		t.Error("BaselineConfig: a #7150 switch is on")
	}
}
