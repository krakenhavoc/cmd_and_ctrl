package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_walker_trample.go is Config.TramplersKillWalkers (#9180): a
// trampler that kills a planeswalker whatever blocks it.
//
// The walker prices read a block as keeping all of the attacker's
// loyalty damage, trample or not, and sureWalkerKill (#7611) skipped any
// attacker that can be blocked. So on seed 9100100, round 6, Kalonian
// Hydra went at a player on an attrition plan past Elspeth, Sun's
// Champion on 4 loyalty with three 1/1s to defend her, and her -3 then
// destroyed it. Every one of them in front of the 8/8 leaves 5.
//
// The kill is certain when the attacker's power, less what the engine
// makes it assign every creature that could block it (CR 702.19b), is
// the loyalty left. Its power is read as its own attack trigger leaves
// it (attackGrown: the Hydra is a 4/4 until it attacks). First strikers
// that could kill it before it deals damage make it uncertain. The
// attack is then worth the kill, less what the defender's blocks gain
// it from the attacker itself.

// certainWalkerKill is atk as its own attack trigger leaves it, and
// whether that kills w past every creature in blockers, all of them in
// front of it.
func (p *Policy) certainWalkerKill(st *state, atk, w *protocol.CardView, blockers []*protocol.CardView) (*protocol.CardView, bool) {
	if !p.cfg.TramplersKillWalkers || protectedFrom(w, atk) {
		return atk, false
	}
	up := atk
	if st.attackToCome() {
		up = attackGrown(atk)
	}
	// Power already sent at w counts only past those blockers too.
	left := gangLoyaltyLeft(st, w, atk, len(blockers))
	power := combatPower(up)
	if left <= 0 || power < left {
		return up, false
	}
	if len(blockers) == 0 {
		return up, true
	}
	blockable := func(a, b *protocol.CardView) bool { return couldBlock(st, w.Controller, a, b) }
	if !hasKeyword(up, "trample") || firstStrikeTeamKills(up, blockers, blockable) {
		return up, false
	}
	for _, b := range blockers {
		power -= toughAbsorb(up, b)
	}
	return up, power >= left
}

// certainWalkerKillValue is what atk's certain kill of w is worth: kill,
// w's removal value, less the attacker where a block kills it (net of
// the one blocker it takes along) or all the blockers together do.
func (p *Policy) certainWalkerKillValue(st *state, atk, up *protocol.CardView, blockers []*protocol.CardView, kill float64) float64 {
	killed := max(st.w.CombatValue(up), st.permanentValue(atk)) + p.commanderDeath(st, atk) + st.ownHeldValue(p.cfg, atk)
	worst := 0.0
	for _, b := range blockers {
		if blockerKills, attackerKills := st.soloExchange(up, b, p.cfg.AttackStrikeOrder); blockerKills {
			gain := killed
			if attackerKills {
				gain -= st.w.CombatValue(b)
			}
			worst = max(worst, gain)
		}
	}
	if worst == 0 && len(blockers) > 1 && gangKills(up, blockers) {
		worst = killed
	}
	return kill - worst
}

// walkerDoomed reports whether an attacker already declared at w, other
// than atk, is certain to kill it: a trampler, or one nothing there can
// block (the loyalty left is otherwise read past atk's blockers, not its).
func (p *Policy) walkerDoomed(st *state, atk, w *protocol.CardView) bool {
	if !p.cfg.TramplersKillWalkers {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.AttackingTarget != w.InstanceID || c.InstanceID == atk.InstanceID {
			continue
		}
		blockers, _, _ := p.walkerBlockers(st, c, w)
		if _, ok := p.certainWalkerKill(st, c, w, blockers); ok {
			return true
		}
	}
	return false
}
