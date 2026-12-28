package legal

import (
	"slices"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// scry_order.go is the ranked half of the scry and surveil answers
// (#9141, look11's audit of the heuristic's library-top choices).
//
// choiceMoves offers a scry or a surveil four shapes: keep all in the
// order seen, send all away, and send exactly one away with the rest kept
// in the order seen. Two answers a player gives every game were missing:
//
//   - the kept cards in another order. A scry 2 that shows Ugin, the
//     Spirit Dragon over the land the hand needs can only keep Ugin on
//     top, so the next draw is the card the seat can't cast; and
//   - two or more of three or more sent away. Scry 3 showing two dead
//     lands and the answer the seat wants kept a land on top.
//
// Every order of every subset is too many to offer (326 for a scry 5), so
// the seat's own ranking chooses them: Options.OrderSearch, the hook a
// library search and a look already use (search_order.go), prices each
// card of the seat's own top cards, and for each k from 1 to N the k best
// are kept, best first, and the rest sent away. With a ranking that holds
// for the cards one at a time, the best answer is one of those prefixes.
// Keep all is also offered with each card pulled to the front, as a
// look_at_top is, since a price of each card alone can't see that a spell
// on top strands the land under it.
//
// No hook, or a hook that prices every card the same (a seat whose policy
// does not rank this prompt), adds nothing, so every other caller gets the
// four shapes back exactly as before.

// rankedScryAnswers adds the prefix answers of a scry (away is the bottom)
// or a surveil (away is the graveyard) over cards, the looked-at cards in
// the engine's order.
func (e *enumerator) rankedScryAnswers(c *game.PendingChoice, reason string, cards []uuid.UUID, base func() choiceParams) {
	if !e.seatLibraryLook(cards) {
		return
	}
	ranked := e.bestSearchFirst(cards)
	score := make([]float64, len(ranked))
	for i, id := range ranked {
		score[i] = e.opts.OrderSearch(TargetCandidate{ID: id})
	}
	if slices.Min(score) == slices.Max(score) {
		return
	}
	surveil := c.Kind == game.PendingChoiceSurveil
	for k := 1; k <= len(ranked); k++ {
		top, away := ranked[:k], ranked[k:]
		if len(away) <= 1 && inSeenOrder(cards, top) {
			// Keep all in order, and one away with the rest in order,
			// are already offered.
			continue
		}
		p := base()
		p.TopOrder = idStrings(top)
		rest := append([]string{}, idStrings(away)...)
		label := reason + ": keep " + pileOrder(e.g, top, -1) + " on top"
		switch {
		case surveil:
			p.Graveyard = rest
			if len(rest) > 0 {
				label += ", the rest to graveyard"
			}
		default:
			p.Bottom = rest
			if len(rest) > 0 {
				label += ", the rest on the bottom"
			}
		}
		e.addChoice(c, label, p)
	}
	// And every card kept, each pulled to the front with the rest in the
	// order seen: the seat's price of a card alone can rank a spell over
	// the land it can't be cast without, and only the order says so.
	for i := 1; i < len(cards); i++ {
		top := append([]uuid.UUID{cards[i]}, cards[:i]...)
		top = append(top, cards[i+1:]...)
		if slices.Equal(top, ranked) {
			continue
		}
		p := base()
		p.TopOrder = idStrings(top)
		if surveil {
			p.Graveyard = []string{}
		} else {
			p.Bottom = []string{}
		}
		e.addChoice(c, reason+": keep all, "+cardName(e.g, cards[i])+" on top (top to bottom: "+pileOrder(e.g, cards, i)+")", p)
	}
}

// inSeenOrder reports whether kept is a subsequence of seen in seen's
// order.
func inSeenOrder(seen, kept []uuid.UUID) bool {
	i := 0
	for _, id := range seen {
		if i < len(kept) && kept[i] == id {
			i++
		}
	}
	return i == len(kept)
}
