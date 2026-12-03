package game

import (
	"math"

	"github.com/google/uuid"
)

// speed_uncapped.go — "Your speed can increase beyond 4" (Gomif, Fast Racer,
// Unknown Event, S82 gap7 f179, #6479). CR 702.179d caps speed at 4; the card
// lifts the cap for its controller while it is on the battlefield. The
// number is still just Player.Speed, so max speed (CR 702.179e, "4 or
// greater") is unchanged. A speed already above 4 stays when the card leaves
// (nothing lowers a speed); it just cannot rise again.

// CatalogSpeedUncapped is the catalog hook the effects package wires at init:
// whether a card's printed text lifts the speed cap.
var CatalogSpeedUncapped func(key string) bool

// speedCapLocked is the highest speed player may have now: MaxSpeed, or a
// limit no one reaches while they control a permanent that lifts the cap.
// Caller must hold g.mu.
func (g *Game) speedCapLocked(player uuid.UUID) int {
	if CatalogSpeedUncapped == nil || g.Battlefield == nil {
		return MaxSpeed
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != player {
			continue
		}
		if key := catalogAbilityKeyOf(c); key != "" && CatalogSpeedUncapped(key) {
			return math.MaxInt32
		}
	}
	return MaxSpeed
}
