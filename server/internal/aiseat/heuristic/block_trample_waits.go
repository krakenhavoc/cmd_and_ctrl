package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_trample_waits.go is Config.BlockNextAttackTrampleWaits (#8840): a
// spare token does not chump a trampler at the desperate price only
// because the life this combat leaves is inside the next attack.
//
// BlockNextAttack (block_next_attack.go, #6791) prices a chump by spare
// tokens at the desperate rate when life less this combat's damage is no
// more than the power attacking the bot: a token that dies now keeps the
// bot out of reach of the same attackers' next swing. In front of a
// trampler that reasoning fails. The chump stops only the token's
// toughness, and the token kept home stops at least as much the next time
// it blocks: the same toughness in front of the same trampler, or a
// non-trampler's whole power, in every opposing combat before the bot
// untaps. In bot231's seed 2312402, turn 16, the bot was on 26 and chumped
// Ghalta, Stampede Tyrant (12/12 trample) with four Warrior 1/1 tokens,
// one at a time, for 1 life each (+0.77 apiece).
//
// The rule holds back only a block where all of these are true:
//
//   - the attacker has trample, and the block kills nothing and leaves
//     some of its damage connecting;
//   - the bot's free creatures that could block it can't grow the block
//     into a kill. A chump on a trampler is the first step of such a gang
//     (seed 2312203, turn 8: four Human 3/3 tokens kill Ghalta the
//     Unstoppable 8/8 for two Humans), and BlockPairKills looks only one
//     partner ahead;
//   - the bot's free spare tokens don't outnumber the opponents'
//     creatures, so none of them is surplus next turn.
//
// Such a block falls through to the rest of decideBlock's rules (the next
// attack kills either way, the next turn's burn, ...), and otherwise to
// MarginalLife, as any other chump at a comfortable total.

// trampleChumpWaits reports whether the block that turns atk's blockers
// from have into gang can wait under Config.BlockNextAttackTrampleWaits.
func (p *Policy) trampleChumpWaits(st *state, atk *protocol.CardView, have, gang []*protocol.CardView) bool {
	if !p.cfg.BlockNextAttackTrampleWaits || st.view == nil || atk == nil || !hasKeyword(atk, "trample") {
		return false
	}
	if gangKills(atk, gang) || p.lifeThrough(atk, gang) <= 0 {
		return false
	}
	grown := append([]*protocol.CardView(nil), gang...)
	spare := 0
	for _, c := range st.creaturesOf(st.me) {
		if c.Tapped || c.AttackingTarget != "" || containsCard(have, c) {
			continue
		}
		if c.IsToken && !c.IsCommander && (containsCard(gang, c) || freeToBlock(c)) {
			spare++
		}
		if !containsCard(gang, c) && freeToBlock(c) && couldBlock(st, st.me, atk, c) {
			grown = append(grown, c)
		}
	}
	if gangKills(atk, grown) {
		return false
	}
	opposing := 0
	for _, o := range st.opps {
		if o.Life > 0 {
			opposing += len(st.creaturesOf(o.ID))
		}
	}
	return spare <= opposing
}

// freeToBlock reports whether c blocks nothing yet.
func freeToBlock(c *protocol.CardView) bool {
	return c.BlockingTarget == "" && len(c.BlockingTargets) == 0
}
