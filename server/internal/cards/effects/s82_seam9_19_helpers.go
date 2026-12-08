package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_19_helpers.go — shared pieces of the GAP9 one-offs seam S9-19
// (counters and piles; batch h031, #6479).

// Kindred is "tribal permanent" / "kindred permanent": the Kindred card
// type, which Oracle text printed before 2024 calls Tribal. The type-line
// parser files the old word "Tribal" among the supertypes, so both places
// are read.
func Kindred() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return c.HasCardType("kindred") || c.HasCardType("tribal") || c.HasSupertype("Tribal") || c.HasSupertype("Kindred")
	}
}

// CountersItHadInExile is "the number of <kind> counters that were on it"
// for a permanent that came to the battlefield from exile, directly or by
// a cast from exile (Vamping Vampire's stall counters, which a plotted
// card gathers while it waits): the count when it last left exile. A
// card's counters do not follow it to a new zone (CR 400.7, CR 122.2), so
// it is read off the log: walking back from now, the latest placement or
// removal of that kind on the card while it was in exile; zero when the
// card came from anywhere else, or entered exile after the last one.
//
// Caller must hold g.mu.
func CountersItHadInExile(g *game.Game, cardID uuid.UUID, kind string) int {
	leftExile := false
	for i := len(g.Events) - 1; i >= 0; i-- {
		ev := &g.Events[i]
		switch {
		case ev.Kind == game.EventCounterPlaced && ev.Target == cardID && ev.Label == kind:
			if !leftExile {
				// A counter put on it after it left exile is not one
				// that "was on it" there.
				continue
			}
			return max(ev.Amount, 0)
		case ev.CardID != cardID:
		case ev.Kind == game.EventCast:
			if ev.OldZone != game.ZoneExile {
				return 0
			}
			leftExile = true
		case ev.Kind == game.EventZoneMove:
			if ev.NewZone == game.ZoneExile {
				return 0
			}
			if ev.OldZone == game.ZoneExile {
				leftExile = true
			} else if ev.OldZone != "" && ev.OldZone != game.ZoneStack && !leftExile {
				return 0
			}
		}
	}
	return 0
}
