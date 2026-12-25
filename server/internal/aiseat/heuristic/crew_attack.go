package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crew_attack.go — a crew of the bot's own Vehicle on its own turn,
// before attackers, priced by the attack the crewed Vehicle makes
// (Config.PriceCrewAttacks).
//
// Crew makes a Vehicle an artifact creature until end of turn (CR
// 702.122a), and the only thing that buys on the bot's own turn is an
// attack. The crew was priced at the flat ActivateBase (0.50) less the
// creatures it taps (tapCreatureCost: a blocker, and before combat the
// attack each of them gives up), so it never cleared PassThreshold. In
// the round 7 sweep (144 all-heuristic games on 48 decks dealt from the
// dump) the bot cast ten different Vehicles and crewed none of them, in
// 0 of 34 seat-games with a crew on offer: Smuggler's Copter, Weatherlight,
// The Indomitable, Brotherhood Vertibird and Salvation Engine among them.
//
// Now, in the bot's precombat main phase and beginning of combat, a crew
// is worth the crewed Vehicle's best attack (attackGivenUp, the number
// decideAttack weighs an attacker at and tapCreatureCost charges the
// crew for), in place of ActivateBase. The trade is then the Vehicle's
// attack against the crew's: a 3/3 flier crewed by a 1/1 that walks into
// a blocker is taken, a Vehicle crewed by the creature that would swing
// for more is not. A Vehicle that cannot attack this turn (tapped, a
// defender, or entered this turn without haste, CR 302.6) is worth
// nothing to crew. Every other window keeps the old price, and
// idle_crew.go still prices a crew with no combat left below passing.
//
// A Vehicle is not a creature until it is crewed, so the view does not
// mark one that entered this turn as summoning-sick (#530). The bot
// reads that from the log instead: a zone event that put it onto the
// battlefield this turn (enteredThisTurn).

// crewAttackValue prices a crew of the bot's own Vehicle by the attack
// it makes. False when the Config, the row or the window does not price
// one, which keeps the row's other prices.
func (p *Policy) crewAttackValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PriceCrewAttacks || src == nil || row == nil || row.CrewCost <= 0 || row.Saddle || row.TapPower ||
		src.Controller != st.me || isCreature(src) || !st.myTurn {
		return 0, false
	}
	if st.step != "precombat_main" && st.step != "begin_combat" {
		return 0, false
	}
	crewed := crewedVehicle(src)
	if !hasKeyword(crewed, "haste") && st.enteredThisTurn(src.InstanceID) {
		crewed.SummoningSick = true
	}
	if !couldAttack(crewed) {
		return 0, true
	}
	// #8240: crew uses the stack (CR 702.122a), and until it resolves the
	// Vehicle is not a creature, so the same crew would be offered and
	// paid again: three crews' worth of creatures tapped for one attack.
	if p.cfg.CrewCountsAttackTriggers && st.rowOnStack(src, row) {
		return 0, true
	}
	v := p.attackGivenUp(st, crewed)
	if p.cfg.CrewCountsAttackTriggers {
		v += p.crewAttackTriggers(st, crewed)
	}
	return v, true
}

// crewAttackTriggers is Config.CrewCountsAttackTriggers (#8240): what the
// crewed Vehicle's attack sets off among the bot's own declared attack
// triggers (attackTriggerValue), at the opponent its attack is worth the
// most against. decideAttack adds the same number to the Vehicle's
// attack once it is a creature, but attackGivenUp, which the crew is
// priced by, leaves it out: Rolling Hamsphere's "whenever this Vehicle
// attacks, create three 1/1 Hamsters, then it deals X damage" was worth
// nothing to crew, and in judged77's 24 games it was offered 533 times
// and crewed none.
func (p *Policy) crewAttackTriggers(st *state, crewed *protocol.CardView) float64 {
	target, best := "", 0.0
	for _, o := range st.opps {
		if a, _ := p.attackValue(st, crewed, o, 0, 0); target == "" || a > best {
			target, best = o.ID, a
		}
	}
	if target == "" {
		return 0
	}
	return max(p.attackTriggerValue(st, crewed, target), 0)
}

// crewedVehicle is src as it is once crewed: an artifact creature with
// its printed power and toughness (CR 702.122a), which the view carries
// on a Vehicle that is not yet a creature.
func crewedVehicle(src *protocol.CardView) *protocol.CardView {
	c := *src
	front, back, split := strings.Cut(c.TypeLine, "—")
	if split {
		c.TypeLine = strings.TrimSpace(front) + " Creature —" + back
	} else {
		c.TypeLine += " Creature"
	}
	return &c
}

// enteredThisTurn reports whether the log shows the permanent with this
// instance ID entering the battlefield this turn. The log is the view's
// recent tail, so a permanent that entered before it starts reads as not
// having entered this turn.
func (st *state) enteredThisTurn(id string) bool {
	if st.view == nil || id == "" {
		return false
	}
	turn := st.view.Turn.Seq
	for i := len(st.view.Log) - 1; i >= 0; i-- {
		e := &st.view.Log[i]
		if e.Turn != 0 && e.Turn < turn {
			break
		}
		if e.Turn == turn && e.CardID == id && e.NewZone == "battlefield" {
			return true
		}
	}
	return false
}
