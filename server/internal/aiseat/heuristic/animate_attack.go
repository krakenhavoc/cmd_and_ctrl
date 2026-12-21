package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// animate_attack.go — #6665: a row of the bot's own that makes a
// permanent it controls a creature until end of turn (TargetPurpose.
// Animates), priced by the attack the new creature makes
// (Config.PriceAnimateAttacks).
//
// Llanowar Loamspeaker's "{T}: Target land you control becomes a 3/3
// Elemental creature with haste until end of turn" declared only a
// benefit to its target, so it kept the flat ActivateBase less the
// tapped Loamspeaker, and was never used in #3615's never-cast sweep
// (0 of 4 seat-games). The row now declares Animates with the new
// creature's size and keywords in its Pump, and in the bot's own
// precombat main phase (the row is sorcery-speed) it is worth, in place
// of ActivateBase, the animated permanent's best attack this turn
// (attackGivenUp, the number crew_attack.go prices a crewed Vehicle by).
// The tapped Loamspeaker is charged as before (tapCreatureCost), so a
// swing that buys less than a 1/3 blocker and a mana is not made. A
// tapped land cannot attack, and a land without haste that entered this
// turn is summoning-sick (CR 302.6), so either is worth nothing; a pick
// that is already a creature is left to the row's other prices.

// animateAttackValue prices a row whose declared target entry animates
// its pick. False when the Config, the row, the pick or the window does
// not price one.
func (p *Policy) animateAttackValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceAnimateAttacks || src == nil || row == nil || row.Purpose == nil || row.Purpose.Targets == nil ||
		src.Controller != st.me || !st.myTurn || len(targets) != 1 {
		return 0, false
	}
	if st.step != "precombat_main" && st.step != "begin_combat" {
		return 0, false
	}
	var e *protocol.TargetPurposeView
	for i := range *row.Purpose.Targets {
		if t := &(*row.Purpose.Targets)[i]; t.Slot == targets[0].Slot && t.Animates && t.Pump != nil {
			e = t
		}
	}
	if e == nil {
		return 0, false
	}
	pick := st.bf[targets[0].ID]
	if pick == nil || pick.Controller != st.me || isCreature(pick) {
		return 0, false
	}
	animated := animatedAs(pick, e.Pump)
	if !hasKeyword(animated, "haste") && st.enteredThisTurn(pick.InstanceID) {
		animated.SummoningSick = true
	}
	if !couldAttack(animated) {
		return 0, true
	}
	return p.attackGivenUp(st, animated), true
}

// animatedAs is permanent c as the row leaves it: a creature of the
// pump's power and toughness, with its keywords added.
func animatedAs(c *protocol.CardView, pump *protocol.PumpView) *protocol.CardView {
	a := *c
	front, back, split := strings.Cut(a.TypeLine, "—")
	if split {
		a.TypeLine = strings.TrimSpace(front) + " Creature —" + back
	} else {
		a.TypeLine += " Creature"
	}
	a.Power, a.Toughness = pump.Power, pump.Toughness
	a.Abilities = append(append([]string(nil), c.Abilities...), pump.Keywords...)
	return &a
}
