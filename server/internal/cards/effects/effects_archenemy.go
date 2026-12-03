package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// effects_archenemy.go is the card side of Archenemy (ADR 0231 §5, GAP7
// seam S7-19, #6479): the shapes a scheme card's abilities take. A scheme
// is an ordinary catalog card keyed by its oracle ID; its abilities
// function while it is face up in its owner's command zone (CR 314.4),
// where it rides the emblem container (game/archenemy.go), so its statics
// join the layer pass and its triggers the harvester with no walk of its
// own. Its controller is its owner, the archenemy (CR 314.5), so "you" is
// read off the source's Controller like any permanent's. Append-only.
//
// A non-ongoing scheme goes back to the bottom of the scheme deck by
// itself once no scheme ability is left to leave the stack (CR 704.6e),
// so a card file never writes that.

// WhenYouSetThisSchemeInMotion is "When you set this scheme in motion,
// <effect>" (CR 701.32, 904.9): the source was just moved off the top of
// its owner's scheme deck and turned face up.
func WhenYouSetThisSchemeInMotion(label string, effect func(*game.Game, *game.StackItem) error) game.TriggeredAbility {
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventSetInMotion}, Key: label,
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.CardID == source.InstanceID && ev.Actor == source.Controller
		},
		Effect: effect,
	}
}

// AbandonThisScheme is "abandon this scheme" (CR 701.33) for the scheme
// whose ability is resolving (CR 314.7: "this scheme" is the source in the
// command zone). It does nothing once that scheme is face down. Reports
// whether it was abandoned.
func AbandonThisScheme(g *game.Game, item *game.StackItem) bool {
	return g.AbandonSchemeForEffect(item.SourceCardID)
}

// ThisSchemeIsFaceUp reports whether the scheme whose ability is resolving
// is still face up (an ongoing scheme not yet abandoned).
func ThisSchemeIsFaceUp(g *game.Game, item *game.StackItem) bool {
	_, ok := g.FaceUpSchemeForEffect(item.SourceCardID)
	return ok
}
