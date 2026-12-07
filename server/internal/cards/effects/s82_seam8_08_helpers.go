package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_08_helpers.go — seam S8-08 (#6479): triggers and effects
// whose targets or picks are made by a player other than the ability's
// controller. The engine half of "its controller chooses" on a trigger is
// game.TargetSpec.ChosenByTriggerActor (OfThatPlayersChoice); this file
// holds the shapes the S8-08 cards share.

// ACreatureOfTypeDied is "whenever a <subtype> dies": any player's creature
// that had the subtype as it last existed on the battlefield (CR 603.10a), a
// changeling included. The word is read from the source's text (CR 612.2).
// Jace's Capenna's "Whenever an Angel dies".
func ACreatureOfTypeDied(subtype string) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		dead, ok := DiedCreature(ev, g)
		return ok && LeftAsSubtype(ev, dead, source.TextSubtype(subtype))
	}
}

// ThatCreaturesControllerMayHaveItDealDamage is "Whenever a creature enters,
// that creature's controller may have it deal damage equal to its power to
// any target of their choice" (Pandemonium; Immersturm's first ability). The
// ability is the source's controller's, but the entering creature's
// controller chooses the "any target" (OfThatPlayersChoice, read off the
// trigger's snapshot of the creature, CR 603.3d) and is asked whether to have
// it deal the damage. The creature is the source and the damage equals its
// power as the ability resolves (its last-known power if it has left, CR
// 608.2h); a target that is no longer legal makes the ability do nothing
// (CR 608.2b).
func ThatCreaturesControllerMayHaveItDealDamage(name string) game.TriggeredAbility {
	return Targeting(
		On(game.EventETB, S82OldD041ACreatureEntered, name+" — that creature's controller may have it deal damage equal to its power to any target of their choice",
			func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || item.Trigger.Object == nil {
					return nil
				}
				chooser := item.Trigger.Object.Controller
				if chooser == uuid.Nil || g.PlayerByIDForEffect(chooser) == nil {
					return nil
				}
				return MayChoice{
					Player:   chooser,
					Question: name + " — have that creature deal damage equal to its power to the target?",
					Then:     thatCreatureDealsDamageEqualToItsPower,
				}.Apply(NewContext(g, item))
			}),
		OfThatPlayersChoice(TargetAny()),
	)
}

// thatCreatureDealsDamageEqualToItsPower is the "yes": the creature deals
// damage equal to its power to the chosen target, if still legal. An on-disk
// key (first registered by Pandemonium): never renamed, never reused.
var thatCreatureDealsDamageEqualToItsPower = MayYes("confirm/pandemonium-damage", func(ctx *Context, _ game.ConfirmAnswer) error {
	creature, ok := ctx.TriggeringPermanent()
	if !ok || ctx.Trigger().Object == nil {
		return nil
	}
	ref := ctx.Trigger().Object.Ref()
	for _, t := range ctx.LegalTargets() {
		return DealDamage{SourceObject: &ref, Target: t.ID, Amount: creature.Power}.Apply(ctx)
	}
	return nil
})

// DivideTriggerObjectPower is "a number of … equal to its power", where "it"
// is the object the triggering event is about: the creature that died, for
// Grand Ossuary (seam S8-08). Read as the trigger is put on the stack (CR
// 603.3d, 601.2d) from the creature as it last existed on the battlefield,
// counters and continuous effects included (CR 608.2h); a power below zero
// divides nothing (CR 107.1b).
var DivideTriggerObjectPower = game.RegisterDivideAmount("s8-08/trigger-object-power",
	func(g *game.Game, a game.DivideAmountArgs) game.DivideSpec {
		if a.TriggerObject == nil {
			return game.DivideSpec{}
		}
		info, ok := g.PermanentForEffect(a.TriggerObject.Ref())
		if !ok || info.Power < 0 {
			return game.DivideSpec{}
		}
		return game.DivideSpec{Total: info.Power}
	})

// AnyCreatureDied is "whenever a creature dies": any player's creature, as
// it last existed on the battlefield (CR 603.10a). Grand Ossuary's watch.
func AnyCreatureDied(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	_, ok := DiedCreature(ev, g)
	return ok
}

// EachPlayerReturnsAllCreatureCardsFromTheirGraveyard is "each player returns
// all creature cards from their graveyard to the battlefield" (Twilight's
// Call's sentence, on Orzhova's planeswalk-away trigger): one simultaneous
// event, each card under its owner's control.
func EachPlayerReturnsAllCreatureCardsFromTheirGraveyard(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, p := range ApnapPlayers(g) {
		ids = append(ids, GraveyardCardIDs(ctx, p, game.Card.IsCreature)...)
	}
	return ReturnFromGraveyardTogether{Targets: ids}.Apply(ctx)
}

// ThatPlayerCopiesIt is "whenever a player casts a spell, that player copies
// it. The player may choose new targets for the copy" (Izzet Steam Maze): the
// copy is created and controlled by the spell's caster, not by the ability's
// controller (CR 707.10), and the caster is asked about new targets (CR
// 707.10c). The spell is named, not targeted, so a spell already gone is
// copied from last-known information (CR 608.2h).
func ThatPlayerCopiesIt(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	spell := item.Trigger.Event.CardID
	caster := item.Trigger.Event.Actor
	if s := g.StackItemForEffect(spell); s != nil {
		caster = s.Controller
	}
	if spell == uuid.Nil || caster == uuid.Nil {
		return nil
	}
	return CopySpell{StackID: spell, Controller: caster, ChooseNewTargets: true, FromLastKnown: true}.Apply(NewContext(g, item))
}

// DealtCombatDamageToAPlayerThisCombat is "that dealt combat damage to a
// player this combat" (Glen Elendra): the creature, as the object it is now
// (CR 400.7), dealt combat damage to a player in the combat phase in
// progress.
func DealtCombatDamageToAPlayerThisCombat() CardPredicate {
	return func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		return len(g.PlayersDealtCombatDamageThisCombatForEffect(c.InstanceID)) > 0
	}
}

// ControlledByThePlayerItDamagedThisCombat is "… that player controls", where
// that player is the one the creature picked for clause `slot` dealt combat
// damage to this combat (game.TargetControlledByPlayerTargetDamagedThisCombat).
func ControlledByThePlayerItDamagedThisCombat(slot int, spec *game.TargetSpec) *game.TargetSpec {
	spec.Relation = &game.TargetRelation{Slot: slot, Kind: game.TargetControlledByPlayerTargetDamagedThisCombat}
	return spec
}
