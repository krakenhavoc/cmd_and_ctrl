package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fact or Fiction — Instant {3}{U}:
//
//	"Reveal the top five cards of your library. An opponent separates
//	 those cards into two piles. Put one pile into your hand and the
//	 other into your graveyard."
//
// The card #568 is named for, and the one a draw player notices
// missing. Three engine pieces, all of them now present:
//
//   - the reveal (#549) makes the five cards public, which is what
//     entitles an opponent to look at cards off the top of somebody
//     else's library at all;
//   - the pile split is a PendingChoiceChooseCards addressed to that
//     opponent — floor zero, ceiling five, so an empty pile is a legal
//     and frequently correct split;
//   - the pile pick is a PendingChoiceOptionPick addressed back to the
//     controller, each option carrying its pile (#568), chained off the
//     split's answer (#552).
//
// The redaction pass is what makes the middle prompt safe: the
// splitter is being shown cards out of a library that is not theirs,
// and protocol shows them exactly the cards the reveal made public and
// nothing else (redactChoiceCards). Without the reveal they would see
// an empty prompt rather than a library.
//
// # WHICH opponent separates (#929)
//
// "An opponent" is the controller's choice in a multiplayer game, and
// it used to be the seat after them in turn order because no prompt
// could ask. The choose-a-player primitive is that prompt, so the
// caveat is gone: at more than two seats the controller names the
// splitter first and the split is queued from that answer.
func init() {
	Register(Spec{
		OracleID: "437b2dab-15e0-4b9a-a204-58622d37a3b3",
		Name:     "Fact or Fiction",
		// #2877: card advantage answers nothing on the stack. #6593: the
		// five cards it splits are what the bot prices it by.
		Purpose:      game.Purpose{Answers: game.AnswerValue, PileSplit: 5},
		Completeness: CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *Context) error {
			return FactOrFictionReveal(ctx)
		},
	})
}

// factOrFictionReveal is the whole card: reveal five, name the
// opponent who separates them, and chain the pile pick back to the
// controller.
//
// Caller holds g.mu.
func FactOrFictionReveal(ctx *Context) error {
	revealed := ctx.Game.RevealTopOfLibraryForEffect(ctx.Controller(), ctx.Source(), 5,
		"Fact or Fiction — reveal the top five cards of your library")
	if len(revealed) == 0 {
		// An empty library reveals nothing, and there is nothing to
		// separate. Not an error: revealing is not drawing.
		return nil
	}
	return ChoosePlayer{
		Among:    Opponents,
		Question: "Fact or Fiction — choose an opponent to separate these cards into two piles",
		Decides:  true,
		ThenKey:  factOrFictionSplit,
		Carry:    revealed,
	}.Apply(ctx)
}

// factOrFictionSplit hands the revealed cards to the chosen opponent.
// Keyed (#4253): the revealed cards ride the prompt as its Carry, so a
// table waiting on the choice of opponent is a restore point. An on-disk
// key: never renamed, never reused.
var factOrFictionSplit = ChoosePlayerThen("option-pick/fact-or-fiction-splitter", func(ctx *Context, splitter uuid.UUID, revealed []uuid.UUID) error {
	if splitter == uuid.Nil {
		// Nobody left to separate them (CR 800.4a). The cards were
		// revealed and the spell still resolves; everything is one pile
		// and the controller takes it, which is the only outcome left.
		return FactOrFictionSettle(ctx.Game, revealed, nil)
	}
	return PileSplit{
		Splitter:      splitter,
		Chooser:       ctx.Controller(),
		Owner:         ctx.Controller(),
		SplitQuestion: "Fact or Fiction — separate these five cards into two piles",
		PickQuestion:  "Fact or Fiction — take one pile into your hand; the other goes to your graveyard",
		Cards:         revealed,
		// Keyed (#4253 slice 10b): both prompts carry the tail.
		ThenTail: ctx.Tail(factOrFictionTake),
	}.Apply(ctx)
})

// factOrFictionTake is the continuation both prompts lead to: the
// chosen pile goes to hand, the other to the graveyard. An on-disk key:
// never renamed, never reused.
var factOrFictionTake = PileTail("then/fact-or-fiction-take", func(ctx *Context, taken, left []uuid.UUID, _ game.TailOutcome) error {
	return FactOrFictionSettle(ctx.Game, taken, left)
})

// factOrFictionSettle moves the two piles. A card that is no longer
// where the split found it is skipped rather than erroring — the
// prompts are asynchronous and the library can move under them, and
// half a Fact or Fiction is better than a resolution that stops at
// the first missing card.
//
// Caller holds g.mu.
func FactOrFictionSettle(g *game.Game, toHand, toGraveyard []uuid.UUID) error {
	for _, id := range toHand {
		if g.FindCardZoneForEffect(id) == nil {
			continue
		}
		if err := g.BounceToHandForEffect(id); err != nil {
			return err
		}
	}
	for _, id := range toGraveyard {
		if g.FindCardZoneForEffect(id) == nil {
			continue
		}
		if err := g.PutIntoGraveyardForEffect(id); err != nil {
			return err
		}
	}
	return nil
}
