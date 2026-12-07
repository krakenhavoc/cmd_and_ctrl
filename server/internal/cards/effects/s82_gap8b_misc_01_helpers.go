package effects

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap8b_misc_01_helpers.go — shared shapes of the gap8b misc batch 01
// cards (#6479). A file of its own, so concurrent batches never collide.

// ExileCardsThenScheduleReturnWithBody is ExileCardsThenScheduleReturn with
// the delayed return's body named: Goramou the Coral-Taken exiles a discarded
// land card and puts it onto the battlefield tapped at the beginning of the
// next end step (ReturnExiledLandsTappedBody).
func ExileCardsThenScheduleReturnWithBody(ctx *Context, ids []uuid.UUID, label string, body game.BodyRef) error {
	return exileCardsThenScheduleReturnBody(ctx, ids, label, body)
}

// SettledBatchCardsIn is the cards a settled "one or more" trigger counted
// (game.Event.CardIDs on a ThatManyEvents settle) that are still in `zone`,
// owned by `owner` and accepted by `match`: "one of them" reads only the
// cards that are still where the batch put them (CR 400.7).
func SettledBatchCardsIn(g *game.Game, item *game.StackItem, zone game.ZoneKind, owner uuid.UUID, match func(game.Card) bool) []uuid.UUID {
	if item == nil || item.Trigger == nil {
		return nil
	}
	var out []uuid.UUID
	for _, id := range item.Trigger.Event.CardIDs {
		z := g.FindCardZoneForEffect(id)
		if z == nil || z.Kind != zone {
			continue
		}
		c, ok := g.LookupCardForEffect(id)
		if !ok || c.Owner != owner || (match != nil && !match(c)) {
			continue
		}
		out = append(out, id)
	}
	return out
}

// DeckCreatureTypesOf is the sorted set of creature types among the
// cards `opp` owns that began the game in their starting deck
// (Aswan Jaguar's "creature type from those in target opponent's deck"): a
// changeling card brings every creature type (CR 702.73a).
func DeckCreatureTypesOf(g *game.Game, opp uuid.UUID) []string {
	seen := map[string]bool{}
	all := false
	for _, id := range g.OwnedCardsMatchingForEffect(opp, func(c game.Card) bool { return g.FromStartingDeckOf(c, opp) }) {
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			continue
		}
		if game.HasAllCreatureTypes(&c) {
			all = true
			break
		}
		for _, s := range c.Effective().Subtypes {
			if t, ok := game.CanonicalCreatureType(s); ok {
				seen[t] = true
			}
		}
	}
	if all {
		return append([]string(nil), game.AllCreatureTypes...)
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}
