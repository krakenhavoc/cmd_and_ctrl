package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Stomping Slabs — Sorcery {2}{R} (Morningtide, S82 OLD, #5592):
//
//	"Reveal the top seven cards of your library, then put those cards on the
//	 bottom of your library in any order. If a card named Stomping Slabs was
//	 revealed this way, Stomping Slabs deals 7 damage to any target."
//
// The target is chosen as the spell is cast (CR 601.2c), as every "target" in a
// spell's text is. The reveal is read once for the name; the pile is ordered on
// the bottom (a prompt when more than one card is left), and the damage follows
// once it is placed. A short library reveals what it has.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b8780f7b-3093-4509-9cb9-afa9c5f218fa",
		Name:         "Stomping Slabs",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			var revealed []uuid.UUID
			if err := (effects.RevealTopOfLibrary{N: 7, Reason: "Stomping Slabs — reveal the top seven cards of your library", Revealed: &revealed}).Apply(ctx); err != nil {
				return err
			}
			then := ctx.ItemTail(stompingSlabsPlaced)
			for _, id := range revealed {
				if c, ok := ctx.Game.LookupCardForEffect(id); ok && c.Name == "Stomping Slabs" {
					then.Carry = []uuid.UUID{id}
					break
				}
			}
			return ctx.Game.PutInLibraryInChosenOrderThenForEffect(game.PutInLibrarySpec{
				Chooser:   ctx.Controller(),
				Source:    ctx.Source(),
				Cards:     revealed,
				From:      game.ZoneLibrary,
				Placement: game.LibraryPlaceBottom,
				Reason:    effects.LibraryOrderLabel(ctx.Game, ctx.Source(), "put those cards on the bottom of your library in any order"),
				ThenTail:  then,
			})
		},
	})
}

// stompingSlabsPlaced is "If a card named Stomping Slabs was revealed this way,
// Stomping Slabs deals 7 damage to any target": the carry holds the revealed
// namesake, if any. An on-disk key: never renamed, never reused.
var stompingSlabsPlaced = effects.CardTail("then/s82-old-d061-stomping-slabs-placed", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 || ctx.Item == nil || len(ctx.Item.Targets) == 0 {
		return nil
	}
	return effects.DealDamage{Source: ctx.Source(), Target: ctx.Item.Targets[0].ID, Amount: 7}.Apply(ctx)
})
