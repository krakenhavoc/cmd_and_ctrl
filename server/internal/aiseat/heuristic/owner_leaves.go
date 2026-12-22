package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// owner_leaves.go is #7022's Config.ReanimateLeavesWithOwner: a card an
// opponent owns, reanimated by the bot, leaves the game with that
// opponent (CR 800.4a: when a player leaves the game, all objects that
// player owns leave too).
//
// reanimationValue prices the permanent a pick becomes, whoever owns the
// graveyard (#3161). In the data18 round (52012 B, turn 27) the bot cast
// Reanimate on baseline2's Consecrated Sphinx, paying 6 life, then swung
// all-in at baseline2 at 5 life and killed it: the Sphinx left with its
// owner, and the bot died the next turn at -1. In 52007 B it did the same
// with current0's Tireless Tracker.
//
// With the flag the pick is worth nothing when its owner dies to the
// bot's swing this turn: the bot's turn before attackers, and lethalPush
// (the board's overflow through the owner's blockers, commander damage
// and poison) says the swing kills that seat.

// Config.StealLeavesWithOwner does the same for a steal that lasts: a
// spell or an Aura that declares it (Purpose.Steals: Entrancing Melody,
// Mind Control), and an activated or triggered row whose label says "gain
// control of" with no "until end of turn". Taking a permanent from the
// opponent the swing already kills buys nothing. A steal until end of turn
// is a threaten (threaten.go), used up before its owner is gone.
//
// A kill the lethal search makes with spells needs no rule here: lethalLine
// casts it before anything else is priced.

// ownerDiesThisTurn reports whether c, a card in a graveyard or a
// permanent, is owned by an opponent the bot's attack this turn kills.
func (p *Policy) ownerDiesThisTurn(st *state, c *protocol.CardView) bool {
	if c == nil || c.Owner == "" || c.Owner == st.me || !st.myTurn {
		return false
	}
	if st.step != "precombat_main" && st.step != "begin_combat" && st.step != "upkeep" && st.step != "draw" {
		return false
	}
	e := st.evals[c.Owner]
	if e == nil || e.Eliminated {
		return false
	}
	return p.lethalPush(st, e)
}

// doomedSteals splits a steal's targets into the ones worth pricing and
// the number whose owner dies this turn.
func (p *Policy) doomedSteals(st *state, targets []targetRef) ([]targetRef, int) {
	kept := make([]targetRef, 0, len(targets))
	for _, t := range targets {
		if t.Kind != "player" && p.ownerDiesThisTurn(st, st.bf[t.ID]) {
			continue
		}
		kept = append(kept, t)
	}
	return kept, len(targets) - len(kept)
}

// onlyDoomedSteals reports whether every target of a steal is a permanent
// whose owner dies this turn.
func (p *Policy) onlyDoomedSteals(st *state, targets []targetRef) bool {
	if !p.cfg.StealLeavesWithOwner || len(targets) == 0 {
		return false
	}
	kept, _ := p.doomedSteals(st, targets)
	return len(kept) == 0
}

// stealLabel reports whether an ability's label takes control of what it
// targets for longer than the turn.
func stealLabel(label string) bool {
	l := strings.ToLower(label)
	return strings.Contains(l, "gain control of") && !strings.Contains(l, "until end of turn")
}

// triggerSteals reports whether the trigger of src's that asks for a target
// is a steal that lasts: the triggered row the prompt's key names, or src's
// only triggered row.
func triggerSteals(src *protocol.CardView, key string) bool {
	only, n := "", 0
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" {
			continue
		}
		if key != "" && r.Label != "" && strings.Contains(key, "|"+r.Label+"|") {
			return stealLabel(r.Label)
		}
		only = r.Label
		n++
	}
	return n == 1 && stealLabel(only)
}
