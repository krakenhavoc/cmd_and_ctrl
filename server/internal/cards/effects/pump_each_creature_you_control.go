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
	// Subtype narrows it to the creatures of that type: "Human creatures
	// you control get +1/+0" (Riot Ringleader, #8852). The footprint
	// still declares every creature the controller controls pumped, which
	// can only ask more; the set that can grow is the subtype's.
	Subtype string
}

func (s PumpEachCreatureYouControl) Apply(ctx *Context) error {
	match := And(Creature(), YouControl())
	if s.Others {
		match = And(match, OtherThan(ctx.Source()))
	}
	if s.Subtype != "" {
		match = And(match, HasSubtype(s.Subtype))
	}
	return BoostUntilEOT{
		Match:     match,
		Power:     s.Power,
		Toughness: s.Toughness,
		Label:     s.Label,
	}.Apply(ctx)
}

func (s PumpEachCreatureYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPumpEachCreature, N: s.Power, Subtype: s.Subtype}, s.Power >= 0 && s.Toughness >= 0 && s.Power+s.Toughness > 0
}

// AttackingCreaturesGetUntilEOT is "attacking creatures get +P/+T until
// end of turn": every attacking creature, whoever controls it, the item's
// source included, locked in as the item resolves (CR 611.2c). Iroh,
// Firebending Instructor; Pianna, Nomad Captain; General Thunderbolt
// Ross's battalion (#8852). OtherAttackersGetUntilEOT leaves the source
// out.
//
// Its footprint is game.FootprintPumpEachCreature with Attacking. A
// negative value has none: it can kill a creature, whose death the step
// does not describe.
//
// WithKeyword narrows it to the attacking creatures with that keyword as
// it resolves: "attacking creatures with flying get +2/+0" (Kangee, Sky
// Warden), "all attacking creatures with flanking get +1/+1" (Telim'Tor,
// #8852). Flying gained or lost afterwards changes nothing (CR 611.2c).
type AttackingCreaturesGetUntilEOT struct {
	Power, Toughness int
	Label            string
	WithKeyword      string
}

func (s AttackingCreaturesGetUntilEOT) Apply(ctx *Context) error {
	match := AttackingCreature()
	if s.WithKeyword != "" {
		match = And(match, HasKeyword(s.WithKeyword))
	}
	return BoostUntilEOT{
		Match:     match,
		Power:     s.Power,
		Toughness: s.Toughness,
		Label:     s.Label,
	}.Apply(ctx)
}

func (s AttackingCreaturesGetUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPumpEachCreature, N: s.Power, Attacking: true, WithKeyword: s.WithKeyword}, s.Power >= 0 && s.Toughness >= 0 && s.Power+s.Toughness > 0
}

// LandCreaturesYouControlGetSourcePowerUntilEOT is "land creatures you
// control get +X/+X until end of turn, where X is this creature's power"
// (Jyoti, Moag Ancient, #9903): X is the source's power as the item
// resolves, and the set is locked in then (CR 611.2c).
//
// Its footprint is game.FootprintPumpEachCreature with LandCreatures and
// AmountFromSourcePower. The check refuses it when the source's power
// isn't above zero, since then the pump could lower a toughness.
type LandCreaturesYouControlGetSourcePowerUntilEOT struct {
	Label string
}

func (s LandCreaturesYouControlGetSourcePowerUntilEOT) Apply(ctx *Context) error {
	x := SourcePowerNow(ctx)
	return BoostUntilEOT{
		Match:     And(Land(), Creature(), YouControl()),
		Power:     x,
		Toughness: x,
		Label:     s.Label,
	}.Apply(ctx)
}

func (s LandCreaturesYouControlGetSourcePowerUntilEOT) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPumpEachCreature, LandCreatures: true, AmountFromSourcePower: true}, true
}
