package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// idle_ping.go is #7362's Config.PingPlayersOnlyToKill: a creature's own
// counters fired at a player only as part of a kill.
//
// A ping at a player paid with the bot's creature's +1/+1 counters was
// priced one counter at a time: the damage against one counter's power
// and toughness, and the last counter against what was left of a 1/1.
// At a player on low life every ping priced above a pass, and the sum
// was a whole creature traded for damage that killed no one: data37's
// 937511 B fired a 7/7 Walking Ballista's seven counters at a seat on 8
// and left it on 1. With the switch on, such a ping is taken only by
// pingFinish (#6610, the pings reach a kill) or as doomedFire (#6682,
// the creature is dying anyway); a ping at a creature or a planeswalker
// keeps its price.

// idlePlayerPing reports whether m is a ping at a player paid with
// counters from its own creature source, which decideGeneral leaves to
// pingFinish and doomedFire (Config.PingPlayersOnlyToKill).
func (p *Policy) idlePlayerPing(st *state, m legal.Move) bool {
	if !p.cfg.PingPlayersOnlyToKill || m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	if len(ap.Targets) == 0 {
		return false
	}
	for _, t := range ap.Targets {
		if t.Kind != "player" || t.ID == st.me {
			return false
		}
	}
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me || !isCreature(src) {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	if row == nil || row.CounterCostN <= 0 || !row.CounterCostSelf || pingEntry(row) <= 0 {
		return false
	}
	return true
}
