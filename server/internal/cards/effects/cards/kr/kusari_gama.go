package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kusari-Gama — Artifact — Equipment {3} (Champions of Kamigawa, #5603):
//
//	"Equipped creature has "{2}: This creature gets +1/+0 until end of turn."
//	 Whenever equipped creature deals damage to a blocking creature, this
//	 Equipment deals that much damage to each other creature defending player
//	 controls.
//	 Equip {3}"
//
// The pump is an ADR 0093 grant (Sorcerer's Wand's shape): the ability is the
// equipped creature's own, so the +1/+0 is the creature's. The trigger is the
// Equipment's own, on any damage (combat or not) the equipped creature deals
// to a creature that is blocking as it is dealt; the damage that "much" is
// the amount dealt, after prevention. The Equipment is the source of the
// second batch of damage, to each creature the defending player controls
// other than the blocking creature that was hit, the set fixed as it resolves
// (CR 608.2). The defending player is the one the equipped creature attacked,
// or, if its attack is no longer on record (it died to the same damage), the
// blocking creature's controller.
//
// No simplification.
func init() {
	const grant = "kusari-gama/pump"
	const text = "{2}: This creature gets +1/+0 until end of turn."
	const label = "Kusari-Gama — this Equipment deals that much damage to each other creature defending player controls"
	effects.Register(effects.Spec{
		OracleID:     "b5585eb5-4df3-4ae2-8c39-a8e7a9706dc2",
		Name:         "Kusari-Gama",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label: text,
				// passaudit9 (#7277): the body, so smart auto-pass reads a pump that
				// raises only this creature's power (#7194).
				Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 1}},
				Cost:    effects.ManaCost("{2}"),
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 0, "Kusari-Gama — +1/+0 until end of turn"),
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
		Triggered: []game.TriggeredAbility{{
			NotHostTrigger: true, // damage to a creature (#7669)
			Watches:        []game.EventKind{game.EventDealDamage},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventDealDamage || ev.Amount <= 0 || !source.IsAttachedTo(ev.Source) {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.Target)
				return ok && c.IsCreature() && c.BlockingTarget != uuid.Nil
			},
			Key: label,
			Effect: func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil {
					return nil
				}
				ev := item.Trigger.Event
				defender := uuid.Nil
				if attacker, ok := g.LookupCardForEffect(ev.Source); ok {
					defender = effects.DefendingPlayerOfAttacker(g, attacker)
				}
				if defender == uuid.Nil {
					if blocker, ok := g.LookupCardForEffect(ev.Target); ok {
						defender = blocker.Controller
					}
				}
				if defender == uuid.Nil {
					return nil
				}
				var ids []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == defender && c.IsCreature() && c.InstanceID != ev.Target {
						ids = append(ids, c.InstanceID)
					}
				}
				ctx := effects.NewContext(g, item)
				return g.DamageInstanceForEffect(func() error {
					for _, id := range ids {
						if err := (effects.DealDamage{Source: item.SourceCardID, Target: id, Amount: ev.Amount}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				})
			},
		}},
		Activated: []effects.ActivatedAbility{effects.EquipAbility("{3}")},
	})
}
