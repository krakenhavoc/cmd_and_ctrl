package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// token_body.go — #7011: a creature token priced by its declared body.
//
// A declared creature token was worth the flat TokenWeight (0.50) in
// purposeValue whatever its body, so Migratory Route's four 1/1 fliers
// priced 0.80 against the 2–8 a five-mana creature cast prices on the
// same board, and in 5 precon seat-games it was never cast. A purpose
// that declares each token's body (CreatureTokenPower,
// CreatureTokenToughness and CreatureTokenKeywords, #6851) now prices
// each creature token as the board prices a creature of that body
// (CreatureValue), summoning-sick as a cast creature is (resolvedValueFor's
// SickCreature), times TokenBodyShare for being a token, and never below
// TokenWeight. A purpose with no declared body keeps TokenWeight.

// tokenBody is the creature token a purpose declares, nil when it
// declares no body.
func tokenBody(p *protocol.PurposeView) *protocol.CardView {
	if p == nil || p.CreatureTokens <= 0 || p.CreatureTokenToughness <= 0 || p.TokensCounted != "" {
		return nil
	}
	body := &protocol.CardView{Power: p.CreatureTokenPower, Toughness: p.CreatureTokenToughness, IsToken: true,
		SummoningSick: true}
	for _, k := range strings.Split(p.CreatureTokenKeywords, ",") {
		if k = strings.TrimSpace(k); k != "" {
			body.Abilities = append(body.Abilities, k)
		}
	}
	return body
}

// tokenBodyValue is what one creature token of body is worth to the bot
// under cfg: never less than TokenWeight.
func (st *state) tokenBodyValue(cfg Config, body *protocol.CardView) float64 {
	return max(cfg.TokenWeight, cfg.TokenBodyShare*st.w.CreatureValue(body))
}

// tokensValue is what the tokens of ps are worth: TokenWeight each, and
// under PriceTokenBodies each creature token with a declared body at
// tokenBodyValue.
func (p *Policy) tokensValue(st *state, ps purposeSet) float64 {
	v := p.cfg.TokenWeight * float64(ps.tokens)
	if st.doomedTokenBody(p.cfg, ps.tokenBody) && ps.bodiedTokens > 0 {
		// #7183: they die as they enter (empty_activations.go).
		return v - p.cfg.TokenWeight*float64(min(ps.bodiedTokens, ps.tokens))
	}
	if !p.cfg.PriceTokenBodies || ps.tokenBody == nil || ps.bodiedTokens <= 0 {
		return v
	}
	return v + float64(ps.bodiedTokens)*(st.tokenBodyValue(p.cfg, ps.tokenBody)-p.cfg.TokenWeight)
}
