package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrifice_each_payoff.go — #9900: an "any number" sacrifice whose row
// pays once for each permanent given up.
//
// Angelic Aberration: "When this creature enters, sacrifice any number of
// creatures each with base power or toughness 1 or less. Create that many
// 4/4 colorless Eldrazi Angel creature tokens with flying and vigilance."
// The prompt is an own_permanents pick of zero to all of the candidates.
// No reader priced it, so every answer was "unrecognised choice" at 0 and
// the first, "choose nothing", won: in data146's round the bot kept its
// Eldrazi Spawn and Scions in 3 of 3 picks (seeds 14610100 and 14610101).
//
// The row now declares the payoff for one permanent with
// SacrificePayoff.Each, and the token's body. With
// Config.PriceEachSacrificePayoff an answer is the sum, over the
// permanents it names, of the payoff less that permanent's sacrifice cost
// (sacrificePayoffGain, sacrificePayoffCost, as the 0-or-1 prompt prices
// its one). A Spawn's 0/1 body and its {C} are worth less than a 4/4
// flier, so it goes; a commander or a creature worth more than the Angel
// costs more than it buys, so any answer naming it scores lower than the
// same answer without it. "Choose nothing" stays at 0.

// eachSacrificePayoff prices an answer naming any number of permanents to a
// row that pays for each.
func (p *Policy) eachSacrificePayoff(st *state, sp *protocol.SacrificePayoffView, src *protocol.CardView, named []string) float64 {
	var v float64
	for _, id := range named {
		c := st.bf[id]
		if c == nil || c.Controller != st.me {
			continue
		}
		v += p.sacrificePayoffGain(st, sp, src, c) - p.sacrificePayoffCost(st, c, []string{id})
	}
	return v
}

// sacrificePayoffTokens is what the tokens sp makes for one sacrifice are
// worth: TokenWeight each, and with Config.PriceEachSacrificePayoff
// tokenBodyValue each when the row declares their body (#9900: the 4/4
// flying Angel, not a Treasure's half point).
func (p *Policy) sacrificePayoffTokens(st *state, sp *protocol.SacrificePayoffView) float64 {
	if sp.Tokens <= 0 {
		return 0
	}
	each := p.cfg.TokenWeight
	if p.cfg.PriceEachSacrificePayoff && sp.TokenToughness > 0 {
		each = st.tokenBodyValue(p.cfg, declaredTokenBody(sp.TokenPower, sp.TokenToughness, sp.TokenKeywords))
	}
	return each * float64(sp.Tokens)
}
