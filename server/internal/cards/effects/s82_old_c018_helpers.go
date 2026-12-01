package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_c018_helpers.go — shared shapes of the GAP4 batch c018 cards
// (#5569, #5573, #5574). A file of its own, so concurrent batches never
// collide.

// UpkeepThatPlayerSacrificesANonSubtype is "At the beginning of each player's
// upkeep, that player sacrifices a non-<subtype> creature of their choice"
// (Call to the Grave; Ruthless Winnower's shape): it fires on every player's
// upkeep, and that player picks among the non-<subtype> creatures they
// control, read through the layered view. A creature that can't be sacrificed
// is not offered; with none nothing happens.
func UpkeepThatPlayerSacrificesANonSubtype(name, subtype string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		player := ctx.Trigger().Event.Actor
		sub := ctx.TextSubtype(subtype)
		var candidates []uuid.UUID
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == player && c.IsCreature() && !c.HasSubtype(sub) && !g.CantBeSacrificedForEffect(c.InstanceID) {
				candidates = append(candidates, c.InstanceID)
			}
		}
		if len(candidates) == 0 {
			return nil
		}
		return SacrificeChoice{
			Player:     player,
			Candidates: candidates,
			Question:   name + " — sacrifice a non-" + subtype + " creature",
		}.Apply(ctx)
	}
}

// GainControlOfTargetForAsLongAsYouControlThis is "gain control of target
// <thing> for as long as you control this creature" as an enters trigger's
// effect (Master Thief; Mind Flayer's shape): the duration is CR 611.2b's
// "as long as you control the source", so the permanent goes home when the
// source leaves AND when somebody else takes the source. A source that has
// already left or changed hands by resolution takes nothing, since the effect
// would never begin. The target is the trigger's first legal one.
func GainControlOfTargetForAsLongAsYouControlThis(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id, ok := B16FirstLegalTargetCard(ctx)
		if !ok {
			return nil
		}
		d, ok := DurationWhileYouControlSource(ctx, item.SourceCardID, item.Controller)
		if !ok {
			return nil
		}
		return GainControl{
			Target:     id,
			Controller: item.Controller,
			Duration:   d,
			Label:      name + " — control for as long as you control " + name,
		}.Apply(ctx)
	}
}

// ThatPlayerAddsAtTheirFirstMain is "At the beginning of each player's first
// main phase, that player adds <mana>" (Magus of the Vineyard): the mana goes
// to the player whose phase it is, read off the event (CR 106.4), and empties
// at the end of the phase as all mana does.
func ThatPlayerAddsAtTheirFirstMain(mana string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		player := TriggeringActor(item)
		if player == uuid.Nil || g.PlayerByIDForEffect(player) == nil {
			return nil
		}
		return g.AddManaForEffect(player, item.SourceCardID, mana)
	}
}

// EachUpkeepThatPlayerMillsTheirHandSize is "At the beginning of each
// player's upkeep, that player mills X cards, where X is the number of cards
// in their hand" (Dreamborn Muse): X is read as the trigger resolves, from the
// hand of the player whose upkeep it is.
func EachUpkeepThatPlayerMillsTheirHandSize(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.Actor == uuid.Nil {
		return nil
	}
	player := item.Trigger.Event.Actor
	p := g.PlayerByIDForEffect(player)
	if p == nil || p.Hand == nil {
		return nil
	}
	return MillCards{Player: player, N: p.Hand.Size()}.Apply(NewContext(g, item))
}
