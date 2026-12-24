package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Everythingamajig — Artifact {5} (Unstable, the variant with oracle
// cfbd861c, S82 GAP8 g016, #6479):
//
//	"{1}: Flip a coin. If you win the flip, add {C}{C}. Activate only as an
//	 instant.
//	 {3}, {T}: Target player discards a card. Activate only during your turn.
//	 {X}: This artifact becomes an X/X Construct artifact creature until end
//	 of turn."
//
// The first is Mana Screw's called-coin mana ability (S8-06,
// game.ManaRandom). The discard is the target player's choice (CR 701.9a).
// The animation is pinned to this object (CR 400.7) and, as an artifact
// already, it gains the creature type and the Construct subtype.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "cfbd861c-6903-4de0-af9a-00d8a3bc3f3c",
		Name:          "Everythingamajig",
		Completeness:  effects.CompletenessFull,
		XMatters:      true,
		ManaAbilities: []effects.ManaAbility{effects.FlipToWinColorless("{1}: Flip a coin. If you win the flip, add {C}{C}. Activate only as an instant.")},
		Activated: []effects.ActivatedAbility{
			{
				Label:     "{3}, {T}: Target player discards a card. Activate only during your turn.",
				Purpose:   effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
				Cost:      effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
				Condition: effects.DuringYourTurn(),
				Targets:   effects.TargetPlayer("target player"),
				Effect:    effects.TargetPlayerDiscards(1),
			},
			{
				Label:   "{X}: This artifact becomes an X/X Construct artifact creature until end of turn.",
				Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
				Cost:    effects.ManaCost("{X}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					x := ctx.X()
					return effects.ScopedEffectFor{
						Target: item.SourceCardID,
						Mods: append([]game.Mod{
							game.AddTypesMod("Artifact", "Creature"),
							game.AddSubtypesMod(ctx.TextSubtype("Construct")),
						}, game.SetBasePTMods(x, x)...),
						Duration: effects.DurationUntilEndOfTurn(ctx),
						Label:    "Everythingamajig — becomes an X/X Construct artifact creature until end of turn",
					}.Apply(ctx)
				},
			},
		},
	})
}
