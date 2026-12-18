package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_two_turns.go weighs a tapped land drop over two turns (#6765,
// Config.LandDropTwoTurns). land_spend.go plays the untapped land
// whenever it makes this turn's castable plays bigger. But a tapped land
// in hand costs one mana on whichever turn it is played, so the right
// turn for it is the one where that mana buys least. When the tapped
// land now and the untapped one next turn spend as much mana value over
// the two turns as the other order and land the commander a turn
// earlier, the tapped land goes now:
//
//   - judged-9148a977-243-s1: Plains now casts Ajani's Pridemate and
//     Myriad Landscape next turn leaves two mana (2 + 2); Myriad now
//     casts Mother of Runes, and next turn's Plains makes three untapped
//     mana for Adeline on curve (1 + 3).
//   - judged-be9d728a-548-s0: Swamp now casts Sanguinary Priest and the
//     second Swamp next turn Clavileño (4 + 3); Goldmire Bridge now
//     casts Clavileño and the Swamp next turn the Priest (3 + 4), with a
//     Swamp still in hand for Timothar.
//
// Only the bot's hand, command zone and mana permanents are read. Next
// turn's hand is this turn's less the cards cast now; no draw is
// assumed. Spells are priced by mana value, as land_spend.go's search.
//
// An order that spends more over the two turns is not enough on its own:
// with no draw counted it undervalues this turn's cast, and #6776's
// one-drop on turn 1 (TestIdleTurnPlaysTheTaplandBeforeTheShockland)
// would wait for a two-drop on turn 2.

// spendCard is one hand or command-zone spell the spend search packs.
type spendCard struct {
	id        string
	cost      manaCost
	commander bool
}

// spendCards is spendCandidates without the "payable now" filter, with
// each spell's id: the hand's and command zone's spells with ordinary
// printed costs, cheapest first, at most landSpendCards of them.
func (st *state) spendCards(needsTarget bool) []spendCard {
	var out []spendCard
	add := func(card *protocol.CardView, zone string, tax int) {
		if isLand(card) || card.ManaCost == "" || card.AdditionalCost != nil || strings.Contains(card.ManaCost, "{X}") {
			return
		}
		if needsTarget && handCardHasNoTarget(card) {
			return
		}
		cost := parseManaCost(card.ManaCost, 0)
		cost.generic += tax
		cost.admits = st.castAdmits(card, zone, card.ActiveFace, 0)
		if cost.total() == 0 {
			return
		}
		out = append(out, spendCard{id: card.InstanceID, cost: cost, commander: zone == "command"})
	}
	for i := range st.seat.Hand.Cards {
		add(&st.seat.Hand.Cards[i], "hand", 0)
	}
	for i := range st.seat.Command.Cards {
		card := &st.seat.Command.Cards[i]
		add(card, "command", 2*st.seat.CommanderCasts[card.InstanceID])
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].cost.total() < out[j-1].cost.total(); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	if len(out) > landSpendCards {
		out = out[:landSpendCards]
	}
	return out
}

// maxSpendSet is maxSpend over cards, skipping the ones in gone, and the
// bits of the set it spends: of two sets that spend the same, the one
// that casts the commander.
func maxSpendSet(units []manaUnit, cards []spendCard, gone uint) (int, uint) {
	best, bestMask, bestCmd := 0, uint(0), false
	for mask := uint(1); mask < 1<<len(cards); mask++ {
		if mask&gone != 0 {
			continue
		}
		sum, cmd := 0, false
		for i := range cards {
			if mask&(1<<i) != 0 {
				sum += cards[i].cost.total()
				cmd = cmd || cards[i].commander
			}
		}
		if sum < best || sum == best && (bestCmd || !cmd) || sum > len(units) {
			continue
		}
		left := append([]manaUnit(nil), units...)
		ok := true
		for i := range cards {
			if mask&(1<<i) == 0 {
				continue
			}
			if left, ok = payMana(left, cards[i].cost, nil); !ok {
				break
			}
		}
		if ok {
			best, bestMask, bestCmd = sum, mask, cmd
		}
	}
	return best, bestMask
}

// nextTurnWith is the bot's state at its next main phase for the spend
// search: every permanent it controls untapped and no longer summoning
// sick, plus lands, untapped.
func (st *state) nextTurnWith(lands ...*protocol.CardView) *state {
	view := *st.view
	view.Battlefield.Cards = append([]protocol.CardView(nil), st.view.Battlefield.Cards...)
	for i := range view.Battlefield.Cards {
		c := &view.Battlefield.Cards[i]
		if c.Controller == st.me {
			c.Tapped, c.SummoningSick = false, false
		}
	}
	future := *st
	future.view = &view
	for _, l := range lands {
		if l != nil {
			future = *future.withUntappedLand(l)
		}
	}
	return &future
}

// commanderTurn is 0 when the set now casts the commander, 1 when next
// turn's does, 2 when neither does.
func commanderTurn(cards []spendCard, now, next uint) int {
	for k, set := range []uint{now, next} {
		for i := range cards {
			if set&(1<<i) != 0 && cards[i].commander {
				return k
			}
		}
	}
	return 2
}

// taplandNowOverTwoTurns reports that tapped land drop slow played now,
// with untapped land fast next turn, is the better order over this turn
// and the next than fast now and, next turn, another untapped land in
// hand (or slow, entering tapped, when there is none): it spends as much
// mana value and casts the commander a turn earlier. Below DangerLife
// this turn's mana is never put off.
func (p *Policy) taplandNowOverTwoTurns(st *state, slow, fast *protocol.CardView) bool {
	if !p.cfg.LandDropTwoTurns || st.seat == nil || slow == nil || fast == nil || st.seat.Life < st.w.DangerLife {
		return false
	}
	key := slow.InstanceID + "/" + fast.InstanceID
	if v, ok := st.landTwoTurns[key]; ok {
		return v
	}
	if st.landTwoTurns == nil {
		st.landTwoTurns = map[string]bool{}
	}
	cards := st.spendCards(p.cfg.LandSpellNeedsTarget)
	if len(cards) == 0 {
		st.landTwoTurns[key] = false
		return false
	}
	mm := p.manaModel(st)
	// The untapped land next turn in the order that plays fast now.
	var after *protocol.CardView
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if isLand(c) && c.InstanceID != slow.InstanceID && c.InstanceID != fast.InstanceID && p.landEntersUntapped(st, c) {
			after = c
			break
		}
	}
	nowFast, setFast := maxSpendSet(st.withUntappedLand(fast).manaAvailable(mm), cards, 0)
	nextFast, setFast2 := maxSpendSet(st.nextTurnWith(fast, after).manaAvailable(mm), cards, setFast)
	nowSlow, setSlow := maxSpendSet(st.manaAvailable(mm), cards, 0)
	nextSlow, setSlow2 := maxSpendSet(st.nextTurnWith(slow, fast).manaAvailable(mm), cards, setSlow)
	fastTotal, slowTotal := nowFast+nextFast, nowSlow+nextSlow
	ok := slowTotal == fastTotal && commanderTurn(cards, setSlow, setSlow2) < commanderTurn(cards, setFast, setFast2)
	st.landTwoTurns[key] = ok
	return ok
}

// taplandWaitsForThis reports that a tapped land on offer goes before
// untapped land fast, m's, by taplandNowOverTwoTurns.
func (p *Policy) taplandWaitsForThis(st *state, m legal.Move, fast *protocol.CardView) bool {
	if !p.cfg.LandDropTwoTurns {
		return false
	}
	for _, other := range st.landChoices {
		if other.Kind != legal.KindLand || other.Source == m.Source {
			continue
		}
		slow := st.castSource(decode[castParams](other.Params).InstanceID)
		if slow != nil && p.landGivesNoManaNow(st, slow) && p.taplandNowOverTwoTurns(st, slow, fast) {
			return true
		}
	}
	return false
}
