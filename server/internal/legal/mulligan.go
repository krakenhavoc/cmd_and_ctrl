package legal

import (
	"fmt"
	"sort"

	"github.com/google/uuid"
)

type mulliganParams struct {
	HandSize int `json:"hand_size"`
}

type mulliganExileHandParams struct {
	CardID string `json:"card_id"`
}

// mulliganMoves enumerates the opening-hand window: keep, or
// mulligan. The London mulligan (CR 103.5, ADR 0168): a mulligan
// draws seven, and a keep puts the counted mulligans' worth of cards
// on the bottom, the first mulligan of a multiplayer game free
// (CR 103.5c). The labels say what each costs. The mulligan's
// hand_size is the opening hand it leads to (seven less what it would
// bottom), which is what the bot's keep rules reason about; the engine
// ignores it inside the window.
func (e *enumerator) mulliganMoves() {
	p := e.p
	if p.HandKept {
		return
	}
	// CR 103.5: decisions go in turn order, starting player first. A
	// seat that is not the one deciding has nothing to offer; the
	// engine refuses its keep and mulligan with ErrNotYourMulligan
	// (#544: the enumerator and the engine answer the same question).
	if e.g.MulliganDeciderLocked() != p.Seat {
		return
	}
	// Backup Plan (ADR 0227's 2026-11-30 amendment): no keep or
	// mulligan until the seats with several hands have kept one; the
	// engine refuses both with ErrDealPending.
	if e.g.BackupHandsOpenLocked() {
		return
	}
	keep := "Keep hand"
	if n := e.g.MulliganBottomCountLocked(p); n > 0 {
		keep = fmt.Sprintf("Keep hand (put %d on the bottom)", n)
	}
	e.add(Move{
		Type:   TypeKeepHand,
		Player: e.seat,
		Kind:   KindMulligan,
		Label:  keep,
	})
	if !e.g.MulliganAllowedLocked(p) {
		return
	}
	// #6126: Serum Powder's "any time you could mulligan … you may
	// exile all the cards from your hand, then draw that many cards".
	// One move, naming the first card in hand that offers it: two
	// Powders do the same thing.
	if card := e.g.MulliganExileHandOfferLocked(p); card != uuid.Nil {
		n := 0
		if p.Hand != nil {
			n = len(p.Hand.Cards)
		}
		e.add(Move{
			Type:   TypeMulliganExileHand,
			Player: e.seat,
			Kind:   KindMulligan,
			Label:  fmt.Sprintf("Exile your hand with %s and draw %d (not a mulligan)", cardName(e.g, card), n),
			Source: card,
			Params: mustJSON(mulliganExileHandParams{CardID: card.String()}),
		})
	}
	// S9-13: No-Regrets Egret's "any time you could mulligan … you may
	// reveal [it]. If you do, look at the top two cards of your
	// library". Offered while the look would show something new.
	if card := e.g.MulliganRevealLookOfferLocked(p); card != uuid.Nil {
		e.add(Move{
			Type:   TypeMulliganRevealLook,
			Player: e.seat,
			Kind:   KindMulligan,
			Label:  fmt.Sprintf("Reveal %s and look at the top of your library (not a mulligan)", cardName(e.g, card)),
			Source: card,
			Params: mustJSON(mulliganExileHandParams{CardID: card.String()}),
		})
	}
	bottom := e.g.MulliganNextBottomLocked(p)
	// CR 103.5: the new hand is the starting hand size (Sovereign's
	// Realm makes it five).
	size := e.g.StartingHandSizeForEffect(p)
	label := fmt.Sprintf("Mulligan (draw %d, free)", size)
	if bottom > 0 {
		label = fmt.Sprintf("Mulligan (draw %d, then put %d on the bottom)", size, bottom)
	}
	e.add(Move{
		Type:   TypeMulligan,
		Player: e.seat,
		Kind:   KindMulligan,
		Label:  label,
		Params: mustJSON(mulliganParams{HandSize: size - bottom}),
	})
}

type discardSelectionParams struct {
	CardIDs []string `json:"card_ids"`
}

// cleanupDiscardMoves enumerates the cleanup-step discard owed by this
// seat (Game.DiscardPending), one move per hand subset of the owed
// size, capped. Returns true when a discard is owed.
func (e *enumerator) cleanupDiscardMoves() bool {
	n, owed := e.g.DiscardPending[e.seat]
	if !owed || n <= 0 || e.p.Hand == nil {
		return owed && n > 0
	}
	// ADR 0122 §6.2: a decision with no pending-choice ID, named for
	// the cut report and the Choice filter by CleanupDiscardChoice.
	if !e.enter(scope{choice: CleanupDiscardChoice}) {
		return true
	}
	pool := make([]uuid.UUID, 0, len(e.p.Hand.Cards))
	for _, c := range e.p.Hand.Cards {
		pool = append(pool, c.InstanceID)
	}
	pool = e.cheapestDiscardFirst(pool)
	for _, set := range e.combos(pool, n, n, e.opts.MaxExpansionPerSource, CapPerSource) {
		label := "Discard to hand size:"
		for _, id := range set {
			label += " " + cardName(e.g, id)
		}
		e.add(Move{
			Type:   TypeDiscardSelection,
			Player: e.seat,
			Kind:   KindChoice,
			Label:  label,
			Params: mustJSON(discardSelectionParams{CardIDs: idStrings(set)}),
		})
	}
	return true
}

// cheapestDiscardFirst orders the hand by the seat's Options.OrderDiscard,
// cheapest to keep first, so the first subset combos returns is the one
// made of the cards the seat would miss least (#6592). A no-op without
// the hook. The pool is this function's own slice, so it sorts in place.
func (e *enumerator) cheapestDiscardFirst(pool []uuid.UUID) []uuid.UUID {
	if e.opts.OrderDiscard == nil || len(pool) < 2 {
		return pool
	}
	price := make(map[uuid.UUID]float64, len(pool))
	for _, id := range pool {
		price[id] = e.opts.OrderDiscard(TargetCandidate{ID: id})
	}
	sort.SliceStable(pool, func(i, j int) bool { return price[pool[i]] < price[pool[j]] })
	return pool
}
