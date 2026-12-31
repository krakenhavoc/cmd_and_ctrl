package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_hold_rival.go is #10393: a held card with a sweep (an overloaded
// Cyclonic Rift, held by sweep_hold.go, #9818, or its single-target mode,
// held by hold_removal.go) is not let go by one opponent's stack item
// aimed at another opponent's permanent.
//
// #6691 (stack_hold.go) releases a held cast when an opponent's stack
// item targets one of its picks, because the item needs its target to be
// there: an Aura, an equip, a pump or protection on the opponent's own
// permanent, which the removal blows out. #9818 releases a held sweep the
// same way for anything it takes. An item that one opponent aims at
// another opponent's permanent is an attack between them, and answering
// it only rescues the victim. look50's seed 505001307 (round 6, seq 978):
// izzet-spellslinger held its overloaded Cyclonic Rift through the round.
// Then atraxa-superfriends' Eternal Wanderer +1 targeted gruul-counters'
// Benevolent Hydra, and the Rift went in atraxa's precombat main, tapping
// 7 mana two turns before izzet's own. It bounced 13 permanents, and
// gruul-counters replayed in its own turn before izzet untapped. With the
// overload held, the single-target Rift went at the Hydra for the same
// reason, spending the overload's card to save the Hydra into its owner's
// hand.
//
// It is kept to cards with a sweep. For other removal at a pick a rival's
// destroy or exile already takes, the stack-doom prices (stack_doom.go and
// its kin) make the same call with their own switches.
//
// The exception is an item that takes control of its target (a declared
// steal, or "gain control of" in its ability's text). The removal stops a
// rival from gaining the permanent, which is the same blowout as an Aura.
//
// It runs under the switch the release already needs
// (HoldRemovalThroughStack).

// rivalItemIsNoReason reports whether opponent stack item it, aimed at the
// permanent id, is one opponent's play at another opponent's permanent
// that doesn't steal it: no reason to release held card, a card with a
// sweep, at id.
func (st *state) rivalItemIsNoReason(cfg Config, card *protocol.CardView, it *protocol.StackItemView, id string) bool {
	if !cfg.HoldRemovalThroughStack || !hasSweep(card) {
		return false
	}
	c := st.bf[id]
	if c == nil || c.Controller == it.Controller || c.Controller == st.me || st.mates[c.Controller] {
		return false
	}
	return !st.itemSteals(it)
}

// itemSteals reports whether stack item it takes control of its target:
// a declared steal on its row, its spell or a chosen mode, or "gain
// control of" in an ability's text.
func (st *state) itemSteals(it *protocol.StackItemView) bool {
	purposes := []*protocol.PurposeView{st.stackItemPurpose(it)}
	if sc := st.stackCard(it.SourceCardID); sc != nil {
		purposes = append(purposes, sc.Purpose)
	}
	purposes = append(purposes, it.ModePurposes...)
	for _, p := range purposes {
		if p != nil && p.Steals {
			return true
		}
	}
	for _, t := range []string{it.AbilityText, it.Label} {
		if strings.Contains(strings.ToLower(t), "gain control of") {
			return true
		}
	}
	return false
}

// hasSweep reports whether card c declares a sweep, in its own purpose or
// in an alternative cost's (an overload).
func hasSweep(c *protocol.CardView) bool {
	if c == nil {
		return false
	}
	if c.Purpose != nil && c.Purpose.Sweep != nil {
		return true
	}
	for i := range c.AlternativeCosts {
		if p := c.AlternativeCosts[i].Purpose; p != nil && p.Sweep != nil {
			return true
		}
	}
	return false
}
