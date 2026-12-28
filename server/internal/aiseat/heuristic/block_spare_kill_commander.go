package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_spare_kill_commander.go is Config.SpareKillSparesCommander: the
// bot's own commander does not join a gang that already kills its
// attacker only to give the kill damage to spare.
//
// BlockSpareKill (#7142, block_poison.go) credits a blocker that turns a
// gang kill with no damage to spare into a safe one with the trick-risk
// share of the kill (Config.BlockTrickShare), less what the attacker's
// damage now takes from the gang that it did not before. The attacker's
// controller picks where that damage goes (CR 510.1c), and the price of
// what it takes is the blocker's body or board value (blockerLossNow).
// For the bot's own commander that leaves out the trip home: it comes
// back only by being cast again from the command zone, for {2} more
// than the last time (CR 903.8), and the turn it was spent on is gone.
//
// Seed 2521020, game 981a9a69 (mono-green-stompy, mono-white-weenie,
// boros-voltron, wubrg-dragons), round 8 (turn 29), seat 3: the bot on 11
// life had Arbor Elf (3/1) on Ajani's Pridemate (3/3), a kill already.
// It added Goreclaw, Terror of Qal Sisma (4/3), its commander cast twice,
// for "a kill with damage to spare" (+0.13). The Pridemate's 3 damage
// went on Goreclaw, the Elf lived, and Goreclaw's next cast cost {4}
// more.
//
// With the switch on, the spare-damage credit is zero when the losses
// of the gang with the new blocker take one of the bot's own commanders
// that the gang without it did not lose. The block then has to pay for
// itself as any other: what it saves, less what it loses. A commander
// that adds no loss (the attacker's damage still goes elsewhere) keeps
// the credit. Off (the baseline and
// `heuristic-without:SpareKillSparesCommander`) the credit is as before.

// spareKillTakesCommander reports whether the attacker's damage, with
// gang blocking it where have did before, now kills one of the bot's own
// commanders. False with the switch off.
func (p *Policy) spareKillTakesCommander(st *state, atk *protocol.CardView, have, gang []*protocol.CardView) bool {
	if !p.cfg.SpareKillSparesCommander {
		return false
	}
	before := p.blockLosses(st, atk, have)
	for _, c := range p.blockLosses(st, atk, gang) {
		if c != nil && c.IsCommander && !c.IsToken && c.Owner == st.me && c.Controller == st.me && !containsCard(before, c) {
			return true
		}
	}
	return false
}
