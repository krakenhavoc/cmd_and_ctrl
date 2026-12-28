package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cycled_payoff.go is Config.PriceCycledPayoffs (#8705): a cycling row
// whose card has a "when you cycle this card" trigger on itself (CR
// 702.29c) is priced with what that trigger does, not as a plain draw.
//
// The trigger fires from the graveyard, so nothing on the hand card's
// cycling row said it was there: Shark Typhoon cycled for X=3 was priced
// as one card drawn less the discard (+1.10 with seven lands), and the
// Shark it makes was never counted. Decree of Pain's cycled -2/-2 to
// every creature was never priced as the sweep it is. The row now
// declares Purpose.CycledPayoff beside its draw, with the trigger's
// effect: Shark Typhoon's one X/X flying Shark (CreatureTokenSizeX, the
// cycling's announced X), Decree of Pain's Sweep, Valor's Flagship's X
// 1/1 Pilots (TokensCounted "x"). PriceHandDiscardRows prices the row by
// its purpose, so the payoff is priced there at the activation's X; a
// sweep is the one sweepValue prices for a cast, so a one-sided board
// wants it and an even one doesn't.
//
// Off (BaselineConfig and `heuristic-without:PriceCycledPayoffs`) the row
// is priced by its draw alone, as before.

// cycledRowPurpose is the purpose a hand row is priced by: the row's own,
// or with the switch off, a CycledPayoff row's draw alone.
func (p *Policy) cycledRowPurpose(pv *protocol.PurposeView) *protocol.PurposeView {
	if pv == nil || !pv.CycledPayoff || p.cfg.PriceCycledPayoffs {
		return pv
	}
	return &protocol.PurposeView{Answers: pv.Answers, Draws: pv.Draws}
}

// withXSizedToken is ps with its one X/X creature token made at `x`,
// unchanged with Config.PriceCycledPayoffs off, at X=0 (a 0/0 Shark
// dies as it is made) or for a purpose that makes none.
func (p *Policy) withXSizedToken(ps purposeSet, x int) purposeSet {
	if !p.cfg.PriceCycledPayoffs || ps.xSizedTokenBody == nil || x <= 0 {
		return ps
	}
	body := *ps.xSizedTokenBody
	body.Power, body.Toughness = x, x
	ps.tokens++
	ps.creatureTokens++
	ps.tokenBody = &body
	ps.bodiedTokens++
	return ps
}
