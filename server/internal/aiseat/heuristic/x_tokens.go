package heuristic

// x_tokens.go is Config.PriceXTokens (#8015): a spell that makes X
// creature tokens ("Create X 1/1 white Warrior creature tokens", March of
// the Canonized's enters "create X 1/1 white Vampire creature tokens with
// lifelink") declares Purpose.TokensCounted "x" and each token's body, as
// a row whose tokens its source counts does (#6917). No printed Tokens
// would be true, so it declared none, and the cast kept the price of a
// card with no amount: March of the Canonized, an enchantment, was +0.00
// at every X and never cast, and Secure the Wastes was priced by the mana
// it spends, a 4/4 flying Angel from Entreat the Angels no more than a
// 1/1.
//
// Here the X the move names becomes that many tokens of the body before
// the purpose is priced, so every token price reads them (TokenWeight,
// the declared body, the creature-enter payoffs).

// tokensCountedX is protocol.PurposeView.TokensCounted for "X tokens"
// (game.TokenCountX).
const tokensCountedX = "x"

// withXTokens is ps with its X tokens made at `x`, unchanged with
// Config.PriceXTokens off or for a purpose that makes none.
func (p *Policy) withXTokens(ps purposeSet, x int) purposeSet {
	if !p.cfg.PriceXTokens || ps.xTokenBody == nil || x <= 0 {
		return ps
	}
	ps.tokens += x
	ps.creatureTokens += x
	ps.tokenBody = ps.xTokenBody
	ps.bodiedTokens += x
	return ps
}
