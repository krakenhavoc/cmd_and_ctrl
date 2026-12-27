package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8657.go — triggered closures from #8657 (the trig94
// audit) as Do steps that declare their footprints. Each does what the
// closure it replaces did.

// SwitchEachTargetPTUntilEOT is "switch the power and toughness of each of
// any number of target creatures until end of turn" (Inversion Behemoth):
// SwitchEachTargetPT over the item's legal targets, a layer-7d record on
// each (CR 613.4d). Its footprint is game.FootprintSwitchTargetsPT, and the
// row needs a declared target clause.
type SwitchEachTargetPTUntilEOT struct {
	Label string
}

func (s SwitchEachTargetPTUntilEOT) Apply(ctx *Context) error {
	return SwitchEachTargetPT(ctx, s.Label)
}

func (s SwitchEachTargetPTUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintSwitchTargetsPT}, s.Label != ""
}

// TargetHasBasePTUntilEOT is "target creature has base power and toughness
// N/N until end of turn" (Octavia, Living Thesis's magecraft): a layer-7b
// record (CR 613.4b) on the first legal card target. Its footprint is
// game.FootprintBasePTTargets with N the toughness, and the row needs a
// declared target clause.
type TargetHasBasePTUntilEOT struct {
	Power, Toughness int
	Label            string
}

func (s TargetHasBasePTUntilEOT) Apply(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		return UntilEndOfTurn(ctx, t.ID, nil, s.Label, game.SetBasePTMods(s.Power, s.Toughness)...)
	}
	return nil
}

func (s TargetHasBasePTUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintBasePTTargets, N: s.Toughness}, s.Power >= 0 && s.Toughness > 0 && s.Label != ""
}

// ExileTheDeadCard is "exile it" on a "whenever a creature dies" row
// (Patron of the Vein): the card the triggering death names, exiled from
// its graveyard if it is in one. Its footprint is
// game.FootprintExileDeadCard.
type ExileTheDeadCard struct{}

func (ExileTheDeadCard) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil || ctx.Item.Trigger.Event.Kind != game.EventLTB {
		return nil
	}
	dead := ctx.Item.Trigger.Event.CardID
	if z := ctx.Game.FindCardZoneForEffect(dead); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return ExileTarget{Target: dead}.Apply(ctx)
}

func (ExileTheDeadCard) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintExileDeadCard}, true
}
