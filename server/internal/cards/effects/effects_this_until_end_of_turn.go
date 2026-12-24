package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// effects_this_until_end_of_turn.go — whole activated-ability bodies
// that change the ability's own source until end of turn: "This
// creature gets +N/+M until end of turn" and "This creature loses
// <keyword> until end of turn". First written for the any-player cards
// (ADR 0106 §1, #1793): the Flailing creatures, Fan Favorite, Oona's
// Prowler, Zerapa Minotaur, Ribbon Snake and Vintara Elephant.
//
// "This creature" is the ability's source (CR 113.7a), never "you": on
// an any-player row the activator may not control it, and the effect
// lands on the permanent all the same. Both bodies go through the
// until-end-of-turn primitives, which refuse a source that left and
// came back as a new object (CR 400.7, source_object_guard.go), and
// which do nothing to a source that is no longer on the battlefield.
//
// Append-only: add a builder, never change what one means.

// thisGetsUntilEndOfTurn is "This creature gets +power/+toughness until
// end of turn" (CR 611.2c, ending at CR 514.2). Negative values are the
// shrink ("gets -1/-1", "gets -2/-0").
func ThisGetsUntilEndOfTurn(power, toughness int, label string) func(g *game.Game, item *game.StackItem) error {
	// A Do of one step, so a triggered row built on it declares
	// FootprintPumpSource (#7817): it resolves exactly as before.
	return Do(ThisGetsUntilEOT{Power: power, Toughness: toughness, Label: label})
}

// ThisGetsUntilEOT is ThisGetsUntilEndOfTurn as a primitive: the item's
// source gets +Power/+Toughness until end of turn, through BoostUntilEOT
// on item.SourceCardID, so the same guard refuses a source that left (CR
// 400.7). It declares FootprintPumpSource when neither value is negative
// (footprint.go, #7817).
type ThisGetsUntilEOT struct {
	Power, Toughness int
	Label            string
}

func (s ThisGetsUntilEOT) Apply(ctx *Context) error {
	if ctx == nil || ctx.Item == nil {
		return nil
	}
	return BoostUntilEOT{
		Target:    ctx.Item.SourceCardID,
		Power:     s.Power,
		Toughness: s.Toughness,
		Label:     s.Label,
	}.Apply(ctx)
}

// thisLosesKeywordUntilEndOfTurn is "This creature loses <keyword>
// until end of turn": a layer-6 ability-removing effect with its own
// timestamp (CR 613.1f), so a grant of the keyword with a LATER
// timestamp puts it back, and an earlier one (or the printed keyword)
// does not.
func ThisLosesKeywordUntilEndOfTurn(keyword, label string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		return UntilEndOfTurn(NewContext(g, item), item.SourceCardID, nil, label,
			game.RemoveKeywordsMod(keyword))
	}
}

// thisGainsKeywordUntilEndOfTurn is "This creature gains <keyword>
// until end of turn": a layer-6 grant pinned to the source (Endling's
// three {B} abilities). A cumulative keyword (undying, prowess) granted
// twice is two instances.
func ThisGainsKeywordUntilEndOfTurn(keyword, label string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		return UntilEndOfTurn(NewContext(g, item), item.SourceCardID, nil, label,
			game.AddKeywordsMod(keyword))
	}
}

// thisLosesOwnReplacementUntilEndOfTurn is "This creature loses '<one of
// its own replacement effects>' until end of turn": row `row` of the
// card's Spec.Replacements switched off by a layer-6 loseOwnAbility
// record with its own timestamp (CR 613.1f, #1859). A grant of the same
// text with a later timestamp is a different row and still applies.
func thisLosesOwnReplacementUntilEndOfTurn(row int, label string) func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		return UntilEndOfTurn(NewContext(g, item), item.SourceCardID, nil, label,
			game.LoseOwnAbilityMod(game.AbilitySlotReplacement, row))
	}
}

// thisGetsRow is the whole activated row "<cost>: This creature gets
// +power/+toughness until end of turn." for a mana cost with no {T}
// (#5634: Storm Shaman, Yavimaya Ancients, Wild Aesthir), so it can be
// activated any number of times, the turn the creature arrives
// included. `name` heads the effect's label. A trade that lowers one
// side (Yavimaya Ancients' +1/-2) declares the pump without an amount,
// since a declared amount is never negative.
func ThisGetsRow(cost string, power, toughness int, name string) ActivatedAbility {
	pt := SignedPT(power, toughness)
	purpose := game.Purpose{Answers: game.AnswerPump}
	if power >= 0 && toughness >= 0 {
		purpose.Pump = &game.Pump{Power: power, Toughness: toughness}
	}
	return ActivatedAbility{
		Label:   cost + ": This creature gets " + pt + " until end of turn.",
		Purpose: purpose,
		Cost:    ManaCost(cost),
		Effect:  ThisGetsUntilEndOfTurn(power, toughness, name+" — "+pt+" until end of turn"),
	}
}
