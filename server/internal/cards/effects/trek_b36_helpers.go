package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trek_b36_helpers.go — shared pieces for Star Trek Commander batch 36
// (#4974).

// trekB36AssimilateTogether is the Star Trek keyword action assimilate on
// several cards in one zone at once (trekB11Assimilate's entry: a +1/+1
// counter, a Borg artifact creature that loses its other creature types),
// put onto the battlefield under the resolving controller's control as one
// simultaneous entry (CR 603.6a). A card that is no longer in `from`, a
// token or a nonpermanent card is skipped.
func TrekB36AssimilateTogether(ctx *Context, from game.ZoneKind, cards []uuid.UUID, label string) error {
	if len(cards) == 0 {
		return nil
	}
	return PutCardsFromZoneTogetherWith(ctx, from, cards,
		game.ZoneEntryOptions{
			Controller:         ctx.Controller(),
			EntersWithCounters: map[string]int{game.CounterPlusOne: 1},
			EntersAs: &game.EntersAs{
				AddTypes:      []string{"Artifact"},
				CreatureTypes: ctx.TextSubtypes("Borg"),
				Label:         label,
			},
		}, game.TailRef{}, 0)
}

// OwnedByNthPlayer is OwnedByNthOpponent for a card that says "for
// each PLAYER": the n-th seat after the chooser's, a teammate's included
// (#8732).
func OwnedByNthPlayer(n int) CardPredicate {
	return func(g *game.Game, chooser uuid.UUID, c game.Card) bool {
		p := g.PlayerSeatAfter(chooser, n)
		return p != nil && c.Owner == p.ID
	}
}

// trekB36ArtifactCreaturesYouControl is "artifact creatures you control",
// read on post-layer types, the source included when it is one.
func TrekB36ArtifactCreaturesYouControl(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.IsArtifact() && target.IsCreature() && target.Controller == source.Controller
}
