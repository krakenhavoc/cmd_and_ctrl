package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order.go — the order the bot puts its own simultaneous
// triggers on the stack (CR 603.3b, #6676).
//
// The rules below moved to protocol/trigger_order_suggest.go (#6689), so
// a player's ordering prompt arrives pre-sorted by the same ones; this
// file prices the bot's answer with them.
//
// Until this file every ordering scored 0.5 and the declared order won,
// so the bot drew before it scried (Tatyova's landfall draw ahead of
// Temple of Mystery's scry), and at 1 life it took City of Brass's 1
// damage before Y'shtola's 2 life. The engine already orders a batch
// itself when nothing in it can change what another does (#2884,
// trigger_independence.go), so a prompt the bot sees is one where the
// order may matter.
//
// The answer lists the triggers in RESOLUTION order, first resolves
// first (Game.ResolveTriggerOrder): the last one put on the stack is the
// first to resolve, and the answer already says it the player's way
// round. Each trigger is read from what the table can see: its source's
// ability row (matched by label, for the declared purpose), its label
// ("Tatyova — gain 1 life and draw a card (landfall)"), and the printed
// effect clause after the trigger condition when the view carries one
// (StackItemView.AbilityText; a pending trigger's is usually empty). An
// ordering's price is the sum, over every pair, of how much the earlier
// one should resolve first:
//
//   - a token or creature maker before what counts the board or pumps
//     the team until end of turn (the new bodies are counted or pumped);
//   - +1/+1 counters before what reads a creature's power, and before
//     what proliferates or doubles them or counts the creatures with one
//     (#6863; evolve is a counter maker);
//   - a draw before a discard ("you may discard", a loot's second half)
//     and before "put a land from your hand" or "put a creature card from
//     your hand onto the battlefield" (the new card may be one), and such
//     a put is itself a creature maker (#6864);
//   - a scry or surveil before a draw (the draw takes the kept card), and
//     "reveal the top card of your library and put it into your hand" is
//     a draw (#6864);
//   - life gain before life the bot loses or damage dealt to it, by far
//     when the loss would otherwise take it to 0, and before what reads
//     its life total;
//   - what destroys or sacrifices before what counts the creatures that
//     died this turn;
//   - a trigger that copies its controller's other triggered abilities
//     before the ones it would copy (#6862, Ulalek, Fused Atrocity).
//
// Nothing here changes what any trigger does, only which resolves
// first, so a batch it cannot read keeps the declared order.

// triggerOrderValue prices one answer to a trigger_order prompt: 0.5 for
// the declared order, more for an order that resolves producers before
// what reads them. ok is false when the Config does not price it.
func (p *Policy) triggerOrderValue(st *state, order []string) (float64, string, bool) {
	if !p.cfg.OrderTriggers || st.view == nil || len(order) < 2 {
		return 0, "", false
	}
	traits := make([]protocol.TriggerTraits, len(order))
	known := false
	for i, id := range order {
		t, ok := st.pendingTriggerTraits(id)
		if ok && p.cfg.StarTriggerOrder && st.seat != nil {
			// #9686: at a Star table, the hit that wins the game first
			// and the one that hands it to another seat last.
			protocol.StarDepartureTraits(st.view, st.seat.ID, protocol.TriggerOptionTakesOut(st.view, id), &t)
		}
		traits[i] = t
		known = known || ok
	}
	if !known {
		return 0, "", false
	}
	score := protocol.TriggerOrderScore(traits, st.myLife())
	// Bounded, so an ordering never outbids an answer of another kind,
	// and a tie (score 0) keeps the declared order, the first offered.
	v := protocol.TriggerOrderValue(score)
	if score > 0 {
		return v, "order triggers: producers before what reads them", true
	}
	return v, "declared order", true
}

// pendingTriggerTraits reads the pending trigger id: its source's ability
// row with the same label (declared purpose), and its label and printed
// effect text. ok is false when the trigger is not in the view.
func (st *state) pendingTriggerTraits(id string) (protocol.TriggerTraits, bool) {
	m := st.triggerTraits
	if m == nil || m.view != st.view || m.seat != st.seat {
		m = &triggerTraitsMemo{view: st.view, seat: st.seat, byID: map[string]pendingTraits{}}
		st.triggerTraits = m
	}
	if got, ok := m.byID[id]; ok {
		return got.traits, got.ok
	}
	t, ok := st.readPendingTriggerTraits(id)
	m.byID[id] = pendingTraits{t, ok}
	return t, ok
}

// triggerTraitsMemo is pendingTriggerTraits' answers for one view and
// seat: a state priced over a changed view or seat reads afresh.
type triggerTraitsMemo struct {
	view *protocol.GameView
	seat *protocol.PlayerView
	byID map[string]pendingTraits
}

// pendingTraits is one pendingTriggerTraits answer, memoized.
type pendingTraits struct {
	traits protocol.TriggerTraits
	ok     bool
}

// readPendingTriggerTraits is pendingTriggerTraits unmemoized. Nothing it
// reads changes during a decision.
func (st *state) readPendingTriggerTraits(id string) (protocol.TriggerTraits, bool) {
	for i := range st.view.PendingTriggers {
		if item := &st.view.PendingTriggers[i]; item.ID == id {
			t := protocol.TriggerTraitsOf(item, st.pendingTriggerPurpose(item))
			if st.seat != nil {
				t.Graveyard = protocol.ZoneSize(&st.seat.Graveyard)
				t.HandEmpty = protocol.ZoneSize(&st.seat.Hand) == 0
			}
			if st.myTurn {
				t.OnOwnUpkeep()
			}
			return t, true
		}
	}
	return protocol.TriggerTraits{}, false
}

// pendingTriggerPurpose is the declared purpose of the ability row on the
// trigger's source whose label is the trigger's, or nil.
func (st *state) pendingTriggerPurpose(item *protocol.StackItemView) *protocol.PurposeView {
	src := st.bf[item.SourceCardID]
	if src == nil {
		src = st.graveyard[item.SourceCardID]
	}
	if src == nil {
		src = st.mine[item.SourceCardID]
	}
	if src == nil {
		return nil
	}
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind == "triggered" && r.Label == item.Label {
			return r.Purpose
		}
	}
	return nil
}
