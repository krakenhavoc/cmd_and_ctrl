package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Liara of the Flaming Fist — Legendary Creature — Human Soldier {R}{W},
// 2/2 (Alchemy Horizons: Baldur's Gate; S82 GAP7 batch f190, #6479):
//
//	"At the beginning of each combat, each creature you control gets +1/+1
//	 until end of turn if it has the same name as another creature you
//	 control or a creature card in your graveyard.
//	 {1}{R}{W}: Another target nontoken creature you control gains first
//	 strike and double team until end of turn. Activate only as a sorcery
//	 and only once."
//
// The combat trigger fixes its set as it resolves (CR 611.2c): each
// creature you control then that shares its effective name (CR 201.2) with
// another creature you control or a creature card in your graveyard. The
// grant is two keywords until end of turn on the target (layer 6); double
// team is the engine keyword (S7-15, game/double_team.go), so the
// creature's next attack this turn conjures a duplicate of its card (which
// has double team only if the card itself does) and both then perpetually
// lose double team, which ends the grant as well (a later layer-6
// removal). "Only once" is OnlyOnce (CR 602.5b), "only as a sorcery"
// SorcerySpeed.
//
// No simplification.
func init() {
	const name = "Liara of the Flaming Fist"
	effects.Register(effects.Spec{
		OracleID:     "8965647b-1032-4b82-825e-fcdaf2ba6f45",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfEachCombat(name+" — each creature you control that shares a name with another creature you control or a creature card in your graveyard gets +1/+1",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					var pumped []uuid.UUID
					for _, c := range ctx.Game.Battlefield.Cards {
						if c.IsCreature() && c.Controller == ctx.Controller() && effects.SharesANameWithAnotherCreatureOrGraveyardCreature(ctx.Game, c) {
							pumped = append(pumped, c.InstanceID)
						}
					}
					for _, id := range pumped {
						if err := (effects.BoostUntilEOT{Target: id, Power: 1, Toughness: 1, Label: name + " — +1/+1 until end of turn"}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{1}{R}{W}: Another target nontoken creature you control gains first strike and double team until end of turn. Activate only as a sorcery and only once.",
			Cost:         effects.ManaCost("{1}{R}{W}"),
			Targets:      effects.Another(effects.TargetCreature("another target nontoken creature you control", effects.YouControl(), effects.Not(effects.IsTokenPredicate()))),
			Purpose:      effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "first strike", game.KeywordDoubleTeam)),
			SorcerySpeed: true,
			OnlyOnce:     true,
			Effect:       liaraGrant,
		}},
	})
}

// liaraGrant gives the target first strike and double team until end of turn.
func liaraGrant(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id := effects.FirstLegalBattlefieldTarget(ctx)
	if id == uuid.Nil {
		return nil
	}
	return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"first strike", game.KeywordDoubleTeam}, Label: "Liara of the Flaming Fist — first strike and double team"}.Apply(ctx)
}
