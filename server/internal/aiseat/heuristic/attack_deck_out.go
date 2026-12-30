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
	if team := p.teamAttackRowDraws(st, atk); team > 0 {
		n += team
		if p.cfg.DrawsKeepNextTurn {
			// #10265, as #7174's cast gate: a declaration that empties
			// the library loses at the next draw step.
			return n, n >= st.seat.Library.Count
		}
	}
	return n, n > st.seat.Library.Count
}

// teamAttackRowDraws is Config.AttackDrawsCountTeamRows (#10265): the
// cards the bot's mandatory creature_attacks rows draw it once atk is
// declared. One firing for atk and one for each attacker of the row's
// subtype already declared, since every attack trigger of the
// declaration resolves before combat damage. The Ur-Dragon's "draw that
// many" is one such row, declared Draws 1 for each Dragon; its "then you
// may put" is not an optional draw.
//
// In seed 17911306, turn 12, the bot declared thirteen attackers, eleven
// of them Dragons, from a library of 6 and lost to the empty draw at 10
// life. Under Config.DrawsKeepNextTurn such a declaration also leaves a
// card in the library.
func (p *Policy) teamAttackRowDraws(st *state, atk *protocol.CardView) int {
	if !p.cfg.AttackDrawsCountTeamRows || st.view == nil {
		return 0
	}
	n := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			pp := r.Purpose
			if r.Kind != "triggered" || pp == nil || pp.Fires != "creature_attacks" || pp.Draws <= 0 ||
				optionalDrawRow(r.Label) || !spellOfFiresSubtype(atk, pp.FiresSubtype) {
				continue
			}
			fired := 1
			for j := range st.view.Battlefield.Cards {
				d := &st.view.Battlefield.Cards[j]
				if d.Controller == st.me && d.InstanceID != atk.InstanceID && d.AttackingTarget != "" && spellOfFiresSubtype(d, pp.FiresSubtype) {
					fired++
				}
			}
			n += pp.Draws * fired
		}
	}
	return n
}

// optionalDrawRow reports whether a row's label makes its draw optional:
// a "you may" before its first "draw". The Ur-Dragon's "draw that many
// cards, then you may put" draws for sure.
func optionalDrawRow(label string) bool {
	l := strings.ToLower(label)
	may := strings.Index(l, "you may")
	if may < 0 {
		return false
	}
	draw := strings.Index(l, "draw")
	return draw < 0 || may < draw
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
