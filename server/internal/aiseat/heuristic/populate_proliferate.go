package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// populate_proliferate.go — #7041: populate and proliferate, priced.
//
// Cayth, Famed Mechanist's "{2}, {T}: Choose one — populate; or
// proliferate" declared only `answers: value`, so the activation kept the
// flat ActivateBase less its mana whatever the board held, and in the
// precon sweep it was offered in 118 windows and taken in none. Its
// bullets now declare their keyword action as a rider (`populate`,
// `proliferate`, beside scry and amass, ADR 0126's amendment of
// 2026-11-05), and with Config.PricePopulateProliferate:
//
//   - a populate is worth the best creature token the bot controls, the
//     copy priced as the new token it is (bestPopulateCopy,
//     populate_new_token.go), as a sacrifice payoff's populate is, and
//     nothing with none;
//   - a proliferate is worth what the engine's suggested pick (the
//     prompt the bot answers with it, proliferate.go) adds: one +1/+1
//     counter on each of the bot's creatures that has one, one loyalty
//     on each of its planeswalkers, one energy, and one -1/-1 counter on
//     each opposing creature that has one (its whole value when that
//     kills it). Other kinds (poison, charge, lore, time) are not
//     priced: what one more of them does is not on the wire.
//   - a modal activated row (modalRowRiderValue) adds the riders of the
//     best bullet it may choose to ActivateBase, the way
//     unpricedRiderValue adds a row's own, and the mode_pick that
//     follows takes that bullet (mode_pick.go prices riders already).

// populateProliferateValue is what the populates and proliferates r
// declares are worth to the bot; 0 with the Config off.
func (p *Policy) populateProliferateValue(st *state, r riderSet) float64 {
	if !p.cfg.PricePopulateProliferate {
		return 0
	}
	var v float64
	if r.populate > 0 {
		v += float64(r.populate) * p.bestPopulateCopy(st, &protocol.CardView{})
	}
	if r.proliferate > 0 {
		v += float64(r.proliferate) * st.proliferateGain()
	}
	return v
}

// proliferateGain is what one proliferate adds for the bot, counted as
// the engine's suggestion picks: its own permanents and itself where a
// counter helps, an opponent's creature where a -1/-1 counter hurts.
func (st *state) proliferateGain() float64 {
	var v float64
	for _, c := range st.bfCards() {
		if c == nil || len(c.Counters) == 0 {
			continue
		}
		plus, minus := c.Counters["+1/+1"], c.Counters["-1/-1"]
		if c.Controller == st.me {
			if isCreature(c) && plus > 0 && minus == 0 {
				grown := *c
				grown.Power++
				grown.Toughness++
				if g := st.w.CreatureValue(&grown) - st.w.CreatureValue(c); g > 0 {
					v += g
				}
			}
			if c.Counters["loyalty"] > 0 {
				v += st.w.loyaltyChange(c, 1)
			}
			continue
		}
		if isCreature(c) && minus > 0 && plus == 0 {
			if c.Toughness <= 1 {
				v += st.w.CreatureValue(c)
				continue
			}
			shrunk := *c
			shrunk.Power = max(shrunk.Power-1, 0)
			shrunk.Toughness--
			if g := st.w.CreatureValue(c) - st.w.CreatureValue(&shrunk); g > 0 {
				v += g
			}
		}
	}
	if st.view != nil {
		for i := range st.view.Seats {
			if pl := &st.view.Seats[i]; pl.ID == st.me && pl.Energy > 0 {
				v += st.w.Energy
			}
		}
	}
	return v
}

// modalRowRiderValue is what the best bullet of a modal activated row
// declares as riders (#7041), for a row whose own purpose prices
// nothing: Cayth's populate or proliferate. ok is false with the Config
// off, for a row with no modes, or when no bullet declares a rider.
func (p *Policy) modalRowRiderValue(st *state, row *protocol.ActivatedAbilityView) (float64, bool) {
	if !p.cfg.PricePopulateProliferate || row == nil || row.Modes == nil {
		return 0, false
	}
	best, found := 0.0, false
	for i := range row.Modes.Options {
		o := &row.Modes.Options[i]
		if o.Used || o.Purpose == nil {
			continue
		}
		var r riderSet
		r.add(o.Purpose)
		if !r.any() {
			continue
		}
		if v := p.riderValue(st, r, nil); !found || v > best {
			best, found = v, true
		}
	}
	return best, found
}
