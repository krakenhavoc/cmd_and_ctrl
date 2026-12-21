package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rise from the Grave — Sorcery {4}{B} (Game Night 2019, S82 older-set gap c007, #5515):
//
//	"Put target creature card from a graveyard onto the battlefield under your
//	 control. That creature is a black Zombie in addition to its other colors and
//	 types."
//
// Ever After's return-together with an indefinite black-Zombie effect pinned to
// the returned object (CR 400.7), over any graveyard and under the caster's
// control rather than the owner's. A target that is no longer a creature card in
// a graveyard on resolution fizzles the spell (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4e769107-0f32-4181-9e57-ffebc2228d3a",
		Name:         "Rise from the Grave",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCardInGraveyard("target creature card from a graveyard", effects.Creature()),
		// #7071: the pick is reanimated, whoever owns the graveyard.
		Purpose: effects.ForTargets(effects.Reanimates(0)),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			ids := effects.LegalTargetCardIDs(ctx)
			if len(ids) == 0 {
				return nil
			}
			return effects.ReturnFromGraveyardTogether{Targets: ids, Controller: item.Controller, ThenTail: riseFromTheGraveZombie}.Apply(ctx)
		},
	})
}

// riseFromTheGraveZombie is "That creature is a black Zombie in addition to its
// other colors and types", pinned to the object that entered. An on-disk key:
// never renamed, never reused.
var riseFromTheGraveZombie = effects.TogetherTail("then/old-c007-rise-from-the-grave-black-zombie",
	func(ctx *effects.Context, entered []uuid.UUID, _ int) error {
		for _, id := range entered {
			if err := (effects.ScopedEffectFor{
				Target:   id,
				Mods:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtypes("Zombie")...), game.AddColorsMod(ctx.TextColors("B")...)},
				Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
				Label:    "Rise from the Grave — a black Zombie in addition to its other colors and types",
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
