package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// holdup_removal_lethal.go: a held removal that breaks a lethal attack
// is a shield too (#10400, judged162, under Config.HoldRemovalMana).
//
// HoldUpMana (holdup.go) keeps held instant removal's mana open for
// holdRemovalShare of its price: what spending the mana loses is this
// round's cast, not the card. A shield (Teferi's Protection, a Fog) is
// worth more there, holdLethalChance of shieldLethalSave, when an
// opponent can attack for the bot's life (heldLethalReach). Held removal
// had no such term, even when its pick is the creature that makes the
// attack lethal. So on seed 16260003 (round 9) dsc-jump-scare, on 6
// life with no creature, faced Kinjalli's Sunwing (2, flying) and
// Wakening Sun's Avatar (4): 6. The Sunwing's "creatures your opponents
// control enter tapped" meant nothing it cast could block. It tapped all
// eight lands for a third Zimone cast (+5.65) over keeping Beast Within's
// three open (half of +5.38), and died to exactly 6 in that round's
// attack. Beast Within at the Avatar leaves 2 in the air and a 3/3 Beast:
// 5, and it lives.
//
// So when the bot is in a held lethal reach and removing the hold's pick
// takes every opponent's reach below its life, the pick's hold card adds
// the shield's lethal term. The reach is attackReachWith's: each
// opponent's combat power, with half the non-evasive part blocked when
// the bot has blockers home, less the pick's power and plus what the
// removal hands its controller back (returnedBodies: Beast Within's 3/3).

// heldRemovalLethalSave is what a held removal at pick (the creature bc)
// adds to its hold card for the lethal attack it breaks: the shield's
// lethal term, or 0 when the bot is in no held lethal reach or every
// opponent's reach without the pick still kills it.
func (p *Policy) heldRemovalLethalSave(st *state, card *protocol.CardView, cp castParams, pick string) float64 {
	if pick == "" || st.myEval == nil || st.myEval.CantLoseLife || !p.heldLethalReach(st) {
		return 0
	}
	if p.cfg.HoldCommanderShields && st.cmdrHitReach() {
		// A commander's hit (CR 903.10a) is read apart from life.
		return 0
	}
	bc := st.bf[pick]
	if bc == nil || bc.Controller == st.me || !isCreature(bc) {
		return 0
	}
	var back []protocol.CardView
	for _, t := range spellTargets(card, cp) {
		if t.Kind == "card" && t.ID == pick {
			back = returnedBodies(bc, castEntryFor(card, cp, t))
			break
		}
	}
	if p.reachWithout(st, bc, back) >= st.myEval.Life {
		return 0
	}
	return holdLethalChance * shieldLethalSave
}

// reachWithout is heldAttackReach with the creature bc gone from its
// controller's side and the bodies back on it.
func (p *Policy) reachWithout(st *state, bc *protocol.CardView, back []protocol.CardView) int {
	blocks := st.myEval.CreatureCount > 0
	if p.cfg.FogHoldSkipsAttackers {
		blocks = st.homeBlockers() > 0
	}
	t := st.table()
	most := 0
	for _, o := range st.opps {
		s := t.Of(o.ID)
		if s == nil {
			continue
		}
		power, air := s.Power, s.EvasivePower
		if o.ID == bc.Controller {
			if cp := combatPower(bc); cp > 0 {
				power -= cp
				if evasive(bc) {
					air -= cp
				}
			}
			for i := range back {
				power += max(back[i].Power, 0)
			}
		}
		reach := power
		if blocks {
			reach = air + (power-air)/2
		}
		most = max(most, reach)
	}
	return most * st.damageToMeFactor()
}

// castStrandsLethalAnswer reports whether cast i, made now from total
// mana, leaves less than a held removal that breaks a lethal attack
// costs. landfallPayoffFirst (landfall_first.go) reads it: its reorder
// runs after HoldUpMana has weighed the land drop, which is never held,
// so a payoff it moves ahead of the land would otherwise never be
// weighed against the hold.
func (p *Policy) castStrandsLethalAnswer(st *state, moves []legal.Move, i, total int) bool {
	if !p.cfg.HoldUpMana || !p.cfg.HoldRemovalMana || len(st.generalVals) != len(moves) || !p.heldLethalReach(st) {
		return false
	}
	cp := decode[castParams](moves[i].Params)
	left := total - st.manaSpentBy(moves[i])
	for _, h := range p.holdCards(st, moves, st.generalVals) {
		if h.breaksLethal && h.card.InstanceID != cp.InstanceID && left < h.cost.total() {
			return true
		}
	}
	return false
}
