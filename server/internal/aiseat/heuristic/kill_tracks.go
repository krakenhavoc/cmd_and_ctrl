package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// kill_tracks.go — #6728: a kill this turn by commander damage or
// poison (Config.KillTracksNow).
//
// lethalPush, the trim and the winning swing asked only whether a swing
// takes a seat's life to zero. attack_next_kill.go already knew the
// other two ways a seat dies, commander damage (CR 704.6c, 903.10a) and
// poison (CR 704.5c), but only as a set-up for next turn. In B seed
// 7131, round 7, heuristic1 had taken 11 from the bot's Aurelia, a
// 14-power flier, with nothing that could block her: one attack was 25
// commander damage. The bot sent her at another seat, "toward next
// turn's kill".
//
// With the knob on, a seat also dies to the swing when one of the bot's
// commanders in it gets enough damage past the seat's best blocks to
// reach the commander-damage limit, or when the infect and toxic
// attackers put enough poison past them. Each track is asked of its
// own attackers against all of the seat's blockers, so the seat spends
// every blocker it has on that track: the answer is a lower bound.

// trackKill reports whether attackers, swung at def this turn, kill it
// by commander damage or poison.
func (p *Policy) trackKill(st *state, def *SeatEval, attackers []*protocol.CardView) bool {
	if def == nil {
		return false
	}
	return p.trackKillPast(st, def, attackers, defenderBlockers(st, def.ID))
}

// trackKillPast is trackKill against these blockers: a kill line may have
// removed some (kill_line_tracks.go).
func (p *Policy) trackKillPast(st *state, def *SeatEval, attackers, blockers []*protocol.CardView) bool {
	if !p.cfg.KillTracksNow || def == nil || def.Life <= 0 || def.Eliminated || len(attackers) == 0 {
		return false
	}
	seat := st.seatByID(def.ID)
	if seat == nil {
		return false
	}
	cmdrLethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		cmdrLethal = s.CommanderDamage
	}
	var poison []*protocol.CardView
	for _, c := range attackers {
		if c.IsCommander && combatPower(c) > 0 &&
			seat.CommanderDamage[c.InstanceID]+blocksThrough(st, def.ID, []*protocol.CardView{st.ownCmdrHit(c)}, blockers) >= cmdrLethal {
			return true
		}
		n := toxic(c)
		if hasKeyword(c, "infect") {
			n += combatPower(c)
		}
		if n > 0 && combatPower(c) > 0 {
			cp := *c
			cp.Power = n
			poison = append(poison, &cp)
		}
	}
	return len(poison) > 0 && seat.Poison+blocksThrough(st, def.ID, poison, blockers) >= st.poisonLimit()
}

// blocksThrough is the damage attackers put past blockers when the
// defender blocks as well as it can: unblockedPower's matching and
// trample bound, before anything that changes the seat's life total
// rather than the damage dealt.
func blocksThrough(st *state, defender string, attackers, blockers []*protocol.CardView) int {
	through, _ := matchBlocks(st.menaceBlocks, attackers, blockers, func(a, b *protocol.CardView) bool {
		return couldBlock(st, defender, a, b) && !grantedProtection(a, b) && !protectedFrom(a, b)
	})
	for _, a := range attackers {
		if hasKeyword(a, "trample") && combatPower(a) > 0 {
			return max(through, trampleBound(st, defender, attackers, blockers))
		}
	}
	return through
}
