package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Toe-Breaking Helmet — Artifact — Equipment {1} (Unknown Event, S82 gap7
// f079, #6479):
//
//	"Equipped creature gets +1/+1.
//	 {2}, {T}, Sacrifice Toe-Breaking Helmet: Put two -1/-1 counters on target
//	 creature. Activate only as a sorcery.
//	 Equip {1}"
//
// Bonesplitter's Equipment shape with Abzan Monument's sorcery-speed
// tap-and-sacrifice ability. The helmet need not be attached to use it, and
// the sacrifice is a cost, so the counters land even once it has gone. Note
// the {T} cost: a noncreature artifact has no summoning sickness (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fd254cdd-746b-4b03-ac82-76b6d8525470",
		Name:         "Toe-Breaking Helmet",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(1, 1)},
		Activated: []effects.ActivatedAbility{
			{
				Label:        "{2}, {T}, Sacrifice Toe-Breaking Helmet: Put two -1/-1 counters on target creature. Activate only as a sorcery.",
				Cost:         effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
				Targets:      effects.TargetCreature("target creature"),
				SorcerySpeed: true,
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range item.Targets {
						if t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
							continue
						}
						return effects.AddCounter{Target: t.ID, Kind: game.CounterMinusOne, N: 2}.Apply(ctx)
					}
					return nil
				},
			},
			effects.EquipAbility("{1}"),
		},
	})
}
