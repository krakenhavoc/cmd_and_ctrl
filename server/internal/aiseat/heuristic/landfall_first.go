package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landfall_first.go is Config.LandfallPayoffFirst (#6765): a landfall
// payoff the bot can cast now goes down before the turn's land drop, so
// the land triggers it.
//
// The land drop is priced far above most casts (Blood Crypt +8.03 beside
// Valakut Exploration +1.50 in #3615's judged17 window
// `judged-fcb9299d-1260-s3`, jund-landfall 96011 round 7), so the bot
// played the land first and cast the payoff after, and that turn's land
// paid it nothing: one Exploration exile and its damage lost, and
// Nissa's landfall mana with it.
//
// With the switch on, in the bot's own main phase with an empty stack,
// when the decision plays a land and a permanent with a declared landfall
// row (none of them priced below nothing) is cast on offer above the pass
// threshold, that cast is made first. It must not crowd out the turn's
// biggest other cast: the mana left after it, with the land's mana if the
// land enters untapped and the board's landfall mana, still pays for the
// biggest other card in hand or the command zone that the turn's mana
// could pay for. The land is decided again in the next window.
//
// The judged17 window itself stays a miss: its seven sources less
// Exploration's three, plus Blood Crypt and Nissa, Resurgent Animist's
// landfall mana, leave six, and Lord Windgrace costs seven with one tax,
// so the cast first gives up the commander this turn.
func (p *Policy) landfallPayoffFirst(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandfallPayoffFirst || !st.sorcerySpeed || !st.myTurn || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindLand || len(st.generalVals) != len(moves) {
		return d, false
	}
	land := st.castSource(decode[castParams](moves[d.Index].Params).InstanceID)
	if land == nil {
		return d, false
	}
	gain := 0
	if p.landEntersUntapped(st, land) {
		gain = 1
	}
	// The land triggers the board's landfall mana (Nissa, Resurgent
	// Animist) whichever goes first.
	total := st.myMana + gain + st.boardLandfallMana(p.cfg)
	topCast := p.bestPricedCast(st, moves, land)
	best, bestVal := -1, p.cfg.PassThreshold
	// #7995: what each payoff cast first spends this turn, -1 unknown.
	spends := map[int]int{}
	for i := range moves {
		if moves[i].Kind != legal.KindCast || st.generalVals[i] <= p.cfg.PassThreshold {
			continue
		}
		if !p.cfg.LandfallPayoffMostSpend && st.generalVals[i] <= bestVal {
			continue
		}
		c := st.castSource(decode[castParams](moves[i].Params).InstanceID)
		if c == nil || isLand(c) || !isPermanentSpell(c) || !st.paysOnLandfall(p.cfg, c) || !st.landfallFiresFor(p.cfg, c, land, total-st.manaSpentBy(moves[i])) {
			continue
		}
		first, with, known := p.payoffFirstSpend(st, moves, moves[i], land, gain > 0, c)
		if i == topCast {
			// #7379: cast this turn either way.
		} else if known {
			if first < with {
				continue
			}
		} else if left := total - st.manaSpentBy(moves[i]); left < st.biggestOtherCastWithin(total, c.InstanceID) {
			continue
		}
		if p.payoffCrowdsOut(st, moves, i, land, gain > 0) {
			continue
		}
		if p.castStrandsLethalAnswer(st, moves, i, total) {
			// #10400 (holdup_removal_lethal.go): nor the mana of held
			// removal that breaks a lethal attack; the land goes first and
			// the next window's hold weighs the payoff.
			continue
		}
		spends[i] = -1
		if known {
			spends[i] = first
		}
		if st.generalVals[i] > bestVal {
			best, bestVal = i, st.generalVals[i]
		}
	}
	if best < 0 {
		return d, false
	}
	why := "landfall payoff before the land drop"
	if p.cfg.LandfallPayoffMostSpend {
		if m := mostSpendPayoff(st, spends, best); m != best {
			why = fmt.Sprintf("landfall payoff before the land drop: the turn spends %d with it first, %d with the dearer one", spends[m], spends[best])
			best, bestVal = m, st.generalVals[m]
		}
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s (+%.2f)", why, bestVal)}, true
}

// mostSpendPayoff is Config.LandfallPayoffMostSpend (#7995): among the
// payoffs that may go before the land drop, the one whose first cast
// spends the most mana this turn, when that is more than best's, the
// highest-priced. Both spends must be known; a tie keeps best, and a tie
// among the others goes to the higher price.
//
// A payoff whose landfall row adds mana (Nissa, Resurgent Animist, Lotus
// Cobra) turns the drop into one more mana only when it is cast first. In
// bot75's seed 7507304 turn 6 the bot cast Bristly Bill (+4.92) and then
// Courser of Kruphix (+3.88) before its Forest, and Nissa (+3.70) stayed
// in hand with two lands idle. With Nissa first, the Forest's Nissa mana
// pays for Courser after Bill.
func mostSpendPayoff(st *state, spends map[int]int, best int) int {
	top := spends[best]
	if top < 0 {
		return best
	}
	out := best
	for i, s := range spends {
		if i == best || s < 0 || s <= top {
			continue
		}
		if out == best || s > spends[out] || s == spends[out] && st.generalVals[i] > st.generalVals[out] ||
			s == spends[out] && st.generalVals[i] == st.generalVals[out] && i < out {
			out = i
		}
	}
	return out
}

// bestPricedCast is Config.LandfallPayoffBestCast (#7379): the index of
// the cast move priced highest of all the casts on offer, when the land
// drop makes no hand card payable that is not payable now; -1 otherwise.
// Such a cast is made this turn whichever goes first, and the land's
// mana joins the mana left after it, so the spend search's other
// orderings, which the bot was not going to cast over it, do not keep
// the land first: in judged36's dsc-jump-scare turn (seed 951908, round
// 4) Zimone, Mystery Unraveler (+6.65) waited behind Island for Fight
// Rigging and Experimental Lab (+1.50, +2.30), and its manifest dread
// was lost.
func (p *Policy) bestPricedCast(st *state, moves []legal.Move, land *protocol.CardView) int {
	if !p.cfg.LandfallPayoffBestCast {
		return -1
	}
	unlocks := p.landUnlocksSpell(st, land)
	if unlocks && !p.cfg.LandfallBestCastPricesUnlocked {
		return -1
	}
	top := -1
	for i := range moves {
		if moves[i].Kind != legal.KindCast {
			continue
		}
		if top < 0 || st.generalVals[i] > st.generalVals[top] {
			top = i
		}
	}
	if unlocks && top >= 0 && !p.outpricesUnlocked(st, land, st.generalVals[top]) {
		return -1
	}
	return top
}

// payoffFirstSpend is Config.LandfallPayoffBySpend (#6765): the payoff
// goes before the land drop when the turn still casts as much mana value
// (first) as with the land played first (with), by land_spend.go's spend
// search. The payoff is paid from the mana without the land; the
// land's mana, when it enters untapped, joins what is left. known is
// false when the search cannot price the payoff (the switch is off, or
// the payoff has X, an additional cost, is past the search's cheapest
// cards or is not payable in its mana model), and the caller keeps the
// biggest-other-cast guard. m is the payoff's cast. With
// Config.LandfallSpendCountsKicks a card is also read at the kicks the bot
// would pay (landfall_kicks.go).
//
// The guard it replaces asked whether the mana left after the payoff
// paid for the biggest other card the turn could cast, whether or not
// the bot would cast it: in lands7's simic-ramp turn (curated A, seed 142006,
// round 6) Titania's Command at six kept Tatyova, Benthic Druid behind
// Rejuvenating Springs, and the bot then cast Tatyova and Courser of
// Kruphix, which Tatyova first pays for too, one card short.
func (p *Policy) payoffFirstSpend(st *state, moves []legal.Move, m legal.Move, land *protocol.CardView, untapped bool, payoff *protocol.CardView) (first, with int, known bool) {
	if !p.cfg.LandfallPayoffBySpend || st.seat == nil {
		return 0, 0, false
	}
	mm := p.landSpendModel(st)
	cards := p.spendCards(st, mm)
	pi := -1
	for i := range cards {
		if cards[i].id == payoff.InstanceID {
			pi = i
		}
	}
	if pi < 0 {
		return 0, 0, false
	}
	before := st.manaAvailable(mm)
	after := before
	if untapped {
		after = st.manaAfterLands(mm, false, land)
	}
	// The land's landfall mana: the board's (Nissa, Resurgent Animist)
	// whichever goes first, and the payoff's own (Lotus Cobra) only when
	// it goes first. Read as one mana of any colour each.
	after = withAnyMana(after, st.boardLandfallMana(p.cfg))
	own := ownLandfallMana(payoff) * st.landfallTriggers(p.cfg)
	kicks := p.landfallKicks(st, moves, cards, withAnyMana(after, own))
	with = maxSpendKicked(after, cards, kicks, 0, p.cfg.LandSpendRocks)
	cost := cards[pi].cost
	if set := decode[castParams](m.Params).OptionalCosts; len(set) > 0 && p.cfg.LandfallSpendCountsKicks {
		if kicked, _, ok := withKicks(payoff, cost, set); ok {
			cost = kicked
		}
	}
	if _, ok := payMana(append([]manaUnit(nil), before...), cost, nil); !ok {
		// The move is on offer, so the model misreads a source: keep
		// the old guard.
		return 0, 0, false
	}
	rest, ok := payMana(append([]manaUnit(nil), after...), cost, nil)
	if !ok {
		return 0, 0, false
	}
	rest = withAnyMana(rest, own)
	return cost.total() + maxSpendKicked(rest, cards, kicks, 1<<pi, p.cfg.LandSpendRocks), with, true
}

// paysOnLandfall reports whether c has a declared landfall row and none
// priced below nothing.
func (st *state) paysOnLandfall(cfg Config, c *protocol.CardView) bool {
	found := false
	for _, r := range c.AbilityRows {
		if landfallCombatRow(cfg, &r) {
			// #8300 (landfall_combat.go): Moraug's added combat.
			found = true
			continue
		}
		if r.Kind != "triggered" || r.Purpose == nil || !landfallRowRead(cfg, r.Purpose.LandfallPayoff) {
			continue
		}
		if st.landfallRowValue(cfg, r.Purpose.LandfallPayoff) < 0 {
			return false
		}
		found = true
	}
	return found
}

// boardLandfallMana is the mana the landfall rows of the bot's
// permanents add for one land, times their triggers.
func (st *state) boardLandfallMana(cfg Config) int {
	n := 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			continue
		}
		for _, r := range c.AbilityRows {
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LandfallPayoff != nil {
				n += r.Purpose.LandfallPayoff.Mana
			}
		}
	}
	return n * st.landfallTriggers(cfg)
}

