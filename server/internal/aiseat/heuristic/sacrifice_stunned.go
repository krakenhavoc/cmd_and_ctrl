package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrifice_stunned.go is Config.SacrificeReadsStun (#9595, judged118): a
// creature with stun counters on it is priced, as a sacrifice, without
// the share of its body those counters idle.
//
// sacrificeLoss prices a sacrifice as the whole creature, untapped,
// because being tapped is a discount for this turn only. A stun counter
// is not: "If a permanent with a stun counter on it would become
// untapped, instead remove a stun counter from it" (CR 122.1d), so each
// counter is an untap step the creature stays tapped through. The
// Watcher in the Water enters tapped with nine (Nauctis preview deck,
// seed 11800301 turn 5). Priced as an untapped 9/9, it was the dearest
// creature the bot had, and Tromokratis was emerged off Xeketh, the
// commander that grants the emerge, while the stunned Watcher stayed.
//
// Only the body is idled. What its rows do (the Watcher's Tentacles)
// works while it is tapped, so the rows' utility stays in the price.

// stunIdleTurns is the horizon a body's price stands for: a creature
// stunned for this many untaps or more is no body at all in it.
const stunIdleTurns = 4

// stunnedBodyLoss is the part of whole's body (CombatValue) that stun
// stun counters idle: one untap in stunIdleTurns for each, at most all.
func (w Weights) stunnedBodyLoss(whole *protocol.CardView, stun int) float64 {
	if whole == nil || stun <= 0 || !isCreature(whole) {
		return 0
	}
	return w.CombatValue(whole) * float64(min(stun, stunIdleTurns)) / stunIdleTurns
}
