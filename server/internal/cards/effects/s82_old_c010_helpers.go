package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c010_helpers.go — shared bodies of the S82 older-set gap batch c010.

// TrialBounceBlockersAndBlocked is Trial's "return all creatures blocking or
// blocked by target creature to their owner's hand" (CR 509.1): the creatures
// blocking the target when it attacks, and the attacker the target blocks.
// The set is read as the spell resolves (CR 608.2h); the target stays.
func TrialBounceBlockersAndBlocked(item *game.StackItem, ctx *Context) error {
	id, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	target, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.InstanceID == id || !c.IsCreature() {
			continue
		}
		if c.IsBlockingAttacker(id) || target.IsBlockingAttacker(c.InstanceID) {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, c := range ids {
		if err := (BounceToHand{Target: c}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// ThresholdEntersTrigger is a creature's "Threshold — As long as there are
// seven or more cards in your graveyard, this creature has 'When this
// creature enters, …'": the enters ability exists only if the graveyard
// held seven cards as the creature entered (CR 603.2, the ability is read as
// the creature is on the battlefield), and once triggered it resolves
// whatever the graveyard holds then (no intervening-if recheck, CR 603.4).
func ThresholdEntersTrigger(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventETB, AllOf(Self, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return FraThresholdMet(g, source.Controller)
	}), label, effect)
}

// itoaC010 is strconv.Itoa for Wild Pair's prompt banner.
func ItoaC010(n int) string { return strconv.Itoa(n) }
