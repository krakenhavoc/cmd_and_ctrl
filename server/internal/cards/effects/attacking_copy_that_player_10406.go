package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// OneOneCopyOfTargetAttackingThatPlayer is "create a token that's a copy of
// that creature, except it's 1/1. The token enters tapped and attacking that
// player" (Echoing Assault, #10406): a copy of the item's first card target
// still on the battlefield (CR 608.2b), with its copiable values (CR 707.2)
// and its power and toughness set to 1 (OffspringOneOne), tapped and
// attacking the player the triggering attack is at, without being declared
// (CR 508.4). Then is the keyed tail handed the token (the end-step
// sacrifice Echoing Assault schedules); it must schedule no more than a
// delayed trigger, which emits no event.
//
// Its footprint is game.FootprintCreateTokenCopyOfTarget with
// TokenAttackingThatPlayer, and the row needs a declared target clause.
type OneOneCopyOfTargetAttackingThatPlayer struct {
	Then game.TailRef
}

func (s OneOneCopyOfTargetAttackingThatPlayer) Apply(ctx *Context) error {
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	tmpl, ok := TokenCopyTemplate(ctx.Game, t.ID)
	if !ok {
		return nil
	}
	OffspringOneOne(&tmpl)
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Item.Controller, Source: ctx.Source(),
		Groups: []game.TokenGroup{{Template: CopiedToken(tmpl), Count: 1, Entry: game.TokenEntryOptions{Tapped: true}, Attacking: TriggerAttackTarget(ctx.Item)}},
	}, ctx.ItemTail(s.Then))
}

func (s OneOneCopyOfTargetAttackingThatPlayer) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfTarget, N: 1, TokenAttackingThatPlayer: true}, s.Then.Key() != ""
}
