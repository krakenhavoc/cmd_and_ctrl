package heuristic

import (
	"encoding/json"
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_dry_run.go — #7207: which creatures the bot's own attack
// planner would send this turn, asked before combat.
//
// A price that guesses an attack from one creature's attackValue or
// pumpAttackGain says nothing about the swing the bot then declares:
// the keep-home, race and attrition plans decide who goes (combat.go's
// decideAttack). The aggro2 round's first cut of #7207 priced moving
// Lightning Greaves onto a summoning-sick creature by pumpAttackGain, and
// in 18 replays only 2 of the 6 creatures it moved onto then attacked.
//
// plannedAttack asks decideAttack itself. It copies the view, sets it to
// the declare-attackers step, offers each of the bot's creatures that can
// attack a plain attack at each live opponent (not one its
// AttackTargetRestrictions bar, and not one whose attack tax the mana
// left cannot pay), and declares the planner's pick, one attacker at a
// time, until the planner stops. The run is on a scratch Policy with a
// copy of the focus memory, so the real one is not moved. It is an
// estimate: blockers' tricks, attack triggers and planeswalker attacks
// are as the planner reads them before combat, and the mana the move
// itself spends is not taken off the tax budget.

// dryRunMaxAttackers bounds the declarations one dry run makes.
const dryRunMaxAttackers = 16

// plannedAttack is the set of the bot's creatures decideAttack sends
// from view (a modified copy of st.view), each with the seat it goes at.
func (p *Policy) plannedAttack(st *state, view protocol.GameView) map[string]string {
	return p.dryRunAttack(st, view, p.spareMana(st), nil)
}

// dryRunAttack is plannedAttack with spare mana for the attack taxes.
// each, when it is not nil, is called with every pick before it is
// declared: the scratch policy, its state and the moves it chose from.
func (p *Policy) dryRunAttack(st *state, view protocol.GameView, spare int, each func(q *Policy, qs *state, moves []legal.Move, ap attackParams)) map[string]string {
	sent, _, _ := p.dryRunAttackMetered(st, view, spare, each, 0)
	return sent
}

// dryRunAttackMetered is dryRunAttack on a meter (#10267,
// equip_dry_run_cap.go): with budget above nothing, work is the estimates
// the run's planner made afresh, and a run whose declarations have made
// more than budget of them stops, cut, with what it had sent so far. The
// meter only counts: a run that is not cut is dryRunAttack's.
func (p *Policy) dryRunAttackMetered(st *state, view protocol.GameView, spare int, each func(q *Policy, qs *state, moves []legal.Move, ap attackParams), budget int) (sent map[string]string, work int, cut bool) {
	me, err := uuid.Parse(st.me)
	if err != nil || len(st.opps) == 0 {
		return nil, 0, false
	}
	q := &Policy{cfg: p.cfg, agg: p.agg}
	if p.agg.avoid != nil {
		q.agg.avoid = make(map[string]int, len(p.agg.avoid))
		for k, v := range p.agg.avoid {
			q.agg.avoid[k] = v
		}
	}
	v := view
	v.Battlefield.Cards = append([]protocol.CardView(nil), view.Battlefield.Cards...)
	v.Turn.Step = "declare_attackers"
	v.Turn.AttackTargets = nil
	sent = map[string]string{}
	for range dryRunMaxAttackers {
		moves := []legal.Move{{Type: legal.TypePassPriority, Player: me, Kind: legal.KindPass, Label: "Pass"}}
		for i := range v.Battlefield.Cards {
			c := &v.Battlefield.Cards[i]
			if c.Controller != st.me || c.AttackingTarget != "" || !couldAttack(c) || hasRestriction(c, "cant_attack") {
				continue
			}
			for _, o := range st.opps {
				if o.Eliminated || barredFrom(c, o.ID) {
					continue
				}
				tax, known := st.seatAttackTax(o.ID)
				if !known || tax > spare {
					continue
				}
				m := legal.Move{
					Type: legal.TypeDeclareAttacker, Player: me, Kind: legal.KindAttack,
					Label:  "Attack with " + c.Name,
					Params: attackParamsJSON(c.InstanceID, o.ID),
				}
				if id, err := uuid.Parse(c.InstanceID); err == nil {
					m.Source = id
				}
				if tax > 0 {
					m.Cost = &legal.MoveCost{Mana: manaString(tax)}
				}
				moves = append(moves, m)
			}
		}
		if len(moves) == 1 {
			break
		}
		qs := q.newState(aiseat.Input{View: v, Seat: me, Moves: moves})
		if budget > 0 {
			if m := qs.crackMemo(); m != nil {
				m.work = &work
			}
		}
		// #7538: the savers stay home here too (attack_keeps_savers.go).
		km, back := q.keepSaversHome(qs, moves)
		d, ok := q.decideAttack(qs, km)
		d = back(d)
		if budget > 0 && work > budget {
			return sent, work, true
		}
		if !ok || d.Index <= 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindAttack {
			break
		}
		ap := decode[attackParams](moves[d.Index].Params)
		if each != nil {
			each(q, qs, moves, ap)
		}
		for i := range v.Battlefield.Cards {
			if c := &v.Battlefield.Cards[i]; c.InstanceID == ap.Attacker {
				c.AttackingTarget = ap.Target
				if !hasKeyword(c, "vigilance") {
					c.Tapped = true
				}
			}
		}
		if tax, _ := st.seatAttackTax(ap.Target); tax > 0 {
			spare -= tax
		}
		sent[ap.Attacker] = ap.Target
	}
	return sent, work, false
}

// barredFrom reports whether c may not attack seat (its
// AttackTargetRestrictions name the seat).
func barredFrom(c *protocol.CardView, seat string) bool {
	for _, r := range c.AttackTargetRestrictions {
		if r.Player == seat {
			return true
		}
	}
	return false
}

// manaString is n generic mana as a cost string, "{n}".
func manaString(n int) string {
	return "{" + strconv.Itoa(n) + "}"
}

// attackParamsJSON is a plain attack move's params.
func attackParamsJSON(attacker, target string) json.RawMessage {
	raw, _ := json.Marshal(map[string]string{"attacker": attacker, "target": target})
	return raw
}
