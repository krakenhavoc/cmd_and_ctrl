package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// plan_land_refunds.go is Config.PlanLandRefunds (#6767): the lands a
// spell untaps as it resolves are mana back for the turn plan.
//
// "Draw two cards, then discard two cards. Untap up to three lands."
// Frantic Search costs three and gives three back, but the plan paid its
// three and saw nothing return. With three lands and a Talisman it never
// found Talrand castable after it, and spent Reality Shift on a tapped
// creature instead (judged21's judged-baaf2a72-962-s3).
//
// The purpose now names the N (refunds_lands), for a spell and for a
// permanent's enters trigger alike, as lands_untapped does: the plan's
// next member is cast in a later window either way, once the stack is
// empty and the untap has resolved.
//
// It only adds sets the mana could not pay for before: a set payable
// without the untap keeps its order and its holds (withoutRefunds). In a
// set only the untap pays for, the member that untaps goes as late as the
// set can still be paid (refunded). Free is not urgent: cast first, the
// Search went ahead of the Lightning Bolt and Primal Amulet the mana
// already paid for (judged-f5ae1ab5-1982-s2).
//
// One that also discards never goes ahead of a sweep the mana pays for
// without it (paidSweeps): a sweep is cheap to keep in hand, so it may be
// what the Search throws away (judged-2d9fb3ec-1804-s0).
//
// What comes back is a floor, never a hope. Only the bot's own lands that
// are tapped by then count: those tapped now and those this plan taps to
// pay (refundWalk). Each gives at most one mana here, of what it makes:
//
//   - N or fewer lands tapped: each comes back as itself;
//   - more than N: which ones come back is a choice untap_pick.go makes
//     without regard to colour, so a colour counts only as many times as
//     the worst choice of N leaves it, and a tapped land that makes no
//     mana (a Maze of Ith), or mana only some costs may spend, is taken
//     to be chosen first. With Config.UntapForHand the pick reads the
//     hand, and the plan counts the lands it will name (untap_for_hand.go).
//
// A rock that paid stays tapped, so which sources pay decides how much
// returns. ManaKeep keeps every nonland source out of such a spell's
// payment when the lands can pay it (keepRefundPrice), and the walk pays
// the same way. When they cannot, or KeepManaSources is off, the walk
// takes the rocks and creatures to have paid first.

// landRefund is what one candidate's "untap up to N lands" may untap.
type landRefund struct {
	n int
	// tapped is one mana for each of the bot's lands that is tapped now,
	// and blank how many more are tapped that make none.
	tapped []manaUnit
	blank  int
	// landsPay says the cast is paid with lands where they can pay it
	// (Config.KeepManaSources).
	landsPay bool
	// picks says the bot untaps the lands its next casts need
	// (Config.UntapForHand).
	picks bool
}

// most is the most mana the refund can give back. Nil-safe.
func (r *landRefund) most() int {
	if r == nil {
		return 0
	}
	return r.n
}

// afterUntapStep is the refund next turn, when no land starts tapped.
// Nil-safe.
func (r *landRefund) afterUntapStep() *landRefund {
	if r == nil {
		return nil
	}
	return &landRefund{n: r.n, landsPay: r.landsPay, picks: r.picks}
}

// landRefundOf is the refund a cast of purpose ps makes, nil when it
// untaps no land or the switch is off.
func (p *Policy) landRefundOf(st *state, ps purposeSet) *landRefund {
	if !p.cfg.PlanLandRefunds || ps.refundsLands <= 0 {
		return nil
	}
	r := &landRefund{n: ps.refundsLands, landsPay: p.cfg.KeepManaSources, picks: p.cfg.UntapForHand}
	mm := p.manaModel(st)
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !c.Tapped || !isLand(c) {
			continue
		}
		src, ok := manaSourceOf(c, mm)
		if !ok || src.input > 0 || (isCreature(c) && c.ActivationSick()) {
			r.blank++
			continue
		}
		r.tapped = append(r.tapped, src.units[0]|manaOfLand)
	}
	return r
}

