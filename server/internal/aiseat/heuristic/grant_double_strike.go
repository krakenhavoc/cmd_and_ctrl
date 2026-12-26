package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// grant_double_strike.go is Config.GrantsReadDoubleStrike (#8564): a
// double striker's two hits in the checks that ask whether a toughness
// grant keeps a creature alive.
//
// grantOutlasts compares the pumped toughness with the damage it is
// handed, and every caller handed it combatPower: once. A double
// striker deals its power in both combat damage steps (CR 702.4b), and
// losses and gangKills already read it so. So in bot199's audit a 3/3
// double striker blocked by the bot's 3/4 read as stopped by a +2/+2
// instant: the block was priced "saved by a spell in hand" (+6.37
// against a plain trade's +2.07), and after the block the bot cast the
// +2/+2 on a 5/6 that 3 + 3 still kills. trickRisk (block_trade.go)
// measured a blocker's margin the same way, so a 4/7 in front of that
// 3/3 read as 4 to spare where it has 1.

// grantDamage is the combat damage src deals the creature it fights,
// for the grant checks: twice its power for a double striker when
// Config.GrantsReadDoubleStrike, else its power once. It errs high: a
// first striker that kills src in the first step takes only the first
// hit, and then the grant is not what saves it.
func (p *Policy) grantDamage(src *protocol.CardView) int {
	pw := combatPower(src)
	if p.cfg.GrantsReadDoubleStrike && pw > 0 && hasKeyword(src, "double strike") {
		return 2 * pw
	}
	return pw
}

// grantDeathDamage is combatDeath's damage to c with each double
// striker among foes counted twice, when Config.GrantsReadDoubleStrike.
// A blocker blocks one attacker; an attacker takes what its unprotected
// blockers deal, as combatDeath sums it.
func (p *Policy) grantDeathDamage(c *protocol.CardView, foes []*protocol.CardView, dmg int) int {
	if !p.cfg.GrantsReadDoubleStrike {
		return dmg
	}
	for _, f := range foes {
		if c.BlockingTarget == "" && protectedFrom(c, f) {
			continue
		}
		dmg += p.grantDamage(f) - combatPower(f)
	}
	return dmg
}
