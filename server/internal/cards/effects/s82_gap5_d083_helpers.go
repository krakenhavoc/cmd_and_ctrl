package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap5_d083_helpers.go — shapes of gap batch d083 (#5595, S82).

// TargetPermanentOrSuspendedCard is "target permanent or suspended card"
// (Clockspinning, Fury Charm): a permanent on the battlefield, or a card in
// exile that has suspend and a time counter on it (CR 702.62b).
func TargetPermanentOrSuspendedCard() *game.TargetSpec {
	return &game.TargetSpec{
		Mode:  "any",
		Label: "target permanent or suspended card",
		Zones: []game.ZoneKind{game.ZoneBattlefield, game.ZoneExile},
		CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, zone game.ZoneKind) bool {
			if zone == game.ZoneBattlefield {
				return true
			}
			return zone == game.ZoneExile && game.CardHasSuspend(c) && c.Counters[game.CounterTime] > 0
		},
		Min: 1, Max: 1,
	}
}

// RemoveTwoTimeCountersFromTheModesTarget is "Remove two time counters from
// target permanent or suspended card" as a modal bullet's body (Fury Charm):
// this occurrence's own target while it is still legal (CR 608.2b). A target
// with fewer than two loses what it has (CR 122.1, "as many as possible").
func RemoveTwoTimeCountersFromTheModesTarget(_ *game.StackItem, ctx *Context, occ int) error {
	t, ok := ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	c, found := ctx.Game.LookupCardForEffect(t.ID)
	if !found {
		return nil
	}
	n := min(2, c.Counters[game.CounterTime])
	if n == 0 {
		return nil
	}
	return ctx.Game.AddCounterForEffect(t.ID, game.CounterTime, -n)
}

// UpkeepSacrificeThisCreatureUnlessYouPay is "At the beginning of your upkeep,
// sacrifice this creature unless you pay <cost>" as a granted ability (Magus of
// the Tabernacle): the creature is the trigger's source (ADR 0093) and its
// controller is asked as the ability resolves.
func UpkeepSacrificeThisCreatureUnlessYouPay(name, cost string) game.TriggeredAbility {
	return AtYourUpkeep("At the beginning of your upkeep, sacrifice this creature unless you pay "+cost, func(g *game.Game, item *game.StackItem) error {
		if !OnBattlefield(g, item.SourceCardID) {
			return nil
		}
		return UpkeepPayUnless{
			Chooser:  item.Controller,
			Cost:     cost,
			Question: name + " — pay " + cost + " or sacrifice this creature?",
			Else:     UpkeepSacrificeSource,
		}.Apply(NewContext(g, item))
	})
}
