package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// finisher_payment.go — #7697 (Config.FinishersCountPayment): a team pump
// cast is priced by the attack it adds once it is paid for.
//
// finisherCastValue (#6594) priced Overrun by the attack the pump adds to
// every creature of the bot's that can still swing. When the lands can't
// pay {2}{G}{G}{G}, the engine taps the mana creatures, and those were the
// creatures the price counted. In data59's 104 Standard 1v1 games, 7 of 29
// Overrun casts were followed by no attack at all:
//
//   - 3 counted the attackers the payment tapped. Seed 7820007, turn 4:
//     four Forests and a lone Llanowar Elves, priced "team pump +3/+3
//     attack". The Elves paid the fifth mana, and nothing was left to
//     attack with. 7820311 turn 4 tapped both Druid of the Cowl and the
//     Elves.
//   - 4 kept the mana-value proxy, 1.80, with nothing the pump added: one
//     Cackling Prowler into three blockers (7820000 turn 5), two 2/2s
//     facing an untapped 12/8 (7820207 turn 6), no untapped creature at
//     all (7820211 turn 8). #7155 ended the same proxy for a mode that
//     pumps the team (mode_team_pump.go). This is the same fix for a team
//     pump on the card itself.
//
// With the switch:
//
//   - when the bot's untapped non-creature sources (lands, rocks, the pool)
//     can't pay the cast's mana cost, the mana creatures that must tap to
//     pay it are left out of the team the pump adds to. That holds for the
//     attack gain and for the lethal check. The creatures given up are the
//     ones whose pumped attack is worth least, which is the most a tap can
//     leave. A lethal check without the pump still reads the board as it
//     is;
//   - a team-pump sorcery whose card declares nothing else priced (or
//     such an instant in the bot's own turn before attackers) that adds no
//     attack and no kill, before combat or after it, is worth nothing in
//     place of the proxy, and the card stays in hand (finisherOnlyPump).
//     One that adds an attack keeps the proxy beside it, as before.
//
// Off, the arena's `heuristic-without:FinishersCountPayment`, both are as
// before.

// finisherPayers is the set of the bot's mana creatures that paying
// card's mana cost must tap: none when its other untapped sources pay it,
// and none when even every mana creature together can't (the model can't
// tell then what the engine will tap).
func (p *Policy) finisherPayers(st *state, card *protocol.CardView, pump *protocol.PumpView) map[string]bool {
	if !p.cfg.FinishersCountPayment {
		return nil
	}
	return p.creaturePayers(st, card, pump)
}

// creaturePayers is finisherPayers without its switch: the mana
// creatures paying card's cost must tap, the least worth pumped first.
func (p *Policy) creaturePayers(st *state, card *protocol.CardView, pump *protocol.PumpView) map[string]bool {
	if card == nil {
		return nil
	}
	cost := parseManaCost(card.ManaCost, 0)
	if cost.total() == 0 {
		return nil
	}
	mm := p.manaModel(st)
	mm.noCreatures = true
	if _, ok := payMana(st.manaAvailable(mm), cost, nil); ok {
		return nil
	}
	// The mana creatures that could pay: own, untapped, past summoning
	// sickness or hasty.
	type dork struct {
		c    *protocol.CardView
		gain float64
	}
	var dorks []dork
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped || c.ActivationSick() || len(c.ManaAbilities) == 0 {
			continue
		}
		gain, _ := p.pumpAttackGain(st, c, pump)
		dorks = append(dorks, dork{c: c, gain: gain})
	}
	// Least worth pumped first: those are the ones to give up.
	sort.SliceStable(dorks, func(i, j int) bool { return dorks[i].gain < dorks[j].gain })
	skip := make(map[string]bool, len(dorks))
	for _, d := range dorks {
		skip[d.c.InstanceID] = true
	}
	paid := map[string]bool{}
	for _, d := range dorks {
		delete(skip, d.c.InstanceID)
		paid[d.c.InstanceID] = true
		mm := p.manaModel(st)
		mm.skip = skip
		if _, ok := payMana(st.manaAvailable(mm), cost, nil); ok {
			return paid
		}
	}
	return nil
}

// withTapped is st with the bot's permanents in `ids` tapped: the board
// once a payment has tapped them.
func (st *state) withTapped(ids map[string]bool) *state {
	if len(ids) == 0 {
		return st
	}
	cards := append([]protocol.CardView(nil), st.view.Battlefield.Cards...)
	view := *st.view
	view.Battlefield.Cards = cards
	next := *st
	next.view = &view
	next.bf = make(map[string]*protocol.CardView, len(st.bf))
	for _, c := range st.bfCards() {
		id := c.InstanceID
		next.bf[id] = c
	}
	for i := range cards {
		c := &cards[i]
		if ids[c.InstanceID] {
			c.Tapped = true
		}
		next.bf[c.InstanceID] = c
	}
	return &next
}

// finisherOnlyPump reports whether a cast of card is a team pump that
// adds nothing now: Config.FinishersCountPayment and PriceFinishers on,
// card a sorcery, or an instant in the bot's own turn before attackers,
// whose purpose declares the team pump and nothing else priced (Overrun),
// and finisherCastValue finds no attack and no kill. moves.go then leaves
// out the mana-value proxy, so the cast is worth nothing. After combat
// that is every such sorcery: replaying data59's seeds with the proxy left
// out only before combat moved 10 Overruns to the postcombat main phase,
// where they did nothing.
//
// A pump that adds an attack keeps the proxy beside it, as before. The
// lethal check can miss a kill the proxy then carries: the suite's
// finisher-lethal-d97e91d9-1266-s0 (Terastodon and Goreclaw into a seat on
// 6) is cast at the proxy plus the attack, and is lost without the proxy.
func (p *Policy) finisherOnlyPump(st *state, card *protocol.CardView) bool {
	if !p.cfg.FinishersCountPayment || !p.cfg.PriceFinishers || card == nil || card.Purpose == nil || card.Purpose.TeamPump == nil {
		return false
	}
	switch {
	case isType(card, "sorcery"):
		// Cast only in the bot's own main phase: before combat it is
		// worth the attack the pump adds, after combat nothing.
	case isType(card, "instant"):
		// At instant speed it may be held for blocks: only the bot's
		// own turn before attackers is read here.
		if !st.myTurn || (st.step != "precombat_main" && st.step != "begin_combat") {
			return false
		}
	default:
		return false
	}
	rest := *card.Purpose
	rest.TeamPump, rest.TeamPumpPerCreature = nil, false
	rest.TeamPumpMinPower, rest.TeamPumpSubtype, rest.TeamPumpExceptSubtype = 0, "", ""
	if rest.Priced() {
		return false
	}
	v, _ := p.finisherCastValue(st, card)
	return v <= 0
}
