package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// sword_footprints.go — the Swords' combat-damage clauses as primitives
// that declare their footprints (#8346, ADR 0018's forty-second
// amendment), so a batch with Sword of Feast and Famine or Sword of
// Fire and Ice beside a trigger that touches none of what they do
// isn't asked about.

// DamagedPlayerDiscardsStep is "that player discards N cards", where that
// player is the one the triggering damage was dealt to (Sword of Feast
// and Famine). The player chooses (CR 701.9a); the prompt is addressed
// to them. Its footprint is game.FootprintDamagedPlayerDiscards.
type DamagedPlayerDiscardsStep struct {
	N int
}

func (s DamagedPlayerDiscardsStep) n() int {
	if s.N <= 0 {
		return 1
	}
	return s.N
}

func (s DamagedPlayerDiscardsStep) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
		Player: ctx.Item.Trigger.Event.Target,
		Source: ctx.Source(),
		N:      s.n(),
	})
	return nil
}

func (s DamagedPlayerDiscardsStep) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamagedPlayerDiscards, N: s.n()}, true
}

// UntapLandsYouControl is "untap all lands you control" (Sword of Feast
// and Famine). Its footprint is game.FootprintUntapLandsYouControl.
type UntapLandsYouControl struct{}

func (UntapLandsYouControl) Apply(ctx *Context) error {
	return UntapAllLandsControlledBy(ctx.Game, ctx.Controller(), ctx)
}

func (UntapLandsYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintUntapLandsYouControl}, true
}

// DamageChosenTargets is "<this> deals N damage to any target": one
// damage instance from the item's source to each target still legal
// (Sword of Fire and Ice). Its footprint is
// game.FootprintDamageTargetPlayer, which the check reads only for a
// player target.
type DamageChosenTargets struct {
	N int
}

func (s DamageChosenTargets) Apply(ctx *Context) error {
	if s.N <= 0 || ctx.Item == nil {
		return nil
	}
	source := ctx.Item.SourceCardID
	return ctx.Game.DamageInstanceForEffect(func() error {
		for _, t := range ctx.LegalTargets() {
			if err := (DealDamage{Target: t.ID, Amount: s.N, Source: source}.Apply(ctx)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s DamageChosenTargets) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamageTargetPlayer, N: s.N}, s.N > 0
}

// DamagedPlayerMills is "that player mills N cards", where that player is
// the one the triggering damage was dealt to (Sword of Body and Mind). Its
// footprint is game.FootprintDamagedPlayerMills (#8379).
type DamagedPlayerMills struct {
	N int
}

func (s DamagedPlayerMills) Apply(ctx *Context) error {
	if s.N <= 0 || ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	victim := ctx.Item.Trigger.Event.Target
	if ctx.Game.PlayerByIDForEffect(victim) == nil {
		return nil
	}
	return MillCards{Player: victim, N: s.N}.Apply(ctx)
}

func (s DamagedPlayerMills) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamagedPlayerMills, N: s.N}, s.N > 0
}

// DamagedPlayerExilesTopToPlay is "look at the top card of that player's
// library, then exile it face down; you may play that card for as long as
// it remains exiled", where that player is the one the triggering damage
// was dealt to (Gonti, Canny Acquisitor; Dream-Thief's Bandana). It is
// Cmdr2S45ExileTopFaceDownToPlay as a step. Its footprint is
// game.FootprintDamagedPlayerExilesTop (#8545).
type DamagedPlayerExilesTopToPlay struct{}

func (DamagedPlayerExilesTopToPlay) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	return Cmdr2S45ExileTopFaceDownToPlay(ctx.Game, ctx.Item)
}

func (DamagedPlayerExilesTopToPlay) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDamagedPlayerExilesTop}, true
}
