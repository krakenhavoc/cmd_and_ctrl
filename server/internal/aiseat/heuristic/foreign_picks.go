package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// foreign_picks.go is #7085's Config.PriceForeignPermanentPicks: an
// own_permanents prompt whose candidates the bot does not control.
//
// The engine queues every ChoosePermanents leg without an `Of` as kind
// own_permanents, whoever controls the candidates. Benthic Anomaly's
// second leg, "choose one of those creatures to copy", lists the
// opponents' creatures, and ownPermanentsValue priced it as giving one up
// (minus its keep value), so the bot copied the weakest: Anger over Omo,
// Queen of Vesuva (precon 54501 B, T5).
//
// With the switch, a named permanent the bot does not control is never
// priced as given up: a prompt that says it copies what it names is worth
// what the named permanents are worth (the copy is a token of the same
// card, so the best one is copied), and any other such answer keeps the
// enumerator's order, as a pick ownPermanentsValue cannot read does.

// #6764 (Config.PriceCopyPicks): Benthic Anomaly's first leg, "choose a
// creature that player controls", asks once per opponent as
// their_permanents, which nothing priced: data53 took the first creature
// listed 24 times of 24. The token's size is the chosen creatures' total and
// it copies one of them, so the best of each player's is the pick. Both legs
// now declare it (choose_destination "copy").

// choiceTheirPermanents is game.PendingChoiceTheirPermanents on the wire.
const choiceTheirPermanents = "their_permanents"

// chooseToCopy is game.ChooseToCopy on the wire.
const chooseToCopy = "copy"

// theirCopyPickValue prices one answer to another player's leg of a pick
// that copies a permanent it names. ok is false with the switch off or for
// a prompt that declares no copy.
func (p *Policy) theirCopyPickValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceCopyPicks || ch == nil || ch.ChooseDestination != chooseToCopy {
		return 0, false
	}
	return st.copiedValue(named), true
}

// namesForeign reports whether any of named is a permanent the bot does
// not control.
func (st *state) namesForeign(named []string) bool {
	for _, id := range named {
		if c := st.bf[id]; c != nil && c.Controller != st.me {
			return true
		}
	}
	return false
}

// chosenCopyValue prices an own_permanents answer whose prompt copies what
// it names. ok is false with the switch off or for any other prompt.
func (p *Policy) chosenCopyValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceForeignPermanentPicks || ch == nil || !strings.Contains(strings.ToLower(ch.Reason), "to copy") {
		return 0, false
	}
	return st.copiedValue(named), true
}

// copiedValue is what the named permanents are worth as the bot's copies.
func (st *state) copiedValue(named []string) float64 {
	var v float64
	for _, id := range named {
		c := st.bf[id]
		if c == nil {
			continue
		}
		// The copy is a new token: untapped, unharmed and nobody's
		// commander, whatever the original is (CR 707.2 copies only
		// the copiable values).
		cp := *c
		cp.Tapped, cp.DamageMarked, cp.IsCommander, cp.IsToken = false, 0, false, true
		v += st.ownPermanentKeep(&cp)
	}
	return v
}
