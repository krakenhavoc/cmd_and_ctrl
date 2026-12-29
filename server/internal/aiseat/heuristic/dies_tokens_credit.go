package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// dies_tokens_credit.go is #8527's Config.DiesTokensCredit: the bot's
// own creature whose death makes creature tokens of a declared size is
// worth less to keep by those tokens.
//
// Dictate of Erebos asked seat 0 (mono-black-aristocrats, 8 life, seed
// 19200000, turn 13) for a creature, and the bot gave up Falkenrath
// Noble (−8.56) to keep Wurmcoil Engine (−10.00), whose "Create two 3/3
// Wurms" row fires as it is sacrificed and feeds that same Noble
// (judged-76e80e8a-2453-s0; judged-20386c99-2524-s2 is Vindictive
// Vampire). ownDiesCredit paid that row the flat DeathPayoff (0.60), as
// if nothing came back. The opposing side already prices those Wurms:
// selfDiesTokens (victim_dies.go, #6917) charges a kill of Wurmcoil for
// them. The bot's own death now reads the same declaration, at the
// board's price of tokens that arrive summoning sick (SickCreature).
//
// The trade: judged-03cd5e05-1125-s3 wants Fleshbag Marauder's spent 3/1
// sacrificed over Wurmcoil, because the Marauder is a Zombie and Plague
// Belcher drains for it. That position's frozen Belcher row is a bare
// "Each opponent loses 1 life" with no purpose, so no declared price can
// see it; it is a known miss with that reason.

// diesTokensCredit is what row r of the bot's own c, a dies row, pays in
// creature tokens under DiesTokensCredit: countedTokensValue's tokens at
// SickCreature, or 0 when the row declares no sized creature tokens.
func (st *state) diesTokensCredit(cfg Config, c *protocol.CardView, r *protocol.AbilityRowView) float64 {
	if !cfg.DiesTokensCredit || r == nil || r.Purpose == nil {
		return 0
	}
	return st.countedTokensValue(c, r.Purpose) * st.w.SickCreature
}