// biggestOtherCastWithin is biggestCastWithin leaving out the card
// `without`.
func (st *state) biggestOtherCastWithin(mana int, without string) int {
	if st.seat == nil {
		return 0
	}
	want := 0
	consider := func(c *protocol.CardView, tax int) {
		if isLand(c) || c.InstanceID == without {
			return
		}
		if mv := manaValue(c.ManaCost, 0) + tax; mv <= mana && mv > want {
			want = mv
		}
	}
	for i := range st.seat.Hand.Cards {
		consider(&st.seat.Hand.Cards[i], 0)
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		consider(c, 2*st.seat.CommanderCasts[c.InstanceID])
	}
	return want
}

// landfallPayoffBeforeRamp is Config.LandfallPayoffBeforeRamp (#6765):
// a landfall payoff the bot can cast now goes down before a spell of its
// own that puts lands onto the battlefield, when the turn's mana still
// pays for that spell after the payoff.
//
// `judged-af32aa6c-300-s1` (simic-ramp, round 3): with six mana the bot
// cast Three Visits, then Tatyova, Benthic Druid, so Three Visits'
// Forest drew nothing. Tatyova first leaves one mana; the land drop adds
// one, and Three Visits still resolves this turn with Tatyova seeing its
// Forest, one more card and one more life.
//
// The rule casts the same two cards in the other order, so it only
// fires when both orders cast both: the mana after the payoff, with the
// land drop's if an untapped land is on offer and the board's and the
// payoff's own landfall mana, pays for the land spell. Either order then
// ends the turn with the same mana left. A small creature payoff on the
// bot's turns 2 and 3 never goes ahead of ramp (RampFirstEarly, the
// owner's decision of 2026-12-21).
func (p *Policy) landfallPayoffBeforeRamp(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandfallPayoffBeforeRamp || !st.sorcerySpeed || !st.myTurn || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) {
		return d, false
	}
	cp := decode[castParams](moves[d.Index].Params)
	ramp := st.castSource(cp.InstanceID)
	if ramp == nil || isLand(ramp) || castPurpose(ramp, cp).lands <= 0 || st.paysOnLandfall(p.cfg, ramp) {
		return d, false
	}
	need := st.manaSpentBy(moves[d.Index])
	gain := 0
	for i := range moves {
		if moves[i].Kind != legal.KindLand {
			continue
		}
		if l := st.castSource(decode[castParams](moves[i].Params).InstanceID); l != nil && p.landEntersUntapped(st, l) {
			gain = 1
			break
		}
	}
	// The turn plan's mana model counts Sol Ring's two, where myMana
	// counts its sources.
	total := len(st.manaAvailable(p.manaModel(st))) + gain
	if gain > 0 {
		total += st.boardLandfallMana(p.cfg)
	}
	early := p.cfg.RampFirstEarly && st.view != nil &&
		st.view.Turn.Number >= rampFirstFirstRound && st.view.Turn.Number <= rampFirstLastRound
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if i == d.Index || moves[i].Kind != legal.KindCast || st.generalVals[i] <= bestVal {
			continue
		}
		c := st.castSource(decode[castParams](moves[i].Params).InstanceID)
		if c == nil || isLand(c) || !isPermanentSpell(c) || !st.paysOnLandfall(p.cfg, c) {
			continue
		}
		if early && p.rampFirstYields(st, moves[i]) {
			continue
		}
		left := total - st.manaSpentBy(moves[i])
		if gain > 0 {
			left += ownLandfallMana(c) * st.landfallTriggers(p.cfg)
		}
		if left < need {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("landfall payoff before %s (+%.2f)", moves[d.Index].Label, bestVal)}, true
}

// ownLandfallMana is the mana c's own landfall rows add for one land.
func ownLandfallMana(c *protocol.CardView) int {
	n := 0
	for _, r := range c.AbilityRows {
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LandfallPayoff != nil {
			n += r.Purpose.LandfallPayoff.Mana
		}
	}
	return n
}

// withAnyMana is units plus n mana of any colour.
func withAnyMana(units []manaUnit, n int) []manaUnit {
	if n <= 0 {
		return units
	}
	out := append([]manaUnit(nil), units...)
	for range n {
		out = append(out, manaAnyColor)
	}
	return out
}
