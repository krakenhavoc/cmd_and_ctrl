package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// goad_buffer.go is Config.GoadBufferSeat (#8697): with two opponents
// left, the one whose life keeps the other's goaded army off the bot is
// not finished this turn.
//
// A creature the bot goaded attacks a player other than the bot if it can
// (CR 701.15b), until the bot's next turn. With two opponents left, that
// player is the other one; once the other one is gone, it is the bot. In
// judged-ac9f6b48-1319-s0 (#3615 judged23) Taunt from the Rampart had
// goaded heuristic1's 43 power of Goyfs, Disa and Rampant Frogantua, at a
// bot on 39. Nelly Borca's 2 and Tectonic Giant's 3 were already declared
// at heuristic3 on 8, which could not block, and the bot sent Puppet
// Master, String Puller there too as margin on the kill. Tectonic Giant's
// attack trigger, in its "3 damage to each opponent" mode, makes the 8
// alone. Killing heuristic3 turns heuristic1's whole army at the bot on
// heuristic1's next turn.
//
// So heuristic3 is the buffer: a seat that is one of two opponents left
// while the other controls creatures the bot goaded whose power reaches
// the bot's life (mass_goad.go's test for a goad that turns the army at
// the bot). With the switch on:
//
//   - the attack planner neither pushes nor adds margin at the buffer, and
//     leaves out an attack that would bring it to lethal with what is
//     declared there and the declared attack triggers' damage. Puppet
//     Master's 2 goes at heuristic1 instead. A small attack at a buffer
//     with life to spare is left alone;
//   - a modal trigger's bullet that deals damage to each opponent is
//     charged LethalBonus when that damage, with the combat damage
//     already declared at the buffer, kills it (mode_pick.go). That is
//     the other half of the same plan: Tectonic Giant's other mode, a
//     card to play, keeps heuristic3 alive at 3.
//
// A table of three or more opponents keeps somebody else for the army to
// attack, and a team game is left as it was. The rule does not look for a
// swing that kills both opponents this turn; with the buffer left out, the
// all-in at the army's controller is still found.

// goadBuffers is the opponents whose death this turn turns an army the bot
// goaded at the bot, or nil.
func (p *Policy) goadBuffers(st *state) map[string]bool {
	if !p.cfg.GoadBufferSeat || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife || st.teamPlay() {
		return nil
	}
	var live []string
	for _, o := range st.opps {
		if !o.Eliminated && o.Life > 0 {
			live = append(live, o.ID)
		}
	}
	if len(live) != 2 {
		return nil
	}
	var out map[string]bool
	for k, seat := range live {
		if st.goadedPowerOf(live[1-k]) >= st.myEval.Life {
			if out == nil {
				out = map[string]bool{}
			}
			out[seat] = true
		}
	}
	return out
}

// goadedPowerOf is the power of seat's creatures the bot goaded that can
// attack on seat's next turn.
func (st *state) goadedPowerOf(seat string) int {
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != seat || !isCreature(c) || !st.goadedAwayFromMe(c) || hasKeyword(c, "defender") ||
			hasRestriction(c, "cant_attack") {
			continue
		}
		n += max(combatPower(c), 0)
	}
	return n
}

// bufferCombat is the combat damage the bot's creatures attacking def deal
// past its blockers: the declared attack triggers left out, since the mode
// pick decides Tectonic Giant's.
func (st *state) bufferCombat(def *SeatEval) int {
	attackers := committedAttackers(st, def)
	if len(attackers) == 0 {
		return 0
	}
	return unblockedPower(st, def.ID, attackers, defenderBlockers(st, def.ID))
}

// bufferBulletCost is what a modal bullet that deals dmg to each opponent
// costs the bot under Config.GoadBufferSeat: LethalBonus when it kills a
// buffer, with the combat damage already declared at it.
func (p *Policy) bufferBulletCost(st *state, dmg int) float64 {
	if dmg <= 0 {
		return 0
	}
	for seat := range p.keepAlive(st) {
		def := st.evals[seat]
		if def != nil && !def.NoDamage && dmg+st.bufferCombat(def) >= def.Life {
			return p.cfg.LethalBonus
		}
	}
	return 0
}

// bufferSafeMoves is moves without the attacks that would bring a buffer to
// lethal, counting what is declared at it with its attack triggers
// (committedPower, Tectonic Giant's 3 among them),
// and the index in moves of each one kept; back is nil when nothing is
// left out.
func (p *Policy) bufferSafeMoves(st *state, moves []legal.Move) (kept []legal.Move, back []int) {
	buffers := p.keepAlive(st)
	// star_kingmaker.go: no attack at all at a Star kingmaker, whose damage
	// only brings the bot's loss nearer.
	kings := p.starKingmakers(st)
	// star_ally_chip.go: nor a chip attack at an ally of convenience.
	chips := p.starChipSpared(st)
	if len(buffers) == 0 && len(kings) == 0 && len(chips) == 0 {
		return moves, nil
	}
	for i := range moves {
		if moves[i].Kind == legal.KindAttack && kings[decode[attackParams](moves[i].Params).Target] {
			continue
		}
		if moves[i].Kind == legal.KindAttack {
			if ap := decode[attackParams](moves[i].Params); chips[ap.Target] && p.attackTriggerValue(st, st.bf[ap.Attacker], ap.Target) <= 0 {
				continue
			}
		}
		if plainAttack(moves[i]) {
			ap := decode[attackParams](moves[i].Params)
			if def := st.evals[ap.Target]; buffers[ap.Target] && def != nil && st.bf[ap.Attacker] != nil &&
				committedPower(st, def)+max(combatPower(st.bf[ap.Attacker]), 0) >= def.Life {
				continue
			}
		}
		kept = append(kept, moves[i])
		back = append(back, i)
	}
	if len(kept) == len(moves) {
		return moves, nil
	}
	return kept, back
}
