package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sylvan_pick.go is #7302's Config.PriceSylvanPick: Sylvan Library's
// "choose two cards in your hand drawn this turn. For each of those
// cards, pay 4 life or put the card on top of your library."
//
// valueKeptInHand priced the pick as a discard, by what the cards it does
// not name are worth to keep. On seven mana sources a Forest and a Sol
// Ring were both worth 0.30, a second Forest as much as the first, so
// every answer tied and the first offered won: Forest and Sol Ring named,
// the other Forest kept free, then 8 life paid for the two
// (judged-b373cc7d-1290-s1). With the switch on:
//
//   - a land past the land drops the bot has left this turn is worth
//     sylvanSpareLandShare of its price. Put back it is the next card
//     drawn, in time for the next land drop. The lands in hand from
//     before this turn take the drops first;
//   - a mana rock that makes more than it costs (Sol Ring) keeps the
//     surplus land's price for each mana it makes. surplus_rock.go halves
//     it because a rock costs mana and a land does not, and this one pays
//     for itself the turn it is cast;
//   - a named card is not discarded, so it earns no discard payoff;
//   - "pay 4 life to keep it" is declined for a land while the other
//     lands in hand already fill the turn's land drops. Asked about two
//     Forests with one drop, the bot puts the first back and may pay for
//     the second.
//
// Off (the baseline and the arena's `heuristic-sylvanflat`) the pick is
// priced as a discard and every land is paid for alike.

// sylvanSpareLandShare is the share of its keep value a land the bot
// cannot play this turn keeps in Sylvan Library's pick.
const sylvanSpareLandShare = 0.5

// sylvanPickReason ends the prompt of Sylvan Library's pick.
const sylvanPickReason = "choose two cards drawn this turn"

// landDropsLeft is how many lands the bot may still play this turn.
func (st *state) landDropsLeft() int {
	if st.seat == nil {
		return 0
	}
	return max(0, st.seat.LandDropsPerTurn-st.seat.LandsPlayedThisTurn)
}

// sylvanPickValue scores one answer of Sylvan Library's pick by the cards
// it keeps for nothing. ok is false for every other prompt.
func (p *Policy) sylvanPickValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceSylvanPick || ch == nil || ch.FromPlayer != st.me || !strings.HasSuffix(ch.Reason, sylvanPickReason) {
		return 0, false
	}
	candidate := make(map[string]bool, len(ch.Options))
	for i := range ch.Options {
		candidate[ch.Options[i].InstanceID] = true
	}
	drops := st.landDropsLeft()
	var kept float64
	var lands []float64
	found := 0
	hand := st.seatHand()
	for i := range hand {
		c := &hand[i]
		if !candidate[c.InstanceID] {
			if isLand(c) {
				drops--
			}
			continue
		}
		found++
		switch {
		case slices.Contains(named, c.InstanceID):
		case isLand(c):
			lands = append(lands, st.handKeepValue(p.cfg, c))
		default:
			kept += st.sylvanKeepValue(p.cfg, c)
		}
	}
	if found == 0 || found != len(ch.Options) {
		return 0, false
	}
	slices.Sort(lands)
	slices.Reverse(lands)
	for i, v := range lands {
		if i >= drops {
			v *= sylvanSpareLandShare
		}
		kept += v
	}
	return kept, true
}

// sylvanKeepValue is handKeepValue for a nonland card, without
// surplusRockShare for a rock that makes more mana than it costs.
func (st *state) sylvanKeepValue(cfg Config, c *protocol.CardView) float64 {
	v := st.handKeepValue(cfg, c)
	if n := repeatableMana(c); n > manaValue(c.ManaCost, 0) {
		if uncapped := st.nonlandKeepValue(cfg, c); uncapped > v {
			return max(v, min(uncapped, st.landWantedValue(cfg, st.manaSources())*float64(n)))
		}
	}
	return v
}

// sylvanSpareLand re-prices "pay 4 life to keep it" for a land the bot
// cannot play this turn: the life buys nothing, so it is only a price
// against the decline's 0.5. `c` is costValue's price of the life. The
// prompt names the card but carries no ID, so the land is found in the
// hand by its name.
func (p *Policy) sylvanSpareLand(st *state, ch *protocol.PendingChoiceView, cost legal.MoveCost, c float64) (float64, bool) {
	if !p.cfg.PriceSylvanPick || ch == nil || !ch.AcceptKeepsCard || cost.Life <= 0 {
		return 0, false
	}
	_, asked, ok := strings.Cut(ch.Reason, " — ")
	if !ok {
		return 0, false
	}
	asked, _, ok = strings.Cut(asked, ": pay ")
	if !ok {
		return 0, false
	}
	lands, isAsked := 0, false
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) {
			lands++
			isAsked = isAsked || hand[i].Name == asked
		}
	}
	if !isAsked || lands-1 < st.landDropsLeft() {
		return 0, false
	}
	return 0.5 + c - p.cfg.LifePayoff*float64(cost.Life), true
}
