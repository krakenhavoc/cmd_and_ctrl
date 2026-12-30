package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// named_option.go is Config.PriceNamedOptions (#7952, ADR 0245): "as this
// enters, choose Believe or Doubt" by what each word's abilities are worth
// on the board.
//
// The options were bare words, so every such prompt was an unrecognised
// choice and the first word won: Phenomenon Investigators' Believe 15
// times out of 15 in judged13 and judged60. Each option now carries the
// abilities it turns on (pick_options[].ability_rows), and an option is
// worth what those rows yield over the bot's next engineTurns turns, in
// the units an engine's cast is priced in (engine_yield.go):
//
//   - your_nontoken_creature_dies (Believe): what one death makes, for
//     the nontoken share of the deaths expected, one a turn while the bot
//     has a creature;
//   - your_end_step with own_return_draws (Doubt): what the best return
//     is worth now (ownReturnGain), this turn's end step included;
//   - your_upkeep (Palace Siege): what one firing does, a drain and a
//     creature card returned to hand among it.
//
// A prompt with an option whose rows it can't price in full (a static, a
// row that declares nothing, another frequency) keeps the first word, so
// a declared line never wins only because the other is silent.
//
// The same switch answers Doubt's own prompt, "you may return a nonland
// permanent you own to your hand; if you do, draw a card". Every answer
// scored 0 there and "choose nothing" won, so Doubt did nothing for the
// bot. Each answer is now the draw less what taking the permanent back
// costs, and below nothing when no permanent is cheap enough to replay.

// namedOptionValue scores one option of an as-enters named choice. False
// for any other option pick, and for one it can't price on every option.
func (p *Policy) namedOptionValue(st *state, ch *protocol.PendingChoiceView, index *int) (float64, string, bool) {
	if !p.cfg.PriceNamedOptions || ch == nil || index == nil || *index < 0 || *index >= len(ch.PickOptions) || len(ch.PickOptions) < 2 {
		return 0, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me || st.seat == nil {
		return 0, "", false
	}
	var picked float64
	for i := range ch.PickOptions {
		rows := ch.PickOptions[i].AbilityRows
		if len(rows) == 0 {
			return 0, "", false
		}
		var v float64
		for j := range rows {
			y, ok := p.namedRowYield(st, &rows[j])
			if !ok {
				return 0, "", false
			}
			v += y
		}
		if i == *index {
			picked = v
		}
	}
	return picked, "as it enters: " + ch.PickOptions[*index].Label, true
}

// namedRowYield is what one row of an option yields over the window. False
// for a row it can't price.
func (p *Policy) namedRowYield(st *state, r *protocol.AbilityRowView) (float64, bool) {
	pp := r.Purpose
	if r.Kind != "triggered" || pp == nil {
		return 0, false
	}
	once := st.firingValue(p.cfg, pp) + st.declaredTokenBodies(p.cfg, pp) +
		p.cfg.DamageToOpponent*float64(pp.LoseLifeEachOpponent*len(st.opps))
	switch pp.Fires {
	case "your_nontoken_creature_dies":
		return once * st.expectedNontokenDeaths(), true
	case "your_end_step":
		if pp.OwnReturnDraws <= 0 {
			return 0, false
		}
		best := 0.0
		for _, c := range st.bfCards() {
			if c.Owner == st.me && !isLand(c) {
				best = max(best, p.ownReturnGain(st, c, pp.OwnReturnDraws))
			}
		}
		n := engineTurns
		if st.myTurn && st.view.Turn.Phase != "ending" {
			n++
		}
		return best * float64(n), true
	case "your_upkeep":
		if pp.Targets == nil {
			return once * engineTurns, true
		}
		if e := entryAt(pp, 0); len(*pp.Targets) == 1 && e != nil && *e == (protocol.TargetPurposeView{Slot: 0, ToHand: true}) {
			return once*engineTurns + p.regrowthYield(st, e), true
		}
	}
	return 0, false
}

// expectedNontokenDeaths is the nontoken share of the creature deaths the
// bot expects over the window (expectedDeaths' one a turn), times its
// death-trigger doublers. A creature that would be exiled instead counts
// as a token does.
func (st *state) expectedNontokenDeaths() float64 {
	creatures, nontoken := 0, 0
	for _, c := range st.bfCards() {
		if c.Controller != st.me || !isCreature(c) {
			continue
		}
		creatures++
		if !c.IsToken && !st.deathStopped(c) {
			nontoken++
		}
	}
	if creatures == 0 {
		return 0
	}
	deaths := float64(min(creatures, engineTurns)) * float64(nontoken) / float64(creatures)
	return deaths * float64(st.deathMultiplier(nil))
}

// regrowthYield is the best engineTurns creature cards of the bot's
// graveyard back in its hand, each less the mana it takes from other
// spells. The row doesn't say which cards its clause takes, so only
// creature cards count, the narrowest printed.
func (p *Policy) regrowthYield(st *state, e *protocol.TargetPurposeView) float64 {
	var worth []float64
	for _, c := range st.myGraveyardCards() {
		if !isCreature(c) {
			continue
		}
		if v, ok := p.returnedCardValue(st, c.InstanceID, e); ok && v > 0 {
			worth = append(worth, max(v-st.replayMana(c), 0))
		}
	}
	slices.Sort(worth)
	slices.Reverse(worth)
	var v float64
	for _, w := range worth[:min(len(worth), engineTurns)] {
		v += w
	}
	return v
}

// ownReturnValue scores one answer to an own_return_draws trigger's "you
// may return a nonland permanent you own": zero for nothing, else
// ownReturnGain. False for any other prompt.
func (p *Policy) ownReturnValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceNamedOptions || ch == nil || ch.ChooseMin != 0 || ch.ChooseMax != 1 {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return 0, false
	}
	for i := range src.AbilityRows {
		if pp := src.AbilityRows[i].Purpose; pp != nil && pp.OwnReturnDraws > 0 {
			if len(named) != 1 || st.bf[named[0]] == nil {
				return 0, true
			}
			return p.ownReturnGain(st, st.bf[named[0]], pp.OwnReturnDraws), true
		}
	}
	return 0, false
}

