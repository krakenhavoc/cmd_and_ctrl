package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f015_helpers.go — shared pieces of the S82 gap7 Attraction batches
// f015 and f016 (#6479). Append-only within the batch.

// WheneverYouRollAResultOf is "Whenever you roll a N" (Dee Kay, Complaints
// Clerk): one EventRollDie of the source's controller whose result, with the
// instruction's modifier (CR 706.2), is n. One event per kept die, so two
// dice that both show n fire it twice; a planar die has no number (CR 706.7).
func WheneverYouRollAResultOf(n int, label string, effect Effect) game.TriggeredAbility {
	return On(game.EventRollDie, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.PlanarFace == "" && ev.Actor != uuid.Nil && ev.Actor == source.Controller && ev.RollResult() == n
	}, label, effect)
}

// AttractionsVisitedThisTurnBy counts the distinct Attractions `player` has
// visited this turn (CR 702.159a: each visit is announced as an
// EventVisitAttraction naming the Attraction), read off the turn's event log.
func AttractionsVisitedThisTurnBy(g *game.Game, player uuid.UUID) int {
	seen := map[uuid.UUID]bool{}
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventVisitAttraction && ev.Actor == player && ev.CardID != uuid.Nil {
			seen[ev.CardID] = true
		}
	}
	return len(seen)
}

// AttractionsVisitedThisTurnOnAnnounce is "X, where X is the number of
// Attractions you've visited this turn", read once as the spell is announced
// (CR 601.2b; TargetSpec.MaxFrom). Registered under an on-disk key: never
// renamed, never reused.
var AttractionsVisitedThisTurnOnAnnounce = game.RegisterDivideAmount("s82-old-f015/attractions-visited-this-turn",
	func(g *game.Game, a game.DivideAmountArgs) game.DivideSpec {
		return game.DivideSpec{Total: AttractionsVisitedThisTurnBy(g, a.Controller)}
	})
