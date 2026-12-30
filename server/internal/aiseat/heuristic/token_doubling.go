package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// token_doubling.go is Config.PriceTokenDoublers (#7654): a card that
// doubles its controller's tokens is worth the tokens it adds.
//
// With 4 mana the bot cast Voice of Victory and left 2 unspent, over
// Parallel Lives with Felidar Retreat out (judged-7ddcad76-1364-s3). The
// doubling was on the wire only as a label, so the card was priced as a
// bare enchantment. It now declares `doubles_tokens`.
//
// A doubler adds one more of each token the bot would make over
// engine_yield.go's window, so it is worth what those tokens are. They are
// counted from what the bot's permanents and hand declare:
//
//   - a landfall or creature-enter row's tokens, for each land or creature
//     expected;
//   - the tokens of a row that says how often it fires;
//   - one card a turn from hand that makes tokens and that the bot's mana
//     sources pay for, the cheapest first.
//
// Tokens from an activated row, a death trigger or a count are left out, as
// is what the bot might draw, so the price is a low one. With nothing that
// makes tokens it is zero. A doubler beside others doubles what they
// already doubled (CR 616.1).

// tokenDoublingYield is what doubler c adds over the window.
func (st *state) tokenDoublingYield(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceTokenDoublers || c.Purpose == nil || !c.Purpose.DoublesTokens {
		return 0
	}
	v := st.expectedTokensValue(cfg, c)
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller == st.me && b.InstanceID != c.InstanceID && b.Purpose != nil && b.Purpose.DoublesTokens && n < 3 {
			v *= 2
			n++
		}
	}
	return v
}

// expectedTokensValue is what the tokens the bot expects to make over the
// window with c out are worth, before any doubling.
func (st *state) expectedTokensValue(cfg Config, c *protocol.CardView) float64 {
	var v float64
	for _, b := range st.bfCards() {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		for i := range b.AbilityRows {
			pp := b.AbilityRows[i].Purpose
			if b.AbilityRows[i].Kind != "triggered" || pp == nil {
				continue
			}
			switch {
			case pp.LandfallPayoff != nil:
				v += st.landfallTokensValue(cfg, pp.LandfallPayoff) * float64(st.landfallTriggers(cfg)) * st.expectedLandfalls(c)
			case pp.CreatureEnterPayoff != nil:
				l := protocol.LandfallPayoffView(*pp.CreatureEnterPayoff)
				v += st.landfallTokensValue(cfg, &l) * float64(len(st.expectedCreatureCasts(c)))
			case pp.Fires != "" && pp.Tokens > 0:
				v += st.firingRowYield(cfg, c, &protocol.PurposeView{Fires: pp.Fires, Tokens: pp.Tokens,
					CreatureTokens: pp.CreatureTokens, PerOpponent: pp.PerOpponent, OncePerTurn: pp.OncePerTurn})
			}
		}
	}
	for _, h := range st.expectedTokenCasts(c) {
		v += st.firingValue(cfg, &protocol.PurposeView{Tokens: h.Purpose.Tokens - h.Purpose.CreatureTokens}) +
			st.landfallTokensValue(cfg, &protocol.LandfallPayoffView{Tokens: h.Purpose.CreatureTokens, TokenPower: h.Purpose.CreatureTokenPower,
				TokenToughness: h.Purpose.CreatureTokenToughness, TokenKeywords: h.Purpose.CreatureTokenKeywords}) +
			float64(h.Purpose.CreatureTokens)*st.creatureEnterPayoff(cfg)
	}
	return v
}

// expectedTokenCasts is the token makers in the bot's hand, other than
// self, that its mana sources pay for: the cheapest, one for each of its
// turns in the window.
func (st *state) expectedTokenCasts(self *protocol.CardView) []*protocol.CardView {
	var out []*protocol.CardView
	sources := st.manaSources()
	for i := range st.seat.Hand.Cards {
		if c := &st.seat.Hand.Cards[i]; c.InstanceID != self.InstanceID && !c.Unimplemented && c.Purpose != nil &&
			c.Purpose.Tokens > 0 && !isLand(c) && manaValue(c.ManaCost, 0) <= sources {
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, func(a, b *protocol.CardView) int {
		return manaValue(a.ManaCost, 0) - manaValue(b.ManaCost, 0)
	})
	return out[:min(len(out), engineTurns)]
}
