package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c021_helpers.go — shared pieces of S82 OLD gap batch c021.

// OldC021EntersRevealingArtifacts is Arsenal Thresher's "As this creature
// enters, you may reveal any number of other artifact cards from your hand.
// This creature enters with a +1/+1 counter on it for each card revealed this
// way." An as-enters reveal (CR 614.12) of any number of artifact cards in the
// entering permanent's controller's hand; revealing none is a legal answer.
// Each revealed card adds one counter to the entry itself, so the creature
// arrives with them and every counter replacement sees them (CR 614.1c).
func OldC021EntersRevealingArtifacts(name string) game.ReplacementEffect {
	return game.ReplacementEffect{
		RowLabel:        "As this creature enters, you may reveal any number of other artifact cards from your hand; it enters with a +1/+1 counter on it for each card revealed.",
		EntryOnly:       true,
		Watches:         []game.EventKind{game.EventZoneMove},
		SelfReplacement: true,
		Label:           name,
		PromptQuestion:  name + " — reveal any number of other artifact cards from your hand?",
		EntryCardChoice: &game.EntryCardChoice{
			Matches: func(c game.Card) bool { return c.IsArtifact() },
			Min:     0,
			Max:     1 << 10,
			Then: func(_ *game.Game, ev *game.ReplacementEvent, picked []uuid.UUID) error {
				if len(picked) > 0 {
					ev.AddCounterAtETB(game.CounterPlusOne, len(picked))
				}
				return nil
			},
		},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return ev.Kind == game.RepEventMove &&
				ev.NewZone == game.ZoneBattlefield &&
				src != nil && ev.CardID == src.InstanceID
		},
		Controller: EnteringPermanentChooser,
	}
}
