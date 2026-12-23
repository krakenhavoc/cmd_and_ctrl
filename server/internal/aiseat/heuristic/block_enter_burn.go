package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_enter_burn.go is Config.BlockCountsEnterBurn (#7637): a block counts
// the damage the opponents' token engines deal next turn when it asks
// whether the life it saves is needed.
//
// decideBlock prices saved damage at the desperate rate when this combat, or
// the attackers' next swing, leaves the bot near death. In
// judged-f7b54caf-1659-s1 the bot was at 20 facing a 6-power Purphoros, God
// of the Forge, and read 14 life as comfortable. But the same player has
// Krenko, Mob Boss and three other Goblins, and Purphoros and Agate
// Instigator deal 3 damage for each creature that enters: four Goblins next
// turn are 12, before any attack.
//
// Only what tokenEngineLethal (token_engine_lethal.go) counts is counted:
// one free {T} activation of each opposing token maker, with the board as it
// is, times its controller's declared creature-enter damage. With the switch
// on and some of that damage coming, a block's saved damage is priced as a
// desperate block's when
//
//   - the burn kills the bot next turn if it takes this damage and not if it
//     blocks; or
//   - one opponent is left, and that burn with its next swing (swingAfter)
//     kills the bot if it takes this damage. As deadEitherWay has it
//     (block_next_attack.go), life is then the resource left, whether or not
//     the block is enough. With more opponents the swing may go elsewhere,
//     so only the burn counts.

// enterBurnNextTurn is the damage the live opponents' free token makers deal
// the bot through their creature-enter payoffs, one activation each.
func (st *state) enterBurnNextTurn() int {
	if st.view == nil {
		return 0
	}
	n := 0
	for _, o := range st.opps {
		if o.Eliminated {
			continue
		}
		per := st.enterDamageOf(o.ID)
		if per <= 0 {
			continue
		}
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == o.ID && !c.Unimplemented && !WontUntap(c) {
				n += per * st.freeTokensOf(c)
			}
		}
	}
	return n
}

// burnNeedsLife reports whether the `saved` damage a block by adding keeps
// off the bot is life it needs against next turn's burn. through is what
// this combat deals without the block.
func (p *Policy) burnNeedsLife(st *state, atk *protocol.CardView, adding []*protocol.CardView, burn, life, through, saved int) bool {
	if !p.cfg.BlockCountsEnterBurn || burn <= 0 || saved <= 0 {
		return false
	}
	left := life - through
	if burn >= left && burn < left+saved {
		return true
	}
	return len(st.opps) == 1 && burn+st.swingAfter(atk.Controller, nil) >= left
}
