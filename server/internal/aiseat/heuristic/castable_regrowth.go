package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// castable_regrowth.go is Config.RegrowthSkipsCastable (#7579): a card the
// bot can already cast from its own graveyard gains less from a return to
// its hand than one it cannot reach there.
//
// Greenwarden of Murasa, Eternal Witness, Timeless Witness and Phyrexian
// Reclamation return a graveyard card to the hand. Their rows declare no
// purpose, so each card was priced by `cardValue` alone, and the bot took
// back what it could already cast: Woe Strider's escape over Exhume (bot40,
// seed 7750006 turn 8), a creature under Muldrotha's permission over Exhume
// and Mulch (7750005 turn 7), Phyrexian Reclamation paying {1}{B} and 2
// life for a Llanowar Elves Muldrotha could cast (7750109 turn 8).
//
// The view says which cards the seat can cast from where they are
// (`castableFromHere`: `castable_here`, or an alternative-cost offer).
// Such a card is already worth FuelRecast of a card in hand where it is
// (fuel.go), so what the return adds is the rest, 1 − FuelRecast of it:
// the price #7242's discard_graveyard.go charges the same card in the
// other direction.

// regrowthGain is v, the price of returning own graveyard card c to the
// bot's hand, less what c is already worth where it is.
func (st *state) regrowthGain(cfg Config, c *protocol.CardView, v float64) float64 {
	if !cfg.RegrowthSkipsCastable || c == nil || c.Owner != st.me || !castableFromHere(c) {
		return v
	}
	if cfg.FuelRecast <= 0 || cfg.FuelRecast >= 1 || v <= 0 {
		return v
	}
	return v * (1 - cfg.FuelRecast)
}
