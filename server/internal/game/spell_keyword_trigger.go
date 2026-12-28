package game

import (
	"strings"

	"github.com/google/uuid"
)

// spell_keyword_trigger.go — "whenever you cast a spell with cascade".
//
// A keyword that is a cast trigger reaches a spell three ways, and the spell
// has the keyword in each: it prints it (Bloodbraid Elf), a static ability
// gives it ("the first spell you cast each turn has cascade", Maelstrom
// Nexus), or a resolved ability gave it to the next spell cast (TARDIS). The
// engine carries the last two as a trigger of the permanent that grants it
// and as a delayed trigger, so "a spell with cascade" is asked of all three.

// CastSpellHasKeywordTriggerForEffect reports whether the spell `ev` (an
// EventCast) announces has the cast-trigger keyword `keyword`, printed or
// granted, as it was cast. A permanent that grants the keyword does not have
// it, so its own granting row says nothing about it as a spell.
//
// A delayed grant is known by its body, registered under "<keyword>/…". The
// triggers of the event itself read this while the harvest is still under way,
// before the matching delayed triggers are taken off the queue.
//
// Caller must hold g.mu.
func (g *Game) CastSpellHasKeywordTriggerForEffect(ev Event, keyword string) bool {
	if ev.Kind != EventCast || ev.CardID == uuid.Nil || keyword == "" {
		return false
	}
	// has reports whether `source` has a live row for the keyword that this
	// cast sets off: the spell's own when fromStack, a granting one otherwise.
	has := func(source *Card, rows []TriggeredAbility, fromStack bool) bool {
		for _, t := range rows {
			if t.Keyword != keyword || t.FromStack != fromStack || !triggerWatches(t.Watches, ev.Kind) {
				continue
			}
			if t.AppliesTo == nil || t.AppliesTo(ev, source, source.Effective(), g) {
				return true
			}
		}
		return false
	}
	if g.Stack != nil {
		for i := range g.Stack.Cards {
			if c := &g.Stack.Cards[i]; c.InstanceID == ev.CardID {
				if has(c, append(triggersOf(c), perpetualFromStackTriggersOf(c)...), true) {
					return true
				}
				break
			}
		}
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if has(c, triggersOf(c), false) {
				return true
			}
		}
	}
	granted := false
	g.forEachCommandSourceLocked(func(src *Card) bool {
		granted = has(src, triggersOf(src), false)
		return !granted
	})
	if granted {
		return true
	}
	for _, dt := range g.DelayedTriggers {
		if dt == nil || dt.Until || !strings.HasPrefix(dt.Body.key, keyword+"/") {
			continue
		}
		if _, matched := dt.matchEventLocked(ev, g); matched {
			return true
		}
	}
	return false
}
