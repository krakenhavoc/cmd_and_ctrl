package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sylvan_keep.go is #9039's Config.PriceSylvanKeep: Sylvan Library's
// "pay 4 life to keep it?" with room in the hand is priced by the card
// it keeps, not by the LifePayoff proxy.
//
// The flat answer was 1 plus the proxy (0.35 a point, 1.40 for 4) less
// LifeCostValue at the bot's life, so above DangerLife every card was
// worth its 4 life: seed 1010005's simic-ramp paid 28 life in four
// rounds for a Forest, a Mind Stone and an Arbor Elf as readily as for
// Avenger of Zendikar, and was on 1 life at its next turn. With the
// switch on:
//
//   - the card put back is the next card drawn, so the life buys the
//     card a turn early and one more fresh draw. The keep is worth
//     sylvanKeepShare of the card's handKeepValue (what the cleanup
//     discard would keep it for: a rock past the mana wanted is worth
//     little, a castable bomb a lot);
//   - the life is LifeCostValue at the bot's life, as before, scaled by
//     how much of the table's starting life is left: 4 of 20 is twice
//     the share of 4 of 40, and the curve is flat above DangerLife;
//   - the answer is the decline's 0.5 plus the keep less that price, so
//     the bot keeps what is worth more than the life and puts the rest
//     back.
//
// Off (the baseline and `heuristic-without:PriceSylvanKeep`) every card
// is taken at the proxy, as before.

// sylvanKeepShare is the share of its keep value a card bought now with
// Sylvan Library's life is worth over drawing it next turn.
const sylvanKeepShare = 0.5

// sylvanKeepCard re-prices "pay N life to keep it" for the card asked
// about, by its keep value against the life. `c` is costValue's price
// of the life (the proxy less LifeCostValue, and whatever the callers
// before have added to it). The prompt names the card but carries no ID,
// so it is found in the hand by its name.
func (p *Policy) sylvanKeepCard(st *state, ch *protocol.PendingChoiceView, cost legal.MoveCost, c float64) (float64, bool) {
	if !p.cfg.PriceSylvanKeep || ch == nil || !ch.AcceptKeepsCard || cost.Life <= 0 {
		return 0, false
	}
	card := st.sylvanAskedCard(ch)
	if card == nil {
		return 0, false
	}
	life := st.myLife()
	if life <= 0 {
		return 0, false
	}
	price := c - p.cfg.LifePayoff*float64(cost.Life)
	if start := st.lifeBar(StartingLife); life < start {
		price -= st.w.LifeCostValue(life, cost.Life) * (float64(start)/float64(life) - 1)
	}
	keep := sylvanKeepShare * st.sylvanKeepValue(p.cfg, card)
	return 0.5 + keep + price, true
}

// sylvanAskedCard is the hand card a Sylvan Library confirm asks about
// ("Sylvan Library — <name>: pay 4 life to keep it?"), or nil.
func (st *state) sylvanAskedCard(ch *protocol.PendingChoiceView) *protocol.CardView {
	_, asked, ok := strings.Cut(ch.Reason, " — ")
	if !ok {
		return nil
	}
	asked, _, ok = strings.Cut(asked, ": pay ")
	if !ok {
		return nil
	}
	hand := st.seatHand()
	for i := range hand {
		if hand[i].Name == asked {
			return &hand[i]
		}
	}
	return nil
}
