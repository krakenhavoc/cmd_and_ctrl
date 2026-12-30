package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_deck_out.go is Config.AttackDrawsCheckLibrary (#7563):
// an attacker whose own "whenever this creature attacks" trigger makes
// the bot draw more cards than its library holds is not declared. The
// trigger resolves in the declare attackers step, before any combat
// damage, and the bot loses the next time state-based actions are
// checked (CR 704.5b), whatever the swing would have done.
//
// In judged49's games the bot declared Ambling Stormshell ("whenever this
// creature attacks, put three stun counters on it and draw three cards")
// from a library of two twice, on a two-turn race each time, and lost
// both games to the empty draw: at 16 life (seed 7590105, round 19) and
// at 32 (seed 7590706, round 14). The row's draw is read from its
// declared purpose (Fires self_attacks, Draws), as attack_pings.go reads
// a self-attack's damage; an optional row ("you may") is left alone.

// attackDrawsDeckOut reports how many cards the triggers of atk's attack
// at target make the bot draw when that is more than its library holds:
// its own rows, and the rows with a condition it meets
// (attack_row_conditions.go, #7638).
func (p *Policy) attackDrawsDeckOut(st *state, atk *protocol.CardView, target string) (int, bool) {
	if atk == nil || st.seat == nil || atk.Controller != st.me {
		return 0, false
	}
	n := 0
	for ri := range atk.AbilityRows {
		r := &atk.AbilityRows[ri]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "self_attacks" || r.Purpose.Draws <= 0 {
			continue
		}
		if strings.Contains(strings.ToLower(r.Label), "you may") {
			continue
		}
		n += r.Purpose.Draws
	}
	n += p.conditionalRowDraws(st, atk, target)
	return n, n > st.seat.Library.Count
}

// attackDeathDecks reports the cards atk's death draws the bot when that
// draws it out and the creatures of the seat it attacks could kill it
// together (#10232, clamp_death_library.go).
func (p *Policy) attackDeathDecks(st *state, atk *protocol.CardView, target string) (int, bool) {
	if atk == nil || atk.Controller != st.me {
		return 0, false
	}
	n, out := p.deathDrawsDeck(st, atk, nil)
	if !out || !couldGangKill(st, attackSeat(st, target), atk) {
		return 0, false
	}
	return n, true
}

// attackDeckOutGate checks decideAttack's pick d. When its attacker's
// attack trigger draws the bot out, it picks again without that
// creature's attacks, or passes. ok is false when d stands.
func (p *Policy) attackDeckOutGate(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.AttackDrawsCheckLibrary || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindAttack {
		return d, false
	}
	doomed := func(m legal.Move) (int, bool) {
		if m.Kind != legal.KindAttack {
			return 0, false
		}
		ap := decode[attackParams](m.Params)
		if n, out := p.attackDrawsDeckOut(st, st.bf[ap.Attacker], ap.Target); out {
			return n, out
		}
		return p.attackDeathDecks(st, st.bf[ap.Attacker], ap.Target)
	}
	n, out := doomed(moves[d.Index])
	if !out {
		return d, false
	}
	atk := st.bf[decode[attackParams](moves[d.Index].Params).Attacker]
	why := fmt.Sprintf("attack: %s's attack trigger draws %d from a library of %d (CR 704.5b)", atk.Name, n, st.seat.Library.Count)
	if k, own := p.attackDrawsDeckOut(st, atk, decode[attackParams](moves[d.Index].Params).Target); !own || k != n {
		why = fmt.Sprintf("attack: %s's death in a block draws %d from a library of %d (CR 704.5b)", atk.Name, n, st.seat.Library.Count)
	}
	var kept []legal.Move
	var index []int
	for i, m := range moves {
		if _, bad := doomed(m); bad {
			continue
		}
		kept = append(kept, m)
		index = append(index, i)
	}
	if d2, ok := p.decideAttack(st, kept); ok && d2.Index >= 0 && d2.Index < len(index) {
		d2.Index = index[d2.Index]
		d2.Reason = why + "; " + d2.Reason
		return d2, true
	}
	for i, m := range moves {
		if m.Kind == legal.KindPass {
			return aiseat.Decision{Index: i, Reason: why}, true
		}
	}
	return d, false
}
