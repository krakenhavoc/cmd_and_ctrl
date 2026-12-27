package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// instant_pump_timing.go — #7698: a targeted instant pump of the bot's own
// creature waits for the blocks, as #6598 holds a team pump.
//
// temporaryBenefitValue (#4302) priced Giant Growth's "+3/+3 until end of
// turn" by the attack it adds, and in the first main phase that is an
// estimate made before anyone has declared an attacker or a blocker. In
// 104 Standard games (data59) the bot cast it 27 of 53 times in its own
// first main phase, showing the pump to the defender before it blocked,
// and 4 times nothing attacked afterwards.
//
// With Config.HoldInstantPumps, on the bot's own turn, a cast of an
// instant whose pick is the bot's own creature and whose change until
// end of turn grants no haste, evasion or protection (grantsAnAttack) is
// priced as heldTeamPump prices a team pump:
//
//   - before attackers are declared (the first main phase and the
//     beginning of combat), only the kill it makes (LethalBonus);
//   - in the declare attackers step, nothing while some attacker could
//     still be blocked;
//   - in the declare blockers step, and outside those steps, its combat
//     price as before.
//
// A pump that saves its pick from something on the stack or from the
// combat damage it would take (grantSave) keeps that price, and so does
// a grant that adds nothing (redundantGrant). A sorcery, an activation
// and a trigger's pick are priced as before: a sorcery cannot wait, and
// a trigger's pick is not a choice of when.

// heldInstantPump is the price of a cast's pick t under
// Config.HoldInstantPumps, or false when it is priced as before. v is the
// pick's temporaryEffectValue price.
func (p *Policy) heldInstantPump(st *state, t targetRef, e *protocol.TargetPurposeView, self *protocol.CardView, v float64) (float64, bool) {
	if !p.cfg.HoldInstantPumps || !st.myTurn || self == nil || !isType(self, "instant") ||
		e == nil || e.UntilEndOfTurn != targetBenefit || e.Pump == nil || t.Kind == "player" || v <= 0 {
		return 0, false
	}
	pump := e.Pump
	if p.instantPumpGrantsAnAttack(pump) || slices.Contains(pump.Keywords, "protection") {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil || c.Controller != st.me || !isCreature(c) {
		return 0, false
	}
	if _, ok := p.grantSave(st, c, pump); ok {
		return 0, false
	}
	switch st.step {
	case "precombat_main", "begin_combat":
		if p.pumpKillsBeforeAttackers(st, c, self, pump) {
			return p.cfg.LethalBonus, true
		}
		return 0, true
	case "declare_attackers":
		if st.attackersBlockable() {
			return 0, true
		}
	case "declare_blockers":
		// #8201 (trample_pump_hold.go).
		if after, ok := p.trampleAfterBlocks(st, c, pump); ok && after > v {
			return after, true
		}
	}
	return 0, false
}

// pumpKillsBeforeAttackers reports whether pump on c, cast from self
// before attackers, makes a kill the swing without it does not.
//
// With Config.HoldInstantPumpsCountPayment (bot221) the swing is counted
// with the mana creatures the payment taps tapped (creaturePayers), as
// #7697 counts a team pump's. Seed 22100104 turn 6: after Overrun the
// bot's only open mana was a 4/4 trampling Llanowar Elves, and Giant
// Growth on a Cackling Prowler was priced as the kill of a seat on 26 by
// a swing that still counted the Elves; it was cast in the first main
// phase, the Elves paid for it, and the seat ended on 5. A swing the
// board as it is already makes lethal is the attack's (lethalPush), so
// that one stays no kill of the pump's.
func (p *Policy) pumpKillsBeforeAttackers(st *state, c, self *protocol.CardView, pump *protocol.PumpView) bool {
	if !p.cfg.HoldInstantPumpsCountPayment {
		_, lethal := p.pumpAttackGain(st, c, pump)
		return lethal
	}
	paid := p.creaturePayers(st, self, pump)
	if len(paid) == 0 {
		_, lethal := p.pumpAttackGain(st, c, pump)
		return lethal
	}
	if paid[c.InstanceID] {
		// The pick pays for its own pump and stays home.
		return false
	}
	for _, o := range st.opps {
		if p.lethalPushNow(st, o) {
			return false
		}
	}
	at := st.withTapped(paid)
	_, lethal := p.pumpAttackGain(at, at.bf[c.InstanceID], pump)
	return lethal
}
