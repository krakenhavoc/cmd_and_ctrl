package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Recoup — Sorcery {1}{R} (Odyssey, S82 gap batch d019, #5613):
//
//	"Target sorcery card in your graveyard gains flashback until end of turn.
//	 The flashback cost is equal to its mana cost. (Mana cost includes color.)
//	 Flashback {3}{R}"
//
// Snapcaster Mage's grant (GrantFlashbackToCard: flashback for the card's mana
// cost until end of turn) on a sorcery card only, and Recoup's own flashback.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "f80d151c-7489-4189-8c5b-6d2a730d238e",
		Name:             "Recoup",
		Completeness:     effects.CompletenessFull,
		Targets:          effects.TargetCardInGraveyard("target sorcery card in your graveyard", effects.YouOwn(), effects.Sorcery()),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{3}{R}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok {
				return nil
			}
			return effects.GrantFlashbackToCard{Target: t.ID, Label: "Flashback — its mana cost (Recoup)"}.Apply(ctx)
		},
	})
}
