package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Honor the Past — Sorcery {2}{W} (Alchemy: Secrets of Strixhaven, S82 GAP7
// f099, #6479):
//
//	"Return target creature card with mana value 6 or less from your graveyard
//	 to the battlefield. It's an artifact. (It's no longer a creature.)"
//
// The card is put onto the battlefield with its type line SET by the putting
// effect (ADR 0210, EntersAs, Tom, Bert, and William's shape): it is an
// artifact and nothing else, so it enters as no creature, its creature
// subtypes go and its supertypes stay (CR 205.4b); it keeps its own abilities.
// It is that for as long as that object is on the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "43dc0473-4b80-4844-9ce5-dc29754756a3",
		Name:         "Honor the Past",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.ForTargets(effects.Reanimates(0)),
		Targets:      effects.TargetCardInGraveyard("target creature card with mana value 6 or less from your graveyard", effects.YouOwn(), effects.Creature(), effects.ManaValueLE(6)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.ReturnFromGraveyardTogether{
				Targets:    []uuid.UUID{id},
				Controller: item.Controller,
				EntersAs: &game.EntersAs{
					Types: []string{"Artifact"},
					Label: "Honor the Past — an artifact (no longer a creature)",
				},
			}.Apply(ctx)
		},
	})
}
