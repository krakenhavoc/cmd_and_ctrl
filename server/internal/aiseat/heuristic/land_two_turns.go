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
// would wait for a two-drop on turn 2. With Config.LandTwoTurnsMore the
// tapped land may spend more, not only as much, but only when it still
// spends mana this turn: judged-8a4c6df8-560-s1 keeps three open for Mana
// Drain beside Temple of Enlightenment and casts Dragonlord Ojutai next
// turn, while judged-1408f749-183-s1's Temple of Abandon would have cost
// the turn's Gruul Signet.

// Config.LandTwoTurnsOneMana (#6765): a tapped land costs one mana, so the
// commander a turn earlier may cost this turn one mana of spells and no
// more. In judged-f2bf9f24-564-s2 the Forest makes Omnath, Locus of Rage's
// seven mana now and Lord Windgrace follows (7 + 5). Overgrown Tomb first
// casts Windgrace now and Omnath next turn (5 + 7), the same total with two
// mana of this turn's left unspent and the bigger body a turn later. Both
// orders above give up exactly one.

// Config.LandTwoTurnsSpendsMore (#8476): an order that spends more over
// the two turns takes the tapped land now without the commander when
// the gap is at least landTwoTurnsSpendMargin. Either order gives up the
// one mana the tapped land costs, so a gap of two is mana the untapped
// order strands next turn: in judged-3f327f5a-423-s3 the Mountain now
// casts Devilish Valet and holds Pongify (3 + 1), and next turn's tapped
// Glacial Fortress leaves no white, so only Resculpt is payable (2).
// Glacial Fortress now casts the Valet (3), and next turn's five mana
// with white and blue cast Boss's Chauffeur (5): 8 against 6. A gap of
// one is left to the rules above, since next turn's draw (not counted)
// can fill a mana the untapped order leaves.
const landTwoTurnsSpendMargin = 2

// spendCard is one hand or command-zone spell the spend search packs.
type spendCard struct {
	id        string
	cost      manaCost
	commander bool
	// adds is the mana the card makes this turn once it resolves, with
	// Config.LandSpendRocks (castAddsMana): a rock's, paid for the
	// spells after it. Nil without.
	adds []manaSource
}

