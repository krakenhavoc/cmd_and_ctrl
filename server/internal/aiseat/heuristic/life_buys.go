package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// life_buys.go is Config.PriceLifeBuys (#6713): life the bot pays is
// priced by what it buys on this board, not by a flat proxy.
//
// In the lost games of #3615's round 9 the bot paid life for little in
// six windows, all judged wrong blind:
//
//   - Beledros Witherbloom's "Pay 10 life: Untap all lands you
//     control" got the LifePayoff proxy (0.35 a point), so ten life
//     "bought" 3.5 whatever the untapped mana then cast: Swiftfoot
//     Boots at 27 life (t B, seed 5015), Arcane Signet down to 7 (seed
//     5010). The row now declares UntapsLands, and the untap is worth
//     the extra mana the bot's hand can spend this turn, at
//     untapTempoShare of SpellPerMana a mana, less the life at
//     LifeCostValue.
//   - Sylvan Library's "pay 4 life to keep it" was taken at 30 and 36
//     life holding 10 and 8 cards, and the cards were discarded at
//     cleanup (seed 5008). The confirm now says it keeps a card
//     (AcceptKeepsCard), and with no room left in the hand through the
//     next cleanup (draw_value.go's drawRoom) the card kept is worth
//     drawOverflowShare of the proxy.
//   - Feed the Swarm's "you lose life equal to that permanent's mana
//     value" is in its resolution, not its cost, so it was free: cast
//     at 6 life on a Sun Titan, it killed its caster (t A, seed 5007).
//     The card now declares LosesLifeTargetManaValue, and the cast is
//     charged that life and refused below LifeFloor.
//
// Off (the baseline and the arena's `heuristic-freelife`) each is priced
// as before.

// untapTempoShare is the share of SpellPerMana one more mana spent this
// turn is worth when it comes from an untap: the cards it casts stay in
// the hand otherwise and are cast next turn, so the untap buys a turn of
// tempo, not the cards.
const untapTempoShare = 0.5

// untapLandsMove reports whether m activates a row of the bot's own
// that untaps its lands.
func untapLandsMove(st *state, m legal.Move) bool {
	if m.Kind != legal.KindActivate {
		return false
	}
	cp := decode[activateParams](m.Params)
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return false
	}
	pv := rowPurpose(src, cp.AbilityIndex)
	return pv != nil && pv.UntapsLands
}

// lifeBuysUntap re-prices an untap-all-lands activation under
// PriceLifeBuys: `v` is the move's payoff and `c` its cost as costValue
// priced it. The flat payoff and the life proxy are replaced by what the
// untapped mana casts this turn.
func (p *Policy) lifeBuysUntap(st *state, m legal.Move, c float64) (float64, string, bool) {
	if !p.cfg.PriceLifeBuys || m.Cost == nil || !untapLandsMove(st, m) {
		return 0, "", false
	}
	proxy := p.cfg.LifePayoff * float64(m.Cost.Life-m.Cost.PhyrexianLife-m.Cost.TargetTaxLife)
	price := c - proxy
	extra := st.untapExtraSpend()
	if extra <= 0 {
		return price, "untap lands: the mana would buy nothing", true
	}
	return untapTempoShare*p.cfg.SpellPerMana*float64(extra) + price, "untap lands: spend the mana this turn", true
}

// untapExtraSpend is how much more mana the bot's hand and command zone
// can spend this turn with every land it controls untapped than with
// the mana it has now. In its own turn only what it casts at sorcery
// speed counts: an instant held up has its mana once the lands untap in
// the next untap step. Any other time only instants and flash count, as
// in untappedManaBuysSomething.
func (st *state) untapExtraSpend() int {
	if st.seat == nil || st.view == nil {
		return 0
	}
	tapped := 0
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && isLand(c) && c.Tapped {
			tapped++
		}
	}
	if tapped == 0 {
		return 0
	}
	costs := st.untapSpends("")
	budget := st.myMana + protocol.ManaPoolTotal(st.seat.ManaPool)
	return spendWithin(costs, budget+tapped) - spendWithin(costs, budget)
}

// untapSpends is the costs of the bot's cards that mana from an untap would
// cast now (untapExtraSpend), except the card skip.
func (st *state) untapSpends(skip string) []int {
	ownMain := st.myTurn && st.step != "end" && st.step != "cleanup"
	var costs []int
	consider := func(c *protocol.CardView, tax int) {
		if isLand(c) || c.ManaCost == "" || c.InstanceID == skip {
			return
		}
		instantSpeed := isType(c, "instant") || hasKeyword(c, "flash")
		if !ownMain && !instantSpeed {
			return
		}
		if ownMain && instantSpeed {
			// Held up, an instant has its mana when the lands untap
			// anyway; ten life now does not buy it (judged-43378bff-586).
			return
		}
		costs = append(costs, manaValue(c.ManaCost, 0)+tax)
	}
	for i := range st.seat.Hand.Cards {
		consider(&st.seat.Hand.Cards[i], 0)
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		consider(c, 2*st.seat.CommanderCasts[c.InstanceID])
	}
	return costs
}

// spendWithin is the most of `budget` the costs can spend, taking the
// dearest that still fits first.
func spendWithin(costs []int, budget int) int {
	cs := append([]int(nil), costs...)
	sort.Sort(sort.Reverse(sort.IntSlice(cs)))
	spent := 0
	for _, c := range cs {
		if c > 0 && spent+c <= budget {
			spent += c
		}
	}
	return spent
}

// lifeBuysKeep re-prices a confirm whose accept keeps a card in hand at
// a life price (Sylvan Library). `c` is costValue's price of the life.
// With room in the hand the answer is the one it was; with none, the
// card kept is discarded at cleanup, so only drawOverflowShare of the
// proxy is a gain and the life is a price. The score is set against the
// decline's 0.5.
func (p *Policy) lifeBuysKeep(st *state, ch *protocol.PendingChoiceView, cost legal.MoveCost, c float64) (float64, bool) {
	if !p.cfg.PriceLifeBuys || ch == nil || !ch.AcceptKeepsCard || cost.Life <= 0 {
		return 0, false
	}
	// No room is a hand that fills the cap through the next cleanup:
	// drawRoom already counts the card asked about, and it counts one
	// play this turn that the bot may not make (judged-ec1f30e4-423).
	if st.drawRoom(nil) > 0 {
		return 0, false
	}
	proxy := p.cfg.LifePayoff * float64(cost.Life)
	return 0.5 + drawOverflowShare*proxy + (c - proxy), true
}

// lifeBuysTargetLoss is the life a cast whose controller loses its
// target's mana value charges (Feed the Swarm, and Reanimate and Ashes
// to Ashes's damage under PriceResolutionLife), and whether the cast
// must be refused because it would leave the bot below LifeFloor.
func (p *Policy) lifeBuysTargetLoss(st *state, card *protocol.CardView, cp castParams) (float64, bool) {
	if !p.cfg.PriceLifeBuys || card == nil {
		return 0, false
	}
	// #7056 (resolution_life.go): a graveyard target's mana value, and
	// a spell's fixed damage to its caster, under PriceResolutionLife.
	mv := p.resolutionLifeLoss(st, card, cp)
	if mv <= 0 {
		return 0, false
	}
	life := st.myLife()
	if life-mv < p.cfg.LifeFloor {
		return 0, true
	}
	return st.w.LifeCostValue(life, mv), false
}
