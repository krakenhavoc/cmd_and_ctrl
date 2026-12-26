package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_cmdr_chump.go is Config.CommanderChumpWaits (#8542, judged96): the
// bot's own commander does not chump an opposing commander for commander
// damage while the same chump next turn would stop the same hit.
//
// #6796's commanderSaved prices the damage a block saves from an attacking
// commander on that commander's own track, and desperately once the hit
// would leave BlockChumpLife or less of it. Life has many threats, but the
// track has only one: this commander's next hit. Without trample, a chump
// stops all of that hit, so a blocker that chumps it next turn saves as
// much as one that chumps it now. When the blocker is the bot's commander,
// chumping now also costs a turn of the commander, its tax and what it
// carries. So such a chump gets no commander-damage price at all, and the
// block is priced on the life it saves, as any other. (The track's life
// curve is no help: at 3 left it is as steep as the desperate price.)
//
// In judged96's `judged-6d39e7ab-765-s0` (seed 9610104, round 5) the bot
// was at 27 life with 9 of 21 commander damage from a 9/9 Bello, Bard of
// the Brambles. It chumped with Aurelia, the Law Above while it held Sword
// of Feast and Famine (protection from green) and Generous Gift.
//
// A trampler is left to the desperate price. Each chump of a trampler lets
// all but the blocker's toughness through, so chumping now and again next
// turn can keep the seat alive a turn longer than one chump later. So is a
// hit that finishes the track this combat, a block that kills the attacker,
// and a commander that survives its block.

// commanderChumpWaits reports whether this block's commander-damage saving
// can wait a turn: the switch is on, atk is a commander without trample
// whose `through` doesn't finish the bot's track for it, the block doesn't
// kill atk, and one of the new blockers in adding is the bot's own
// commander, which the attack kills (blockLosses over the whole gang).
func (p *Policy) commanderChumpWaits(st *state, atk *protocol.CardView, adding, gang []*protocol.CardView, through int) bool {
	if !p.cfg.CommanderChumpWaits || atk == nil || !atk.IsCommander || st.seat == nil {
		return false
	}
	if hasKeyword(atk, "trample") || gangKills(atk, gang) || st.commanderTrack(atk)-through <= 0 {
		return false
	}
	lost := p.blockLosses(st, atk, gang)
	for _, c := range adding {
		if c != nil && c.IsCommander && c.Controller == st.me && containsCard(lost, c) {
			return true
		}
	}
	return false
}
