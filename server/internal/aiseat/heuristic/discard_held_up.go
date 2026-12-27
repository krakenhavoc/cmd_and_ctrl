package heuristic

// discard_held_up.go is Config.DiscardKeepsHeldUp (#9120): a discard does
// not throw away the card the bot is holding mana open for this turn.
//
// holdUp (holdup.go) keeps an instant's mana open and can make one cast
// first, and hold_removal.go passes with instant removal held for an
// opponent's turn. When the cast made beside the hold is a loot, or a
// planeswalker's draw-then-discard, its discard is a window of its own,
// with no cast on offer. There discard_held.go's held picks (#7177), noted
// per cast window, are empty, and the held card was priced by its flat
// keep value: an instant's DiscardSpellPerMana a mana. In data133's 21
// first four-seat games that discarded the held card three times:
//
//   - seed 13310100, turn 8, mardu-vampires: holdUp kept 3 mana for
//     Generous Gift at Kellogg, Dangerous Mind (+27.71, a +55.42 cast)
//     and flashed back Faithless Looting first; the loot discarded the
//     Gift with a Plains, and the held mana went to Drana and Linvala;
//   - seed 13310200, turn 9, esper-control: on an opponent's upkeep,
//     Teferi, Master of Time's +1 discarded the Infernal Grasp held at
//     Dragon Elemental (+3.92) over Divination;
//   - seed 13310203, turn 7, jund-landfall: Lord Windgrace's +2
//     discarded the Heroic Intervention holdUp kept 2 mana for, from a
//     three-way tie with Explore and Life from the Loam.
//
// So each card holdUp holds (noteHoldUp) and each held removal cast
// (noteHeldPicks) is remembered for the turn with its price, the best one
// per card, and with the switch on a discard pick that names it loses that
// price, as discard_held.go charges an additional-cost discard.
//
// Only a choose-cards discard (valueKeptInHand: a loot, a rummage's
// resolution, a planeswalker's draw-then-discard). The cleanup's discard to
// hand size has rules of its own for a held instant (cleanup_release.go,
// #6969; cleanup_keeps_answer.go, #7608), and a first cut that charged it
// too kept a held Incinerate over the only land in hand of a seat on 3
// lands, and lost the strength deal at table 2, seed 1002. The
// memory is the policy's, like turnHolds, never game state, and a new
// turn forgets it. Off (BaselineConfig and
// `heuristic-without:DiscardKeepsHeldUp`) the held card is priced as before.

// turnPrices is a price per card instance for one seat's turn.
type turnPrices struct {
	seat string
	turn int
	vals map[string]float64
}

// noteDiscardHold remembers that the bot holds the card id this turn, at
// the price v.
func (p *Policy) noteDiscardHold(st *state, id string, v float64) {
	if !p.cfg.DiscardKeepsHeldUp || id == "" || v <= 0 {
		return
	}
	h := p.discardHolds
	if h == nil || h.seat != st.me || h.turn != st.view.Turn.Seq {
		h = &turnPrices{seat: st.me, turn: st.view.Turn.Seq, vals: map[string]float64{}}
		p.discardHolds = h
	}
	h.vals[id] = max(h.vals[id], v)
}

// heldThisTurnPrices is the cards held this turn and their prices, or nil.
func (p *Policy) heldThisTurnPrices(st *state) map[string]float64 {
	h := p.discardHolds
	if !p.cfg.DiscardKeepsHeldUp || h == nil || h.seat != st.me || h.turn != st.view.Turn.Seq || len(h.vals) == 0 {
		return nil
	}
	return h.vals
}

// heldUpCost is what discarding the card id gives up of this turn's
// holds: the hold's price, or 0 for a card the bot does not hold.
func (st *state) heldUpCost(id string) float64 {
	if v := st.heldUp[id]; v > 0 {
		return v
	}
	return 0
}
