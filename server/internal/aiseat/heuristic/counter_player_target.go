package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_player_target.go is Config.CounterPlayerTargetByHarm (#8571):
// a spell whose claim on the bot is a player target, and which declares
// nothing it does to anyone, is priced as a counter target like any other
// spell of its mana value, not at the flat CounterValue.
//
// counterThreatOf adds CounterValue for each player target that is the
// bot, whatever the spell does to it. Seed 9800105 (judged98, game
// fd7d0ae5), turn 11: seat 3 cast Gitaxian Probe naming esper-control,
// and Negate went at it for +3.00, a card and two mana to deny a look at
// the hand and a cantrip.
//
// A spell that declares nothing is not read as harmless: hundreds of
// catalog rows that target a player (Mind Rake, Mindstab, Mind Shatter)
// declare no purpose though they make it discard. So the spell must
// declare what it does, and that must be its caster's draw alone, as
// Peek and Gitaxian Probe declare (Draws, with Answers value). Burn and
// discard at the bot declare their harm (Lightning Bolt's damage, a
// target entry's discards) and keep CounterValue. So does a cantrip that
// answers something: Abeyance ("restrict") and Leadership Vacuum
// ("remove") draw a card too, and what they do to the player they name has
// no amount to declare.

// harmlessPlayerTarget reports whether spell c, cast as stack item it,
// is a nonpermanent spell whose declared purposes, for the way it was
// cast, are its controller's draws and nothing else, so a player target
// of it claims nothing the bot can price.
func harmlessPlayerTarget(c *protocol.CardView, it *protocol.StackItemView) bool {
	if isCreature(c) || isPermanentSpell(c) {
		return false
	}
	ps := stackItemPurposes(c, it)
	if len(ps) == 0 {
		return false
	}
	for _, p := range ps {
		q := *p
		if q.Answers != nil && !q.AnswersNothing() {
			return false
		}
		if q.Draws <= 0 && !q.DrawsIsX {
			return false
		}
		q.Draws, q.DrawsIsX = 0, false
		if q.Priced() {
			return false
		}
	}
	return true
}
