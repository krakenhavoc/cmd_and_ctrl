package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_life_loss.go is Config.CounterPricesLifeLoss (#8141): a counter
// at an opponent's spell is worth the life that spell declares the bot
// loses, on the life curve, and the game when that loss kills it.
//
// counterThreatOf priced a spell with no sweep and no target of the
// bot's at half SpellPerMana a mana of its mana value, X included. In
// seed 10702002 (bot107), turn 13, heuristic2 sat at 8 life with Force of
// Negation in hand under heuristic3's Exsanguinate for X = 14. The counter
// was priced 3.6, under keepsCounter's reserve, so the bot held it and
// lost the game to the drain. Exsanguinate declares
// `lose_life_each_opponent_x`, which stackLossAtMe (stack_life_save.go,
// #7087) already reads for the life-gain save. This reads the same
// declarations for one item (itemLossAtMe): damage or life loss to each
// opponent, and damage or life loss aimed at the bot, at the item's X.
//
// The price is lifeLossCost of that loss at the bot's life, the curve
// the crack-back prices life on. A loss that kills the bot adds
// CrackBackDeath, as a lethal team pump does (counter_puts.go), and is
// never kept for a later threat (keepsCounter). The price is added to the
// spell's other price, so a small drain at a high life total keeps the
// price it had. Off (the baseline and the arena's
// `heuristic-without:CounterPricesLifeLoss`), the loss is not read.

// counterLifeLoss is what the life opponent item `it` declares the bot
// loses is worth to counter, and whether that loss kills the bot.
func (st *state) counterLifeLoss(cfg Config, it *protocol.StackItemView) (float64, bool) {
	if !cfg.CounterPricesLifeLoss || st.myEval == nil || st.myEval.CantLoseLife {
		return 0, false
	}
	loss := st.itemLossAtMe(it)
	if loss <= 0 {
		return 0, false
	}
	life := st.myEval.Life
	v := st.w.lifeLossCost(life, float64(loss))
	lethal := loss >= life
	if lethal {
		v += cfg.CrackBackDeath
	}
	return v, lethal
}
