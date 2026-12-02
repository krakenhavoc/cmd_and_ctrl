package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trap Digger — Creature — Human Soldier {3}{W}, 1/3 (Scourge, S82 gap batch
// d030, #5608):
//
//	"{2}{W}, {T}: Put a trap counter on target land you control.
//	 Sacrifice a land with a trap counter on it: This creature deals 3 damage to
//	 target attacking creature without flying."
//
// The second ability's cost is the sacrifice of one land that carries a trap
// counter (CR 118.3, 701.21a), chosen as the ability is activated; it has no
// mana or tap in it, so it can be activated whenever its controller has
// priority. The 3 damage is dealt by this creature (CR 609.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91857f68-4b0e-4fdf-8782-74324b496648",
		Name:         "Trap Digger",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{2}{W}, {T}: Put a trap counter on target land you control.",
				Cost:    effects.Plus(effects.ManaCost("{2}{W}"), effects.TapCost()),
				Targets: effects.TargetPermanent("target land you control", effects.And(effects.Land(), effects.YouControl())),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					return effects.AddCounter{Target: id, Kind: "trap", N: 1}.Apply(ctx)
				},
			},
			{
				Label: "Sacrifice a land with a trap counter on it: This creature deals 3 damage to target attacking creature without flying.",
				Cost: effects.SacrificeN(1, "a land with a trap counter on it", effects.Land(),
					func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return effects.HasCounterOfKind(c, "trap") }),
				Targets: effects.TargetCreature("target attacking creature without flying", effects.And(effects.IsAttackingCreature(), effects.WithoutKeyword("flying"))),
				Purpose: effects.ForTargets(effects.DamageToTarget(0, 3)),
				Effect:  effects.SourceDealsDamageToTheTarget(3),
			},
		},
	})
}
