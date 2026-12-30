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
// whole swing kills that seat this turn (lethalPush). The race chooses
// its own defender; the attrition plan tries the open seats first with
// Config.AttritionOpenSeats (openSeatsFirst).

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
		// #7943: a seat the table already hit hard this round is no
		// open door (attack_spread.go).
		if !canBeBlockedAt(st, ap.Target, atk) && !p.hitHard(st, ap.Target) {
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
//
// At a Star table an owed attack goes at an ally of convenience only
// when the requirement leaves it no other seat (owedSparesStarAllies,
// star_owed_attack.go, #10294).
func (p *Policy) owedAttack(st *state, moves []legal.Move) int {
	if !p.cfg.AttackOpenSeats {
		return -1
	}
	if spared := p.owedSparesStarAllies(st); len(spared) > 0 {
		if i := p.owedAttackAt(st, moves, spared); i >= 0 {
			return i
		}
	}
	return p.owedAttackAt(st, moves, nil)
}

// owedAttackAt is owedAttack over the owed attacks at seats not in skip.
func (p *Policy) owedAttackAt(st *state, moves []legal.Move, skip map[string]bool) int {
	best, bestVal, bestKill := -1, 0.0, false
	kills := map[string]bool{}
	for i := range moves {
		if !moves[i].AlwaysLegal || !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, def := st.bf[ap.Attacker], st.evals[ap.Target]
		if atk == nil || def == nil || skip[ap.Target] {
			continue
		}
		declared, declaredPower := declaredAgainst(st, ap.Target, p.cfg.FocusNeedsValue)
		v, _ := p.attackValue(st, atk, def, declared, declaredPower)
		if def.CantLoseLife || def.Life <= 0 {
			v -= float64(combatPower(atk)) * p.cfg.DamageToOpponent
		}
		kill := false
		if p.cfg.OwedJoinsKill {
			k, seen := kills[ap.Target]
			if !seen {
				k = p.killUnderway(st, def)
				kills[ap.Target] = k
			}
			kill = k
		}
		switch {
		case best < 0, kill && !bestKill:
		case kill == bestKill && v > bestVal:
		default:
			continue
		}
		best, bestVal, bestKill = i, v, kill
	}
	return best
}

// killUnderway reports whether the bot has already declared attackers at
// def and the whole swing there kills it (Config.OwedJoinsKill, #7176): an attacker a requirement forces into combat costs nothing
// at home, so it joins that kill as margin against the blocks and the
// attack triggers (Hellrider's) it adds, rather than going at the seat
// its ordinary price prefers. In 151012 B turn 7 (M1) the Goblin owed
// by Goblin Rabblemaster went at a seat on 12 while the all-in left its
// target on 3.
func (p *Policy) killUnderway(st *state, def *SeatEval) bool {
	if def.Life <= 0 || def.CantLoseLife || def.NoDamage {
		return false
	}
	if n, _ := declaredAgainst(st, def.ID, false); n == 0 {
		return false
	}
	return p.lethalPush(st, def)
}

// openSeatsFirst reorders the seats the attrition plan tries
// (Config.AttritionOpenSeats, #6609): first the seats where nothing can
// block any creature of mine that could join a swing there, then the
// rest, each group in the order given. A judged window had Goreclaw's
// attrition line go at the focus seat, into an untapped Adeline 4/4,
// while a seat with no creatures was open to the same line.
func openSeatsFirst(st *state, moves []legal.Move, order []*SeatEval) []*SeatEval {
	open := make([]*SeatEval, 0, len(order))
	var rest []*SeatEval
	for _, def := range order {
		if seatOpenToSwing(st, moves, def) {
			open = append(open, def)
		} else {
			rest = append(rest, def)
		}
	}
	return append(open, rest...)
}

// seatOpenToSwing reports whether def has nothing that can block any of
// my creatures that could attack it this turn, and there is at least one.
func seatOpenToSwing(st *state, moves []legal.Move, def *SeatEval) bool {
	if def.Life <= 0 || def.CantLoseLife {
		return false
	}
	committed, joinable := raceSwing(st, moves, def)
	if len(committed)+len(joinable) == 0 {
		return false
	}
	for _, c := range append(committed, joinable...) {
		if canBeBlockedAt(st, def.ID, c) {
			return false
		}
	}
	return true
}
