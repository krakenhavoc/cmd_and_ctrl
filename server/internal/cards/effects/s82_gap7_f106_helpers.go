package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f106_helpers.go — shared pieces for GAP7 batches f106 and later,
// the Alchemy seek cards that discard what they seek (S82, #6479, seam
// S7-03): Arius, Flyby Trawler, Killian, Spotlight Chaser, Perilous
// Iteration.

// SeekDiscardLater is "seek <quality> [and <quality>]. Discard that card /
// those cards at the beginning of the next end step" (Arius, Killian) or "at
// the beginning of your next turn's end step" (Perilous Iteration). One
// seek per Match, each a different card (seek.go, seam S7-03), all moved
// into the hand together; the cards that arrived are the payload of ONE
// delayed trigger (CR 603.7) that discards those still in that hand.
type SeekDiscardLater struct {
	// Matches is one quality per card sought, in printed order.
	Matches []func(c game.Card) bool
	// YourNextTurn is "at the beginning of your next turn's end step";
	// false is "at the beginning of the next end step".
	YourNextTurn bool
}

// Apply picks the cards, puts them into the hand and schedules the discard.
func (s SeekDiscardLater) Apply(ctx *Context) error {
	player := ctx.Controller()
	var ids []uuid.UUID
	for _, match := range s.Matches {
		var cands []uuid.UUID
		for _, id := range SeekCandidates(ctx.Game, player, match) {
			if !B23HasID(ids, id) {
				cands = append(cands, id)
			}
		}
		if len(cands) == 0 {
			continue
		}
		ids = append(ids, ctx.Game.ChooseAtRandomForEffect(RandomDraw(ctx), cands, 1)...)
	}
	NoteSeek(ctx, player, len(ids))
	if len(ids) == 0 {
		return nil
	}
	tail := seekDiscardNextEndStepTail
	if s.YourNextTurn {
		tail = seekDiscardYourNextTurnEndStepTail
	}
	return ctx.Game.TakeFromLibraryToHandKeyedForEffect(player, ids, ctx.ItemTail(tail))
}

// seekDiscardNextEndStepTail schedules the discard of the sought cards that
// reached the hand at the beginning of the next end step. An on-disk key:
// never renamed, never reused.
var seekDiscardNextEndStepTail = CardTail("seek-discard-later/next-end-step", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return ScheduleDelayedTrigger{
		Label: "Discard the sought cards",
		Cards: o.IDs,
		Body:  seekDiscardTheSoughtCards,
	}.Apply(ctx)
})

// seekDiscardYourNextTurnEndStepTail is the same at the beginning of the
// end step of the controller's next turn. An on-disk key: never renamed,
// never reused.
var seekDiscardYourNextTurnEndStepTail = CardTail("seek-discard-later/your-next-turn-end-step", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return ScheduleDelayedTrigger{
		Label:              "Discard the sought cards",
		ControllerTurnOnly: true,
		AfterThisTurn:      true,
		Cards:              o.IDs,
		Body:               seekDiscardTheSoughtCards,
	}.Apply(ctx)
})

// seekDiscardTheSoughtCards discards the listed cards (the delayed
// trigger's payload, on the fired item's Targets) still in the trigger's
// controller's hand. An on-disk key: never renamed, never reused.
var seekDiscardTheSoughtCards = game.SimpleDelayedBody("seek-discard-later/discard-the-sought-cards", func(g *game.Game, item *game.StackItem) error {
	inHand := map[uuid.UUID]bool{}
	for _, id := range AllHandCardIDs(g, item.Controller) {
		inHand[id] = true
	}
	var ids []uuid.UUID
	for _, ref := range item.Targets {
		if ref.Kind == game.TargetCard && inHand[ref.ID] {
			ids = append(ids, ref.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return g.DiscardCardsKeyedForEffect(item.Controller, ids, item.SourceCardID, game.KeyedTail{})
})

// YouHaveMaxSpeedForModes is "if you have max speed, choose both instead"
// (CR 702.179e), read as the spell is cast (CR 601.2b) and fixed from then
// on (Surge of Acclaim).
var YouHaveMaxSpeedForModes = game.ModeCondition("you-have-max-speed", func(g *game.Game, chooser uuid.UUID) bool {
	return YouHaveMaxSpeed(g, chooser)
})
