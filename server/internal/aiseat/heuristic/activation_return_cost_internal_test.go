package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestActivationReturnCostChargesTokensOnly is #8069: a token returned to
// pay an activated ability's cost is charged its whole value, a returned
// card nothing, and the switch off charges neither.
func TestActivationReturnCostChargesTokensOnly(t *testing.T) {
	dryad := &protocol.CardView{InstanceID: "dryad", Name: "Forest Dryad", TypeLine: "Token Land Creature — Forest Dryad",
		Power: 1, Toughness: 1, IsToken: true, Controller: "me"}
	island := &protocol.CardView{InstanceID: "island", Name: "Island", TypeLine: "Basic Land — Island", Tapped: true, Controller: "me"}
	cfg := DefaultConfig()
	st := &state{me: "me", w: cfg.Weights, bf: map[string]*protocol.CardView{"dryad": dryad, "island": island}}
	p := &Policy{cfg: cfg}
	if got := p.activationReturnCost(st, nil, []string{"dryad"}); got <= 0 || got != st.selfReturnCost(dryad) {
		t.Errorf("token returned: cost %.2f, want its whole value %.2f", got, st.selfReturnCost(dryad))
	}
	if got := p.activationReturnCost(st, nil, []string{"island"}); got != 0 {
		t.Errorf("card returned: cost %.2f, want 0", got)
	}
	off := cfg
	off.ActivationReturnsTokenCost = false
	if got := (&Policy{cfg: off}).activationReturnCost(st, nil, []string{"dryad"}); got != 0 {
		t.Errorf("switch off: cost %.2f, want 0", got)
	}
}
