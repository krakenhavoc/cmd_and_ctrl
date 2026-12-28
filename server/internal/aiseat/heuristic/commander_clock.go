package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// commander_clock.go is Config.PriceCommanderClock (#6719, owner decision
// 2026-12-22): an opposing commander that has already dealt the bot combat
// damage is priced, as a removal target, by how many more hits kill.
//
// #2679's cap prices a commander's removal at its tax and one turn of its
// body, because it comes back. RemovalByThreat lifts the cap when the next
// hit is the bot's 21st point (CR 903.10a). One hit short of that the cap
// applied in full, so a commander two hits from killing the bot was worth
// no more than one that had never connected.
//
// With the switch on, the part of the commander's price above the cap is
// counted in the share 1/N, where N is the hits left: half at two, a third
// at three, nothing beyond commanderClockHits. The damage must already
// have begun: every big commander is a few hits from 21, and an unstarted
// clock says nothing about whom it attacks.
//
// An Equipment or Aura on a clocked commander that has shroud or hexproof
// is priced with a share of that commander too: while it is there the bot
// cannot answer the clock (judged-719e8ad8-868-s3, Lightning Greaves on an
// 8-power Adeline with 12 damage dealt).

const (
	// commanderClockHits is the longest clock that is priced.
	commanderClockHits = 3
	// clockShieldShare is the share of a clocked commander's removal
	// price that what shields it is worth: it answers nothing by itself.
	clockShieldShare = 0.25
)

// commanderDamageLimit is the commander damage that loses the game.
func (st *state) commanderDamageLimit() int {
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		return s.CommanderDamage
	}
	return 21
}

// commanderClock is how many more hits of opposing commander c kill the
// bot by commander damage, when it has already dealt some and at most
// commanderClockHits are left; 0 otherwise.
func (st *state) commanderClock(cfg Config, c *protocol.CardView) int {
	if !cfg.RemovalByThreat || !cfg.PriceCommanderClock || c == nil || !c.IsCommander || c.Controller == st.me || st.seat == nil || !isCreature(c) {
		return 0
	}
	dealt, power := st.seat.CommanderDamage[c.InstanceID], st.cmdrHit(c, 0)
	if dealt <= 0 || power <= 0 {
		return 0
	}
	hits := (max(st.commanderDamageLimit()-dealt, 1) + power - 1) / power
	if hits > commanderClockHits {
		return 0
	}
	return hits
}

// clockedRemovalValue adds to capped, the commander's price under #2679's
// cap, its clock's share of what the cap takes off full.
func (st *state) clockedRemovalValue(cfg Config, c *protocol.CardView, capped, full float64) float64 {
	hits := st.commanderClock(cfg, c)
	if hits == 0 || full <= capped {
		return capped
	}
	return capped + (full-capped)/float64(hits)
}

// clockShield is what opposing attachment c adds to its own removal price
// by keeping the bot from targeting the clocked commander it is on.
func (st *state) clockShield(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceCommanderClock || c.AttachedTo == nil || c.Controller == st.me {
		return 0
	}
	host := st.bf[c.AttachedTo.ID]
	if host == nil || host.Controller != c.Controller || st.commanderClock(cfg, host) == 0 ||
		!hasKeyword(host, "shroud") && !hasKeyword(host, "hexproof") {
		return 0
	}
	return clockShieldShare * st.permanentValue(host)
}