// ownReturnGain is what returning c, a permanent the bot owns, to its hand
// is worth when that draws n cards: the cards, less the cost of replaying
// it. The replay costs the mana it takes from the bot's other spells, the
// table round c is gone for (phaseOutShare of it), and the +1/+1 counters
// and Auras of the bot's it leaves behind; and it repeats c's enters
// effect. One the bot can't cast next turn costs what it is worth on the
// battlefield less the card, and a token is lost (CR 111.7). One an
// opponent controls comes off their board as well.
func (p *Policy) ownReturnGain(st *state, c *protocol.CardView, n int) float64 {
	v := st.w.Hand * float64(n)
	worth := st.permanentValue(c)
	switch {
	case c.IsToken:
		return v - worth
	case c.Controller != st.me:
		return v + st.w.Hand + st.cardTargetValue(p.cfg, c.InstanceID)
	case c.IsFaceDownPermanent() || st.manaShort(p.cfg, c, st.manaSources()-repeatableMana(c), "") > 0:
		return v - max(worth-st.w.Hand, 0)
	}
	v -= st.replayMana(c) + phaseOutShare*worth
	v -= (st.w.Power + st.w.Toughness) * float64(max(c.Counters["+1/+1"], 0))
	for _, a := range st.bfCards() {
		if a.Controller == st.me && a.AttachedTo != nil && a.AttachedTo.ID == c.InstanceID && hasSubtypeWord(a, "aura") {
			v -= st.w.utilityPermanentValue(a)
		}
	}
	return v + p.entersValue(st, c, cardPurpose(c)) + p.enterRemovalValue(st, entersRemoves(c))
}

// replayMana prices the mana casting c next turn takes from the bot's
// other spells: what c and the cards in its hand need past its sources and
// its next land, at PermanentPerMana, and never more than c's own cost.
func (st *state) replayMana(c *protocol.CardView) float64 {
	have, want := st.manaSources(), manaValue(c.ManaCost, 0)
	mv, land := want, 0
	hand := st.seatHand()
	for i := range hand {
		if isLand(&hand[i]) {
			land = 1
		} else {
			want += manaValue(hand[i].ManaCost, 0)
		}
	}
	return st.w.PermanentPerMana * float64(min(max(want-have-land, 0), mv))
}
