package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrifice_mana.go is #7629's Config.SacrificeKeepsMana: a mana creature
// costs its mana to sacrifice while the hand or the command zone holds a
// card the bot cannot yet cast.
//
// A creature is priced by its body, so a Llanowar Elves and a spent 1/1
// Genesis Hydra tied, and Plaguecrafter's edict took the Elves, the first
// offered (judged-bdeb1f2f-556-s0): the bot had six sources and a land in
// hand for a seven-mana Omnath. A land given up in the same spot is already
// charged so (#6901, sacrifice_loss.go).
//
// A sacrifice payoff's fodder keeps its own charge (Config.PayoffManaEngines,
// sacrifice_payoff.go), which would count the mana twice.
//
// With nothing left to ramp to, the mana is worth nothing here and the
// bodies decide, as before.

// sacrificedManaLoss is what the mana of the bot's own creature c adds to
// the price of sacrificing it.
func (st *state) sacrificedManaLoss(cfg Config, c *protocol.CardView) float64 {
	if !cfg.SacrificeKeepsMana || !isCreature(c) || c.Controller != st.me {
		return 0
	}
	mana := st.w.killedManaValue(c)
	if mana <= 0 || !st.handNeedsMana() {
		return 0
	}
	return mana
}
