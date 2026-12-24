package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_keeps_answer.go is Config.CleanupKeepsAnswer (#7608): a hand one
// card over its maximum gives up the spare card, not the held removal.
//
// cleanup_release.go (#6969) casts held removal in the bot's own end step
// when the cleanup would discard it, since holding it would then lose it.
// It took the discard as given. In judged-0ee102d6-911-s2 the bot, with
// eight cards in hand, cast Swords to Plowshares at a summoning-sick
// Noxious Gearhulk because Swords is its cheapest card (1.00). The next
// cheapest was a Fumigate it did not want to cast (1.25), and the Plains
// stayed open through three opponents' turns, where the same cast sees
// what each of them does first.
//
// Waiting costs the card discarded in the removal's place and nothing
// else: the mana the cast needs is open now, and nothing untaps or spends
// it before the opponents' turns (CR 502.3). So when that card's keep
// price is under InstantThreshold, what a play must be worth to be made at
// instant speed now, the removal follows hold_removal.go's rules as at any
// other time, and this turn's discard keeps it (state.cleanupKept).
//
// Not when that card is an instant answer too: one answer gone for another
// buys nothing. Only one card over: with more to discard the hand holds more than the
// bot can use, and the release stands. Only instant removal of an opposing
// permanent: a flash creature's or a counterspell's worth later is not the
// price of a pick on offer now.

// keptAnswer is the held removal a turn's cleanup discard keeps: policy
// memory like turnHolds, never game state.
type keptAnswer struct {
	seat string
	turn int
	id   string
}

// cleanupSparesAnswer reports whether m, a cast discardedAtCleanup would
// release, is removal to keep: the next cheapest card in hand is a spare one.
func (p *Policy) cleanupSparesAnswer(st *state, m legal.Move) bool {
	if !p.cfg.CleanupKeepsAnswer || len(st.seat.Hand.Cards) != st.seat.MaxHandSize+1 {
		return false
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) {
		return false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		bc := st.bf[t.ID]
		if t.Kind != "card" || bc == nil || bc.Controller == st.me || !removalPick(card, cp, t) {
			return false
		}
	}
	// The first cheapest, as the discard's own stable order takes it.
	var spare *protocol.CardView
	var keep float64
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if c.InstanceID == cp.InstanceID {
			continue
		}
		if k := st.discardKeepPrice(p.cfg, c.InstanceID); spare == nil || k < keep {
			spare, keep = c, k
		}
	}
	return spare != nil && keep < p.cfg.InstantThreshold && !instantAnswer(spare)
}

// noteCleanupKeep remembers the removal decision d passes on that the
// cleanup's discard would otherwise take.
func (p *Policy) noteCleanupKeep(st *state, moves []legal.Move, d aiseat.Decision) {
	if !p.cfg.CleanupKeepsAnswer || !st.myTurn || st.step != "end" || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindPass {
		return
	}
	for _, m := range moves {
		if p.discardedAtCleanup(st, m) && p.holdsRemoval(st, m) {
			p.cleanupKept = &keptAnswer{seat: st.me, turn: st.turn, id: decode[castParams](m.Params).InstanceID}
			return
		}
	}
}

// keptAtCleanup is the card this turn's cleanup discard keeps, or "".
func (p *Policy) keptAtCleanup(st *state) string {
	k := p.cleanupKept
	if k == nil || !p.cfg.CleanupKeepsAnswer || k.seat != st.me || k.turn != st.turn {
		return ""
	}
	return k.id
}
