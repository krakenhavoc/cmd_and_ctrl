package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Memnarch — Legendary Artifact Creature — Wizard {7}, 4/5 (Secret Lair Drop):
//
//	"{1}{U}{U}: Target permanent becomes an artifact in addition to its other types.
//	 (This effect lasts indefinitely.)
//	 {3}{U}: Gain control of target artifact. (This effect lasts indefinitely.)"
//
// Two activated abilities, both with no duration (CR 611.2a). The first adds the
// artifact type to the target as the object it is now (Ashnod's Transmogrant's
// type change, pinned to it so a blinked permanent is a new object, CR 400.7); the
// second is Admiral Beckett Brass's indefinite control change over an artifact, and
// the permanent, once an artifact, can be taken by the second ability, the target
// of the first included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "52d8e70b-7e94-4e17-811f-70afe39ff9bd",
		Name:         "Memnarch",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}{U}{U}: Target permanent becomes an artifact in addition to its other types.",
				Cost:    effects.ManaCost("{1}{U}{U}"),
				Targets: effects.TargetPermanent("target permanent"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok || !effects.OnBattlefield(g, id) {
						return nil
					}
					return effects.ScopedEffectFor{
						Target:   id,
						Mods:     []game.Mod{game.AddTypesMod("Artifact")},
						Duration: g.PinnedTo(game.IndefiniteDuration(), id),
						Label:    "Memnarch — becomes an artifact in addition to its other types",
					}.Apply(ctx)
				},
			},
			{
				Label:   "{3}{U}: Gain control of target artifact.",
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Cost:    effects.ManaCost("{3}{U}"),
				Targets: effects.TargetPermanent("target artifact", effects.Artifact()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.GainControl{Target: id, Controller: uuid.Nil, Duration: game.IndefiniteDuration(),
						Label: "Memnarch — gain control of target artifact"}.Apply(ctx)
				},
			},
		},
	})
}
