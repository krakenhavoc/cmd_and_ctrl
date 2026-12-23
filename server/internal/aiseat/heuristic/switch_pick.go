package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// switch_pick.go is Config.PriceSwitchPicks (#7295): "switch the power
// and toughness of … target creature(s) until end of turn" (Inversion
// Behemoth, Twisted Image, About Face). The engine declares the pick
// neither Harmful nor Beneficial, so each of the bot's own creatures took
// the flat OwnPermanentTarget and the answer naming the most of them
// won: #3615's judged29 saw Inversion Behemoth switch its own
// summoning-sick Ulalek (2/5) and itself (2/9), leaving them 5/2 and 9/2
// in front of three opponents with nothing gained.
//
// With the switch on, each creature in the answer is priced by what the
// switch does to it:
//   - the bot's own creature that can still attack this turn and whose
//     toughness is above its power gains the difference in power, at
//     switchPowerGain each (capped at OwnPermanentTarget's tenfold);
//   - one whose new toughness (its power) is not above the damage marked
//     on it dies, and costs what losing it costs;
//   - any other own creature costs switchIdleCost: it gains nothing and
//     is left easier to kill;
//   - an opponent's creature the switch kills keeps its removal price
//     (targetsValue), and one it does not kill is worth nothing.
//
// Off, the arena's `heuristic-switchpickflat`, the pick keeps the flat
// prices.

// switchPowerGain is what one point of power gained for this turn's
// attack is worth: a fraction of a card, like a pump's.
const switchPowerGain = 0.25

// switchIdleCost is what switching an own creature that gains nothing
// costs: it is left with less toughness until end of turn.
const switchIdleCost = 0.2

// isSwitchPick reports whether ch picks targets for a power and
// toughness switch.
func (st *state) isSwitchPick(ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.PickTarget == nil {
		return false
	}
	t := st.ownPickText(ch)
	return strings.Contains(t, "switch") && strings.Contains(t, "power and toughness")
}

// switchPickValue prices one answer to a switch pick. The second return
// is false when the rule has no opinion.
func (p *Policy) switchPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceSwitchPicks || !st.isSwitchPick(ch) {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || !isCreature(c) {
			v += st.targetsValue(p.cfg, []targetRef{t})
			continue
		}
		dies := c.Power <= c.DamageMarked
		if c.Controller == st.me {
			switch {
			case dies:
				v -= st.permanentValue(c)
			case c.Toughness > c.Power && st.switchAttackLeft(c):
				v += switchPowerGain * float64(min(c.Toughness-c.Power, 10))
			default:
				v -= switchIdleCost
			}
			continue
		}
		if dies {
			v += st.targetsValue(p.cfg, []targetRef{t})
		}
	}
	return v, true
}

// switchAttackLeft reports whether c, the bot's own creature, can still
// be declared as an attacker this turn.
func (st *state) switchAttackLeft(c *protocol.CardView) bool {
	if !st.myTurn || c.Tapped || sickToAttack(c) || hasKeyword(c, "defender") {
		return false
	}
	switch st.step {
	case "untap", "upkeep", "draw", "precombat_main", "begin_combat":
		return true
	}
	return false
}
