package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Essence of Ajani — Emblem {2}{W} (Mystery Booster 2 playtest):
//
//	"(As this spell resolves, put it into the command zone.)
//	 Whenever you cast a spell, you gain 1 life."
//
// An Emblem-layout card cast as a spell. It has no instant type and no
// flash, so it is cast in a main phase with the stack empty (CR 117.1a).
// As it resolves the card moves itself into its owner's command zone
// (game.PutResolvingSpellIntoCommandZoneAsEmblemForEffect), filed as the
// emblem below, whose trigger functions there (CR 114.4). A copy of the
// spell makes no emblem: outside the stack it ceases to exist
// (CR 707.10a).
//
// No simplification.
func init() {
	const gain = "Essence of Ajani — you gain 1 life"
	effects.Register(effects.Spec{
		OracleID:     "115e3d3a-1625-4cb7-b988-6addcbac6713",
		Name:         "Essence of Ajani",
		Completeness: effects.CompletenessFull,
		Emblem: &effects.EmblemSpec{
			Label: "Essence of Ajani emblem",
			Text:  "Whenever you cast a spell, you gain 1 life.",
			Triggered: []game.TriggeredAbility{
				effects.WheneverYouCast(nil, gain, effects.Do(effects.GainLife{Amount: 1})),
			},
		},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.PutResolvingSpellIntoCommandZoneAsEmblemForEffect(ctx.Source())
		},
	})
}
