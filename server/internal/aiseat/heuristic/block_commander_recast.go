package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_commander_recast.go is Config.BlockChargesCommanderRecast
// (#8815): the bot's own commander lost in a block costs its recast.
//
// blockerLossNow priced a blocker that dies at its body, its board value
// at most, for a commander as for any card. Every other place the bot
// gives up its own commander charges the recast as well: the edict
// (sacrificeLoss), the outlet (outlet_commander.go, #8554), its own fight
// (own_fight_row.go) and the counter it lets resolve (counter_commander.go)
// add CommanderBonus, the deck's best card, and Weights.CommanderTax for
// the {2} its next cast adds and for each {2} already added (CR 903.8),
// since a commander that dies goes home and is cast again from there
// (CR 903.9a). A block did not, so the price of a commander's chump did
// not climb with its tax.
//
// In seed 2330501 (the otc precon table, turn 14) the bot had cast Stella
// Lee, Wild Card three times. It blocked a 4/4 Elemental with her, a
// 3/3, to keep Ugin, the Ineffable on 1 loyalty after its −3 ("block for
// my planeswalker", +1.60). She died, and the next cast cost {8} more.
//
// With the switch on, a block that loses the bot's own commander and
// does not kill the attacker also costs Weights.CommanderTax for each
// cast already made: the {2}s its recast pays again on top of its
// printed cost. A trade is left as it was: the judged positions in which
// a commander trades with an opposing one (Atraxa's deathtouch into
// Dragonlord Ojutai, Olivia into Syr Konrad) take it at any tax. The first death adds
// nothing: the body price already counts the card as gone for good,
// though it comes back for {2}, and the judged block positions that a
// first-cast commander blocks in stay as they were. The charge is scaled,
// as an edict's is, by the chance it returns by itself
// (sacrificeReturnKeep) and by the bot's own sweep next turn
// (sweptNextTurn). It is added where a block's deaths are priced
// (blockLossValue), which knows whether the group kills, not to
// blockerLoss, which also prices the counters a
// wither attacker leaves on a survivor. A block that saves the bot's life
// still pays: desperateSaved is far above the charge. Off (the baseline
// and `heuristic-without:BlockChargesCommanderRecast`) it is priced as
// any other card.

// blockCommanderRecast is what losing blocker c costs beyond its body
// when it is the bot's own commander: zero for any other creature and
// with the switch off.
func (p *Policy) blockCommanderRecast(st *state, c *protocol.CardView) float64 {
	if !p.cfg.BlockChargesCommanderRecast || c == nil || !c.IsCommander || c.IsToken || c.Owner != st.me || c.Controller != st.me {
		return 0
	}
	return st.w.CommanderTax * float64(st.commanderCasts(c.InstanceID)) * st.sacrificeReturnKeep(p.cfg, c)
}
