package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldB881BandsLandSpec is a Legends "<colour> legendary creatures you control
// have 'bands with other legendary creatures.'" land (Cathedral of Serra,
// Mountain Stronghold, Adventurers' Guildhouse, Unholy Citadel, Seafarer's
// Quay; S82 OLD, #5639): a layer-6 grant of the bands-with-other token
// (CR 702.22c) to the controller's creatures of that colour that are
// legendary, read from current colours and supertypes.
func OldB881BandsLandSpec(oracleID, name, color string) Spec {
	word := game.ColorName(color)
	label := word + " legendary creatures you control have \"bands with other legendary creatures.\""
	grant := B16GrantKeywords(func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.Controller == source.Controller &&
			target.IsLegendary() && target.HasColor(source.TextColor(color))
	}, game.BandsWithOtherLegendary)
	grant.Label = label
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		Static:       []game.StaticAbility{grant},
	}
}

// OldB881DuringAnyUpkeep is "Activate only during any upkeep step"
// (Tolaria): the step is the upkeep of whichever player's turn it is.
func OldB881DuringAnyUpkeep() ActivationCondition {
	return func(g *game.Game, _, _ uuid.UUID) bool {
		return g.Turn.Step == game.StepUpkeep
	}
}

// OldB881TargetLosesBanding is "Target creature loses banding and all 'bands
// with other' abilities until end of turn" (Tolaria): losing banding takes
// every bands-with-other ability with it (CR 702.22b).
func OldB881TargetLosesBanding(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id := FirstLegalBattlefieldTarget(ctx)
		if id == uuid.Nil {
			return nil
		}
		return UntilEndOfTurn(ctx, id, nil, label, game.RemoveKeywordsMod(game.KeywordBanding))
	}
}

// oldB881UpkeepDestroy is the decline of "destroy this creature unless you
// pay {1}": the creature is destroyed (CR 701.8; it may be regenerated).
// Keyed; an on-disk identity.
var oldB881UpkeepDestroy = PayUnlessElse("pay-unless/old-b881-upkeep-destroy", func(ctx *Context, r game.PayUnlessAnswer) error {
	if r.Source == uuid.Nil {
		return nil
	}
	return DestroyTarget{Target: r.Source}.Apply(ctx)
})

// OldB881UpkeepDestroyUnlessPay is "At the beginning of your upkeep, destroy
// this creature unless you pay <cost>" as a granted ability (The Tabernacle
// at Pendrell Vale): the creature is the trigger's source (ADR 0093), its
// controller is asked as it resolves.
func OldB881UpkeepDestroyUnlessPay(name, cost string) game.TriggeredAbility {
	return AtYourUpkeep("At the beginning of your upkeep, destroy this creature unless you pay "+cost, func(g *game.Game, item *game.StackItem) error {
		if !OnBattlefield(g, item.SourceCardID) {
			return nil
		}
		return UpkeepPayUnless{
			Chooser:  item.Controller,
			Cost:     cost,
			Question: name + " — pay " + cost + " or destroy it?",
			Else:     oldB881UpkeepDestroy,
		}.Apply(NewContext(g, item))
	})
}
