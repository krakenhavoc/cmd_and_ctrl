package game

import "github.com/google/uuid"

// saga_flip_ahead.go — the two engine pieces of Flip Ahead (S10-07, #6479,
// Saga of Krark Losing His Thumb, Q27 reading):
//
//	"Flip Ahead (If you would put a lore counter on this saga, instead flip
//	 a coin. If you lose the flip, don't put a counter on and repeat the
//	 current chapter.)"
//
// The card's replacement cancels the lore counter and asks its controller
// to call a coin (FlipCoinForEffect), so the placement never waits on the
// call: the window settles at once, as a turn-based action's must
// (addCounterMustSettleNowLocked), and the call is an ordinary keyed prompt.
// What the flip's continuation does next is here:
//
//   - a won flip puts the counter on, marked CounterAfterFlip so the
//     replacement that flipped for it does not apply to it again (CR
//     614.5), while every other lore-counter replacement still sees it;
//   - a lost flip repeats the current chapter: the chapter ability for the
//     Saga's lore count triggers again (CR 714.2b's event, EventSagaChapter).

// PutCounterAfterFlipForEffect puts `delta` counters named `name` on
// `cardID` for `placer`, through the CR 614 window, marked CounterAfterFlip.
//
// Caller must hold g.mu (write).
func (g *Game) PutCounterAfterFlipForEffect(placer, cardID uuid.UUID, name string, delta int) error {
	if delta <= 0 || name == "" {
		return ErrInvalidParam
	}
	return g.placeCountersThroughReplacementsLocked(&ReplacementEvent{
		Kind:             RepEventCounter,
		CounterTarget:    cardID,
		CounterName:      name,
		CounterDelta:     delta,
		CounterPlacer:    placer,
		CounterAfterFlip: true,
	})
}

// RepeatSagaChapterForEffect is "repeat the current chapter": the chapter
// ability whose number is the Saga's lore count triggers again. Nothing
// happens for a Saga with no lore counter, past its final chapter, or no
// longer a Saga on the battlefield. Reports whether a chapter was repeated.
//
// Caller must hold g.mu (write).
func (g *Game) RepeatSagaChapterForEffect(sagaID uuid.UUID) bool {
	card := findBattlefieldCard(g, sagaID)
	if card == nil || !IsSaga(*card) {
		return false
	}
	n := card.Counters[CounterLore]
	if n <= 0 {
		return false
	}
	if final := SagaFinalChapter(*card); final > 0 && n > final {
		return false
	}
	g.fireSagaChaptersLocked(*card, n-1, n)
	return true
}
