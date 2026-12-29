package game

// once_each_turn_footprint.go — #9977: a row whose action is "Do this only
// once each turn" (CR 603.2h) declares the tally it reads and writes
// (FootprintCondOnceEachTurn). The tally is per object and per row
// (Game.InstructionDoneThisTurn), so two items of one row of one object
// tie on it: whichever resolves first takes the turn's action and the
// other does nothing, and their amounts can differ (Nykthos Paragon after
// two gains of different sizes).

// onceEachTurnTie reports the first item with a FootprintCondOnceEachTurn
// step that another item of the batch shares its tally with (the same row,
// by stack label, of the same source object under the same controller) and
// can differ from: their triggering events carry different amounts, or
// either reads something else of its own event. Two that are the same
// take the same action whichever resolves first. A new item of the row is
// put on the stack only by an event the row watches, which the reactor
// rule reads.
func onceEachTurnTie(items []*StackItem, accs []triggerAccess) (int, bool) {
	for i := range accs {
		if !accs[i].onceEachTurn {
			continue
		}
		t := items[i]
		for j, o := range items {
			if j == i || o.SourceCardID != t.SourceCardID || o.SourceEpoch != t.SourceEpoch ||
				o.Label != t.Label || o.Controller != t.Controller {
				continue
			}
			if accs[i].ownReads || accs[j].ownReads || eventAmount(t) != eventAmount(o) {
				return i, true
			}
		}
	}
	return 0, false
}

// eventAmount is an item's triggering event's Amount, or -1 with none.
func eventAmount(t *StackItem) int {
	if t.Trigger == nil {
		return -1
	}
	return t.Trigger.Event.Amount
}
