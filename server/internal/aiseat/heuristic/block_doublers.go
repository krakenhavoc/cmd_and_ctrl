package heuristic

// block_doublers.go is Config.BlockReadsDamageDoublers (#10372): a block
// reads the damage doublers that chose the bot.
//
// damage_doubler.go (#8217) doubles the combat damage coming at the bot
// for each permanent that declares DoublesDamageToChosen with the bot as
// its chosen player, and the fog price, the shield hold, attackReach and
// the sweep price read it. No block did. In judged160's seed 16030001,
// round 6, seq 1133, dsc-jump-scare on 20 life faced 10 power from
// m3c-creative-energy, which had a token copy of Sawhorn Nemesis that
// chose the bot. It declared no blocks, the 10 dealt 20, and it died.
// Glitch Interpreter on Aetherborn left 6 through, 12 doubled, and the
// bot on 8.
//
// With the switch on, blockLife (block_incoming_amps.go) divides the
// life the bot can lose by the doublers' factor, as it does for an
// own-turn life doubler such as Bloodletter (#7750): on 20 under one
// Nemesis the bot is as near to dead as on 10, so the damage left
// through is read against that. A Nemesis also doubles the damage dealt
// to the chosen player's creatures; a block doesn't read that yet.

// blockDoublerFactor is what the combat damage at the bot is multiplied
// by for a block: damageToMeFactor, or 1 with the switch off.
func (p *Policy) blockDoublerFactor(st *state) int {
	if !p.cfg.BlockReadsDamageDoublers {
		return 1
	}
	return st.damageToMeFactor()
}
