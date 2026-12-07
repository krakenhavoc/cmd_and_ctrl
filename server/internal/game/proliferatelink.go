package game

import "github.com/google/uuid"

// proliferatelink.go — Phyrexian Seedling (a Mystery Booster 2 playtest
// card; S82 GAP6, #5465):
//
//	"Proliferatelink (Damage dealt by this creature also causes you to
//	 proliferate that many times. You proliferate before checking for lethal
//	 damage on creatures.)"
//
// Lifelink's shape (CR 702.15b) with a proliferate in place of the life
// gain: the source's controller proliferates once per point of damage it
// dealt, after the damage has landed, through the proliferate keyword
// action (so "proliferate twice instead" doubles each). The keyword rides
// the damage tail's result traits (DamageResultSource.Proliferatelink), read
// off the source as the damage is dealt, or as it last existed (CR 608.2h),
// and off a combat damage frame for an assignment answered later.
//
// "Before checking for lethal damage": the proliferate's prompts are asked
// before the next state-based action check (CR 704.3). Inside a resolution
// the open resolution already holds that check; combat damage is a
// turn-based action (CR 510.2), so holdForProliferateLinkLocked holds it
// while a proliferate prompt is open outside a resolution, and the check
// runs once the last one is answered.

// KeywordProliferatelink is the canonical token for proliferatelink.
const KeywordProliferatelink = "proliferatelink"

// proliferateLinkLocked makes the damage source's controller proliferate
// `amount` times for damage a source with proliferatelink dealt. Zero or
// prevented damage proliferates nothing.
//
// Caller must hold g.mu.
func (g *Game) proliferateLinkLocked(t *damageTail, sourceID uuid.UUID, amount int) {
	if amount <= 0 || t == nil || !t.result.Proliferatelink || t.controller == uuid.Nil {
		return
	}
	if _, err := g.runKeywordActionLocked(&ReplacementEvent{
		Kind:               RepEventKeywordAction,
		Actor:              t.controller,
		Source:             sourceID,
		KeywordAction:      KeywordActionProliferate,
		KeywordActionCount: amount,
		keywordAction:      &keywordActionTail{ask: true},
	}); err != nil {
		g.EmitEvent(Event{Kind: EventEffectError, ErrorMsg: "proliferatelink: " + err.Error()})
	}
}

// holdForProliferateLinkLocked reports whether a proliferate prompt is open
// while no resolution is: the one way one is asked outside a resolution is
// proliferatelink on combat damage, and its proliferates come before the
// check for lethal damage.
//
// Caller must hold g.mu.
func (g *Game) holdForProliferateLinkLocked() bool {
	if g.resolutionOpen {
		return false
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceProliferate {
			return true
		}
	}
	return false
}
