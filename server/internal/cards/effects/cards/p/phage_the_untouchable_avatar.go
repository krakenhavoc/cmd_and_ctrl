package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phage the Untouchable Avatar — Vanguard (MTGO Vanguard, hand +0, life -5):
//
//	"Pay 1 life: Until end of turn, whenever a creature deals combat damage
//	 to you, destroy that creature.
//	 Pay 1 life: Until end of turn, whenever target creature you control
//	 deals combat damage to a creature, destroy the damaged creature."
//
// Two activated abilities of a vanguard, activated from its owner's command
// zone (CR 902.7, ADR 0232), each setting up a repeating delayed trigger for
// the turn (CR 603.7b) controlled by its owner (CR 603.7d). The first fires
// for every creature, whoever controls it, that deals combat damage to its
// owner, and destroys that creature if it is still the object that dealt the
// damage (CR 603.7c). The second is bound to the creature chosen as the
// ability goes on the stack (CR 601.2c via 602.2b), as the object it is
// then; it fires for each creature that creature deals combat damage to (a
// double strike's two hits are two triggers) and destroys the damaged
// creature. The life is paid as a cost. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6569e4d8-067b-4639-8388-cd9dc11be857",
		Name:         "Phage the Untouchable Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Pay 1 life: Until end of turn, whenever a creature deals combat damage to you, destroy that creature.",
				Zones:   effects.VanguardZone,
				Cost:    effects.PayLife(1),
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Effect:  phageAvatarWatchYou,
			},
			{
				Label:   "Pay 1 life: Until end of turn, whenever target creature you control deals combat damage to a creature, destroy the damaged creature.",
				Zones:   effects.VanguardZone,
				Cost:    effects.PayLife(1),
				Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
				Effect:  phageAvatarWatchTarget,
			},
		},
	})
}

var (
	// "Whenever a creature deals combat damage to you": the creature, as
	// the object that dealt it.
	phageAvatarCreatureHitsYou = game.DelayedEachCondition("damage/phage-avatar-creature-combat-to-you",
		func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, _ game.EffectParams) []uuid.UUID {
			if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Amount <= 0 || ev.Target != dt.Controller || ev.Source == uuid.Nil {
				return nil
			}
			if c, ok := g.LookupCardForEffect(ev.Source); !ok || !c.IsCreature() {
				return nil
			}
			return []uuid.UUID{ev.Source}
		})

	// "Whenever target creature you control deals combat damage to a
	// creature": the damaged creature, when the damage came from the bound
	// object.
	phageAvatarTargetHitsACreature = game.DelayedEachCondition("damage/phage-avatar-target-combat-to-creature",
		func(ev game.Event, _ *game.DelayedTrigger, g *game.Game, p game.EffectParams) []uuid.UUID {
			if ev.Kind != game.EventDealDamage || !ev.Combat || ev.Source == uuid.Nil || p.Object.ID == uuid.Nil || ev.Source != p.Object.ID {
				return nil
			}
			if ref, ok := g.PermanentRefForEffect(ev.Source); !ok || ref.Epoch != p.Object.Epoch {
				return nil
			}
			c, ok := effects.B28CreatureWasDealtDamage(ev, g)
			if !ok {
				return nil
			}
			return []uuid.UUID{c.InstanceID}
		})
)

func phageAvatarWatchYou(g *game.Game, item *game.StackItem) error {
	return effects.DelayedOnEvent{
		Label:     "Phage the Untouchable Avatar — destroy that creature",
		On:        []game.EventKind{game.EventDealDamage},
		Condition: phageAvatarCreatureHitsYou,
		Body:      effects.DestroyThePayloadPermanentBody,
		Repeats:   true,
	}.Apply(effects.NewContext(g, item))
}

func phageAvatarWatchTarget(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		c, ok := effects.BattlefieldCardForEffect(g, t.ID)
		if !ok {
			continue
		}
		return effects.DelayedOnEvent{
			Label:      "Phage the Untouchable Avatar — destroy the damaged creature",
			On:         []game.EventKind{game.EventDealDamage},
			Condition:  phageAvatarTargetHitsACreature,
			CondParams: game.EffectParams{Object: game.ObjectRef{ID: t.ID, Epoch: c.ObjectEpoch}},
			Body:       effects.DestroyThePayloadPermanentBody,
			Repeats:    true,
		}.Apply(ctx)
	}
	return nil
}
