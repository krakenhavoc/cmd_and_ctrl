package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lair of the Ashen Idol — Plane — Azgol (Planechase Anthology, S82 gap7, #6479):
//
//	"At the beginning of your upkeep, sacrifice a creature. If you can't,
//	 planeswalk.
//	 Whenever chaos ensues, any number of target players each create a 2/2 black
//	 Zombie creature token."
//
// A plane (ADR 0216 §6). The upkeep ability is the planar controller's: they
// choose a creature they control to sacrifice (a prompt; Eldrazi Monument's
// shape), and the keyed answer planeswalks if no creature was sacrificed, which
// covers having none and a sacrifice that was prevented (CR 701.17, CR 901.8).
// The chaos ability (CR 311.7) takes any number of target players, zero to all,
// chosen as it goes on the stack; each target still legal as it resolves makes
// one Zombie under its own control (CR 608.2b).
//
// No simplification.
func init() {
	const label = "Lair of the Ashen Idol — sacrifice a creature; if you can't, planeswalk"
	effects.Register(effects.Spec{
		OracleID:     "ac4fe2a2-76ff-49d9-b506-26a17b4bf892",
		Name:         "Lair of the Ashen Idol",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #8155: an edict on the upkeep's player, the planar controller.
			effects.TriggerEdictOf(game.EdictEventActor, effects.AtYourUpkeep(label,
				func(g *game.Game, item *game.StackItem) error {
					return g.PlayerSacrificesThenKeyedForEffect(item.SourceCardID, item.Controller,
						effects.SacrificeSpec("a creature", effects.Creature()),
						"Lair of the Ashen Idol — sacrifice a creature (if you can't, planeswalk)", 1,
						lairOfTheAshenIdolSacrificed, []uuid.UUID{item.Controller})
				})),
			effects.Targeting(effects.WheneverChaosEnsues("Lair of the Ashen Idol — any number of target players each create a 2/2 black Zombie creature token",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetPlayer {
							continue
						}
						if err := (effects.CreateToken{Controller: t.ID, Template: effects.TokenCard("2/2 black Zombie"), N: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
				effects.TargetPlayer("any number of target players").WithCount(0, 0)),
		},
	})
}

var lairOfTheAshenIdolSacrificed = game.RegisterPromptRunThen("prompt-run/lair-of-the-ashen-idol-sacrificed", func(g *game.Game, r game.RunDone) error {
	if len(r.Carry) == 0 {
		return nil
	}
	me := r.Carry[0]
	if len(r.Sacrifices().By(me)) > 0 {
		return nil
	}
	return g.PlaneswalkForEffect(me)
})
