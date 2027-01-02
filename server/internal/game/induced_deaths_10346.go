package game

import "github.com/google/uuid"

// induced_deaths_10346.go — #10346 row 6 (trig201's audit, 201007 T4):
// Bastion of Remembrance beside Mulldrifter's evoke sacrifice and its draw
// asked "Bastion of Remembrance watches permanents leaving the battlefield".
// The sacrifice kills a creature Bastion's controller controls, so
// Bastion's drain goes on the stack above the items still waiting, and
// where it lands depends on the order. A drain beside a draw gives the same
// game wherever it lands.
//
// So a described "whenever a creature you control dies" row (or an
// opponent's), whose filter says whose creatures it sees
// (LeaveWatch.YourControlOnly or OpponentsOnly), is read as #9791 reads an
// entry watcher: one item for each creature the batch names as leaving that
// the filter may see, held to the same test as every other item. Each
// creature dies at most once (CR 400.7), so a creature two items name is
// counted once. The count is an upper bound: a named creature that ends up
// exiled instead (a finality counter, a replacement) makes no item, and
// those are read apart (the reactor rule's replacements).
//
// It reads only when the check can read the whole batch:
//
//   - every item names each creature it can take off the battlefield
//     (creatureLeaverUnknown is false for all), and none puts a permanent
//     onto the battlefield, changes control or changes the rules;
//   - the row watches only EventLTB, sees only creatures dying, declares
//     whose, and has no "you may", target, mode, Build, state, zone or
//     intervening "if", with a plain footprint;
//   - no item writes the row's permanent (it could leave or change first);
//   - its item doesn't read or write the creature that died, and emits no
//     departure, entry or zone move of its own, which would trigger
//     watchers again.
//
// Anything else keeps the reactor rule's prompt.
//
// Caller must hold g.mu.
func (g *Game) inducedDeathItemsLocked(accs []triggerAccess) ([]*StackItem, []triggerAccess, map[inducedRow]bool) {
	if g.Battlefield == nil {
		return nil, nil, nil
	}
	var leavers []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for i := range accs {
		a := &accs[i]
		if a.creatureLeaverUnknown || a.emits[EventETB] || a.emits[EventControlChanged] || len(a.entries) > 0 || a.rules || a.returned != uuid.Nil {
			return nil, nil, nil
		}
		for _, id := range a.creatureLeavers {
			if !seen[id] {
				seen[id] = true
				leavers = append(leavers, id)
			}
		}
	}
	if len(leavers) == 0 {
		return nil, nil, nil
	}
	var items []*StackItem
	var out []triggerAccess
	var rows map[inducedRow]bool
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		for _, t := range triggersOf(c) {
			w := t.LeaveWatch
			if len(t.Watches) != 1 || t.Watches[0] != EventLTB || !w.Creature || !w.DiesOnly || w.YourControlOnly == w.OpponentsOnly ||
				t.Enters || t.State != "" || t.StateWatch != nil || t.OptionalPrompt != nil || t.Targets != nil || t.TargetsFrom != nil ||
				t.TargetsFromReadsBoard || t.Modes != nil || t.Build != nil || len(t.Footprint) == 0 || len(t.Zones) > 0 {
				continue
			}
			plain := true
			for _, s := range t.Footprint {
				if s.Kind == FootprintCondition || s.Kind == FootprintMayPayMana || s.Kind == FootprintPayEnergy {
					plain = false
				}
			}
			ref := triggeredAbilityRefFor(t)
			if !plain || ref == nil {
				continue
			}
			var seenBy []uuid.UUID
			for _, id := range leavers {
				l, ok := g.LookupCardForEffect(id)
				if !ok {
					return nil, nil, nil
				}
				if w.Subtype != "" && !l.HasSubtype(w.Subtype) && c.TextSubtype(w.Subtype) == w.Subtype && !g.boardTypeChangesLocked().any() {
					continue
				}
				mine := !g.IsOpponent(c.Controller, l.Controller)
				if w.YourControlOnly && l.Controller != c.Controller || w.OpponentsOnly && mine {
					continue
				}
				seenBy = append(seenBy, id)
			}
			if len(seenBy) == 0 {
				continue
			}
			if len(seenBy) > inducedEntryCap {
				return nil, nil, nil
			}
			for j := range accs {
				if accs[j].writes[c.InstanceID] {
					return nil, nil, nil
				}
			}
			for _, id := range seenBy {
				// The item the harvester would build
				// (buildTriggerItemBodyLocked), for the creature that died.
				item := NewTriggeredItem(c, t.Key)
				item.Body, item.Params.Ability = CatalogTriggeredBodyKey, ref
				item.Trigger = &TriggerContext{Event: Event{Kind: EventLTB, Actor: c.Controller, CardID: id, OldZone: ZoneBattlefield, NewZone: ZoneGraveyard}}
				item.GrantedBy = triggerGrantor(t, c)
				a, described := g.triggerAccessLocked(item)
				if !described || a.optional || a.ownReads || a.reads[id] || a.writes[id] ||
					a.emits[EventETB] || a.emits[EventZoneMove] || a.emits[EventLTB] || len(a.entries) > 0 || a.rules {
					return nil, nil, nil
				}
				a.source = c.InstanceID
				items = append(items, item)
				out = append(out, a)
			}
			if rows == nil {
				rows = map[inducedRow]bool{}
			}
			rows[inducedRow{c.InstanceID, t.Key}] = true
		}
	}
	return items, out, rows
}
