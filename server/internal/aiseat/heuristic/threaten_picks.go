package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// threaten_picks.go — #7118: a threaten's pick by what the creature does
// for the bot this turn.
//
// Coercive Recruiter's "gain control of target creature until end of
// turn. Untap that creature. It gains haste" declares no purpose, so its
// pick was priced as removal (the opponent's most valuable body, a
// Yawgmoth whose rows would only eat the bot's own creatures, over an
// Atraxa that swings for 4 in the air) or, among the bot's own, by
// own_pick_gain's flat read (an untapped Regal Behemoth that could
// already attack, over a summoning-sick Raging Regisaur the haste would
// send in). The creature comes back at end of turn, so what the pick
// buys is this turn's attack.
//
// With Config.PriceThreatenPicks, a pick_target for the bot's own trigger
// whose label reads "gain control of target creature until end of turn",
// before its attackers on its own turn, prices each creature at its best
// attack (attackValue) as an untapped hasty creature of the bot's, plus,
// for an opponent's creature, the blocker its controller loses for the
// turn. A creature of the bot's own that is untapped and could attack
// anyway gains nothing.

// threatenLabel reports whether a trigger label is a threaten: control of
// a creature until end of turn.
func threatenLabel(l string) bool {
	return strings.Contains(l, "gain control of target creature until end of turn")
}

// threatenPickValue prices a threaten's pick, and whether it applies.
func (p *Policy) threatenPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceThreatenPicks || ch == nil || ch.PickTarget == nil || len(targets) == 0 {
		return 0, false
	}
	if !st.myTurn || (st.step != "precombat_main" && st.step != "begin_combat" && st.step != "upkeep" && st.step != "draw") {
		return 0, false
	}
	if src := st.bf[ch.Source]; src == nil || src.Controller != st.me || !threatenLabel(outcomeLabel(ch, src)) {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" && t.Kind != "" || c == nil || !isCreature(c) {
			continue
		}
		v += p.threatenedAttack(st, c)
	}
	return v, true
}

// threatenKill is the price of a threaten whose creature turns the
// bot's attack into a kill this turn: the swing then ends a seat.
const threatenKill = 5.0

// threatenDamage is the price of each point the creature adds to the
// swing's damage through the defender's blockers.
const threatenDamage = 0.1

// threatenedAttack is what taking c until end of turn, untapped and with
// haste, is worth to the bot's attack this turn: its own best attack, or
// the damage it adds to the bot's whole swing at one seat and the kill
// when that swing then kills, whichever is more; plus, for an opponent's
// untapped creature, the blocker it no longer is.
func (p *Policy) threatenedAttack(st *state, c *protocol.CardView) float64 {
	if c.Controller == st.me && !c.Tapped && !c.SummoningSick {
		return 0
	}
	atk := *c
	atk.Controller, atk.Tapped, atk.SummoningSick = st.me, false, false
	if atk.Power <= 0 || hasKeyword(&atk, "defender") {
		return 0
	}
	// The view's order, not the state's map: lockstep replays must
	// decide the same way twice.
	var board []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		if b := st.bf[st.view.Battlefield.Cards[i].InstanceID]; b != nil {
			board = append(board, b)
		}
	}
	var team []*protocol.CardView
	for _, b := range board {
		if b.Controller == st.me && b.InstanceID != c.InstanceID && couldAttack(b) {
			team = append(team, b)
		}
	}
	best := 0.0
	for _, o := range st.opps {
		if o == nil || o.Life <= 0 {
			continue
		}
		if a, _ := p.attackValue(st, &atk, o, 0, 0); a > best {
			best = a
		}
		var blockers, without []*protocol.CardView
		for _, b := range board {
			if b.Controller == o.ID && isCreature(b) && !b.Tapped {
				blockers = append(blockers, b)
				if b.InstanceID != c.InstanceID {
					without = append(without, b)
				}
			}
		}
		before := lethalCombat(st, o.ID, team, blockers)
		after := lethalCombat(st, o.ID, append(team[:len(team):len(team)], &atk), without)
		gain := float64(after-before) * threatenDamage
		if before < o.Life && after >= o.Life {
			gain += threatenKill
		}
		if gain > best {
			best = gain
		}
	}
	if c.Controller != st.me && !c.Tapped {
		best += tappedBlocker
	}
	return best
}
