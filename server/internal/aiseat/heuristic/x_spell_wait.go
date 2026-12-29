package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// x_spell_wait.go is Config.XSpellWaits (#9775): an X spell cast for a
// small X with the turn's leftover mana waits for next turn's X when that
// X is priced at much more.
//
// The enumerator offers a mana X spell at the largest X the untapped
// mana pays, so once the turn's other casts are made the X on offer is
// often 1. Priced as any spell of its X, X=1 still beats a pass, and the
// whole card went for almost nothing. In bot283's precon games (seed
// 283200, otc table): Epic Experiment was on offer at X=6 (+3.60), and
// after Stella Lee was cast from the command zone it went for X=1 (+0.60);
// Walking Ballista was on offer at X=4 (+6.39), and after Lotus Cobra and a
// land it went for X=1 (+2.47), with an opponent at 5 life and next turn's
// X 6. #8076's XSearchWaits held only X library searches this way.
//
// The rule asks the same "is next turn's X much bigger" question #8076
// does (x_tutor_wait.go: every mana source, tapped or not, plus a land
// drop from hand, at least xSearchWaitFactor·X + xSearchWaitMargin), each
// {X} in the cost taking its share. It then prices the cast at that X
// (withXValue, as land_hold.go does) and holds it only when that price is
// at least xSpellWaitWorth times the price now. A cast whose smaller X
// already does what the card is for (a sweep a bigger X would turn on the
// bot's own creatures, a spot kill) is priced no higher at the bigger X,
// and still goes. X library searches are XSearchWaits'; an X paid in life
// is not mana next turn brings.

// xSpellWaitWorth is how many times the price now next turn's X must be
// worth for the cast to wait a turn.
const xSpellWaitWorth = 2.0

// xSpellWaits reports whether cast m of card, at a small X, is better held
// for next turn's bigger X. It is read only for the largest X the untapped
// mana pays: the cast that spends the turn's leftover mana.
func (p *Policy) xSpellWaits(st *state, card *protocol.CardView, m legal.Move, cp castParams) bool {
	if !p.cfg.XSpellWaits || st.xWaitPricing || card == nil || cp.XValue <= 0 || cp.FromZone != "hand" {
		return false
	}
	if card.Purpose != nil && card.Purpose.SearchesForX || paysXLife(card) {
		return false
	}
	xs := strings.Count(strings.ToUpper(card.ManaCost), "{X}")
	if xs == 0 || !st.myTurn || !st.sorcerySpeed || len(st.view.Stack.Cards) > 0 {
		return false
	}
	// Only the X the untapped mana pays at most: a smaller X on offer
	// beside it (an end-step draw's ladder, eot_draws.go) is one the bot
	// chose to leave mana with, and next turn has no bearing on it.
	mm := p.manaModel(st)
	if now := (len(st.manaAvailable(mm)) + len(st.oneShotUnits()) - manaValue(card.ManaCost, 0)) / xs; cp.XValue < now {
		return false
	}
	next := p.nextTurnX(st, card, xs)
	if next < xSearchWaitFactor*cp.XValue+xSearchWaitMargin {
		return false
	}
	bigger, ok := withXValue(m, next)
	if !ok {
		return false
	}
	st.xWaitPricing = true
	now, _ := p.valueOf(st, m)
	then, _ := p.valueOf(st, bigger)
	st.xWaitPricing = false
	return now > p.cfg.PassThreshold && then >= xSpellWaitWorth*now
}

// nextTurnX is the X card's xs {X} slots could announce next turn: every
// mana source the bot has, tapped or not, and a land drop from hand, less
// the fixed part of the cost. XSearchWaits' count (x_tutor_wait.go).
func (p *Policy) nextTurnX(st *state, card *protocol.CardView, xs int) int {
	mm := p.manaModel(st)
	full := len(st.manaAvailable(mm)) + len(st.oneShotUnits()) + st.tappedManaUnits(mm)
	for _, h := range st.seatHand() {
		if isLand(&h) {
			full++
			break
		}
	}
	return (full - manaValue(card.ManaCost, 0)) / max(xs, 1)
}
