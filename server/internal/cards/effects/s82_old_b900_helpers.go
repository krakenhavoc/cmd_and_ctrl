package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b900_helpers.go — shared shapes of Limited Edition Alpha batch 900
// (S82 OLD, #5642): damage.

// OldB900LandEntersDamageItsController is "Whenever a land enters, this
// <permanent> deals N damage to that land's controller" (Ankh of Mishra): the
// controller is read as the trigger is built, so a land that has since left
// or changed hands is still attributed correctly.
func OldB900LandEntersDamageItsController(name string, n int) game.TriggeredAbility {
	label := name + " — damage to that land's controller"
	return game.TriggeredAbility{
		Watches: []game.EventKind{game.EventETB},
		AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
			_, ok := B39LandEnteredController(ev, g)
			return ok
		},
		Key: label,
		Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
			item := game.NewTriggeredItem(source, label)
			item.Params.Player, _ = B39LandEnteredController(ev, g)
			return item
		},
		Effect: func(g *game.Game, item *game.StackItem) error {
			return DealDamage{Source: item.SourceCardID, Target: item.Params.Player, Amount: n}.Apply(NewContext(g, item))
		},
	}
}

// OldB900EachPlayersUpkeepDamage is "At the beginning of each player's upkeep,
// this <permanent> deals N damage to that player" (Copper Tablet).
func OldB900EachPlayersUpkeepDamage(name string, n int) game.TriggeredAbility {
	return OldB900EachPlayersUpkeepDamageFor(name, func(*game.Game, uuid.UUID) int { return n })
}

// OldB900EachPlayersUpkeepDamageFor is the same trigger with the amount read
// as it resolves, from the game and the player whose upkeep it is (Power
// Surge). An amount of zero or less deals nothing (CR 107.1b).
func OldB900EachPlayersUpkeepDamageFor(name string, amount func(g *game.Game, player uuid.UUID) int) game.TriggeredAbility {
	return On(game.EventBeginUpkeep,
		func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.Actor != uuid.Nil
		},
		name+" — damage to that player",
		func(g *game.Game, item *game.StackItem) error {
			p := TriggeringActor(item)
			if p == uuid.Nil {
				return nil
			}
			n := amount(g, p)
			if n <= 0 {
				return nil
			}
			return DealDamage{Source: item.SourceCardID, Target: p, Amount: n}.Apply(NewContext(g, item))
		})
}

// VolcanicEruptionResolve is Volcanic Eruption: destroy the X target
// Mountains still legal as one simultaneous event, then the spell deals
// damage to each creature and each player equal to the number of Mountains
// put into a graveyard this way (CR 701.8a).
func VolcanicEruptionResolve(_ *game.StackItem, ctx *Context) error {
	var ids []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard || ctx.IsNewSourceObject(t.ID) {
			continue
		}
		dup := false
		for _, id := range ids {
			dup = dup || id == t.ID
		}
		if !dup {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	n := ctx.Game.DestroyPermanentsForEffect(ids)
	if n <= 0 {
		return nil
	}
	return B23DamageEachCreatureAndEachPlayer(ctx, n)
}

// IllusionaryMaskResolve is Illusionary Mask's {X} ability (#6219): the
// creature cards in hand the mana spent on X could pay, offered as a free
// face-down cast.
func IllusionaryMaskResolve(g *game.Game, item *game.StackItem) error {
	cands := g.MaskCandidatesForEffect(item.Controller, item.Paid.Mana)
	g.OfferMaskCastForEffect(item.Controller, item.SourceCardID, "Illusionary Mask", cands)
	return nil
}