// landRefundSpells is the cards in the bot's hand that untap lands.
func (st *state) landRefundSpells() map[string]bool {
	if st.seat == nil {
		return nil
	}
	var out map[string]bool
	for i := range st.seat.Hand.Cards {
		if c := &st.seat.Hand.Cards[i]; c.Purpose != nil && c.Purpose.RefundsLands > 0 {
			if out == nil {
				out = map[string]bool{}
			}
			out[c.InstanceID] = true
		}
	}
	return out
}

// nonlandManaSources is the bot's untapped permanents that make mana and
// are not lands.
func (st *state) nonlandManaSources() map[string]bool {
	out := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && !c.Tapped && !isLand(c) && len(c.ManaAbilities) > 0 {
			out[c.InstanceID] = true
		}
	}
	return out
}

// tagLand is src, c's mana source, with its units marked as a land's
// under mm.tagSources. A filter land is not marked: its input is fed
// before the walk starts, so what it taps cannot be read back.
func (mm manaModel) tagLand(c *protocol.CardView, src manaSource) manaSource {
	if mm.tagSources && isLand(c) && src.input == 0 {
		for i := range src.units {
			src.units[i] |= manaOfLand
		}
	}
	return src
}

// refundWalk follows the bot's tapped lands through one planWalk. Nil
// when no member untaps any, and then every payment is payMana's.
type refundWalk struct {
	// tapped is a mana for each land the walk taps, or that was tapped
	// before it; a land that makes two counts twice, which only makes the
	// refund smaller.
	tapped []manaUnit
	// sure is how many of them are tapped however the engine pays, and
	// blank the tapped lands no mana is counted for.
	sure, blank int
}

func newRefundWalk(cands []*planCandidate, seq []int) *refundWalk {
	for _, i := range seq {
		if r := cands[i].refund; r != nil {
			return &refundWalk{tapped: append([]manaUnit(nil), r.tapped...), sure: len(r.tapped), blank: r.blank}
		}
	}
	return nil
}

// pay is payMana for c's cost, noting the lands it taps. A member that
// untaps lands is paid from the pool and the lands alone when they can
// (landRefund.landsPay).
func (w *refundWalk) pay(units []manaUnit, c *planCandidate, later []manaUnit) ([]manaUnit, bool) {
	return w.payKeeping(units, c, later, nil)
}

// payKeeping is pay with keep, the held cards' symbols the auto-tapper
// keeps payable (payManaKeeping).
func (w *refundWalk) payKeeping(units []manaUnit, c *planCandidate, later, keep []manaUnit) ([]manaUnit, bool) {
	if w == nil {
		return payManaKeeping(units, c.cost, later, keep)
	}
	if c.refund != nil && c.refund.landsPay {
		var from, kept []manaUnit
		for _, u := range units {
			if u&(manaOfLand|manaOfPool) != 0 {
				from = append(from, u)
			} else {
				kept = append(kept, u)
			}
		}
		if left, ok := w.payNoting(from, c.cost, later, keep); ok {
			return append(left, kept...), true
		}
	}
	return w.payNoting(units, c.cost, later, keep)
}

func (w *refundWalk) payNoting(units []manaUnit, cost manaCost, later, keep []manaUnit) ([]manaUnit, bool) {
	var lands []manaUnit
	for _, u := range units {
		if u&manaOfLand != 0 {
			lands = append(lands, u)
		}
	}
	others := len(units) - len(lands)
	left, ok := payManaKeeping(units, cost, later, keep)
	if !ok {
		return left, false
	}
	for _, u := range left {
		if u&manaOfLand == 0 {
			continue
		}
		for k := range lands {
			if lands[k] == u {
				lands = removeUnit(lands, k)
				break
			}
		}
	}
	w.tapped = append(w.tapped, lands...)
	// At worst the pool, the rocks and the creatures all paid first.
	w.sure += min(len(lands), max(0, cost.total()-others))
	return left, true
}

