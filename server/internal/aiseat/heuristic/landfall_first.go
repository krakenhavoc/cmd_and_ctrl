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
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if moves[i].Kind != legal.KindCast || st.generalVals[i] <= bestVal {
			continue
		}
		c := st.castSource(decode[castParams](moves[i].Params).InstanceID)
		if c == nil || isLand(c) || !isPermanentSpell(c) || !st.paysOnLandfall(p.cfg, c) || !st.landfallFiresFor(p.cfg, c, land, total-st.manaSpentBy(moves[i])) {
			continue
		}
		left := total - st.manaSpentBy(moves[i])
		if left < st.biggestOtherCastWithin(total, c.InstanceID) {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("landfall payoff before the land drop (+%.2f)", bestVal)}, true
}

// paysOnLandfall reports whether c has a declared landfall row and none
// priced below nothing.
func (st *state) paysOnLandfall(cfg Config, c *protocol.CardView) bool {
	found := false
	for _, r := range c.AbilityRows {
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
	for _, c := range st.bf {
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
