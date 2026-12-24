package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_spare_token.go is Config.BlockSpareToken (#6791): a spare token
// chumps an attacker that would kill the bot in three hits.
//
// Away from BlockChumpLife and the next attack (block_next_attack.go) the
// damage a block saves is priced at Weights.Life, 0.12 a point. In
// judged-591102c2-1494-s0 the bot is on 21 life and Purphoros, a 7/5
// commander with Torbran beside it, hits for 9. That came to about one
// point, less than a 1/2 Plant costs, so seven untapped Plants watched it
// connect. A chump there costs one body of seven and saves a turn of a
// three-turn clock.
//
// With the switch on, a block by tokens prices the damage it saves at half
// DesperateDamage a point (BlockNextAttack, one hit nearer death, pays the
// whole), when all of these hold:
//
//   - the attacker's hit, on its own, kills in spareTokenHits of them: off
//     the bot's life, or off the commander-damage track for a commander;
//   - the bot keeps, after the block, another free creature token that can
//     block this attacker for each attacker now pointed at it, so the same
//     attack can be chumped again next turn;
//   - the bot's own next attack does not need the token for the kill.
//
// The last two are what "spare" means: the token's worth as next turn's
// chump is covered, and what is left is its body, which blockerLoss
// charges.

// spareTokenHits is how many hits like this one kill the bot for its
// attacker to be worth a spare token.
const spareTokenHits = 3

// spareTokenBlock reports whether adding are spare tokens in front of atk,
// a block that saves `saved` of the bot's life.
func (p *Policy) spareTokenBlock(st *state, atk *protocol.CardView, adding []*protocol.CardView, incoming map[string]*protocol.CardView, life, saved int) bool {
	if !p.cfg.BlockSpareToken || st.view == nil || saved <= 0 || !allSpareTokens(adding) {
		return false
	}
	left := life
	if atk.IsCommander && p.cfg.BlockCommanderDamage {
		left = min(left, st.commanderTrack(atk))
	}
	if spareTokenHits*saved < left {
		return false
	}
	spare := 0
	for _, c := range st.creaturesOf(st.me) {
		if c.IsToken && !c.IsCommander && !containsCard(adding, c) &&
			c.BlockingTarget == "" && len(c.BlockingTargets) == 0 && couldBlock(st, st.me, atk, c) {
			spare++
		}
	}
	return spare >= len(incoming) && !st.swingNeeds(atk.Controller, adding)
}

// spareTokenSaved is the price of the damage a spare token's block saves.
func (p *Policy) spareTokenSaved(saved int) float64 {
	return float64(saved) * p.cfg.DesperateDamage / 2
}
