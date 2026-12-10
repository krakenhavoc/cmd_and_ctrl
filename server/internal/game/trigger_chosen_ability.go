package game

import "github.com/google/uuid"

// trigger_chosen_ability.go — "Choose a triggered ability of target
// permanent. It triggers. You control that ability." (Trigger Happy; S82
// seam S10-18, owner answer Q27 (a), #6479).
//
// The printed text names no trigger event, so the owner's adopted reading
// (docs/rulings/un-readings.md, Q27) settles it: the chosen ability triggers
// as though its event had happened with no event objects. Words that refer
// to the event ("that creature", "that player", "that much") refer to
// nothing and count as 0, which is what an item with no trigger context
// already reads (TriggerContext.Fired is false). An intervening "if" is
// checked as usual (CR 603.4): when it triggers, through the row's declared
// condition (CatalogTriggerInterveningIf), and again as it resolves, inside
// its Effect. Delayed and reflexive triggers are not abilities of the
// permanent, so they are never offered: the list is the permanent's own
// triggered rows (triggersOf: printed, granted, keyword-derived and lent).
//
// "You control that ability" is the controller of the object the harvest is
// handed: a value copy of the permanent with its controller set to the
// chooser, so the item is built for them, they choose its modes and targets
// and "you" in its text is them (CR 603.3a is the default this replaces).
// The permanent itself is not changed. No trigger doubler applies, because
// no event caused it. The ability waits in the pending-trigger queue like any
// other and goes on the stack the next time a player would receive priority
// (CR 603.3).
//
// No route from Game to a func is added: the rows are the catalog's, read
// through triggersOf as every harvest reads them.

// choosableTriggersLocked is the permanent's triggered abilities in the order
// they are offered, or nil when it is not on the battlefield.
//
// Caller must hold g.mu.
func (g *Game) choosableTriggersLocked(permanentID uuid.UUID) (*Card, []TriggeredAbility) {
	g.RecomputeLayersIfStaleLocked()
	c := findBattlefieldCard(g, permanentID)
	if c == nil {
		return nil, nil
	}
	var out []TriggeredAbility
	for _, t := range triggersOf(c) {
		if !t.builds() || (len(t.Watches) == 0 && t.State == "") {
			continue
		}
		out = append(out, t)
	}
	return c, out
}

// TriggeredAbilityLabelsForEffect is the printed label of each triggered
// ability the permanent has, in the order TriggerChosenAbilityForEffect
// indexes them. Empty for a permanent with none, or one not on the
// battlefield.
//
// Caller must hold g.mu.
func (g *Game) TriggeredAbilityLabelsForEffect(permanentID uuid.UUID) []string {
	_, rows := g.choosableTriggersLocked(permanentID)
	out := make([]string, 0, len(rows))
	for _, t := range rows {
		label := t.Key
		if label == "" {
			label = t.Keyword
		}
		out = append(out, label)
	}
	return out
}

// TriggerChosenAbilityForEffect makes the permanent's `index`th triggered
// ability (TriggeredAbilityLabelsForEffect's order) trigger with no event,
// controlled by `controller`. Reports whether it triggered: false for a
// permanent that has left, an index out of range, or an intervening "if"
// that is false.
//
// Caller must hold g.mu in write mode.
func (g *Game) TriggerChosenAbilityForEffect(permanentID uuid.UUID, index int, controller uuid.UUID) bool {
	c, rows := g.choosableTriggersLocked(permanentID)
	if c == nil || index < 0 || index >= len(rows) || g.playerByIDLocked(controller) == nil {
		return false
	}
	t := rows[index]
	source := *c
	lki := source.Effective()
	source.Controller = controller
	if CatalogTriggerInterveningIf != nil {
		if cond := CatalogTriggerInterveningIf(t); cond != nil && !cond(g, NewTriggeredItem(&source, t.Key)) {
			return false
		}
	}
	// An ability whose target clause cannot be filled is removed (CR
	// 603.3d), as any dispatch does; it still counts as having triggered.
	g.dispatchTriggerInstanceLocked(Event{}, source, lki, t, doublerRef{})
	return true
}
