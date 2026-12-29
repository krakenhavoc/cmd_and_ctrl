package game

import "github.com/google/uuid"

// induced_own_death_9121.go — a "When this dies" row of a permanent the
// batch itself takes off the battlefield, read as one more item of the
// batch (#9121, beside #8152's draw watchers and #8553's gain watchers).
//
// A blitzed creature's granted "When this creature dies, draw a card"
// (BlitzDrawGrant, CR 702.152a) watches its own sacrifice at the next end
// step. Before this, the reactor rule saw a row watching a permanent the
// batch writes leave the battlefield, and every blitz end step with another
// trigger asked. Beside God-Pharaoh's Statue's drain the order can't show:
// the sacrifice makes the draw trigger, which goes on the stack above the
// items still waiting, and a draw that commutes with each of them gives the
// same game wherever it lands.
//
// So the row's item, built the way the harvester builds it, is read as an
// item of the batch and held to the same test as every other: it must
// commute with all of them, and what it does (a draw) feeds the draw
// watchers' induced items after it. Its object dies at most once (CR 400.7:
// what comes back is a new object), so it is read once.
//
// The row qualifies only when the check can read it whole:
//
//   - it fires only on its own death (tokenRowOnlyOwnDeath), with no "you
//     may", no target, no mode, no Build and no intervening "if", and
//     declares a plain footprint;
//   - its permanent is one an item of the batch writes (a permanent no item
//     touches is ownDeathSetAsideLocked's question, and keeps its answer);
//   - no item puts anything onto the battlefield or changes control: a
//     permanent that returns is a new object with the row again, and a
//     controller who changes before the death changes who the item is for
//     (CR 603.3a);
//   - its item emits no departure or entry of its own, which would trigger
//     watchers again.
//
// Anything else keeps the reactor rule's prompt.
//
// Caller must hold g.mu.
func (g *Game) inducedOwnDeathItemsLocked(accs []triggerAccess) ([]*StackItem, []triggerAccess, map[inducedRow]bool) {
	if g.Battlefield == nil {
		return nil, nil, nil
	}
	written := map[uuid.UUID]bool{}
	for i := range accs {
		a := &accs[i]
		if a.emits[EventETB] || a.emits[EventControlChanged] || a.returned != uuid.Nil {
			return nil, nil, nil
		}
		for id := range a.writes {
			written[id] = true
		}
	}
	if len(written) == 0 {
		return nil, nil, nil
	}
	var items []*StackItem
	var out []triggerAccess
	var rows map[inducedRow]bool
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !written[c.InstanceID] {
			continue
		}
		for _, t := range triggersOf(c) {
			if !tokenRowOnlyOwnDeath(&t) || t.OptionalPrompt != nil || t.Targets != nil || t.TargetsFrom != nil ||
				t.TargetsFromReadsBoard || t.Modes != nil || t.Build != nil || len(t.Footprint) == 0 {
				continue
			}
			plain := true
			for _, s := range t.Footprint {
				if s.Kind == FootprintCondition || s.Kind == FootprintMayPayMana || s.Kind == FootprintPayEnergy {
					plain = false
				}
			}
			if !plain || triggeredAbilityRefFor(t) == nil {
				continue
			}
			ev := Event{Kind: EventLTB, CardID: c.InstanceID, NewZone: ZoneGraveyard}
			// The item the harvester would build (buildTriggerItemBodyLocked).
			item := g.buildTriggerItemBodyLocked(t, ev, *c, c.Effective())
			if item == nil {
				continue
			}
			item.Trigger = &TriggerContext{Event: ev}
			a, described := g.triggerAccessLocked(item)
			if !described || a.optional || a.emits[EventLTB] || a.emits[EventETB] || a.emits[EventControlChanged] {
				continue
			}
			a.source = c.InstanceID
			items = append(items, item)
			out = append(out, a)
			if rows == nil {
				rows = map[inducedRow]bool{}
			}
			rows[inducedRow{c.InstanceID, t.Key}] = true
		}
	}
	return items, out, rows
}
