package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// No Secret Is Hidden from Me — Scheme (Duskmourn Commander, GAP7 batch
// f216, seam S7-19, #6479):
//
//	"When you set this scheme in motion, exile cards from the top of your
//	 library until you exile a nonland card. You may cast that card without
//	 paying its mana cost. Then if you control six or more lands, repeat
//	 this process once."
//
// Nico Minoru's exile-until-nonland free cast, made during the resolution
// (CR 608.2g). The first round's offer hands on to a check of the lands
// the archenemy controls once it is answered (the spell cast, if any, is
// on the stack and has not resolved); with six or more the process runs
// once more, and the second round hands on to nothing.
//
// No simplification.
func init() {
	const name = "No Secret Is Hidden from Me"
	// Assigned here, not at package level: the repeat runs the round
	// whose tail names it (an initialization cycle as a var).
	noSecretRepeat = effects.AskedPick("choose-cards/no-secret-is-hidden-from-me-repeat", noSecretRepeatBody)
	effects.Register(effects.Spec{
		OracleID:     "1cb62ecf-91af-4663-b93a-3c3bed17ea74",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — exile cards from the top of your library until you exile a nonland card; you may cast it free; then with six or more lands, repeat once",
				func(g *game.Game, item *game.StackItem) error {
					return noSecretRound(effects.NewContext(g, item), 0)
				}),
		},
	})
}

// noSecretRound runs one round of the process; round 0 is the first.
func noSecretRound(ctx *effects.Context, round int) error {
	perm := effects.ExileUntilNonlandFreeCastPermission(ctx, "No Secret Is Hidden from Me")
	t := game.KeyedTail{Ref: noSecretExiled, Player: ctx.Controller(), Source: ctx.Source(), N: round, Permission: &perm}
	return ctx.Game.MillToZoneKeyedForEffect(ctx.Controller(), 0, game.ZoneExile, effects.UntilNonland, t)
}

// noSecretExiled grants the free cast over the nonland card exiled and
// offers it, the first round handing on to the repeat check. An on-disk
// key: never renamed, never reused.
var noSecretExiled = effects.CardTail("exile-until-nonland/no-secret-is-hidden-from-me", func(ctx *effects.Context, o game.TailOutcome) error {
	if o.Tail.Permission == nil {
		return nil
	}
	perm := *o.Tail.Permission
	you := o.Tail.Player
	var granted []uuid.UUID
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		z := ctx.Game.FindCardZoneForEffect(id)
		if !ok || c.IsLand() || z == nil || z.Kind != game.ZoneExile {
			continue
		}
		grant := perm
		grant.Player = you
		grant.Zone = game.ZoneExile
		ctx.Game.GrantCastPermissionToCardsForEffect(grant, []game.Card{c})
		granted = append(granted, id)
	}
	var then game.ChooseCardsThen
	if o.Tail.N == 0 {
		then = noSecretRepeat
	}
	if len(granted) == 0 || !ctx.Game.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       perm.Source,
		Reason:       perm.SourceName,
		Cards:        granted,
		Keyword:      game.MayCastKeywordPaidCast,
		AcceptLabel:  "Cast it",
		DeclineLabel: effects.DeclineLeaveInExile,
		Then:         then,
		Carry:        granted,
	}) {
		ctx.Game.RunResolutionCastThenForEffect(then, you, perm.Source, nil)
	}
	return nil
})

// noSecretRepeat is "Then if you control six or more lands, repeat this
// process once", run after the first round's offer is answered. Its key
// is an on-disk identity: never renamed, never reused.
var noSecretRepeat game.ChooseCardsThen

func noSecretRepeatBody(ctx *effects.Context, r game.CardsChosen) error {
	if effects.B02CountLandsControlledBy(ctx.Game, r.Chooser) < 6 {
		return nil
	}
	return noSecretRound(ctx, 1)
}
