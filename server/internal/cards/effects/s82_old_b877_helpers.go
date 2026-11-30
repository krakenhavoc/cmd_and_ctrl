package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldB877TargetsBecomeColor is "One or more target creatures become <colour>
// until end of turn" (Legends' five colour-change instants): a layer 5 colour
// change that replaces each legal target's colours (CR 613.1e).
func OldB877TargetsBecomeColor(name, color string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, t := range ctx.LegalTargets() {
			if t.Kind != game.TargetCard {
				continue
			}
			if err := UntilEndOfTurn(ctx, t.ID, nil, name+" — "+color+" until end of turn", game.SetColorsMod(ctx.TextColors(color)...)); err != nil {
				return err
			}
		}
		return nil
	}
}

var oldB877VisionsShuffle = MayYes("s82-old-b877/visions-shuffle", func(ctx *Context, r game.ConfirmAnswer) error {
	return ShuffleLibrary{Player: CarryAt(r, 0)}.Apply(ctx)
})

// OldB877Visions is "look at the top five cards of target player's library.
// You may then have that player shuffle that library".
func OldB877Visions(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		g.LookAtTopOfPlayersLibraryForEffect(item.Controller, t.ID, 5)
		return MayChoice{
			Player:   ctx.Controller(),
			Question: "Visions — have that player shuffle their library?",
			YesLabel: "Shuffle it",
			NoLabel:  "Leave it as it is",
			Then:     oldB877VisionsShuffle,
			Carry:    []uuid.UUID{t.ID},
		}.Apply(ctx)
	}
	return nil
}
