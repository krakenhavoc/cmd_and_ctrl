package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_fuel_hold.go is #9299's Config.HoldCastFuel: an instant that is worth
// casting only for what the bot's own cast payoff adds waits for a later
// turn's trigger.
//
// graveyardCopyPayoff (#7895) prices Arcane Bombardment's free copy into the
// turn's first instant or sorcery. In bot259's seed 2590204 (round 12) that
// was the whole price of Aetherize with nothing attacking (+1.82): the bot
// cast it in its own main phase, heads-up against about 40 creatures, and
// had spent the one card in hand that answers their attack.
//
// The trigger is "your first instant or sorcery spell each turn", so every
// player's turn has one. The mana left open in the bot's turn is still there
// in the end step before its next, and the same cast there makes
// the same copy. In between, the card can still do what it says.
//
// Each turn has only one trigger, though, so a hand with more such casts than
// turns to make them in gains by starting now. The bot counts the instants on
// offer that its mana pays for together against the opponents' turns still to
// come before its own (fuelTurnsAhead). While there is a turn for each, all of
// them wait. With one more than that, the best goes now, or in an opponent's
// turn in its end step, after that turn's attack (fuelDue).
//
// The cast is NOT held when:
//
//   - it is worth making for itself (more than PassThreshold without the
//     payoff): Aetherize against an attack. A card that draws, finds a card or
//     makes mana is left to its own hold rules (eot_draws.go, holdinstants.go);
//   - no opponent's turn comes first, or in each that does the bot can't cast
//     spells (Grand Abolisher, locked_turn.go);
//   - the bot's cleanup would discard it (cleanup_release.go);
//   - its mana is in the pool, and empties (main_phase_casts.go);
//   - the stack is about to take the payoff;
//   - the card answers nothing (its Answers declare value alone, or nothing):
//     waiting keeps nothing worth having;
//   - the copy is likely to help in this main phase, and the opponents'
//     creatures together can't take half the bot's life (copyUsefulNow).
//     Held, a copy that draws or makes Treasures arrives in time for the
//     bot's next turn, but the mana it would have used this turn is lost.
//     That is worth more than an answer with nothing much to answer, and
//     less than one the bot may need.
//
// In the bot's own main phase, a sorcery or an instant that answers nothing is
// a reason to hold the answer, not to cast it: that card takes this turn's
// trigger.
//
// A ritual's mana is not on the wire (game.Purpose.ManaOnly), so a graveyard of
// rituals, whose copies are worth nothing in an end step, is not read.
//
// A held card is no candidate for the window or its plan, and holdUp weighs
// its mana at holdRemovalShare of its price, as held removal's.

