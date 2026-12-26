package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_wide_punisher.go — Config.WidePricesPunishers (#8502): a swing
// of several attackers (attack_wide.go) priced with the attack-count
// triggers its size sets off.
//
// bot187, seed 1871 round 9: mono-green-stompy planned a swing of eight
// at a seat on 39 with Aurelia, the Law Above (8/8 flying, vigilance,
// double strike) untapped, 15 through (+3.70). wideValue never read
// Aurelia's "three or more attackers" and "five or more attackers" rows,
// so the plan was started; #6922's attackPunisherGate (attack_punisher.go)
// prices them one declaration at a time and stopped the third. Two
// creatures went alone into the 8/8, chosen for the swing's overflow, and
// one of them died to the block.
//
// With the switch on, the swing's value is less what every threshold it
// crosses costs (attackPunishGifts, priced by giftsValue), counted from
// the attackers the bot has already declared at any seat. A crossing whose
// damage is the bot's last life rules the swing out. bestWideSwing then
// drops members while that raises the value, so a swing either stops
// below the threshold or is worth the firing. A member of the plan that
// priced the firing is sent: the gate does not stop it halfway.

// punisherRuledOut is the price of a swing whose trigger kills the bot.
const punisherRuledOut = 1e6

// widePunishCost is what bringing the bot's attackers from what it has
// declared to that plus extra costs it in opponents' attack-count
// triggers.
func (p *Policy) widePunishCost(st *state, extra int) float64 {
	if !p.cfg.WidePricesPunishers || !p.cfg.AttackPunishers || extra <= 0 || st.myEval == nil {
		return 0
	}
	have := st.myAttackers()
	cost := 0.0
	for n := have + 1; n <= have+extra; n++ {
		gifts, _ := st.attackPunishGifts(n)
		if len(gifts) == 0 {
			continue
		}
		if g := gifts[st.me]; g != nil && g.damage > 0 && !st.myEval.CantLoseLife && g.damage-g.lifeGain >= st.myEval.Life {
			return punisherRuledOut
		}
		if c := -p.giftsValue(st, gifts, nil); c > 0 {
			cost += c
		}
	}
	return cost
}

// wideReasonPrefix starts the reason of every declaration wideAttack
// makes.
const wideReasonPrefix = "attack: a swing of "

// widePlanSends reports whether d is a declaration of the swing the bot
// would make or finish, priced with the triggers it sets off. A pick
// another plan made (a race, attrition) is left to the gate, though the
// swing would send the same attacker.
func (p *Policy) widePlanSends(st *state, moves []legal.Move, d aiseat.Decision) bool {
	if !p.cfg.WidePricesPunishers || !p.cfg.AttackWide || !strings.HasPrefix(d.Reason, wideReasonPrefix) {
		return false
	}
	ap := decode[attackParams](moves[d.Index].Params)
	for _, continuing := range []bool{true, false} {
		wp := p.planWide(st, moves, continuing)
		if wp == nil {
			continue
		}
		return wp.target == ap.Target && slices.ContainsFunc(wp.members, func(c *protocol.CardView) bool {
			return c.InstanceID == ap.Attacker && c.AttackingTarget == ""
		})
	}
	return false
}
