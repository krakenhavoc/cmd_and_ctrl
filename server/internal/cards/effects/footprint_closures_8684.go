package effects

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8684.go — "deals damage equal to its power to each
// opponent" from a source that died, and from the trigger's subject, as Do
// steps that declare their footprint (#8684, the trig95 audit).

// ItDiedDealsDamageEqualToItsPowerToEachOpponent is "When this creature
// dies, it deals damage equal to its power to each opponent" (Heartfire
// Hero, Flaming Tyrannosaurus): the source, as it last existed on the
// battlefield (CR 608.2h), deals damage equal to that power to each
// opponent as one damage instance. A power of zero or less deals none.
//
// Its footprint is game.FootprintDamageEachOpponent with
// AmountFromDepartedSourcePower: the power is frozen, so nothing another
// item does can change it.
type ItDiedDealsDamageEqualToItsPowerToEachOpponent struct{}

func (ItDiedDealsDamageEqualToItsPowerToEachOpponent) Apply(ctx *Context) error {
	info, ok := ctx.TriggeringPermanent()
	if !ok || info.Power <= 0 {
		return nil
	}
	return OriginOfThorDealToEachOpponent(ctx, ctx.Item.SourceCardID, info.Power)
}

func (ItDiedDealsDamageEqualToItsPowerToEachOpponent) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageEachOpponent, AmountFromDepartedSourcePower: true}, true
}

// TheSubjectDealsDamageEqualToItsPowerToEachOpponent is "it [that
// creature] deals damage equal to its power to each opponent", where the
// creature is the one the triggering event names (Champion of the Path's
// entering Elemental, Pyrotechnic Performer's creature turned face up).
// With a triggering object, it is read as that object is now or as it last
// existed (CR 608.2h), and deals nothing unless it is a creature; without
// one, the creature's power now or as it last existed. One damage instance
// to each opponent; a power of zero or less deals none.
//
// Its footprint is game.FootprintDamageEachOpponent with
// SubjectDealsByPower: the check reads the creature and its
// characteristics, so a pump or a counter on it in the same batch still
// asks.
type TheSubjectDealsDamageEqualToItsPowerToEachOpponent struct{}

func (TheSubjectDealsDamageEqualToItsPowerToEachOpponent) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	creature := ctx.Item.Trigger.Event.CardID
	var power int
	if ctx.Item.Trigger.Object != nil {
		info, ok := ctx.TriggeringPermanent()
		if !ok || !slices.Contains(info.Characteristic.Types, "Creature") {
			return nil
		}
		power = info.Power
	} else {
		power = PowerNowOrLastKnown(ctx.Game, creature)
	}
	if power <= 0 {
		return nil
	}
	return OriginOfThorDealToEachOpponent(ctx, creature, power)
}

func (TheSubjectDealsDamageEqualToItsPowerToEachOpponent) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageEachOpponent, SubjectDealsByPower: true}, true
}