// untap adds what c's refund gives back to units, for the members after it
// (their coloured symbols, later). Nil-safe.
func (w *refundWalk) untap(units []manaUnit, c *planCandidate, later []manaUnit) []manaUnit {
	if w == nil || c.refund == nil {
		return units
	}
	n := c.refund.n
	if w.sure == len(w.tapped) && len(w.tapped)+w.blank <= n {
		units = append(units, w.tapped...)
		w.tapped, w.sure = nil, 0
		return units
	}
	// Mana only some costs may spend is taken to come back first too.
	var plain []manaUnit
	for _, u := range w.tapped {
		if u.class() == 0 {
			plain = append(plain, u)
		}
	}
	if c.refund.picks && w.sure == len(w.tapped) {
		// #7634: the bot names the lands the members after it need.
		back, _ := pickUntaps(units, plain, n, later)
		w.blank += len(w.tapped) - len(back)
		w.tapped, w.sure = nil, 0
		for _, k := range back {
			units = append(units, plain[k])
		}
		return units
	}
	idle := w.blank + len(w.tapped) - len(plain)
	back := worstOf(plain, max(0, min(n, w.sure+w.blank)-idle))
	// Which lands are still tapped is not known, so none is counted on
	// for a second refund.
	w.blank += len(w.tapped) - len(back)
	w.tapped, w.sure = nil, 0
	return append(units, back...)
}

// worstOf is k mana as a choice of any k of lands is sure to make them: a
// symbol is on as many of the k as must make it whichever are chosen, so
// a mana no symbol is sure of pays generic only.
func worstOf(lands []manaUnit, k int) []manaUnit {
	out := make([]manaUnit, k)
	for i := range out {
		out[i] = manaOfLand
	}
	for sym := manaW; sym <= manaC; sym <<= 1 {
		sure := k
		for _, u := range lands {
			if u&sym == 0 {
				sure--
			}
		}
		for i := 0; i < sure; i++ {
			out[i] |= sym
		}
	}
	return out
}

// withoutRefunds is cands with no lands untapped: the plan before this
// file. It is cands itself when none untaps any.
func withoutRefunds(cands []*planCandidate) []*planCandidate {
	out := cands
	for i, c := range cands {
		if c.refund == nil {
			continue
		}
		if &out[0] == &cands[0] {
			out = append([]*planCandidate(nil), cands...)
		}
		bare := *c
		bare.refund = nil
		out[i] = &bare
	}
	return out
}

// refunded is s.feasible for a set the bot's mana pays for only with the
// lands its members untap: those members, in order, as late among the rest
// as the set is still payable, and behind any sweep paidSweeps names when
// one of them discards. It returns the order that paid.
func (s setSearch) refunded(cands []*planCandidate, order []int, mask uint, scratch []manaUnit) (uint, []int, bool) {
	var untaps, rest []int
	discards := false
	for _, i := range order {
		switch {
		case mask&(1<<i) == 0:
		case cands[i].refund != nil:
			untaps = append(untaps, i)
			discards = discards || cands[i].discards
		default:
			rest = append(rest, i)
		}
	}
	if len(untaps) == 0 {
		return 0, nil, false
	}
	first := 0
	if discards {
		first = s.paidSweeps(cands, rest, scratch)
	}
	for at := len(rest); at >= first; at-- {
		try := append(append(append([]int(nil), rest[:at]...), untaps...), rest[at:]...)
		if held, ok := s.feasible(cands, try, mask, scratch); ok {
			return held, try, true
		}
	}
	return 0, nil, false
}

// paidSweeps is how many of rest, in order, run through the last declared
// sweep the bot can pay for with no land untapped: on its own, or with the
// mana the members before it add.
func (s setSearch) paidSweeps(cands []*planCandidate, rest []int, scratch []manaUnit) int {
	n, adds := 0, uint(0)
	for k, i := range rest {
		bit := uint(1) << i
		if cands[i].sweep && (planFeasible(s.base, cands, rest, bit, scratch) || planFeasible(s.base, cands, rest, adds|bit, scratch)) {
			n = k + 1
		}
		if len(cands[i].adds) > 0 {
			adds |= bit
		}
	}
	return n
}
