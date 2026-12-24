package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Config.DiscardSeesReturn (discard_return.go, #7242): a 3/3 that declares
// it returns itself is a cheaper discard than a 2/2 that doesn't, as long
// as the bot can pay for the return.
func TestDiscardPitchesTheCardThatReturns(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.DiscardSeesReturn = false
	bear := creature(cardID(1), 0, "Plain Bear", 2, 2, withCost("{1}{G}"))
	for _, tc := range []struct {
		name string
		ret  *protocol.SelfReturnView
		life int
		want string
	}{
		{"free", &protocol.SelfReturnView{To: "battlefield"}, 30, "Returner"},
		{"life", &protocol.SelfReturnView{To: "hand", Life: 1}, 30, "Returner"},
		{"its last life", &protocol.SelfReturnView{To: "hand", Life: 1}, 1, "Plain Bear"},
		{"mana", &protocol.SelfReturnView{To: "battlefield", Mana: "{1}{B}"}, 30, "Returner"},
		{"mana it lacks", &protocol.SelfReturnView{To: "hand", Mana: "{8}"}, 30, "Plain Bear"},
		{"no return", nil, 30, "Plain Bear"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := creature(cardID(2), 0, "Returner", 3, 3, withCost("{2}{B}"))
			body.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return it", Purpose: &protocol.PurposeView{SelfReturn: tc.ret}}}
			in := ownDiscard(t, tc.life, 6, bear, body)
			wantDiscard(t, in, heuristic.NewWithConfig(off), "Plain Bear")
			wantDiscard(t, in, heuristic.New(), tc.want)
		})
	}
}
