package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestEndStepTokensYield is #8070: an end-step row that declares a 5/5
// flier yields its body over the engine window, more than a bare token
// row does; a row with targets (a return) and the switch off yield
// nothing.
func TestEndStepTokensYield(t *testing.T) {
	cfg := DefaultConfig()
	st := &state{me: "me", w: cfg.Weights}
	demon := &protocol.PurposeView{Fires: "your_end_step", Tokens: 1, CreatureTokens: 1,
		CreatureTokenPower: 5, CreatureTokenToughness: 5, CreatureTokenKeywords: "flying"}
	bare := &protocol.PurposeView{Fires: "your_end_step", Tokens: 1, CreatureTokens: 1}
	got := st.endStepTokensYield(cfg, demon, cfg.TokenWeight)
	if want := engineTurns * st.tokenBodyValue(cfg, tokenBody(demon)); got != want || got <= 0 {
		t.Errorf("5/5 flier: yield %.2f, want %.2f", got, want)
	}
	if b := st.endStepTokensYield(cfg, bare, cfg.TokenWeight); b != engineTurns*cfg.TokenWeight || b >= got {
		t.Errorf("bodiless token: yield %.2f, want %.2f and below the 5/5's %.2f", b, engineTurns*cfg.TokenWeight, got)
	}
	ret := *demon
	ret.Targets = &[]protocol.TargetPurposeView{{Slot: 0}}
	if v := st.endStepTokensYield(cfg, &ret, cfg.TokenWeight); v != 0 {
		t.Errorf("a row with targets: yield %.2f, want 0", v)
	}
	off := cfg
	off.PriceEndStepTokens = false
	if v := st.endStepTokensYield(off, demon, cfg.TokenWeight); v != 0 {
		t.Errorf("switch off: yield %.2f, want 0", v)
	}
}