// spendCards is the hand's and command zone's spells with ordinary
// printed costs (no X, no additional cost), each with its id, cheapest
// first, at most landSpendCards of them. With LandSpellNeedsTarget a
// spell with no legal target now is left out (#6625).
func (p *Policy) spendCards(st *state, mm manaModel) []spendCard {
	var out []spendCard
	add := func(card *protocol.CardView, zone string, tax int) {
		if isLand(card) || card.ManaCost == "" || card.AdditionalCost != nil || strings.Contains(card.ManaCost, "{X}") {
			return
		}
		if p.cfg.LandSpellNeedsTarget && handCardHasNoTarget(card) {
			return
		}
		cost := parseManaCost(card.ManaCost, 0)
		cost.generic += tax
		cost.admits = st.castAdmits(card, zone, card.ActiveFace, 0)
		if cost.total() == 0 {
			return
		}
		sc := spendCard{id: card.InstanceID, cost: cost, commander: zone == "command"}
		if p.cfg.LandSpendRocks {
			// A rock's adds are its mana next turn too (withCastSources),
			// when one that enters tapped has untapped: #8510's
			// this-turn reading is not this model's.
			two := mm
			two.tappedRocks = false
			sc.adds = castAddsMana(card, purposeSet{}, two)
		}
		out = append(out, sc)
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

// maxSpendSet is the most total mana value among cards, skipping the
// ones in gone, that units pay together, each paid in turn out of what
// the ones before it left, and the bits of the set it spends: of two
// sets that spend the same, the one that casts the commander. With
// rocks, a card that adds mana (spendCard.adds) is paid first and its
// mana joins the units for the rest of the set: this turn's sets only.
// Next turn's set reads it as a spell, as before #7050, or the two-turn
// rule's "as much over the two turns" would trade the commander on curve
// for a rock cast and spent next turn (judged-be9d728a-548-s0, Commander's
// Sphere).
func maxSpendSet(units []manaUnit, cards []spendCard, gone uint, rocks bool) (int, uint) {
	if !rocks {
		bare := make([]spendCard, len(cards))
		for i, c := range cards {
			c.adds = nil
			bare[i] = c
		}
		cards = bare
	}
	gain := 0
	for i := range cards {
		for _, a := range cards[i].adds {
			if n := a.net(); n > 0 {
				gain += n
			}
		}
	}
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
		if sum < best || sum == best && (bestCmd || !cmd) || sum > len(units)+gain {
			continue
		}
		if paySet(units, cards, mask) {
			best, bestMask, bestCmd = sum, mask, cmd
		}
	}
	return best, bestMask
}

// paySet reports that units pay every card in mask: first the ones that
// add mana, each adding it once paid, then the rest, cheapest first.
func paySet(units []manaUnit, cards []spendCard, mask uint) bool {
	left := append([]manaUnit(nil), units...)
	var ok bool
	for pass := 0; pass < 2; pass++ {
		for i := range cards {
			if mask&(1<<i) == 0 || (len(cards[i].adds) > 0) != (pass == 0) {
				continue
			}
			if left, ok = payMana(left, cards[i].cost, nil); !ok {
				return false
			}
			for _, a := range cards[i].adds {
				left = addSource(left, a, nil)
			}
		}
	}
	return true
}

// withCastSources is units plus, next turn, the mana of the cards in set
// that add mana: a rock cast this turn untaps with the rest.
func withCastSources(units []manaUnit, cards []spendCard, set uint) []manaUnit {
	var srcs []manaSource
	for i := range cards {
		if set&(1<<i) != 0 {
			srcs = append(srcs, cards[i].adds...)
		}
	}
	if len(srcs) == 0 {
		return units
	}
	return append(append([]manaUnit(nil), units...), unitsOf(srcs)...)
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
	mm := p.landSpendModel(st)
	cards := p.spendCards(st, mm)
	if len(cards) == 0 {
		st.landTwoTurns[key] = false
		return false
	}
	// The untapped land next turn in the order that plays fast now.
	var after *protocol.CardView
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if isLand(c) && c.InstanceID != slow.InstanceID && c.InstanceID != fast.InstanceID && p.landEntersUntapped(st, c) {
			after = c
			break
		}
	}
	nowFast, setFast := maxSpendSet(st.withUntappedLand(fast).manaAvailable(mm), cards, 0, true)
	nextFast, setFast2 := maxSpendSet(withCastSources(st.nextTurnWith(fast, after).manaAvailable(mm), cards, setFast), cards, setFast, false)
	nowSlow, setSlow := maxSpendSet(st.manaAvailable(mm), cards, 0, true)
	nextSlow, setSlow2 := maxSpendSet(withCastSources(st.nextTurnWith(slow, fast).manaAvailable(mm), cards, setSlow), cards, setSlow, false)
	if p.cfg.LandTwoTurnsOneMana && nowFast-nowSlow > 1 && nowFast+nextFast == nowSlow+nextSlow {
		st.landTwoTurns[key] = false
		return false
	}
	fastTotal, slowTotal := nowFast+nextFast, nowSlow+nextSlow
	cmdSlow, cmdFast := commanderTurn(cards, setSlow, setSlow2), commanderTurn(cards, setFast, setFast2)
	ok := (slowTotal == fastTotal || p.cfg.LandTwoTurnsMore && slowTotal > fastTotal && nowSlow > 0) && cmdSlow < cmdFast
	// #8476: two more mana value over the two turns is the tapped land's
	// order whether or not the commander is in either set.
	ok = ok || p.cfg.LandTwoTurnsSpendsMore && slowTotal >= fastTotal+landTwoTurnsSpendMargin && nowSlow > 0 && cmdSlow <= cmdFast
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
