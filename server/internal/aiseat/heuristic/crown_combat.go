package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crown_combat.go is Config.AttackForCrown (#7225) and
// Config.BlockForCrown (#7226), the combat10 lane of #3615 round 11:
// the monarch and the initiative in combat.
//
// Combat damage to the monarch makes the attacking player the monarch
// (CR 725.2), and combat damage to the player with the initiative takes
// it (CR 726.2). Neither was read anywhere in the policy, so an
// attacker that would connect on the crown holder went at another open
// seat for the same damage, and a holder passed a block that would have
// kept the crown against a lone attacker. The crown is about a card a
// turn (the monarch's end-step draw, the initiative's venture) for as
// long as it is held, and losing it hands that card to the attacker,
// so a crown is priced at Config.CrownCards cards in hand (Weights.Hand,
// two by default: the card kept and the card denied).
//
// The attack credit goes to the attacker whose declaration first makes
// the swing at the holder expected to connect: one no blocker the
// holder has can stop, or one that outnumbers the holder's blockers.
// An attack a blocker can stop, or a second attacker at a holder the
// swing already reaches, earns nothing extra.
//
// The block credit goes to a block that stops its attacker's damage
// to the holder outright, while the holder's other creatures can stop
// every other attacker coming at it, a trampler in full. When some
// attacker gets through anyway (more attackers than blockers, trample
// over a chump) the crown is gone whatever is blocked, and nothing is
// credited. A block that keeps the crown is not charged
// Config.BlockCardTradeCost either: that cost is for a card spent on
// life the bot does not need, and this card is spent on a card.

// crownsHeld is how many of the monarch and the initiative seat holds.
func crownsHeld(st *state, seat string) int {
	if st == nil || st.view == nil || seat == "" {
		return 0
	}
	n := 0
	if st.view.Monarch == seat {
		n++
	}
	if st.view.Initiative == seat {
		n++
	}
	return n
}

// crownValue is n crowns at Config.CrownCards cards each.
func (p *Policy) crownValue(st *state, n int) float64 {
	return float64(n) * p.cfg.CrownCards * st.w.Hand
}

// crownLabel names what a seat holding n crowns holds, for a reason.
func crownLabel(st *state, seat string) string {
	switch {
	case st.view.Monarch == seat && st.view.Initiative == seat:
		return "the monarch and the initiative"
	case st.view.Monarch == seat:
		return "the monarch"
	default:
		return "the initiative"
	}
}

// swingConnects reports whether some of these attackers at seat gets
// past every block the seat's untapped creatures could make.
func swingConnects(st *state, seat string, attackers []*protocol.CardView) bool {
	if len(attackers) == 0 {
		return false
	}
	through, _ := matchBlocks(st.menaceBlocks, attackers, defenderBlockers(st, seat), func(a, b *protocol.CardView) bool {
		return couldBlock(st, seat, a, b)
	})
	return through > 0
}

// declaredAt is the bot's attackers already declared at seat that deal
// combat damage.
func declaredAt(st *state, seat string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.AttackingTarget == seat && combatPower(c) > 0 {
			out = append(out, c)
		}
	}
	return out
}

// crownAttackValue is the crown atk takes by attacking seat
// (Config.AttackForCrown): the holder's crowns at a card each when this
// attacker makes the swing at the holder connect, and nothing when the
// swing already did or still does not.
func (p *Policy) crownAttackValue(st *state, atk *protocol.CardView, seat string) (float64, string) {
	if !p.cfg.AttackForCrown || seat == st.me || combatPower(atk) <= 0 {
		return 0, ""
	}
	n := crownsHeld(st, seat)
	if n == 0 {
		return 0, ""
	}
	have := declaredAt(st, seat)
	if swingConnects(st, seat, have) {
		return 0, ""
	}
	if !swingConnects(st, seat, append(have, atk)) {
		return 0, ""
	}
	v := p.crownValue(st, n)
	return v, fmt.Sprintf(" (takes %s +%.2f)", crownLabel(st, seat), v)
}

// crownBlockValue is the crown the block of atk by gang keeps
// (Config.BlockForCrown): the bot's crowns at a card each, when the
// block stops atk's damage to the bot that the blockers already on it
// (have) did not, and the bot's creatures left free can stop every
// other attacker coming at it.
func (p *Policy) crownBlockValue(st *state, incoming map[string]*protocol.CardView, atk *protocol.CardView, have, gang []*protocol.CardView) float64 {
	if !p.cfg.BlockForCrown {
		return 0
	}
	n := crownsHeld(st, st.me)
	if n == 0 {
		return 0
	}
	if p.blockConnects(atk, have) <= 0 || p.blockConnects(atk, gang) > 0 {
		return 0
	}
	used := map[string]bool{}
	for _, b := range gang {
		used[b.InstanceID] = true
	}
	// Every other attacker still connecting, and the bot's creatures
	// not yet in front of anything.
	var rest []*protocol.CardView
	for id, c := range incoming {
		if id == atk.InstanceID {
			continue
		}
		on := blockersOn(st, id)
		for _, b := range on {
			used[b.InstanceID] = true
		}
		if p.blockConnects(c, on) > 0 {
			rest = append(rest, c)
		}
	}
	if len(rest) == 0 {
		return p.crownValue(st, n)
	}
	var free []*protocol.CardView
	for _, b := range defenderBlockers(st, st.me) {
		if !used[b.InstanceID] && b.BlockingTarget == "" && len(b.BlockingTargets) == 0 {
			free = append(free, b)
		}
	}
	through, _ := matchBlocks(st.menaceBlocks, rest, free, func(a, b *protocol.CardView) bool {
		return couldBlock(st, st.me, a, b) && p.blockConnects(a, []*protocol.CardView{b}) <= 0
	})
	if through > 0 {
		return 0
	}
	return p.crownValue(st, n)
}
