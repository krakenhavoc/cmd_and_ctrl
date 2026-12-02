package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6126: the bot declines Serum Powder's third mulligan answer. It keeps
// or mulligans the hand exactly as it would without the offer, on a
// keepable hand and on one it sends back, wherever the offer sits in the
// list.
func TestMulliganNeverTakesTheSerumPowderExile(t *testing.T) {
	keep, mull := mulliganMoves(t, 7)
	powder := legal.Move{
		Type: legal.TypeMulliganExileHand, Player: seatID(0), Kind: legal.KindMulligan,
		Label:  "Exile your hand with Serum Powder and draw 7 (not a mulligan)",
		Source: uuid.MustParse(cardID(9)),
		Params: mustJSON(t, map[string]string{"card_id": cardID(9)}),
	}
	keepable := game2Hand()
	keepable[6] = spell(cardID(7), 0, "Arcane Signet", "{2}")
	for _, tc := range []struct {
		name string
		hand []protocol.CardView
		want string
	}{
		{"keepable", keepable, "Keep hand"},
		{"no two-drop", game2Hand(), "Mulligan"},
	} {
		for _, order := range [][]legal.Move{{powder, keep, mull}, {keep, mull, powder}} {
			in := input(0, newView([]protocol.PlayerView{newSeat(0, withHand(tc.hand...)), newSeat(1)}), order...)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Fatalf("%s hand: chose %q, want %q", tc.name, got, tc.want)
			}
		}
	}
}
