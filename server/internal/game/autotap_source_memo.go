package game

import "github.com/google/uuid"

// ManaSourceMemo keeps the auto-tapper's source gather for the length of
// one read-only pass over a game, so a caller that asks the affordability
// probe many times in a row walks the battlefield once per seat rather
// than once per question (#6736).
//
// The legal-move enumerator is the caller. It asks
// AutoTapTopUpForEffectExcludingMemo once for every activated ability it
// prices, and every one of those used to gather every mana source the
// seat controls again: on a 200-permanent token board that was
// abilities × sources work per seat per view, 300 ms an enumeration.
//
// What is kept, and why it is the same answer:
//
//   - Only a gather whose wish is NEUTRAL is kept (memoable): no source
//     kinds wished for, no cast spend context (so no restricted output is
//     admitted, no rider is ranked, no colour is read back, no hand
//     colour is kept for a paid card), and no source restriction of the
//     spell's or the cost's own. That is every activated ability's
//     payment (an activation names no wish, autotap_wish.go). A cast's
//     gather is not kept; the enumerator asks that once per card in hand.
//   - The gather is kept WITHOUT exclusions, and each question's
//     exclusions are applied to a copy (filterExcluded) exactly as the
//     gather applies them: a source named TRUE is dropped, and a source
//     named FALSE (ADR 0135 §4) keeps every candidate but the ones that
//     sacrifice it. Those are the only two places the gather reads the
//     exclusions, and filtering keeps the gather's order, so the solver
//     sees the slice it would have built.
//   - The key is the game, the controller, the costed switch (#2455) and
//     whether trigger mana is counted (ADR 0074 amendment, item 8): the
//     remaining inputs of the gather.
//
// Invalidation is the memo's lifetime: the caller makes one per pass,
// under g.mu, and drops it when the pass ends. Nothing in the pass
// writes the game, so nothing in it can make a kept gather stale. A
// different *Game (a clone the pass might probe) is never answered from
// the memo.
//
// Not safe for concurrent use; the enumerator is one goroutine.
type ManaSourceMemo struct {
	g       *Game
	entries map[manaSourceMemoKey][]tapSource
	// Gathers and Hits count the walks made and the walks saved, for the
	// tests and the benchmark.
	Gathers, Hits int
}

type manaSourceMemoKey struct {
	controller uuid.UUID
	costed     bool
	triggers   bool
}

// NewManaSourceMemo is an empty memo for one pass over g.
func NewManaSourceMemo(g *Game) *ManaSourceMemo {
	return &ManaSourceMemo{g: g}
}

// memoFor is the memo a gather under this wish may read, or nil.
func (w *autoTapWish) memoFor(g *Game) *ManaSourceMemo {
	if w == nil || w.sources == nil || w.sources.g != g || !w.memoable() {
		return nil
	}
	return w.sources
}

// memoable reports a neutral wish: one whose gather is a function of the
// board and the controller alone (see ManaSourceMemo).
func (w *autoTapWish) memoable() bool {
	return w.kinds == 0 &&
		w.restrictedSpend() == nil &&
		w.paidCard() == uuid.Nil &&
		w.spend.wish == nil &&
		w.spend.SourceOnly == 0 &&
		w.spend.costSourceOnly == 0
}

// gather is gatherSources through the memo.
func (m *ManaSourceMemo) gather(g *Game, controller uuid.UUID, excluded map[uuid.UUID]bool, wish *autoTapWish, costed bool) []tapSource {
	key := manaSourceMemoKey{controller: controller, costed: costed, triggers: wish.countsTriggerMana()}
	all, ok := m.entries[key]
	if ok {
		m.Hits++
	} else {
		m.Gathers++
		all = gatherSourcesRaw(g, controller, nil, wish, costed)
		stampHandDemand(g, controller, uuid.Nil, all)
		wish.stampReads(all)
		if m.entries == nil {
			m.entries = make(map[manaSourceMemoKey][]tapSource, 2)
		}
		m.entries[key] = all
	}
	return filterExcluded(all, excluded)
}

// filterExcluded is a copy of sources with the exclusions applied as
// gatherSourcesRaw applies them (autoTapMayUse; a hand or graveyard
// source is never a sacrifice, so a FALSE entry keeps it, as the zone
// walk does). The copy is the caller's to sort and stamp.
func filterExcluded(sources []tapSource, excluded map[uuid.UUID]bool) []tapSource {
	if len(sources) == 0 {
		return nil
	}
	out := make([]tapSource, 0, len(sources))
	for _, s := range sources {
		if full, named := excluded[s.CardID]; named && (full || s.Sacrifices) {
			continue
		}
		out = append(out, s)
	}
	return out
}
