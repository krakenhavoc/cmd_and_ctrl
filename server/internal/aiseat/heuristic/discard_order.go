package heuristic

import (
	"sync"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// discard_order.go orders the hand for the cleanup-step discard to hand
// size (#6592).
//
// The enumerator offers at most twelve subsets of the owed size, spent
// in the order the hand is handed to it. With ten cards and three to
// discard, every one of the twelve held the hand's first two cards: a
// bot at ten lands that held Aetherize and Counterspell first threw both
// away and kept an Island, because no subset of three lands was on
// offer. valueOfChoice already priced each subset correctly; it was
// choosing among the wrong ones.
//
// The order is the price valueOfChoice gives each card (handKeepValue
// less discardPayoff, so a madness card or a dead extra land at seven
// or more sources sorts first), and the first subset offered is then
// the one valueOfChoice scores highest.

// DiscardPricer is implemented by Policy. See aiseat.DiscardPricer.
var _ aiseat.DiscardPricer = (*Policy)(nil)

// DiscardPrice implements aiseat.DiscardPricer: higher is worth more to
// keep. Nil with Config.OrderDiscards off, which keeps the hand order.
func (p *Policy) DiscardPrice(in aiseat.Input) legal.DiscardOrder {
	if !p.cfg.OrderDiscards {
		return nil
	}
	p.mu.Lock()
	st := p.newState(in)
	p.mu.Unlock()
	// #8314 (cleanup_kept_hand.go): greedy elimination against the kept
	// hand. The runner asks for this order before every move it makes
	// (aiseat's enumerationOrder), and only a discard reads it, so it is
	// built on the first price asked for, not here (#10176): a hand two or
	// more cards over its limit through a long main phase ran the whole
	// elimination once per move.
	var (
		once  sync.Once
		order map[string]float64
	)
	return func(c legal.TargetCandidate) float64 {
		once.Do(func() { order = p.keptHandOrder(st) })
		if v, ok := order[c.ID.String()]; ok {
			return v
		}
		return p.cleanupPrice(st, c.ID.String())
	}
}

// cleanupPrice is discardKeepPrice less what discarding the card gets the
// bot (discard_gains.go).
func (p *Policy) cleanupPrice(st *state, id string) float64 {
	return st.discardKeepPrice(p.cfg, id) - p.discardGains(st, nil, []string{id})
}

// discardKeepPrice is what keeping one card in hand is worth at the
// cleanup discard: handKeepValue less discardPayoff. valueOfChoice scores
// a subset as minus the sum of these, so the two cannot disagree. Removal
// the end step held past the discard (Config.CleanupKeepsAnswer) is kept at
// InstantThreshold or more.
func (st *state) discardKeepPrice(cfg Config, id string) float64 {
	c := st.mine[id]
	v := st.keepFromDiscard(cfg, c) - st.discardPayoff(cfg, c) + st.answerDiscardCost(cfg, c) - st.discardBackCredit(cfg, c)
	// #10021 (cleanup_danger_answer.go): an answer needed before its next turn.
	v = st.dangerAnswerKeep(cfg, c, v)
	// #9965 (discard_far_removal.go): live removal over far cards.
	v = st.farRemovalKeep(cfg, c, v)
	// #10343 (discard_overload_wipe.go): a one-sided overload over single answers.
	v = st.overloadWipeKeep(cfg, c, v)
	if id != "" && id == st.cleanupKept {
		// #7608 (cleanup_keeps_answer.go): held through the end step for
		// a card priced below this.
		v = max(v, cfg.InstantThreshold)
	}
	return v
}
