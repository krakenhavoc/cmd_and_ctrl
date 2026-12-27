package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sword of Fire and Ice and War and Peace — {6} Artifact — Equipment (Unknown
// Event, S82 gap7 f070, #6479):
//
//	"Equipped creature gets +4/+4 and has protection from white, blue, and red.
//	 Whenever equipped creature deals combat damage to an opponent, this
//	 Equipment deals 2 damage to any target and you draw a card. Then, it deals
//	 damage to defending player equal to the number of cards in their hand and
//	 you gain 1 life for each card in your hand.
//	 Equip {4}"
//
// Sword of Fire and Ice's trigger followed by Sword of War and Peace's, in one
// resolution: the hand counts are read after the draw ("then"). The defending
// player is the opponent the creature just dealt combat damage to.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "64bd0722-7123-43cf-b22d-0b4a385974e0",
		Name:         "Sword of Fire and Ice and War and Peace",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.PumpAttached(4, 4),
			effects.GrantToAttached("protection from white", "protection from blue", "protection from red"),
		},
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			DamageWatch: game.DamageWatch{CombatOnly: true},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AttachedCreatureDealtCombatDamageToPlayer(ev, source, g) && g.IsOpponent(source.Controller, ev.Target)
			},
			Targets: effects.TargetAny(),
			Purpose: effects.DamagingUntargetedPlayer(effects.ForTargets(effects.DamageToTarget(0, 2))),
			Key:     "Sword of Fire and Ice and War and Peace — 2 damage and a card, then damage to defending player equal to their hand and life equal to your hand",
			Effect:  swordOfFireAndIceAndWarAndPeaceResolve,
		}},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{4}")},
	})
}

func swordOfFireAndIceAndWarAndPeaceResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if err := g.DamageInstanceForEffect(func() error {
		for _, t := range ctx.LegalTargets() {
			if err := (effects.DealDamage{Target: t.ID, Amount: 2, Source: item.SourceCardID}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if err := (effects.DrawCards{Player: item.Controller, N: 1}).Apply(ctx); err != nil {
		return err
	}
	victim := item.Trigger.Event.Target
	damage, life := 0, 0
	if p := g.PlayerByIDForEffect(victim); p != nil && p.Hand != nil {
		damage = p.Hand.Size()
	}
	if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
		life = p.Hand.Size()
	}
	if damage > 0 {
		if err := (effects.DealDamage{Source: item.SourceCardID, Target: victim, Amount: damage}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.GainLife{Amount: life}.Apply(ctx)
}
