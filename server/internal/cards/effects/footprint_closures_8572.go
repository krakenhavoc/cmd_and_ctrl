package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8572.go — the rows of #8572 (the data116 audit) that
// still asked for a trigger order because their closures declared
// nothing, as Do steps that declare their footprints. Each does what the
// closure it replaces did.

// SacrificeThisUnlessItEscapedStep is "sacrifice it unless it escaped"
// (Uro, Phlage): the item's source is sacrificed if it is still on the
// battlefield and was not cast for its escape cost (CR 702.138b).
//
// Its footprint is game.FootprintSacrificeSourceUnlessEscaped.
type SacrificeThisUnlessItEscapedStep struct{}

func (s SacrificeThisUnlessItEscapedStep) Apply(ctx *Context) error {
	src := ctx.Source()
	if !OnBattlefield(ctx.Game, src) || ctx.Escaped() {
		return nil
	}
	return SacrificePermanent{Target: src}.Apply(ctx)
}

func (s SacrificeThisUnlessItEscapedStep) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintSacrificeSourceUnlessEscaped}, true
}

// Footprint is game.FootprintPutLandFromHand, for the plain "you may put
// a land card from your hand onto the battlefield" clause only
// (MayPutALandFromHand and its tapped twin): one land, the item's
// controller's, with no rule on the pick and nothing that follows it but
// "if you don't, draw a card" (Hakbal, MayPutALandFromHandOrDraw).
func (p PutFromHandOntoBattlefield) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPutLandFromHand, N: p.DeclineDraws},
		p.landClause && p.Optional && p.Max <= 1 && p.Player == uuid.Nil &&
			p.Rule.then.Key() == "" &&
			(p.ThenTail.Key() == "" && p.DeclineDraws == 0 || p.ThenTail.Key() == MshA6OriginDrawIfNone.Key() && p.DeclineDraws == 1)
}

// ReturnALandYouControl is "return a land you control to its owner's
// hand" (the bounce lands): ReturnOneYouControl over lands.
//
// Its footprint is game.FootprintReturnLandYouControl.
type ReturnALandYouControl struct {
	// Question is the prompt header.
	Question string
}

func (s ReturnALandYouControl) Apply(ctx *Context) error {
	return ReturnOneYouControl{Match: MatchLand, Question: s.Question}.Apply(ctx)
}

func (s ReturnALandYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnLandYouControl}, true
}

// TheTargetBecomesAndGains is "target <permanent> becomes a <Subtype> in
// addition to its other types. It gains <abilities>" (Clavileño, First of
// the Blessed): the first card target still legal as the item resolves
// (CR 608.2b), and nothing when none is. The types and the abilities are
// one effect with no stated duration, so they last until the permanent
// leaves (CR 611.2a), pinned to the object.
//
// Its footprint is game.FootprintGrantTargets, and the row needs a
// declared target clause to choose it from.
type TheTargetBecomesAndGains struct {
	Subtype string
	Keys    []string
	Label   string
}

func (s TheTargetBecomesAndGains) Apply(ctx *Context) error {
	target, ok := B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return GrantAbilitiesFor{
		Target:   target,
		Keys:     s.Keys,
		Also:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtype(s.Subtype))},
		Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), target),
		Label:    s.Label,
	}.Apply(ctx)
}

func (s TheTargetBecomesAndGains) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintGrantTargets}, s.Subtype != "" && len(s.Keys) > 0 && s.Label != ""
}
