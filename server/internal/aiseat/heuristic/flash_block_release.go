package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// flash_block_release.go — #7791: an opponent's attack releases a held
// flash creature only for a block worth making.
//
// holdsFlash (#6680) let go of a held flash creature in an opponent's
// declare attackers step whenever something attacked the bot. In 40
// curated duels 4 of the 12 creatures cast there never blocked: Faerie
// Mastermind 2/1 and Wan Shi Tong 1/1 could only chump Aurelia at 36 to
// 39 life. Cast in combat, the creature comes down a whole postcombat
// main phase before the end-step cast the hold was waiting for, and
// gains nothing for it.
//
// With Config.FlashReleaseNeedsABlock the attack releases a flash
// creature only when it can block (couldBlock) a creature attacking the
// bot or its permanents and kill it or survive it, or when the attack would kill the bot
// (the unblocked damage reaches its life, or one commander's reaches
// lethal commander damage), where even a chump is worth making. An
// instant that makes creature tokens keeps the old release: its tokens'
// bodies are not on the card.

// flashReleasedByAttack reports whether an opponent's attack at the bot
// releases the held flash card `card` in the declare attackers step.
func (p *Policy) flashReleasedByAttack(st *state, card *protocol.CardView) bool {
	if !p.cfg.FlashReleaseNeedsABlock || card == nil || !isCreature(card) {
		return true
	}
	dmg, cmdrLethal := st.incomingCombatDamage(nil)
	lethal := cmdrLethal || (!st.myEval.CantLoseLife && dmg >= st.myEval.Life)
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller == st.me || !st.attacksMine(a) || !couldBlock(st, st.me, a, card) {
			continue
		}
		if lethal || kills(card, a) || !kills(a, card) {
			return true
		}
	}
	return false
}

// attacksMine reports whether attacker a attacks the bot or a permanent
// it controls or protects, as attackedNow reads an attack.
func (st *state) attacksMine(a *protocol.CardView) bool {
	if a.AttackingTarget == "" {
		return false
	}
	if a.AttackingTarget == st.me {
		return true
	}
	t := st.bf[a.AttackingTarget]
	return t != nil && (t.Controller == st.me || t.ProtectorPlayer == st.me)
}
