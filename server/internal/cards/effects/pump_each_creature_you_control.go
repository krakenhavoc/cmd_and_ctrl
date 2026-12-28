package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// PumpEachCreatureYouControl is "creatures you control get +P/+T until
// end of turn" in a triggered ability's effect (Canyon Jerboa's landfall,
// Wildfire Elemental, Zhao, Ruthless Admiral, #8757): every creature the
// item's controller controls as it resolves, locked in then (CR 611.2c).
// It resolves exactly as BoostUntilEOT with And(Creature(), YouControl())
// does.
//
// Its footprint is game.FootprintPumpEachCreature (ADR 0018's
// hundred and tenth amendment). A negative value has none: it can kill a
// creature, whose death the step does not describe.
type PumpEachCreatureYouControl struct {
	Power, Toughness int
	Label            string
	// Others leaves the item's source out: "other creatures you control"
	// (Rumbleweed, #9903). The footprint is the same: it declares the
	// source pumped too, which can only ask more.
	Others bool
}

func (s PumpEachCreatureYouControl) Apply(ctx *Context) error {
	match := And(Creature(), YouControl())
	if s.Others {
		match = And(match, OtherThan(ctx.Source()))
	}
	return BoostUntilEOT{
		Match:     match,
		Power:     s.Power,
		Toughness: s.Toughness,
		Label:     s.Label,
	}.Apply(ctx)
}

func (s PumpEachCreatureYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPumpEachCreature, N: s.Power}, s.Power >= 0 && s.Toughness >= 0 && s.Power+s.Toughness > 0
}
