package game

import "strings"

// name_condition_footprint.go — Guardian Project's intervening "if",
// read for the trigger-order check (#9901): "if it doesn't have the same
// name as another creature you control or a creature card in your
// graveyard". It was a FootprintCondBoard, which conflicts with any draw
// while a static reads a hand and with any token. The condition reads
// names only: of the creature that entered, of the other creatures its
// controller controls, and of the creature cards in their graveyard.

// FootprintCondEnteredNameUnshared: the creature whose entry triggered the
// item doesn't share a name with another creature the item's controller
// controls or with a creature card in their graveyard (CR 603.4, read
// again as the item resolves). Refused when the trigger names no entered
// object, or the entered permanent has no spelled name.
const FootprintCondEnteredNameUnshared FootprintCond = "entered_name_unshared"

// addEnteredNameReadLocked reads a FootprintCondEnteredNameUnshared step
// into a.
//
// Caller must hold g.mu.
func (g *Game) addEnteredNameReadLocked(a *triggerAccess, t *StackItem) bool {
	if t.Trigger == nil || t.Trigger.Object == nil {
		return false
	}
	obj := t.Trigger.Object
	entered := Card{Name: obj.Name}
	if c, ok := g.LookupCardForEffect(obj.ID); ok && c.ObjectEpoch == obj.Epoch {
		if z := g.findCardZoneLocked(obj.ID); z != nil && z.Kind == ZoneBattlefield {
			// Not a read of the object: only its name is read, and
			// nameConditionSees takes any change to a permanent beyond a
			// pump or a combat keyword to change it.
			entered = c
		}
	}
	if strings.TrimSpace(entered.Name) == "" || !HasAName(entered) {
		return false
	}
	a.nameReads = true
	a.nameEntered = entered
	return true
}

// nameConditionSees reports whether what a does can change b's
// FootprintCondEnteredNameUnshared answer: it changes a permanent (a copy
// or a death can change a name on the battlefield or put a card into a
// graveyard) unless it only pumps or grants combat keywords, it changes the rules, it moves a card
// between zones (a mill, a death, an exile from a graveyard), it moves
// control of a permanent, or it puts a permanent onto the battlefield
// under b's controller that might share the entered creature's name: a
// card, a token the footprint doesn't name, or a token with that name. A
// draw, a life change, a token of another name or a permanent entering
// under another player changes neither set.
func nameConditionSees(a *triggerAccess, b *triggerAccess) bool {
	if a.rules || a.pumpRules {
		return true
	}
	if len(a.writes) > 0 && !pumpOrKeywordOnly(a) {
		return true
	}
	if a.nonTokenZoneMove || a.emits[EventLTB] || a.emits[EventMill] || a.emits[EventControlChanged] {
		return true
	}
	if (a.emits[EventETB] || a.emits[EventTokenCreated]) && len(a.entries) == 0 {
		return true
	}
	for _, e := range a.entries {
		if e.controller != b.controller {
			continue
		}
		if !e.token || strings.TrimSpace(e.name) == "" || NamesShared(Card{Name: e.name}, b.nameEntered) {
			return true
		}
	}
	return false
}

// pumpOrKeywordOnly reports an item whose every step is a positive pump
// (pumpOnlySteps) or a grant of combat keywords to its controller's
// creatures (FootprintKeywordsOnYourCreatures, combatOnlyKeywords): it
// changes no name, and kills and moves nothing (Rumbleweed, #9903).
func pumpOrKeywordOnly(a *triggerAccess) bool {
	if len(a.steps) == 0 || len(a.countersOn) > 0 {
		return false
	}
	for _, s := range a.steps {
		if !pumpOnlySteps[s.Kind] && s.Kind != FootprintKeywordsOnYourCreatures {
			return false
		}
	}
	return true
}
