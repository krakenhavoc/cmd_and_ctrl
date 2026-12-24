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
// A CAST memo (NewCastManaSourceMemo, #7005) keeps a cast's gathers
// too. The enumerator prices one cast move's keep-lock groups with a plan
// each, up to maxKeepGroups + 1 of them, and a cast's wish is not neutral,
// so each plan walked the battlefield again. A cast memo lives for ONE
// cast's probes: one controller, one spend context and one X, with only
// the exclusions changing between them. Within that lifetime the gather
// of a non-neutral wish is still a function of the board and of the
// wish's own switches, which the key names (wishKey): the source kinds,
// the costed planner's plain switch, the spell's and the cost's source
// restrictions and the paid card. Everything else the gather reads off
// the wish (the restricted spend, the riders, the colours the spell
// reads) is the spend context the memo's lifetime fixes. Neutral
// gathers go to the parent pass memo, when there is one, so a cast memo
// never gathers what the pass already holds.
//
// Not safe for concurrent use; the enumerator is one goroutine.
type ManaSourceMemo struct {
	g       *Game
	entries map[manaSourceMemoKey][]tapSource
	// cast is set on a cast memo: it answers non-neutral wishes too.
	cast bool
	// parent is the pass memo a cast memo reads neutral gathers from.
	parent *ManaSourceMemo
	// needs is each controller's held cards, priced once for the pass
	// (#7677, handNeeds).
	needs map[uuid.UUID]*handNeedMemo
	// Gathers and Hits count the walks made and the walks saved, for the
	// tests and the benchmark.
	Gathers, Hits int
}

type manaSourceMemoKey struct {
	controller uuid.UUID
	costed     bool
	triggers   bool
	// wished is the wish's own switches, zero for a neutral wish. Only a
	// cast memo keeps an entry with it set.
	wished wishKey
}

// wishKey is what tells two wishes of one cast apart (#7005): every wish
// a cast memo serves is built from the same spend context, so these are
// the only gather inputs left that may differ between them.
type wishKey struct {
	cast           bool
	plain          bool
	kinds          ManaSourceKinds
	sourceOnly     ManaSourceKinds
	costSourceOnly ManaSourceKinds
	paid           uuid.UUID
}

// NewCastManaSourceMemo is an empty memo for one cast's payment probes
// (#7005): every payment asked through it must be the same cast, paid by
// the same controller under the same spend context and X; only the
// exclusions may differ. `parent` is the pass memo neutral gathers are
// read from (nil for none).
func NewCastManaSourceMemo(g *Game, parent *ManaSourceMemo) *ManaSourceMemo {
	if parent != nil && parent.g != g {
		parent = nil
	}
	return &ManaSourceMemo{g: g, cast: true, parent: parent}
}

// NewManaSourceMemo is an empty memo for one pass over g.
func NewManaSourceMemo(g *Game) *ManaSourceMemo {
	return &ManaSourceMemo{g: g}
}

// memoFor is the memo a gather under this wish may read, or nil.
func (w *autoTapWish) memoFor(g *Game) *ManaSourceMemo {
	if w == nil || w.sources == nil || w.sources.g != g {
		return nil
	}
	if !w.memoable() && !w.sources.cast {
		return nil
	}
	return w.sources
}

// key is the wish's own switches for a cast memo's key; zero for a
// neutral wish, which every memo keys by the board alone.
func (w *autoTapWish) key() wishKey {
	if w.memoable() {
		return wishKey{}
	}
	return wishKey{
		cast:           true,
		plain:          w.plain,
		kinds:          w.kinds,
		sourceOnly:     w.spend.SourceOnly,
		costSourceOnly: w.spend.costSourceOnly,
		paid:           w.paidCard(),
	}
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

// gatherInto is gatherSourcesInto through the memo: written into buf's
// array when it has the room (perf9), else into a new slice.
func (m *ManaSourceMemo) gatherInto(buf []tapSource, g *Game, controller uuid.UUID, excluded map[uuid.UUID]bool, wish *autoTapWish, costed bool) []tapSource {
	key := manaSourceMemoKey{controller: controller, costed: costed, triggers: wish.countsTriggerMana(), wished: wish.key()}
	if key.wished == (wishKey{}) && m.parent != nil {
		return m.parent.gatherInto(buf, g, controller, excluded, wish, costed)
	}
	all, ok := m.entries[key]
	if ok {
		m.Hits++
	} else {
		m.Gathers++
		all = gatherSourcesRaw(g, controller, nil, wish, costed)
		stampHandDemand(g, controller, wish, all)
		wish.stampReads(all)
		if m.entries == nil {
			m.entries = make(map[manaSourceMemoKey][]tapSource, 2)
		}
		m.entries[key] = all
	}
	return filterExcludedInto(buf, all, excluded)
}

// filterExcludedInto is a copy of sources with the exclusions applied as
// gatherSourcesRaw applies them (autoTapMayUse; a hand or graveyard
// source is never a sacrifice, so a FALSE entry keeps it, as the zone
// walk does). The copy is the caller's to sort and stamp. It is written
// into buf's array when that holds len(sources), so a caller that reuses
// one buffer copies the memo's candidates without allocating (perf9).
func filterExcludedInto(buf, sources []tapSource, excluded map[uuid.UUID]bool) []tapSource {
	if len(sources) == 0 {
		return nil
	}
	out := buf[:0]
	if cap(out) < len(sources) {
		out = make([]tapSource, 0, len(sources))
	}
	for _, s := range sources {
		if full, named := excluded[s.CardID]; named && (full || s.Sacrifices) {
			continue
		}
		out = append(out, s)
	}
	return out
}
