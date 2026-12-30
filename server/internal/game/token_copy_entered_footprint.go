package game

import (
	"strings"

	"github.com/google/uuid"
)

// token_copy_entered_footprint.go — "create a token that's a copy of it",
// where "it" is the permanent whose entry triggered the item (Miirym,
// Sentinel Wyrm, #9992). Without a footprint every batch Miirym's copy
// joined asked "can't yet compare Miirym, Sentinel Wyrm's trigger", beside
// Ganax's Treasure and the entering Dragon's own Treasures too.

// FootprintCreateTokenCopyOfEntered: the controller creates one token that
// is a copy of the permanent the triggering entry put onto the
// battlefield, read off its copiable values as the item resolves, or its
// last-known ones if it has left (CR 707.2, CR 608.2h). It is read exactly
// as FootprintCreateTokenCopyOfTarget reads its copy, and refused for the
// same originals. With TokenNotLegendary the copy isn't legendary, so a
// legendary original is described too.
const FootprintCreateTokenCopyOfEntered FootprintKind = "create_token_copy_of_entered"

// addTokenCopyOfEnteredLocked reads a FootprintCreateTokenCopyOfEntered
// step into a. An item with no triggering entry is refused. A creature
// original whose printed toughness is 0 or less is refused, as
// FootprintCreateTokenCopyOfTarget's is: the copy would die as it enters
// (CR 704.5f).
//
// Caller must hold g.mu.
func (g *Game) addTokenCopyOfEnteredLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if t.Trigger == nil || t.Trigger.Event.Kind != EventETB || t.Trigger.Event.CardID == uuid.Nil || t.Trigger.Event.CardID == t.SourceCardID {
		return false
	}
	of := t.Trigger.Event.CardID
	src, ok := g.TokenCopySourceForEffect(of)
	if !ok || src.IsCreature() && src.Toughness <= 0 {
		return false
	}
	return g.addTokenCopyOfExceptLocked(a, t, of, false, s.TokenNotLegendary)
}

// typeLineWithoutLegendary is a type line with its "Legendary" supertype
// taken out: "Legendary Creature — Dragon" is "Creature — Dragon". A type
// line without it is returned as it is.
func typeLineWithoutLegendary(tl string) string {
	head, tail, dashed := strings.Cut(tl, "—")
	words := strings.Fields(head)
	out := words[:0]
	for _, w := range words {
		if !strings.EqualFold(w, "legendary") {
			out = append(out, w)
		}
	}
	if !dashed {
		return strings.Join(out, " ")
	}
	return strings.Join(out, " ") + " —" + tail
}
