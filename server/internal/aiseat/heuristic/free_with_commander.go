package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_with_commander.go is Config.CommanderFreesHolds (#7974): no mana is
// kept open for a spell the bot's commander makes free, against a line
// that casts the commander.
//
// Flawless Maneuver costs {2}{W}, or nothing while its caster controls a
// commander, and the view offers the free cost only then. In
// judged-ad052ef7-1252-s3 the bot had five lands, Adeline in the command
// zone and the Maneuver in hand. HoldUpMana kept three mana for the
// Maneuver and passed. Cast, Adeline leaves the Maneuver free.
//
// The card declares free_with_commander. For a line that casts the bot's
// commander, holdUp drops such a card from its hold cards. The model
// prices every shield by the same save, and serves a wipe or an attack
// with one card, so a free shield also stands in for the other shields in
// hand (Teferi's Protection there), unless an opponent can attack for the
// bot's life: Teferi's Protection stops that and the Maneuver does not.
// An attack bounce (Aetherize) is no such shield and keeps its hold. A
// commander the bot already controls frees the same cards.

// withoutCommanderFreed is holds less what a commander makes free: one the
// bot controls, or one the line (indices into moves) casts.
func (p *Policy) withoutCommanderFreed(st *state, moves []legal.Move, line []int, holds []holdCard) []holdCard {
	if !p.cfg.CommanderFreesHolds ||
		!st.controlsCommander() && !slices.ContainsFunc(line, func(i int) bool { return st.castsCommander(moves[i]) }) {
		return holds
	}
	freed := func(c *protocol.CardView) bool { return c.Purpose != nil && c.Purpose.FreeWithCommander }
	shield := slices.ContainsFunc(holds, func(h holdCard) bool { return h.kind == holdShield && freed(h.card) }) &&
		!p.lethalAttackReach(st)
	return slices.DeleteFunc(holds, func(h holdCard) bool {
		return freed(h.card) || shield && h.kind == holdShield && h.card.Purpose.Declares("survive")
	})
}

// controlsCommander reports whether the bot controls a commander, its own
// or another player's.
func (st *state) controlsCommander() bool {
	for _, c := range st.bfCards() {
		if c.Controller == st.me && c.IsCommander {
			return true
		}
	}
	return false
}

// castsCommander reports whether m casts a commander the bot owns.
func (st *state) castsCommander(m legal.Move) bool {
	if m.Kind != legal.KindCast {
		return false
	}
	card := st.castSource(decode[castParams](m.Params).InstanceID)
	return card != nil && card.IsCommander && isPermanentSpell(card)
}
