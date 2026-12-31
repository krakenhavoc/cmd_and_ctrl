package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// punisher_sure_crack.go is Config.PunisherSureCrack (#10316): an
// attack-count trigger whose damage takes the bot into reach of a swing
// it can't block.
//
// attackPunisherGate (attack_punisher.go) refuses a firing whose damage
// is the bot's last life, and sends any attacker a kill still needs. The
// firing's damage short of that was priced only as gifts. In the look44
// audit (develop 815694129, seed 44440204, round 6) mono-green stompy was
// on 13 beside heuristic2's Aurelia, the Law Above: a 10/8 flier with
// first strike and protection from green, which nothing on its all-green
// board could block. Its all-in at a seat on 18 needed a fifth attacker,
// which set off Aurelia's five-attacker trigger: 3 damage, 13 to 10. The
// kill was made, and Aurelia's swing killed the bot the next turn.
//
// With the switch on, the attacker that brings the count to such a
// trigger stays home when the firing's net damage to the bot, short of
// its life, leaves it on no more than one opponent's crack-back through
// the creatures it keeps home (homeBlockers, less the attacker unless it
// is vigilant), counting only the attackers none of them could block, as
// crack_sure_killer.go reads them. The bot must be out of that reach
// before the firing: a death it already faces is not the firing's. The
// attacked seat's creatures are left out, since the kill may take them.
// An attack at the last opponent left wins the game, and is sent. So is
// any attack at a team table, whose one swing team_race.go reads.

// punisherSureCrack is the name of the opponent whose unblockable swing
// the firing gifts puts the bot in reach of, or "" when there is none.
func (p *Policy) punisherSureCrack(st *state, gifts map[string]*giftAmounts, atk *protocol.CardView, def *SeatEval) string {
	return p.punisherSureCrackOf(st, gifts, func(b *protocol.CardView) bool {
		return b.InstanceID == atk.InstanceID && !hasKeyword(atk, "vigilance")
	}, def)
}

// punisherSureCrackOf is punisherSureCrack with gone naming the creatures
// that leave home: the attacker, or the whole push (#10353,
// attack_punisher_push.go).
func (p *Policy) punisherSureCrackOf(st *state, gifts map[string]*giftAmounts, gone func(*protocol.CardView) bool, def *SeatEval) string {
	if !p.cfg.PunisherSureCrack || st.view == nil || st.myEval == nil || st.myEval.CantLoseLife || st.teamOpponents() || p.ownTurnNext(st) {
		return ""
	}
	if g := gifts[st.me]; g == nil || g.damage <= 0 {
		return ""
	}
	net, _, _ := st.giftsTake(gifts, st.me)
	life := st.myEval.Life
	after := life - net
	if net <= 0 || after <= 0 {
		return ""
	}
	living := 0
	for _, o := range st.opps {
		if o != nil && !o.Eliminated && o.Life > 0 {
			living++
		}
	}
	if living <= 1 {
		return ""
	}
	var home []*protocol.CardView
	for _, b := range homeBlockers(st) {
		if !gone(b) {
			home = append(home, b)
		}
	}
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.ID == def.ID || st.sameLife(o.ID, st.me) {
			continue
		}
		through := 0
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != o.ID || !st.canCrackBack(c) || hasKeyword(c, "infect") {
				continue
			}
			blocked := false
			for _, b := range home {
				if couldBlock(st, st.me, c, b) {
					blocked = true
					break
				}
			}
			if !blocked {
				through += st.threatHit(c)
			}
		}
		if through >= after && through < life {
			return st.seatName(o.ID)
		}
	}
	return ""
}
