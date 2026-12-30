package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// control_tax.go is #7496's Config.PriceControlTax: "an opponent gains
// control of this creature unless you sacrifice a land" (Custody Battle).
//
// The option pick had no reader, so both branches scored 0 and the
// enumerator's first, "Sacrifice a land", won every upkeep: in data52 a
// seat stuck on three lands gave up three of them in three upkeeps to
// keep Knight of Glory, a 2/1, with two castable creatures in hand.
//
// The options now say what each gives up (PickOptionView.Sacrifices and
// GivesSourceTo), and the bot takes the cheaper loss:
//
//   - The permanent costs what losing it for good costs (sacrificeLoss),
//     without its own death trigger: it does not die. What the opponent
//     gains is not charged, since the tax goes with the creature and the
//     opponent owes the land from its next upkeep.
//   - The sacrifice costs the cheapest permanent of the named type, priced
//     as one given up for a payoff is (sacrificePayoffCost: a surplus land
//     is cheap, a land by its colours, more while the hand needs mana),
//     and more while the bot is short of LandsWanted. Asked in the bot's
//     own upkeep the question comes back next turn, so a payment is
//     counted controlTaxTurns times: this land and the next one.

// controlTaxTurns is how many payments keeping the permanent is counted
// as when the question returns every upkeep.
const controlTaxTurns = 2.0

// controlTaxValue prices branch index of an option pick whose branches are
// a sacrifice and handing the prompt's source to an opponent. ok is false
// for any other prompt.
func (p *Policy) controlTaxValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceControlTax || ch == nil || index == nil || len(ch.PickOptions) != 2 || *index < 0 || *index >= len(ch.PickOptions) {
		return 0, "", false
	}
	a, b := ch.PickOptions[0], ch.PickOptions[1]
	if a.Sacrifices == "" {
		a, b = b, a
	}
	src := st.bf[ch.Source]
	if a.Sacrifices == "" || b.GivesSourceTo == "" || b.GivesSourceTo == st.me || src == nil || src.Controller != st.me {
		return 0, "", false
	}
	if ch.PickOptions[*index].GivesSourceTo != "" {
		cfg := p.cfg
		cfg.PriceSacrificeLoss, cfg.SacrificeDiesCredit, cfg.CreditClampDeaths = true, false, false
		return -st.sacrificeLoss(cfg, src), "control tax: hand over " + src.Name, true
	}
	cost, found := 0.0, false
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isType(c, a.Sacrifices) {
			continue
		}
		v := p.sacrificePayoffCost(st, c, []string{c.InstanceID})
		if !found || v < cost {
			cost, found = v, true
		}
	}
	if !found {
		return 0, "", false
	}
	if a.Sacrifices == "land" {
		if n := st.manaSources() - 1; n < p.cfg.LandsWanted {
			cost += max(st.landWantedValue(p.cfg, n)-st.w.ManaSource, 0)
		}
	}
	if st.myTurn && st.step == "upkeep" {
		cost *= controlTaxTurns
	}
	return -cost, "control tax: sacrifice a " + a.Sacrifices + " to keep " + src.Name, true
}
