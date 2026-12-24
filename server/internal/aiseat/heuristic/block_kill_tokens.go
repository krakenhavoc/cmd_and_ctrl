package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_kill_tokens.go is Config.BlockPricesDeathTokens (#7140): killing
// an attacker that dies into creature tokens gains the attacker less the
// tokens.
//
// tradeKillBase took one card (Weights.Hand) off an attacker with a dies
// row, whatever the row makes. At 10 life with a 4/4 already blocking
// Wurmcoil Engine, the bot added its commander Kynaios and Tiro of
// Meletis (2/8) to finish the kill (judged-94c1385b-2824-s1). Deathtouch
// kills the commander, and Wurmcoil leaves two 3/3 Wurms: the block
// bought almost nothing.
//
// With the switch on, a dies row that declares its creature tokens
// (selfDiesTokens, as a sweep and a removal spell already read them)
// costs the kill those tokens, times one plus the attacking player's
// death_extra_triggers, when that is more than the flat card.

// deathPayback is what the attacker's own dies rows give its controller
// back when a block kills it.
func (p *Policy) deathPayback(st *state, atk *protocol.CardView) float64 {
	if !diesRow(atk) {
		return 0
	}
	v := st.w.Hand
	pays := 0.0
	if p.cfg.BlockPricesDeathTokens {
		pays = st.selfDiesTokens(atk)
	}
	if p.cfg.BlockKillPaysBack {
		// #7141: and the cards it draws, on top (block_dies_rows.go).
		pays += st.selfDiesDraws(atk)
	}
	v = max(v, pays)
	return v * float64(1+st.deathExtraOf(atk.Controller))
}
