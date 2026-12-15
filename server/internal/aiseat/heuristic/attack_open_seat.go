package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_open_seat.go: the seat an attacker goes at is one it connects
// with (#6609, Config.AttackOpenSeats).
//
// The attack price compares one attacker against one seat at a time.
// A blocker the defender would not block with at a profit ("blockers
// can't profit", "outnumbers their blockers") left the damage at full
// value, and the threat scale and the focus bonus then sent a 3/1 into
// an untapped Goreclaw while two other seats had no creature at all.
// The defender gets a free choice: trade, chump or take it. An open
// seat gives it none. Seven of 22 judged politics windows were that
// mistake.
//
// So, when an attacker has a legal seat with nothing that can block it,
// its attacks at seats that can block it are not considered, unless the
// whole swing kills that seat this turn (lethalPush). The race and the
// attrition plan choose their own defender and are not affected.

// canBeBlockedAt reports whether the seat has an untapped creature
// that could legally block atk (couldBlock), two of them for menace.
func canBeBlockedAt(st *state, seat string, atk *protocol.CardView) bool {
	need := 1
	if hasKeyword(atk, "menace") {
		need = 2
	}
	n := 0
	for _, b := range defenderBlockers(st, seat) {
		if couldBlock(st, seat, atk, b) {
			n++
			if n >= need {
				return true
			}
		}
	}
	return false
}

// openSeats maps each attacker on offer to whether some opponent it may
// attack has nothing that can block it. A seat that cannot lose life
// is not an open door: damage there does nothing.
func (p *Policy) openSeats(st *state, moves []legal.Move) map[string]bool {
	if !p.cfg.AttackOpenSeats {
		return nil
	}
	out := map[string]bool{}
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil || def.Life <= 0 || def.CantLoseLife || out[ap.Attacker] {
			continue
		}
		if !canBeBlockedAt(st, ap.Target, atk) {
			out[ap.Attacker] = true
		}
	}
	return out
}

// blockedWhileOpen reports whether the attack sends atk at a seat that
// can block it while another seat is open to it.
func blockedWhileOpen(st *state, open map[string]bool, atk *protocol.CardView, seat string) bool {
	return open[atk.InstanceID] && canBeBlockedAt(st, seat, atk)
}

// owedAttack picks, among the always-legal moves a CR 508.1d attack
// requirement leaves this seat (#1571), the attack worth the most by
// the ordinary attack price, so a Goblin Rabblemaster forces into
// combat goes at a seat that cannot block it (#6609). -1 when the
// knob is off or no always-legal move is an attack.
func (p *Policy) owedAttack(st *state, moves []legal.Move) int {
	if !p.cfg.AttackOpenSeats {
		return -1
	}
	best, bestVal := -1, 0.0
	for i := range moves {
		if !moves[i].AlwaysLegal || !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil {
			continue
		}
		declared, declaredPower := declaredAgainst(st, ap.Target, p.cfg.FocusNeedsValue)
		v, _ := p.attackValue(st, atk, def, declared, declaredPower)
		if def.CantLoseLife || def.Life <= 0 {
			v -= float64(combatPower(atk)) * p.cfg.DamageToOpponent
		}
		if best < 0 || v > bestVal {
			best, bestVal = i, v
		}
	}
	return best
}
