package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_free_gang.go is Config.BlockFreeGangKills (#7141): a gang of
// blockers whose deaths the bot's own payoffs pay for is built up one
// blocker at a time until it kills the attacker.
//
// The bot declares one block at a time. A gang of small creatures kills
// a big attacker only once enough of them stand in front of it, and each
// blocker before the last adds no kill and one more creature the
// attacker's damage can kill, so no step was worth declaring. In blocks1's
// t13w05 (seed 142308, round 11, seat 3, orzhov-aristocrats) the bot,
// with Dictate of Erebos and Teysa Karlov out, chumped a 5/5 Valgavoth
// with one Spirit token. Six Spirits and a Faerie Rogue kill it, and
// every token that dies makes each opponent sacrifice two creatures: the
// deaths cost the bot nothing (BlockDeathCredits prices each at no more
// than what the payoffs return).
//
// With the switch on, a block whose new blockers all die for free
// (blockerLoss no more than ownDeathCredit) is also credited the kill
// of the attacker (tradeKillValue less attackerDeathCost) when the
// other creatures offered a block of the same attacker that also die
// for free, added biggest power first, complete a gang that kills it.
// Each step of the gang is then worth declaring, and the step that
// completes the kill takes decideBlock's own kill price instead. A gang
// that needs a creature whose death costs something is left as it was.

// freeGangKill is the kill credit for the block of atk by gang (have
// plus adding) when free deaths complete a kill of it. Zero when the
// block already kills, a new blocker's death costs something, no such
// gang kills, or the switch is off.
func (p *Policy) freeGangKill(st *state, moves []legal.Move, atk *protocol.CardView, gang, adding []*protocol.CardView) float64 {
	if !p.cfg.BlockFreeGangKills || atk == nil || atk.AttackBand != 0 || gangKills(atk, gang) {
		return 0
	}
	for _, b := range adding {
		if !p.freeDeath(st, b) {
			return 0
		}
	}
	seen := make(map[string]bool, len(gang))
	for _, g := range gang {
		seen[g.InstanceID] = true
	}
	var extra []*protocol.CardView
	for i := range moves {
		if moves[i].Kind != legal.KindBlock || moves[i].Type == legal.TypeDeclareBlockers {
			continue
		}
		a, bs := st.blockMove(moves[i])
		if a == nil || a.InstanceID != atk.InstanceID || len(bs) != 1 || seen[bs[0].InstanceID] {
			continue
		}
		seen[bs[0].InstanceID] = true
		if p.freeDeath(st, bs[0]) {
			extra = append(extra, bs[0])
		}
	}
	slices.SortStableFunc(extra, func(a, b *protocol.CardView) int { return combatPower(b) - combatPower(a) })
	all := slices.Clip(gang)
	for _, e := range extra {
		if gangKills(atk, all) {
			break
		}
		all = append(all, e)
	}
	if !gangKills(atk, all) {
		return 0
	}
	return max(p.tradeKillValue(st, atk)-p.attackerDeathCost(st, atk, true), 0)
}

// freeDeath reports whether the bot's creature c dies for free in a
// block: what its death costs (blockerLoss) is no more than what the
// bot's death payoffs return for it (ownDeathCredit).
func (p *Policy) freeDeath(st *state, c *protocol.CardView) bool {
	return p.cfg.BlockTradesByCard && p.blockerLoss(st, c) <= p.sweptDeathCredit(st, c, p.ownDeathCredit(st, c))
}
