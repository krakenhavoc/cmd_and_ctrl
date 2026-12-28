package legal

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// activation_x_offer.go is Options.OfferX for an activation whose X is paid
// in energy alone (#8946): Sphinx of the Revelation's "{W}{U}{U}, {T}, Pay X
// {E}: Draw X cards."
//
// The enumerator announces an open X at the largest value the seat can pay
// (ADR 0122 §6.2), and OfferX (#6711, #8259) named more values only for a
// cast. So a bot that chooses among moves could draw 19 cards off the
// Sphinx with an empty hand, or none: in data130's seed 13010201 it drew 19
// and discarded 10 at its cleanup, spending the energy that would have
// drawn 10 more the next turn.
//
// Here the policy is asked about the activation's source, and each X it
// names inside the move's open range is offered as one more move: the same
// activation with that x_value, that label and that energy. Only an X paid
// in energy and nothing else is asked about. The mana cost has no {X}
// slot, so the mana the first announcement solved pays for every X; a life,
// loyalty, counter or blight X, or an X that also counts a payment, is left
// at the one announcement as before. The move's open range already says
// every X in it is payable with the rest of its params unchanged.

// offerActivationX adds the X values Options.OfferX names for activation
// m, the move already added for row cost `cost` at its largest X.
func (e *enumerator) offerActivationX(m Move, cost game.AbilityCost) {
	if e.opts.OfferX == nil || m.Value == nil || m.Value.Kind != ValueX || m.Value.Min == nil || m.Value.Max == nil {
		return
	}
	if !cost.EnergyX || cost.XSlots() > 0 || cost.LifeX || cost.LoyaltyX || cost.BlightX || playerCounterX(cost) {
		return
	}
	var p activateParams
	if err := json.Unmarshal(m.Params, &p); err != nil {
		return
	}
	lo, hi := *m.Value.Min, *m.Value.Max
	seen := map[int]bool{p.XValue: true}
	for _, x := range e.opts.OfferX(m.Source, lo, hi) {
		if x < lo || x > hi || seen[x] {
			continue
		}
		seen[x] = true
		q := p
		q.XValue = x
		mx := m
		mx.Params = mustJSON(q)
		mx.Label = withXLabel(m.Label, p.XValue, x)
		var c *MoveCost
		if m.Cost != nil {
			cc := *m.Cost
			cc.Energy = 0
			c = &cc
		}
		mx.Cost = withEnergy(c, game.AbilityEnergyCost(cost, x))
		e.add(mx)
	}
}

// withXLabel is label with its " for X=from" announcement read as X=to.
func withXLabel(label string, from, to int) string {
	old := fmt.Sprintf(" for X=%d", from)
	if i := strings.LastIndex(label, old); i >= 0 {
		return label[:i] + fmt.Sprintf(" for X=%d", to) + label[i+len(old):]
	}
	return label + fmt.Sprintf(" for X=%d", to)
}
