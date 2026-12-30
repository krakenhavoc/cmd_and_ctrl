package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_defender_grant.go is Config.AttackReadsDefenderGrants (#10066):
// the grant a defender can give its blocker after blocks, priced into
// the attack.
//
// attackValueOf read a block at the blocker's printed stats, so Hornet
// Queen 2/2 with deathtouch swung into Aurelia, the Law Above as
// "blockers can't profit" while Mother of Runes stood untapped beside
// her: Aurelia blocked, Mother gave her protection from green, and the
// Queen died for nothing (game 3192008, round 8). The block side has
// read the bot's own grant since #6637 (heldGrantSaves). This is the
// attacking twin, read from public information only: the defender's
// untapped source on the battlefield, its activation's declared purpose
// and legal targets, and the mana the defender has open.

// defenderGrantSaves reports whether def can give blocker b a grant
// after blocks that keeps it alive against atk's damage: protection from
// a colour atk has, indestructible, or toughness past the damage.
func (p *Policy) defenderGrantSaves(st *state, def *SeatEval, atk, b *protocol.CardView) bool {
	if !p.cfg.AttackReadsDefenderGrants || def == nil || atk == nil || b == nil || b.Controller != def.ID {
		return false
	}
	foes := []*protocol.CardView{atk}
	dmg := p.grantDamage(atk)
	for _, src := range st.bfCards() {
		if src.Controller != def.ID || src.Unimplemented {
			continue
		}
		for i := range src.ActivatedAbilities {
			pump := grantUsableBy(st, def.ID, src, &src.ActivatedAbilities[i], b)
			if pump != nil && grantOutlasts(b, pump, foes, dmg) {
				return true
			}
		}
	}
	return false
}