// isCastFuel reports whether m, priced v, casts an instant answer from hand that
// is worth casting only for the copies it sets off, and the permanents that make
// them.
func (p *Policy) isCastFuel(st *state, m legal.Move, v float64) ([]*protocol.CardView, bool) {
	if !p.cfg.HoldCastFuel || m.Kind != legal.KindCast || !planEligible(m) {
		return nil, false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if !fromHand(cp) || card == nil || !isType(card, "instant") || isPermanentSpell(card) || !answersSomething(card) {
		return nil, false
	}
	sources := p.graveyardCopySources(st, card)
	if len(sources) == 0 {
		return nil, false
	}
	pays := float64(len(sources)) * p.randomGraveyardCopyValue(st, card)
	ps := castPurpose(card, cp)
	return sources, pays > 0 && v-pays <= p.cfg.PassThreshold && !ps.drawsAny() && ps.tutors == 0 && ps.lands == 0
}

// holdsFuel reports whether m, priced v, is a cast held for a later turn's
// cast payoff.
func (p *Policy) holdsFuel(st *state, moves []legal.Move, m legal.Move, v float64) bool {
	if st.beforeMyUntap || st.beforeMyMain {
		return false
	}
	sources, ok := p.isCastFuel(st, m, v)
	if !ok || p.discardedAtCleanup(st, m) || p.castLosesMana(st, m) || p.payoffsDoomed(st, sources) || p.copyUsefulNow(st, moves, m) {
		return false
	}
	if !st.myTurn && st.step != "end" {
		// This turn's end step makes the same copy, unless the bot can't
		// cast in it, and then nothing is on offer now either.
		return true
	}
	turns := p.fuelTurnsAhead(st)
	return turns > 0 && p.fuelWaits(st, moves, turns)
}

// fuelDue reports whether m, priced v, is such a cast let go in an opponent's
// turn before the last one: in its end step, or as the stack takes the payoff.
// No later window makes that turn's copy, so PassThreshold is enough, as it is
// in the bot's own main phase.
func (p *Policy) fuelDue(st *state, moves []legal.Move, m legal.Move, v float64) bool {
	if st.myTurn {
		return false
	}
	_, ok := p.isCastFuel(st, m, v)
	return ok && !p.holdsFuel(st, moves, m, v)
}

// answersSomething reports whether card declares an answer to anything: a
// removal, a shield or a prevention, not value alone.
func answersSomething(card *protocol.CardView) bool {
	if card.Purpose == nil || card.Purpose.Answers == nil {
		return false
	}
	return slices.ContainsFunc(*card.Purpose.Answers, func(a string) bool { return a != "value" })
}

// copyUsefulNow reports whether, in the bot's own main phase, the copy that
// casting m sets off is likely to help this turn, and the opponents' creatures
// together have too little power to take half the bot's life before its next.
// The pick is random, so more than half of the graveyard's instants and
// sorceries must draw, find a card or make Treasures or lands, and the mana
// left after m must cast what they give (eot_draws.go's test for a draw made
// now).
func (p *Policy) copyUsefulNow(st *state, moves []legal.Move, m legal.Move) bool {
	if !st.sorcerySpeed {
		return false
	}
	power, table := 0, st.table()
	for _, o := range st.opps {
		if s := table.Of(o.ID); s != nil {
			power += s.Power
		}
	}
	if st.costsHalfLife(power * st.damageToMeFactor()) {
		return false
	}
	useful, all := 0, 0
	for _, g := range st.myGraveyardCards() {
		if !isType(g, "instant") && !isType(g, "sorcery") {
			continue
		}
		all++
		if ps := cardPurpose(g); ps.drawsAny() || ps.tutors > 0 || ps.lands > 0 || ps.tokens > ps.creatureTokens {
			useful++
		}
	}
	if 2*useful <= all {
		return false
	}
	if st.landDropFindable(moves) {
		return true
	}
	cp := decode[castParams](m.Params)
	cost, ok := st.planCastCost(m, st.castCard(cp), cp)
	if !ok {
		return false
	}
	left, ok := payMana(st.manaAvailable(p.manaModel(st)), cost, nil)
	return ok && len(left) >= eotDrawSpare
}

// payoffsDoomed reports whether the stack takes every one of sources.
func (p *Policy) payoffsDoomed(st *state, sources []*protocol.CardView) bool {
	for _, b := range sources {
		if !st.doomedOnStack(b, p.cfg.PriceStackRemoval, p.cfg.AbilitiesOnStack) {
			return false
		}
	}
	return true
}

// fuelWaits reports whether every instant on offer that sets off the bot's
// payoff has one of the next turns to be cast in, or a card on offer with no
// reason to wait takes this turn's trigger.
func (p *Policy) fuelWaits(st *state, moves []legal.Move, turns int) bool {
	costs := map[string]manaCost{}
	for _, m := range moves {
		if m.Kind != legal.KindCast {
			continue
		}
		cp := decode[castParams](m.Params)
		card := st.castCard(cp)
		if card == nil || len(p.graveyardCopySources(st, card)) == 0 {
			continue
		}
		v, _ := p.valueOf(st, m)
		if ps := castPurpose(card, cp); !isType(card, "instant") || !answersSomething(card) && !ps.drawsAny() && ps.tutors == 0 {
			if v > p.cfg.PassThreshold {
				return true
			}
			continue
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok || v <= p.cfg.LeftoverThreshold {
			continue
		}
		if old, seen := costs[cp.InstanceID]; !seen || cost.total() < old.total() {
			costs[cp.InstanceID] = cost
		}
	}
	if len(costs) <= turns {
		return true
	}
	byCost := make([]manaCost, 0, len(costs))
	for _, c := range costs {
		byCost = append(byCost, c)
	}
	slices.SortFunc(byCost, func(a, b manaCost) int { return a.total() - b.total() })
	left, n := p.lastingMana(st), 0
	for _, c := range byCost {
		rest, ok := payMana(append([]manaUnit(nil), left...), c, nil)
		if !ok {
			continue
		}
		left = rest
		n++
	}
	return n <= turns
}

// fuelTurnsAhead is how many opponents' turns come after this one and before
// the bot's next, less those in which the bot can't cast spells. A team's
// shared turn is one.
func (p *Policy) fuelTurnsAhead(st *state) int {
	seats := st.view.Seats
	next := nextTurnSeat(st.view)
	n, last := 0, ""
	for k := 0; next >= 0 && k < len(seats); k++ {
		s := &seats[(next+k)%len(seats)]
		if s.ID == st.me || st.shareTeam(s.ID, st.me) {
			break
		}
		if s.Eliminated || last != "" && st.shareTeam(s.ID, last) {
			continue
		}
		last = s.ID
		if !st.locksMyCasts(s.ID) {
			n++
		}
	}
	return n
}
