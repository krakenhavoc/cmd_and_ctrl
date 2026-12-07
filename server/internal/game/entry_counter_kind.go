package game

import (
	"github.com/google/uuid"
)

// entry_counter_kind.go — "for each creature card exiled this way, this
// creature enters with a +2/+0, +1/+1, or +0/+2 counter on it"
// (Frankenstein's Monster, ADR 0170 amendment 2026-12-01).
//
// An entry card choice (entry_card_choice.go) whose declaration carries
// EntryCardChoice.CounterPerCard asks, once its action has settled, one
// question per card that really moved: which of those counter kinds this
// one buys. Each answer adds one counter of that kind to the paused entry
// (ReplacementEvent.AddCounterAtETB), so the permanent has them as it
// arrives (CR 614.1c, 614.12) and the ordinary counter window sees them
// (Doubling Season doubles them, Hardened Scales adds to a +1/+1). The
// entry waits on the whole chain: the prompt is re-queued with one fewer
// left until the last answer, which re-enters the apply-loop.
//
// The prompt's frame carries the event alone, as aura_host's does: the
// effect that asked has already applied (CR 614.5), so a restored binary
// could not gather it again, and the resolver needs nothing from it. The
// counter kinds ride the options, each option's Label being the counter's
// name ("+2/+0"), and how many are left rides Count. So a table paused
// here is a restore point with no new snapshot field.
//
// An entry that cannot pause, or a chooser who has left, takes the first
// kind for every card: an entry must not be stranded on a question
// nobody can answer, and every listed kind is one the card prints.

// PendingChoiceEntryCounterKind is the per-card counter question:
// "which counter does this card buy?" Answered with {option_index: N},
// the payload option_pick, entry_controller and entry_read_ahead take,
// routed by kind for their reason. Count is how many cards are still to
// be answered for, this one included.
//
// The chooser is the entering permanent's would-be controller.
const PendingChoiceEntryCounterKind PendingChoiceKind = "entry_counter_kind"

// entryCounterOptions is the prompt's option list: one per counter kind,
// labelled with the counter's own name.
func entryCounterOptions(kinds []string) []ChoiceOption {
	out := make([]ChoiceOption, 0, len(kinds))
	for _, k := range kinds {
		out = append(out, ChoiceOption{Label: k})
	}
	return out
}

// offerEntryCounterKindLocked starts the per-card counter questions for
// `n` cards. Returns true when a prompt was queued and the caller must
// leave the entry paused; false when the counters were settled inline
// (the first kind, n times) and the caller continues the entry.
//
// Caller must hold g.mu.
func (g *Game) offerEntryCounterKindLocked(ev *ReplacementEvent, chosen activeReplacement, kinds []string, n int) bool {
	if n <= 0 || len(kinds) == 0 || ev.Canceled {
		return false
	}
	chooser := g.entryChoicePlayerLocked(ev, chosen)
	if len(kinds) == 1 || ev.mustSettleNow || !g.optionalReplacementResumableLocked(ev) ||
		chooser == uuid.Nil || g.chooserGoneLocked(chooser) {
		g.settleEntryCountersByDefaultLocked(ev, kinds, n)
		return false
	}
	var source uuid.UUID
	if chosen.source != nil {
		source = chosen.source.InstanceID
	}
	question := ""
	if spec := chosen.effect.EntryCardChoice; spec != nil {
		question = spec.Question
	}
	if question == "" {
		question = chosen.effect.Label
	}
	if !g.queueEntryCounterKindLocked(ev, chooser, source, question, entryCounterOptions(kinds), n) {
		g.settleEntryCountersByDefaultLocked(ev, kinds, n)
		return false
	}
	return true
}

// queueEntryCounterKindLocked queues one counter question with `left`
// cards still to answer for. Reports whether it was queued.
//
// Caller must hold g.mu.
func (g *Game) queueEntryCounterKindLocked(ev *ReplacementEvent, chooser, source uuid.UUID, reason string, opts []ChoiceOption, left int) bool {
	return g.QueueChoiceForEffect(PendingChoice{
		Kind:        PendingChoiceEntryCounterKind,
		Chooser:     chooser,
		FromPlayer:  chooser,
		Count:       left,
		Source:      source,
		Reason:      reason,
		PickOptions: opts,
		replacementResume: &replacementResumeFrame{
			ev: ev,
		},
	}) != uuid.Nil
}

// settleEntryCountersByDefaultLocked gives the entry the first kind for
// each of `n` cards.
//
// Caller must hold g.mu.
func (g *Game) settleEntryCountersByDefaultLocked(ev *ReplacementEvent, kinds []string, n int) {
	if len(kinds) == 0 || n <= 0 {
		return
	}
	ev.AddCounterAtETB(kinds[0], n)
}

// ResolveEntryCounterKind answers a PendingChoiceEntryCounterKind:
// `index` is the offset into the prompt's counter kinds. One counter of
// that kind is added to the paused entry. With cards left to answer for,
// the same question is asked again with one fewer; after the last, the
// apply-loop is re-entered (CR 616.1f) and the settled entry is landed.
//
// An out-of-range index, or an option that names neither a P/T counter
// nor a keyword counter (CR 122.1b; Red and Black Legac's deathtouch or
// first strike, S8-05), is refused with the prompt still open.
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveEntryCounterKind(choiceID, chooserID uuid.UUID, index int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	idx, choice := g.findChoiceLocked(choiceID)
	if idx < 0 {
		return ErrPendingChoiceNotFound
	}
	if choice.Kind != PendingChoiceEntryCounterKind {
		return ErrInvalidParam
	}
	if choice.Chooser != chooserID {
		return ErrNotTheChooser
	}
	if index < 0 || index >= len(choice.PickOptions) {
		return ErrInvalidParam
	}
	kind := choice.PickOptions[index].Label
	if _, _, ok := ParsePTCounter(kind); !ok && !IsKeywordCounter(kind) {
		return ErrInvalidParam
	}
	frame := choice.replacementResume
	left := choice.Count
	source, reason := choice.Source, choice.Reason
	opts := append([]ChoiceOption(nil), choice.PickOptions...)
	g.dequeueChoiceLocked(idx)
	if frame == nil || frame.ev == nil {
		return ErrInvalidParam
	}
	if g.dropStaleReplacementResumeLocked(frame) {
		return nil
	}
	ev := frame.ev
	if !ev.Canceled {
		ev.AddCounterAtETB(kind, 1)
		g.EmitEvent(Event{Kind: EventOptionChosen, Actor: chooserID, CardID: ev.CardID, Label: "a " + kind + " counter"})
	}
	if left > 1 && !ev.Canceled {
		if g.queueEntryCounterKindLocked(ev, chooserID, source, reason, opts, left-1) {
			return nil
		}
		// The chooser can no longer be asked (#864): the rest take the
		// first kind.
		kinds := make([]string, 0, len(opts))
		for _, o := range opts {
			kinds = append(kinds, o.Label)
		}
		g.settleEntryCountersByDefaultLocked(ev, kinds, left-1)
	}
	return g.continueEntryAfterChoiceLocked(ev)
}
