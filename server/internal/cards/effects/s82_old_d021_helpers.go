package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d021_helpers.go — Odyssey, gap batch d021 (#5613): the five Spheres
// and Shifty Doppelganger.

// OldD021PreventTwoFromColorToYou is a Sphere's "If a <color> source would deal
// damage to you, prevent 2 of that damage." (CR 615.1a). The source is read as
// the damage event snapshotted it (CR 608.2h), by its colors; colorless sources
// are no color.
func OldD021PreventTwoFromColorToYou(color, colorName, sphere string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,
		PreventionNames: game.PreventionNamesBoth, // CR 801.13b
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if src == nil || ev.Kind != game.RepEventDamage || ev.DamageAmount <= 0 || ev.DamageTarget != src.Controller {
				return false
			}
			ch, ok := DamageSourceCharacteristics(ev, g)
			if !ok {
				return false
			}
			return slices.ContainsFunc(ch.Colors, func(c string) bool {
				return strings.EqualFold(c, color) || strings.EqualFold(c, colorName)
			})
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.DamageAmount -= 2
			if ev.DamageAmount < 0 {
				ev.DamageAmount = 0
			}
			return nil
		},
		Modification: game.ModifyPrevent(2),
		Controller:   func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Label:        sphere + " — prevent 2 of that damage",
		RowLabel:     "If a " + colorName + " source would deal damage to you, prevent 2 of that damage.",
	}
}

// OldD021ShiftyEntered is Shifty Doppelganger's "if you do, that creature
// gains haste until end of turn. At the beginning of the next end step,
// sacrifice that creature. If you do, return this card to the battlefield."
// The Doppelganger (the exiled source) rides in the delayed trigger's second
// object. An on-disk key.
var OldD021ShiftyEntered = PutFromHandTail("old-d021/shifty-doppelganger-entered", func(ctx *Context, res PutFromHandResult) error {
	if res.Entered == uuid.Nil {
		return nil
	}
	c, ok := BattlefieldCardForEffect(ctx.Game, res.Entered)
	if !ok {
		return nil
	}
	if err := (GrantKeywordUntilEOT{Target: res.Entered, Keywords: []string{"haste"},
		Label: "Shifty Doppelganger — haste"}).Apply(ctx); err != nil {
		return err
	}
	self := ctx.Source()
	return ScheduleDelayedTrigger{
		Label: "Shifty Doppelganger — sacrifice the creature, then return Shifty Doppelganger",
		Body:  OldD021ShiftySacrifice,
		Params: game.EffectParams{Objects: []game.ObjectRef{
			{ID: res.Entered, Epoch: c.ObjectEpoch},
			{ID: self},
		}},
	}.Apply(ctx)
})

// OldD021ShiftySacrifice is the delayed trigger: sacrifice that creature (only
// the same object still under your control, CR 603.7c), and if you do, return
// the exiled Doppelganger to the battlefield.
var OldD021ShiftySacrifice = game.DelayedBody("old-d021/shifty-doppelganger-sacrifice", func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
	if len(p.Objects) != 2 {
		return nil
	}
	creature, self := p.Objects[0], p.Objects[1]
	c, ok := g.LookupCardForEffect(creature.ID)
	if !ok || !OnBattlefield(g, creature.ID) || c.ObjectEpoch != creature.Epoch || c.Controller != item.Controller {
		return nil
	}
	ctx := NewContext(g, item)
	tail := ctx.Tail(oldD021ShiftyReturn)
	tail.Carry = []uuid.UUID{self.ID}
	return SacrificePermanent{Target: creature.ID, ThenTail: tail}.Apply(ctx)
})

// oldD021ShiftyReturn returns the exiled Doppelganger when the sacrifice
// happened. An on-disk key.
var oldD021ShiftyReturn = CardTail("old-d021/shifty-doppelganger-return", func(ctx *Context, o game.TailOutcome) error {
	if !OneWentThisWay(o) || len(o.Tail.Carry) != 1 {
		return nil
	}
	return ReturnFromExile{Target: o.Tail.Carry[0]}.Apply(ctx)
})
