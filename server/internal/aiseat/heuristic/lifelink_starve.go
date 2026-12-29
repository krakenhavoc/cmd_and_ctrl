package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// lifelink_starve.go is Config.PushStarvesLifelink: the all-in push
// leaves home the attackers that give a seat's lifelink blocker a block
// (look25).
//
// #6727 (lifelink_blocks.go) charges a kill check the life a seat's
// lifelink blockers gain by blocking. That gain needs an attacker the
// blocker can block, but the push asks only whether everything the bot
// could send kills, so one attacker the blocker can reach undid the
// whole kill. Seed 2525200's table, game 4b4220ba (curated table 3,
// develop 9c5cdc3a5), round 8: izzet-spellslinger had seven 1/1 Bird
// Illusions and two Drakes, all flying, and Talrand, who doesn't fly, at
// a seat on 4 whose one flier was a 1/1 Thopter and whose Wurmcoil
// Engine has lifelink. With Talrand in the swing, Wurmcoil blocks him and
// gains 6, so 9 through reads as 3 and the seat as alive. The bot sent 5
// power at a seat on 35 instead, and the seat on 4 lived a round more.
//
// With the switch on, a push that does not kill is asked again without
// the attackers not yet declared that one of the seat's lifelink
// blockers could block. If that kills, the seat is pushed, and those
// attackers are not sent at it (they may still attack elsewhere or stay
// home). Attackers already declared stay in the count: they are
// attacking whatever the bot thinks of them.

// starveLifelink is sw without its undeclared attackers that one of
// defender's lifelink blockers with power could block, and whether any
// were taken out (and some are left).
func starveLifelink(st *state, defender string, sw, blockers []*protocol.CardView) ([]*protocol.CardView, bool) {
	var links []*protocol.CardView
	for _, b := range blockers {
		if hasKeyword(b, "lifelink") && combatPower(b) > 0 {
			links = append(links, b)
		}
	}
	if len(links) == 0 {
		return sw, false
	}
	out := make([]*protocol.CardView, 0, len(sw))
	for _, a := range sw {
		if a.AttackingTarget == "" && feedsLifelink(st, defender, a, links) {
			continue
		}
		out = append(out, a)
	}
	return out, len(out) < len(sw) && len(out) > 0
}

// feedsLifelink reports whether one of links could block a.
func feedsLifelink(st *state, defender string, a *protocol.CardView, links []*protocol.CardView) bool {
	if combatPower(a) <= 0 {
		return false
	}
	for _, b := range links {
		if hasKeyword(b, "lifelink") && combatPower(b) > 0 && couldBlock(st, defender, a, b) && !grantedProtection(a, b) && !protectedFrom(a, b) {
			return true
		}
	}
	return false
}

// feedsStarvedKill reports whether atk, not yet declared, is one of the
// attackers the push at def left out: the whole swing does not kill def,
// the swing without them does, and one of def's lifelink blockers could
// block atk.
func (p *Policy) feedsStarvedKill(st *state, def *SeatEval, atk *protocol.CardView) bool {
	if !p.cfg.PushStarvesLifelink || !p.cfg.SearchLethal || atk == nil || atk.AttackingTarget != "" {
		return false
	}
	blockers := defenderBlockers(st, def.ID)
	if !feedsLifelink(st, def.ID, atk, blockers) {
		return false
	}
	return !p.lethalPushFrom(st, def, nil, false)
}
