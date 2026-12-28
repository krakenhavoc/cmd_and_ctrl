package cardsh

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Holy Frazzle-Cannon — Artifact — Equipment, the BACK FACE of Invasion
// of New Capenna (face 1):
//
//	"Whenever equipped creature attacks, put a +1/+1 counter on that
//	 creature and each other creature you control that shares a creature
//	 type with it.
//	 Equip {1}"
//
// Registered under "<oracle_id>#1". The attacker is the one the
// trigger saw; the creatures that share a type with it are read as the
// trigger resolves, a changeling sharing with every creature that has a
// type (CR 702.73a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     effects.InvasionOfNewCapennaOracleID + "#1",
		Name:         "Holy Frazzle-Cannon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttachedCreatureAttacked(ev, source)
			}, "Holy Frazzle-Cannon — put a +1/+1 counter on that creature and each other creature you control that shares a creature type with it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					attacker := item.Trigger.Event.CardID
					// The creature types are the attacker's, as it last had
					// them once it has left. Its card back as a new object is
					// one of the "other" creatures (CR 400.7, 608.2h).
					here := ctx.TriggerSubjectHere(attacker)
					it, ok := ctx.TriggerSubjectInfo()
					if !ok {
						return nil
					}
					if err := (effects.AddCounter{Target: attacker, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
						return err
					}
					for _, c := range g.BattlefieldCardsForEffect() {
						c := c
						if (here && c.InstanceID == attacker) || c.Controller != item.Controller || !c.IsCreature() ||
							!holyFrazzleCannonSharesType(it, &c) {
							continue
						}
						if err := (effects.AddCounter{Target: c.InstanceID, Kind: game.CounterPlusOne, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
		},
		Activated: []effects.ActivatedAbility{
			effects.EquipAbility("{1}"),
		},
	})
}

// holyFrazzleCannonSharesType reports whether c shares a creature type with
// the attacker as `it` reads it, a permanent that is every creature type
// sharing with any creature that has one (CR 702.73a).
func holyFrazzleCannonSharesType(it game.PermanentInfo, c *game.Card) bool {
	if it.Characteristic.AllCreatureTypes {
		return game.HasAllCreatureTypes(c) || slices.ContainsFunc(c.Effective().Subtypes, game.IsCreatureType)
	}
	return slices.ContainsFunc(it.Characteristic.Subtypes, func(t string) bool {
		return game.IsCreatureType(t) && c.HasSubtype(t)
	})
}
