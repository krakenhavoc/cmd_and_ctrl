package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// activated_pumps_kill.go — #7058: the bot's own activated team pump in
// the all-in kill check.
//
// lethalPush and the trim that narrows it (lethal_push.go) priced the
// swing by printed power and the attack-trigger pumps (#6724). A
// repeatable activated team pump the bot's open mana pays for was left
// out, then spent after the attack as a mana sink. Curated deal 52010 A,
// turn 33: Purphoros, God of the Forge's two {2}{R} activations would
// have put Purphoros alone through for 8 into a seat on 7, and the other
// three attackers through for exactly the second seat's 14. The kill
// check did not see it, sent Fearless Liberator after Purphoros at the
// first seat, and the second seat lived on 4 and won the one-on-one.
//
// With Config.ActivatedPumpsInKill, on the bot's own turn from the
// beginning of combat to the declare-blockers step, the all-in check
// (lethalPushAs) and the declared attackers' kill (committedPower, which
// the trim, winningSwing and answerableKill read) add the cheapest such
// pump as many times as the bot's untapped mana sources pay for it, to
// every creature the pump reaches. The mana is read off the battlefield
// each time, so a pump already activated shows in power and is no
// longer in the untapped mana: nothing is counted twice. Before combat
// the mana may still go to a spell, so the main phases are left as they
// were. The pump itself waits for blocks (#6598, pump_timing.go), and
// in the declare-blockers step pumpAfterBlocks prices the kill it makes.
//
// The rows read are nextSwing's (attack_next_kill.go): a declared
// TeamPump, paid with mana only (no {T}, no X), not per creature.

// cheapestTeamPump is the bot's repeatable activated team pump with the
// lowest mana value, and that value; nil when it has none.
func (st *state) cheapestTeamPump() (*protocol.PumpView, int) {
	var pump *protocol.PumpView
	cost := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me {
			continue
		}
		for j := range c.ActivatedAbilities {
			ab := &c.ActivatedAbilities[j]
			if ab.Purpose == nil || ab.Purpose.TeamPump == nil || ab.Purpose.TeamPumpPerCreature || ab.TapCost ||
				ab.ManaCost == "" || strings.Contains(ab.ManaCost, "X") {
				continue
			}
			mv := parseManaCost(ab.ManaCost, 0).total()
			if mv <= 0 {
				continue
			}
			if pump == nil || mv < cost {
				pump, cost = ab.Purpose.TeamPump, mv
			}
		}
	}
	return pump, cost
}

// activatedPumpsNow is the team pump and how many times the bot's
// untapped mana pays for it this combat, under
// Config.ActivatedPumpsInKill; nil and 0 outside its window.
func (st *state) activatedPumpsNow() (*protocol.PumpView, int) {
	if st == nil || !st.activatedPumpsInKill || !st.myTurn {
		return nil, 0
	}
	switch st.step {
	case "begin_combat", "declare_attackers", "declare_blockers":
	default:
		return nil, 0
	}
	pump, cost := st.cheapestTeamPump()
	if pump == nil || pump.Power <= 0 {
		return nil, 0
	}
	n := st.openManaOf(st.me) / cost
	if n <= 0 {
		return nil, 0
	}
	return pump, n
}

// withActivatedPumps is attackers with the activated pumps the bot can
// still pay for added to each of its own that the pump reaches; the
// slice itself when there are none. The view is not touched.
func (st *state) withActivatedPumps(attackers []*protocol.CardView) []*protocol.CardView {
	pump, n := st.activatedPumpsNow()
	if pump == nil || len(attackers) == 0 {
		return attackers
	}
	out := make([]*protocol.CardView, len(attackers))
	for i, a := range attackers {
		out[i] = a
		if a.Controller != st.me || grantsNothingNew(a, pump) {
			continue
		}
		cp := *a
		cp.Power += n * pump.Power
		cp.Toughness += n * pump.Toughness
		out[i] = &cp
	}
	return out
}
