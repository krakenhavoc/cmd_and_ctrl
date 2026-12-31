package game

import "github.com/google/uuid"

// greatest_artifact_footprint_10049.go — #10049: the trigger-order check's
// reading of Padeem, Consul of Innovation's intervening "if" ("if you
// control the artifact with the greatest mana value or tied for the
// greatest mana value"). It was a FootprintCondBoard, a read of the whole
// battlefield, so Thopter Spy Network's upkeep Thopter beside Padeem's draw
// (trig154's audit, 154204 T9) asked, though a mana value 0 Thopter can't
// take the greatest mana value from anyone.
//
// FootprintCondGreatestArtifact is narrower: the artifacts on the
// battlefield, any player's, their mana values and controllers, read
// through the layers as the item resolves. Another item changes the answer
// only if it can change one of those artifacts, or puts onto the
// battlefield an artifact that could top the greatest mana value, or tie it
// under the reading item's controller while that player ties nothing now.
// A token whose mana value isn't known, any entry while there are no
// artifacts at all, and a card put onto the battlefield are read as able
// to. A pump until end of turn changes no mana value or card type (CR
// 613.4c), so an item that is only pumps and conditions is read past unless
// it pumps an artifact or an object the check can't find.

// FootprintCondGreatestArtifact: whether the item's controller controls the
// artifact with the greatest mana value, or one tied for it, among every
// artifact on the battlefield (Padeem, Consul of Innovation, #10049).
const FootprintCondGreatestArtifact FootprintCond = "greatest_artifact"

// greatestArtifactLocked is the greatest mana value among the artifacts on
// the battlefield, whether there is one, and whether p controls one with
// that mana value.
//
// Caller must hold g.mu.
func (g *Game) greatestArtifactLocked(p uuid.UUID) (best int, found, ties bool) {
	if g.Battlefield == nil {
		return 0, false, false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !c.IsArtifact() {
			continue
		}
		mv := c.ManaValue()
		switch {
		case !found || mv > best:
			best, found, ties = mv, true, c.Controller == p
		case mv == best && c.Controller == p:
			ties = true
		}
	}
	return best, found, ties
}

// changesGreatestArtifactLocked reports whether a can change what an item
// reading FootprintCondGreatestArtifact for p sees.
//
// Caller must hold g.mu.
func (g *Game) changesGreatestArtifactLocked(a *triggerAccess, p uuid.UUID, statics func() layerStatics) bool {
	if a.grantsTypes || a.rules || a.pumpRules {
		return true
	}
	best, found, ties := g.greatestArtifactLocked(p)
	var typesChange *boardTypeChange
	cardTypes := func() bool {
		if typesChange == nil {
			v := g.boardTypeChangesLocked()
			typesChange = &v
		}
		return typesChange.cardTypes
	}
	joins := func(e footprintEntry) bool {
		if !e.mayBeArtifact(cardTypes()) {
			return false
		}
		if !e.manaValueKnown || !found || cardTypes() {
			return true
		}
		return e.manaValue > best || (e.manaValue == best && e.controller == p && !ties)
	}
	if !pumpsAndConditionsOnly(a) {
		return g.countMayChangeLocked(a, statics, true, joins)
	}
	for id := range a.pumped {
		if c, ok := g.LookupCardForEffect(id); !ok || c.IsArtifact() {
			return true
		}
	}
	rest := *a
	rest.pumped = nil
	rest.writes = map[uuid.UUID]bool{}
	for id := range a.writes {
		if !a.pumped[id] {
			rest.writes[id] = true
		}
	}
	return g.countMayChangeLocked(&rest, statics, true, joins)
}
