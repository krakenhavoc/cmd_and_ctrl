package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_enter_trigger.go is Config.CopyPickSeesEnterTrigger (#7621): a
// token copy of a permanent that did something when it entered is worth
// that too, since the copy enters and does it again.
//
// The picks were priced by the body and a flat amount for each ability
// row, so a copy of Pantlaza, Sun-Favored, which discovers as it enters,
// lost to one of a Gemrazer with reach and trample
// (judged-ea036c30-1680-s2), and a copy of End-Raze Forerunners, which
// gives every other attacker +2/+2, to one of an enchantment
// (judged-952f8eab-2569-s2).
//
// The wire does not say which triggered row is an enters trigger, but the
// game log shows one: a trigger of a permanent's own, in the event batch it
// entered in. The log is the view's recent tail, so a permanent that
// entered before it starts shows no trigger and keeps the price it had.
//
// Such a trigger is worth, once per copy:
//
//   - what its row's declared purpose does, when it declares one the bot
//     prices: a team pump by the attack it adds to the bot's creatures now,
//     the rest as a cast of it is priced;
//   - else copyEnterCards cards, since the label alone says only that it
//     does something. A trigger whose label names a cost, a copy or a scry
//     (unpricedEnterWords) adds nothing: it may cost more than it gives,
//     need the spell that a token never was, or copy without end.

// copyEnterCards is what an enters trigger nothing describes is worth, in
// cards: between a surveil and Mulldrifter's two cards or Myr
// Battlesphere's four bodies, nearer the second, because an enters trigger
// is usually most of what its card was cast for.
const copyEnterCards = 2.0

// unpricedEnterWords are label words that leave an undescribed enters
// trigger at nothing.
var unpricedEnterWords = []string{
	"copy", "copies", "sacrifice", "-1/-1", "scry", "surveil", "return a land", "destroy all",
	"each creature", "each player", "partner with",
}

// enterTriggerLabels is the labels, lower case and without the source's
// name, of the triggers of c's own that the log shows it made as it last
// entered the battlefield.
func (st *state) enterTriggerLabels(c *protocol.CardView) []string {
	if st.view == nil || c == nil {
		return nil
	}
	log := st.view.Log
	for i := len(log) - 1; i >= 0; i-- {
		if log[i].CardID != c.InstanceID || log[i].NewZone != "battlefield" {
			continue
		}
		var out []string
		for j := i + 1; j < len(log) && log[j].Batch == log[i].Batch; j++ {
			if log[j].Kind != protocol.LogTrigger || log[j].CardID != c.InstanceID {
				continue
			}
			label := log[j].Label
			if _, after, ok := strings.Cut(label, " — "); ok {
				label = after
			}
			out = append(out, strings.ToLower(label))
		}
		return out
	}
	return nil
}

// copyEnterValue is what a token copy of c does as it enters.
func (p *Policy) copyEnterValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.CopyPickSeesEnterTrigger {
		return 0
	}
	var v float64
	for _, label := range st.enterTriggerLabels(c) {
		v += p.enterTriggerValue(st, c, label)
	}
	return v
}

// enterTriggerValue prices one enters trigger of c by its label.
func (p *Policy) enterTriggerValue(st *state, c *protocol.CardView, label string) float64 {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || !strings.EqualFold(r.Label, label) {
			continue
		}
		if r.Purpose.TeamPump != nil && !r.Purpose.TeamPumpPerCreature {
			return p.teamPumpAttack(st, r.Purpose.TeamPump)
		}
		var ps purposeSet
		ps.add(r.Purpose)
		if p.purposePriced(ps) {
			return max(0, p.purposeValue(st, ps, 0, nil, true))
		}
	}
	for _, w := range unpricedEnterWords {
		if strings.Contains(label, w) {
			return 0
		}
	}
	return copyEnterCards * st.w.Hand
}

// teamPumpAttack is the attack a team pump until end of turn adds to the
// bot's creatures this turn, with LethalBonus once when it makes a kill,
// as teamPumpValue prices an activated one.
func (p *Policy) teamPumpAttack(st *state, pump *protocol.PumpView) float64 {
	v, lethal := 0.0, false
	for _, c := range st.teamPumped(pump) {
		gain, kills := p.pumpAttackGain(st, c, pump)
		if kills {
			gain -= p.cfg.LethalBonus
			lethal = true
		}
		v += gain
	}
	if lethal {
		v += p.cfg.LethalBonus
	}
	return v
}
