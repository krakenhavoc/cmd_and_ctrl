package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// padHand fills the seat's hand with Islands until it holds n cards.
func padHand(p *game.Player, n int) {
	for p.Hand.Size() < n {
		handCard(p, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	}
}

// TestAnswersNowCastAtYourOwnEndStepOverYourHandSize is passaudit3's
// cause (#7048): at the seat's own end step with an empty stack, while
// its hand holds more cards than its maximum hand size, a cast from that
// hand matches. The cleanup step makes the seat discard down to the
// maximum (CR 514.1), so an instant it would cast now is otherwise a
// card it discards. Swords to Plowshares declares remove, which carries
// no verdict anywhere else, so the other cases keep none: the hand at
// its maximum, an opponent's end step (only the active player discards),
// the seat's own end step with a spell on the stack, and no maximum hand
// size (CR 402.2).
func TestAnswersNowCastAtYourOwnEndStepOverYourHandSize(t *testing.T) {
	swords := game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW}
	opt := game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO}
	for _, tc := range []struct {
		name      string
		offset    int
		hand      int
		ownSpell  bool
		noMaximum bool
		want      *bool
	}{
		{"own end step, eight cards in hand", 0, 8, false, false, verdict(true)},
		{"own end step, seven cards in hand", 0, 7, false, false, nil},
		{"an opponent's end step, eight cards in hand", 2, 8, false, false, nil},
		{"own end step, eight cards in hand, own Opt on the stack", 0, 8, true, false, nil},
		{"own end step, eight cards in hand, no maximum hand size", 0, 8, false, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, tc.offset, false)
			lands(b.g, b.seat, "Plains", "Plains", 1)
			advanceTo(t, b.g, game.StepEnd)
			id := handCard(b.seat, swords)
			padHand(b.seat, tc.hand)
			if tc.noMaximum {
				b.g.WithWriteLock(func() {
					if err := b.g.SetMaxHandSizeForEffect(b.seat.ID, game.NoMaxHandSize); err != nil {
						t.Fatal(err)
					}
				})
			}
			if tc.ownSpell {
				pushSpellAW(b.g, b.seat, opt)
			}
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Swords to Plowshares", id, legal.KindCast, tc.want)
		})
	}
}
