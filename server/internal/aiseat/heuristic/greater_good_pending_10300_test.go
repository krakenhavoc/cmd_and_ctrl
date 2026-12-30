package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// greater_good_pending_10300_test.go is #10300: the bot's own Greater Good
// activations already on the stack draw the power their costs sacrificed
// (StackItemView.SacrificedPower), and the library clock takes them off
// the library before it prices one more. data184's seed 18410707 had
// golgari-reanimator, at a library of 32, sacrifice twenty-odd creatures in
// answer to Damnation and lose to the empty library at 14 life.

// greaterGoodPending prices sacrificing a 2/2 to Greater Good with
// `library` cards left and `pending` of the bot's own activations of it on
// the stack, each drawing 2.
func greaterGoodPending(t *testing.T, library, pending int) (float64, string) {
	t.Helper()
	bf := []protocol.CardView{greaterGood(cardID(1)), creature(cardID(2), 0, "Plant", 2, 2)}
	var items []protocol.StackItemView
	for i := 0; i < pending; i++ {
		items = append(items, protocol.StackItemView{
			ID: "gg-" + string(rune('a'+i)), Kind: "activated", Controller: seatID(0).String(), Owner: seatID(0).String(),
			SourceCardID: cardID(1), Label: greaterGoodLabel, SacrificedPower: 2,
		})
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLibraryCount(library)), newSeat(1)},
		withBattlefield(bf...), withStackItems(items...), withTurn(5, 1, "precombat_main"))
	in := input(0, v, passMove(0), greaterGoodMove(t, cardID(2)))
	var val float64
	for _, c := range heuristic.New().Rank(context.Background(), in) {
		if c.Index == 1 {
			val = c.Value
		}
	}
	return val, chose(t, in, decide(t, heuristic.New(), in))
}

// Six activations drawing 2 each are waiting on a library of 12: a
// seventh draws from an empty library, so it is refused and the bot passes.
func TestGreaterGoodPendingActivationsCountAgainstTheLibrary(t *testing.T) {
	val, got := greaterGoodPending(t, 12, 6)
	if val > -10 {
		t.Errorf("a seventh Greater Good activation with six drawing 12 from a library of 12 priced %.2f; want it refused (it decks the bot)", val)
	}
	if got != "Pass priority" {
		t.Errorf("chose %q; want Pass priority", got)
	}
}

// The same six activations with a library of 40 leave room: the seventh's
// two cards are counted as cards, not refused.
func TestGreaterGoodPendingActivationsLeaveARoomyLibraryAlone(t *testing.T) {
	val, _ := greaterGoodPending(t, 40, 6)
	if val <= -10 {
		t.Errorf("a seventh Greater Good activation with six drawing 12 from a library of 40 priced %.2f; want it priced as draws, not refused", val)
	}
	none, _ := greaterGoodPending(t, 12, 0)
	if none <= -10 {
		t.Errorf("one Greater Good activation drawing 2 from a library of 12 with nothing on the stack priced %.2f; want it not refused", none)
	}
}
