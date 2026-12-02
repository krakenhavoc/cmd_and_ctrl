package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	rakdosRiteknifeGrant = "rakdos-riteknife/blood"
	rakdosRiteknifeBlood = "blood"
)

// Rakdos Riteknife — Artifact — Equipment {2} (Dissension, S82 gap batch d074,
// #5598):
//
//	"Equipped creature gets +1/+0 for each blood counter on this Equipment and
//	 has "{T}, Sacrifice a creature: Put a blood counter on Rakdos Riteknife."
//	 {B}{R}, Sacrifice this Equipment: Target player sacrifices a permanent of
//	 their choice for each blood counter on this Equipment.
//	 Equip {2}"
//
// The bonus is Malefic Scythe's live read of the Equipment's counters
// (PumpAttachedPer). The granted ability is Shuriken's shape: its cost taps the
// equipped creature and sacrifices a creature (itself included), and it puts the
// counter on the grantor, which must still be on the battlefield. The second
// ability sacrifices the Equipment as a cost, so the number of blood counters is
// read as it last existed (CR 608.2h, Magma Mine's SourcePermanent); with none, the target
// sacrifices nothing. The player chooses what to sacrifice, one permanent at a
// time.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "43a2bd01-3fce-4191-a08a-1e379c7770b0",
		Name:         "Rakdos Riteknife",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: rakdosRiteknifeGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}, Sacrifice a creature: Put a blood counter on Rakdos Riteknife.",
				Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
				Cost:    effects.Plus(effects.TapCost(), effects.SacrificeN(1, "a creature", effects.Creature())),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					knife := ctx.Grantor()
					if knife == uuid.Nil || !effects.OnBattlefield(g, knife) {
						return nil
					}
					return effects.AddCounter{Target: knife, Kind: rakdosRiteknifeBlood, N: 1}.Apply(ctx)
				},
			}},
			Text: "{T}, Sacrifice a creature: Put a blood counter on Rakdos Riteknife.",
		}},
		Static: []game.StaticAbility{
			effects.PumpAttachedPer(1, 0, func(_ *game.Game, source *game.Card) int {
				return source.Counters[rakdosRiteknifeBlood]
			}),
			effects.GrantAbilitiesToAttached(rakdosRiteknifeGrant),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{B}{R}, Sacrifice this Equipment: Target player sacrifices a permanent of their choice for each blood counter on this Equipment.",
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Cost:    effects.Plus(effects.ManaCost("{B}{R}"), effects.SacrificeThis()),
				Targets: effects.TargetPlayer("target player"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					player, ok := effects.FirstLegalPlayerTarget(ctx)
					if !ok {
						return nil
					}
					info, ok := ctx.SourcePermanent()
					if !ok || info.Counters[rakdosRiteknifeBlood] <= 0 {
						return nil
					}
					n := info.Counters[rakdosRiteknifeBlood]
					g.PlayerSacrificesNForEffect(item.SourceCardID, player, effects.SacrificeSpec("a permanent"),
						"Rakdos Riteknife — sacrifice a permanent", n)
					return nil
				},
			},
			effects.EquipAbility("{2}"),
		},
	})
}
