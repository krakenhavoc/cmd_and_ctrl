package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// searched_land_drop.go is #7632's Config.PriceSearchedLandDrop: a land spell
// that also puts a land into the hand supplies the turn's land drop when the
// bot has no land to play.
//
// Cultivate declares one land onto the battlefield and one card searched out
// to hand (`lands` 1, `tutors` 1). The second was priced as any tutored card.
// With no land in hand it is one more thing: played this turn, it is a mana
// source from now on, with its landfall. In judged-893461d7-647-s2 the bot
// had four mana, no land in hand and a six-drop, and cast a 3/3 (+3.25) over
// Cultivate (+2.60).
//
// With the switch on, in the bot's own main phase with a land drop left and
// no land to play, one such card is worth the mana source it becomes, the
// ramp premium for it after the lands the spell puts down, and the bot's
// landfall payoffs for it, less the card it takes out of the hand
// (Weights.Hand). Never below zero: the land need not be played. So a bot
// with its mana covered and no landfall payoff adds nothing.
//
// A search says it finds a land with `tutors_land_to_hand`: Sylvan Scrying,
// Lay of the Land, Borderland Ranger's enters trigger. Demonic Tutor and a
// "creature or land card" tutor don't declare it and keep their price. An
// activated row that declares it (a landcycling, Horizon Spellbomb) is the
// land drop in the same way.
//
// A cast that declares both `lands` and `tutors` without it is still read as
// a search for lands that splits them, as Cultivate was before the field:
// Settle the Wilds, Bounty of Skemfar and Verdant Crescendo, whose second
// card is another kind, are priced too high by this much.
//
// The turn plan (Config.PlanSearchedLandMana) also counts the mana the land
// makes the turn it is played, one of any colour, as it counts a land that
// Harrow puts down untapped (castAddsMana). In judged-9dc63ca9-1312-s0 the
// bot has seven mana, a land drop and no land in hand. Sylvan Scrying,
// Rampant Frogantua and Eternal Witness cost eight, and the land found pays
// the eighth; without it the plan took Harrow, which untaps two lands, and
// left the drop unused. The bot chooses the land, and its search price
// (searchEntryValue) weighs an untapped one against the colours it needs, so
// a tapped land found for its colours still costs the plan that mana. Such a
// tutor at instant speed is not held for the end step (§5): the land would
// miss the turn's drop. Only the declared field is read here.
//
// The turn has one drop to fill, so a plan of two such casts counts its
// price and its mana once (oneLandDrop, planWalk).

// suppliesLandDrop reports whether what ps declares puts a land into the
// bot's hand that is this turn's land drop: its own main phase, a drop left
// and no land to play.
func (p *Policy) suppliesLandDrop(st *state, ps purposeSet) bool {
	split := ps.lands > 0 && ps.tutors-ps.tutorsOntoBattlefield > 0 && ps.landsFromHand == 0
	// #8056 (revealed_lands.go): a reveal for lands may be the drop too.
	reveals := p.cfg.PriceRevealedLands && ps.revealsLandsToHand > 0
	if !p.cfg.PriceSearchedLandDrop || !p.cfg.PricePurposes || !st.sorcerySpeed || st.seat == nil ||
		ps.tutorsLandToHand <= 0 && !split && !reveals ||
		st.seat.LandsPlayedThisTurn >= st.seat.LandDropsPerTurn {
		return false
	}
	return indexOfKind(st.landChoices, legal.KindLand) < 0 && !st.holdsLand()
}

// searchedLandDropValue is what the land that card's cast or row puts into
// the hand adds as this turn's land drop.
func (p *Policy) searchedLandDropValue(st *state, card *protocol.CardView, ps purposeSet) float64 {
	if !p.suppliesLandDrop(st, ps) {
		return 0
	}
	v := st.w.ManaSource - st.w.Hand
	v += p.rampFor(st, card, ps.lands+1) - p.rampFor(st, card, ps.lands)
	v += p.landfallValue(st, 1)
	v = max(v, 0)
	if ps.tutorsLandToHand <= 0 && ps.lands == 0 && ps.revealsLandsToHand > 0 {
		// #8056: a reveal finds the drop only as often as it finds a land.
		v *= st.revealFindsLand(ps.revealsLandsToHand)
	}
	return v
}

// markLandDrop fills c's land-drop fields (planCandidate.fillsDrop) for a
// candidate whose cast declares ps, after its premium, amount, lands and adds.
func (p *Policy) markLandDrop(st *state, c *planCandidate, ps purposeSet) {
	if !p.suppliesLandDrop(st, ps) {
		return
	}
	c.fillsDrop = true
	c.amount++
	with, without := &Policy{cfg: p.cfg}, &Policy{cfg: p.cfg}
	with.cfg.RampPerMana, without.cfg.RampPerMana = 0, 0
	without.cfg.PriceSearchedLandDrop = false
	v, _ := with.valueOf(st, c.move)
	v0, _ := without.valueOf(st, c.move)
	c.dropValue = max(v-v0, 0)
	// #8056 (revealed_lands.go): a reveal's land, when it is likely.
	likely := p.cfg.PriceRevealedLands && ps.revealsLandsToHand > 0 && st.revealFindsLand(ps.revealsLandsToHand) >= revealPlanChance
	if p.cfg.PlanSearchedLandMana && (ps.tutorsLandToHand > 0 || likely) {
		c.dropMana = true
		c.lands++
		c.adds = append(c.adds, manaSource{units: []manaUnit{manaAnyColor}})
	}
}

// oneLandDrop is what the members in mask count more than once for the
// turn's one land drop: the price of every land but the best, and the mana a
// turn of each after the first.
func oneLandDrop(cands []*planCandidate, mask uint) (value float64, amount int) {
	var sum, best float64
	n := 0
	for i, c := range cands {
		if mask&(1<<i) == 0 || !c.fillsDrop {
			continue
		}
		n++
		sum += c.dropValue
		best = max(best, c.dropValue)
	}
	if n < 2 {
		return 0, 0
	}
	return sum - best, n - 1
}
