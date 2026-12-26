package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestEndStepDiscoverYield is #8388: an end-step row that declares
// discover 5 yields one discover a turn over the engine window, at
// riders.go's price; a row with targets, one with no discover and the
// switch off yield nothing.
func TestEndStepDiscoverYield(t *testing.T) {
	cfg := DefaultConfig()
	st := &state{me: "me", w: cfg.Weights}
	chimil := &protocol.PurposeView{Fires: "your_end_step", Discover: 5}
	got := st.endStepDiscoverYield(cfg, chimil)
	if want := engineTurns * (cfg.Weights.Hand + 5*cfg.DiscoverPerMana); got != want || got <= 0 {
		t.Errorf("discover 5: yield %.2f, want %.2f", got, want)
	}
	if v := st.firingRowYield(cfg, &protocol.CardView{}, chimil); v != got {
		t.Errorf("firingRowYield: %.2f, want the discover's %.2f", v, got)
	}
	if v := st.endStepDiscoverYield(cfg, &protocol.PurposeView{Fires: "your_end_step", Tokens: 1}); v != 0 {
		t.Errorf("no discover: yield %.2f, want 0", v)
	}
	ret := *chimil
	ret.Targets = &[]protocol.TargetPurposeView{{Slot: 0}}
	if v := st.endStepDiscoverYield(cfg, &ret); v != 0 {
		t.Errorf("a row with targets: yield %.2f, want 0", v)
	}
	off := cfg
	off.PriceEndStepDiscover = false
	if v := st.endStepDiscoverYield(off, chimil); v != 0 {
		t.Errorf("switch off: yield %.2f, want 0", v)
	}
}
