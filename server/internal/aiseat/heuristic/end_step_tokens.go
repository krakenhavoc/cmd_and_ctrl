package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// end_step_tokens.go is #8070's Config.PriceEndStepTokens.
//
// ADR 0241's `fires: your_end_step` was declared only on Mirko's and
// Meren's end-step returns, which binned_returns.go prices, so
// firingRowYield had no case for it: a token maker declared with it would
// still yield nothing. Demonic Covenant ("At the beginning of your end
// step, create a 5/5 black Demon creature token with flying") declared no
// purpose at all and was priced +3.00 as a bare permanent; in #3615
// judged71 it was offered 22 times in 2 games and never cast, losing to
// The Master of Keys for X=5 (+5.05) on eight lands.
//
// A row that fires at its controller's end step and declares creature
// tokens, with no targets, now yields one firing per turn over
// engineTurns, as a `your_upkeep` row does. Each creature token is priced
// at its declared body (tokenBodyValue, token_body.go) in place of
// firingValue's flat TokenWeight. A row with targets (a return) is left
// to binned_returns.go.

// endStepTokensYield is what an end-step row pp yields over the engine
// window, given once, firingRowYield's price of one firing. Zero when
// the Config does not price it or the row is not a token maker.
func (st *state) endStepTokensYield(cfg Config, pp *protocol.PurposeView, once float64) float64 {
	if !cfg.PriceEndStepTokens || pp.CreatureTokens <= 0 || pp.Targets != nil {
		return 0
	}
	if body := tokenBody(pp); body != nil {
		each := st.tokenBodyValue(cfg, body)
		if st.doomedTokenBody(cfg, body) {
			each = 0
		}
		n := float64(pp.CreatureTokens)
		if pp.PerOpponent {
			n *= float64(len(st.opps))
		}
		once += n * (each - cfg.TokenWeight)
	}
	return once * engineTurns
}
