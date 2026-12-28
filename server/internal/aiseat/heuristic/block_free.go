package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_free.go is Config.BlockFreeSurvivors (#7235, the combat10 lane
// of #3615 round 11): a block that costs nothing is taken.
//
// judged23 found decideBlock answering "No blocks" with an untapped
// creature home that would live through the block, kill nothing of the
// bot's and save life: Courser of Kruphix (2/4) in front of Orzhov
// Advokist (3/6), Harmonic Prodigy (1/3) in front of Y'shtola's 2
// commander damage. The pin blocks in both. What turned them down was
// trickRisk (block_trade.go, #6797): a blocker that lives by one point
// of toughness, against a player with mana open and a card in hand,
// risks a quarter of itself to a pump. That charge came from a Yawgmoth
// blocking a prowess Mentor with blue mana open, where the board says a
// pump is coming; in these windows nothing on the board says so, and the
// life saved is certain.
//
// With the switch on, a lone new blocker that lives through the block,
// on an attacker no other creature of the bot's blocks, in a block that
// kills nothing of the bot's and saves life or commander damage, is not
// charged trickRisk unless the attacker has prowess. A blocker needed
// elsewhere is still charged that (neededElsewhere, keepValue's home
// reserve on the attack side).
//
// judged23's third window (Ajani's Pridemate blocking a 1/1 Human rather
// than Ocelot Pride, whose lifelink would feed Pridemate) is not this
// cause: on a board cut down from it the bot already picks Ocelot Pride.

// freeSurvivorBlock reports whether adding to atk's blockers is a free
// block for Config.BlockFreeSurvivors: one new blocker, none already on
// atk, nothing of the bot's lost, and life or commander damage saved.
func (p *Policy) freeSurvivorBlock(st *state, atk *protocol.CardView, have, adding, gang []*protocol.CardView) bool {
	if !p.cfg.BlockFreeSurvivors || len(have) != 0 || len(adding) != 1 {
		return false
	}
	if len(p.blockLosses(st, atk, gang)) != 0 {
		return false
	}
	return p.lifeThrough(atk, have)-p.lifeThrough(atk, gang) > 0
}

// freeBlockSkipsTrick reports whether a free block is spared trickRisk:
// nothing on the board says the attacker grows (prowess), and no pump
// the bot has seen in its controller's hand is ready
// (Config.BlockTrickReadsSeenHand).
func (p *Policy) freeBlockSkipsTrick(st *state, atk *protocol.CardView, have, adding, gang []*protocol.CardView) bool {
	return !hasKeyword(atk, "prowess") && !p.seenPumpReady(st, atk.Controller) && p.freeSurvivorBlock(st, atk, have, adding, gang)
}
