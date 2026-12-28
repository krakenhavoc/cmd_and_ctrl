package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// autotap_held_spent.go — tap98 (#9867): a card the cast's own cost
// discards or exiles is not held.
//
// The held-card judge and the generic recruit left out the spell being
// paid for (paidCard) and, since tap47 (#8166), the card an ability moves
// out of its zone (leavingCard), but not the cards a cast spends. A
// jump-started Radical Idea discarding a Lightning Bolt kept the Mountain
// "for" the Bolt, beside three Islands, and stranded a held {U}{U}. An
// escaped Cling to Dust exiling two Faithless Lootings kept the Mountain
// for their flashback and stranded a held {U}{U}{U}. The cast's spend
// context now names those cards (ManaSpendContext.spentCards), and both
// read them out. ORDERING ONLY, under ADR 0136's held-cards rules: no
// source is added or removed, only which colours are kept.

// castSpentCards is the cards `params` names to the cast's costs that
// leave their zone when it is paid (CR 601.2h): the alternative cost's
// cards (a jump-start or retrace discard, escape's exiles; for a
// sacrifice offer these are permanents, which no held card names),
// an additional cost's discards and exiles, and delve's exiles. Nil
// when there are none.
func castSpentCards(params CastSpellParams) []uuid.UUID {
	var out []uuid.UUID
	for _, ids := range [][]uuid.UUID{params.AltCostIDs, params.DiscardIDs, params.ExileIDs,
		params.ExileFromHandIDs, params.DelveIDs} {
		out = append(out, ids...)
	}
	return out
}

// spent reports whether this payment's cast spends card `id`.
func (w *autoTapWish) spent(id uuid.UUID) bool {
	return w != nil && w.spend.Purpose == SpendPurposeCast && slices.Contains(w.spend.spentCards, id)
}

// spentKey is the cast's spent cards as a memo key component: empty for
// none, so every cast that spends nothing keys as before.
func (w *autoTapWish) spentKey() string {
	if w == nil || w.spend.Purpose != SpendPurposeCast || len(w.spend.spentCards) == 0 {
		return ""
	}
	ids := make([]string, len(w.spend.spentCards))
	for i, id := range w.spend.spentCards {
		ids[i] = id.String()
	}
	slices.Sort(ids)
	return strings.Join(ids, ",")
}

// withoutSpentHeld is `held` less each card this payment's cast spends.
func (w *autoTapWish) withoutSpentHeld(held []heldCard) []heldCard {
	if w.spentKey() == "" {
		return held
	}
	return slices.DeleteFunc(held, func(h heldCard) bool { return h.card != uuid.Nil && w.spent(h.card) })
}

// withoutSpentNeeds is `needs` less each card this payment's cast spends.
// It never edits `needs` in place: the slice may be a pass memo's.
func (w *autoTapWish) withoutSpentNeeds(needs []handNeed) []handNeed {
	if w.spentKey() == "" {
		return needs
	}
	var out []handNeed
	for i := range needs {
		if !w.spent(needs[i].card) {
			out = append(out, needs[i])
		}
	}
	return out
}

// landDropColors is landDropColors for the payment this wish belongs to:
// a land in hand its cast discards (retrace) is not a land drop. Before,
// a retraced Embrace the Unknown discarding a Plains counted the Plains
// as the {W} two held {R}{W} cards would be cast with, and tapped the
// Island a held {U} needed.
func (w *autoTapWish) landDropColors(g *Game, controller uuid.UUID) [][]string {
	if w.spentKey() == "" {
		return landDropColors(g, controller)
	}
	return landDropColorsExcept(g, controller, w.spent)
}
