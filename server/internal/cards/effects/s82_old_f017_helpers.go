package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f017_helpers.go — "Attractions you've visited this turn"
// (Soul Swindler, Squirrel Squatters, Storybook Ride; ADR 0207).

// AttractionsVisitedThisTurn counts the Attractions `player` has
// visited this turn (CR 701.52a): each Attraction once, however many
// times it was visited, read off the turn's EventVisitAttraction
// announcements. An Attraction that has since left the battlefield
// still counts: it was visited this turn.
func AttractionsVisitedThisTurn(g *game.Game, player uuid.UUID) int {
	seen := map[uuid.UUID]bool{}
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventVisitAttraction && ev.Actor == player {
			seen[ev.CardID] = true
		}
	}
	return len(seen)
}

// YouveVisitedAnAttractionThisTurn is "as long as you've visited an
// Attraction this turn" as a layer pass gate: it wakes as a visit is
// announced and the turn's own advance clears it.
func YouveVisitedAnAttractionThisTurn(g *game.Game, player uuid.UUID) bool {
	return AttractionsVisitedThisTurn(g, player) > 0
}

// SelfKeywordWhileYouveVisitedAnAttractionThisTurn is "As long as
// you've visited an Attraction this turn, this creature has
// <keyword>" (Soul Swindler): a layer 6 grant to the source.
func SelfKeywordWhileYouveVisitedAnAttractionThisTurn(keyword string) game.StaticAbility {
	ab := KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
		return SelfCreature(target, g, source) && YouveVisitedAnAttractionThisTurn(g, source.Controller)
	}, keyword)
	ab.Label = "As long as you've visited an Attraction this turn, this creature has " + keyword + "."
	ab.DependsOnEvents = []game.EventKind{game.EventVisitAttraction}
	return ab
}

// ClaimThePrize is "claim the prize!" (CR 702.159b): the actions after
// the Attraction's long dash are performed, then the claim is announced
// (game.EventClaimPrize) for "whenever you claim the prize of an
// Attraction". `prize` is the Prize paragraph; it runs against the same
// resolving visit ability, so "this Attraction" is the visit's source.
func ClaimThePrize(g *game.Game, item *game.StackItem, prize Effect) error {
	if err := prize(g, item); err != nil {
		return err
	}
	g.ClaimPrizeForEffect(item.Controller, item.SourceCardID)
	return nil
}
