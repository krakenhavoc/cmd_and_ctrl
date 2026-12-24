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

// A card that returns itself earns no credit when a permanent of the bot's
// exiles every discard (Bag of Holding); one that may exile it is declined.
func TestDiscardDoesNotPitchTheReturnerIntoExile(t *testing.T) {
	bear := creature(cardID(1), 0, "Plain Bear", 2, 2, withCost("{1}{G}"))
	body := creature(cardID(2), 0, "Returner", 3, 3, withCost("{2}{B}"))
	body.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{SelfReturn: &protocol.SelfReturnView{To: "battlefield"}}}}
	for how, want := range map[string]string{"always": "Plain Bear", "may": "Returner"} {
		in := ownDiscard(t, 30, 6, bear, body)
		in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, discardExiler(cardID(60), how))
		wantDiscard(t, in, heuristic.New(), want)
	}
}

// A creature that returns itself and that a held reanimation would return
// comes back once: its discard is worth the larger of the two credits.
func TestDiscardCreditsOneReturn(t *testing.T) {
	price := func(self, reanimated bool) float64 {
		in := fattyDiscard(t, 4, "{1}{B}")
		if !reanimated {
			in.View.Seats[0].HandFromGraveyard = nil
		}
		ps := &protocol.PurposeView{}
		if self {
			ps.SelfReturn = &protocol.SelfReturnView{To: "battlefield"}
		}
		// The row is there either way: a body with one is worth more.
		in.View.Seats[0].Hand.Cards[0].AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: ps}}
		return rankValue(t, heuristic.New(), in, "discard Fatty")
	}
	none, self, reanimated, both := price(false, false), price(true, false), price(false, true), price(true, true)
	if self <= none || reanimated <= none {
		t.Fatalf("no credit to compare: none %.2f, itself %.2f, reanimated %.2f", none, self, reanimated)
	}
	if !nearly(both, max(self, reanimated)) {
		t.Errorf("both returns priced %.2f, want the larger of %.2f and %.2f", both, self, reanimated)
	}
}
