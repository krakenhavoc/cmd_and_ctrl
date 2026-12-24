package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// attack_menace.go: a lone blocker does not stop a menace attacker
// (#7630, Config.AttackReadsMenace).
//
// A creature with menace can't be blocked except by two or more
// creatures (CR 702.111b). The choice of seat (canBeBlockedAt), the kill
// check and the race (matchBlocks, Config.MenaceBlocks) read that, but
// the price of one attack at a seat did not: attackValueOf gave the
// defender the best block any one of its creatures could make.
// So a seat with a single 8/8 was open to a 3/3 menace attacker when the
// bot chose where to attack, and the attack was then priced as blocked
// by that 8/8 and lost, and the creature stayed home.
//
// With the switch on, an attacker with menace that fewer than two of the
// defender's untapped creatures could block is priced as unblocked. With
// two or more the price is as before: the block is one the defender can
// make, and the best single blocker's part in it stands for the pair.
//
// An attack at a planeswalker (walkerAttackValue) still counts the lone
// blocker. Reading menace there too is right by the rule, but it sent
// Satya at Tezzeret ahead of the attack a judge wanted
// (judged-806a72d5-2043-s1), so it is left out until that is settled:
// docs/bot-measurements/7630-a-lone-blocker-and-a-menace-attacker.md.

// blockersForMenace is the creatures that can block atk, given those that
// could each legally be declared as one of its blockers: none of them
// when atk has menace and there are fewer than two.
func (p *Policy) blockersForMenace(atk *protocol.CardView, blockers []*protocol.CardView) []*protocol.CardView {
	if p.cfg.AttackReadsMenace && len(blockers) < 2 && hasKeyword(atk, "menace") {
		return nil
	}
	return blockers
}
