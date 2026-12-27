package cardsr

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Remove Enchantments — Instant {W} (Legends, S82 OLD batch 876, #5639):
//
//	"Return to your hand all enchantments you both own and control, all Auras you own
//	 attached to permanents you control, and all Auras you own attached to attacking
//	 creatures your opponents control. Then destroy all other enchantments you control, all
//	 other Auras attached to permanents you control, and all other Auras attached to
//	 attacking creatures your opponents control."
//
// Two sweeps, the second over what the first left: the returned set is read first and
// each card goes to its owner's hand (it is the caster's, since the caster owns them); the
// destroy set is read after the return, so a permanent that was just returned is not
// destroyed and an Aura whose host went home is judged by where it is then (it is no
// longer attached to an attacking creature once the creature has left combat). Regeneration and
// indestructible apply to the destruction.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fa879d99-3d2b-4a9a-a17f-d5ac109f8f44",
		Name:         "Remove Enchantments",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(game.Purpose{Sweep: game.Sweep{Matches: game.SweepEnchantments, How: game.SweepDestroy, Partial: true}}, game.AnswerRemove),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			you := ctx.Controller()
			ret := oldB876RemoveEnchantmentsSet(ctx.Game, you, true, nil)
			for _, id := range ret {
				if err := (effects.BounceToHand{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			doomed := oldB876RemoveEnchantmentsSet(ctx.Game, you, false, ret)
			if len(doomed) == 0 {
				return nil
			}
			return effects.DestroyAllMatching{Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
				return slices.Contains(doomed, c.InstanceID)
			}}.Apply(ctx)
		},
	})
}

// oldB876RemoveEnchantmentsSet reads one of the two sweeps of Remove Enchantments as the
// battlefield is now: the permanents to return to hand (ownAndControl: the caster must own
// them too) or, with `except` the cards already dealt with, those to destroy.
func oldB876RemoveEnchantmentsSet(g *game.Game, you uuid.UUID, returning bool, except []uuid.UUID) []uuid.UUID {
	all := g.BattlefieldCardsForEffect()
	host := map[uuid.UUID]game.Card{}
	for _, c := range all {
		host[c.InstanceID] = c
	}
	var out []uuid.UUID
	for _, c := range all {
		if slices.Contains(except, c.InstanceID) {
			continue
		}
		isAura := c.HasSubtype("Aura")
		onYours, onAttacking := false, false
		if isAura && c.AttachedTo.ID != uuid.Nil {
			if h, ok := host[c.AttachedTo.ID]; ok {
				onYours = h.Controller == you
				onAttacking = h.IsCreature() && h.AttackingTarget != uuid.Nil && g.IsOpponent(you, h.Controller)
			}
		}
		var hit bool
		if returning {
			hit = (c.HasCardType("Enchantment") && c.Owner == you && c.Controller == you) ||
				(isAura && c.Owner == you && (onYours || onAttacking))
		} else {
			hit = (c.HasCardType("Enchantment") && c.Controller == you) || (isAura && (onYours || onAttacking))
		}
		if hit {
			out = append(out, c.InstanceID)
		}
	}
	return out
}
