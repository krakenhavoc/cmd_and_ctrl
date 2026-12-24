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
	return declaredTokenBody(p.CreatureTokenPower, p.CreatureTokenToughness, p.CreatureTokenKeywords)
}

// landfallTokenBody is the creature token a landfall row declares, nil
// when it declares no body (#7684).
func landfallTokenBody(l *protocol.LandfallPayoffView) *protocol.CardView {
	if l == nil || l.Tokens <= 0 || l.TokenToughness <= 0 {
		return nil
	}
	return declaredTokenBody(l.TokenPower, l.TokenToughness, l.TokenKeywords)
}

// landfallTokensValue is what the tokens row l makes for one land are
// worth: TokenWeight each, and under PriceLandfallTokenBodies (#7684)
// tokenBodyValue each when the row declares their body. Omnath, Locus of
// Rage's 5/5 was priced as Tireless Tracker's Clue is. A token the bot's
// own entering damage kills is worth nothing, as in tokensValue.
func (st *state) landfallTokensValue(cfg Config, l *protocol.LandfallPayoffView) float64 {
	each := cfg.TokenWeight
	if cfg.PriceLandfallTokenBodies {
		if body := landfallTokenBody(l); st.doomedTokenBody(cfg, body) {
			each = 0
		} else if body != nil {
			each = st.tokenBodyValue(cfg, body)
		}
	}
	return each * float64(l.Tokens)
}

// declaredTokenBody is a creature token of that power, toughness and
// comma-separated keywords, as it enters.
func declaredTokenBody(power, toughness int, keywords string) *protocol.CardView {
	body := &protocol.CardView{Power: power, Toughness: toughness, IsToken: true,
		SummoningSick: true}
	for _, k := range strings.Split(keywords, ",") {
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
