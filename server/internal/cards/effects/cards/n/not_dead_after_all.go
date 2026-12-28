package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Not Dead After All — Instant {B}:
//
//	"Until end of turn, target creature you control gains "When this
//	 creature dies, return it to the battlefield tapped under its
//	 owner's control, then create a Wicked Role token attached to it."
//	 (Enchanted creature gets +1/+1. When this token is put into a
//	 graveyard, each opponent loses 1 life.)"
//
// Fake Your Own Death's duration grant (ADR 0093 PR 4). The granted
// trigger is the creature's own, so "you" is its controller as it died.
// The Role goes on the creature that RETURNED — a new object with a new
// ID — and only if it did return: a token is gone (CR 111.7) and a card
// that left the graveyard first is not the object that died (CR 400.7),
// so neither gets a Role.
//
// No simplifications.
const notDeadAfterAllReturn = "not-dead-after-all/return"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "380c367f-73ea-485f-a37b-5af0ba160893",
		Name:         "Not Dead After All",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		Grants: []effects.AbilityGrant{{
			Key: notDeadAfterAllReturn,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisDies("Not Dead After All — return it tapped, then create a Wicked Role token attached to it",
					notDeadAfterAllReturnBody),
			},
			Text: "When this creature dies, return it to the battlefield tapped under its owner's control, then create a Wicked Role token attached to it.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			target, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.GrantAbilitiesFor{
				Target: target,
				Keys:   []string{notDeadAfterAllReturn},
				Label:  "Not Dead After All — it returns when it dies",
			}.Apply(ctx)
		},
	})
}

// notDeadAfterAllReturnBody returns the dead creature tapped, then
// attaches a Wicked Role to the returned object.
func notDeadAfterAllReturnBody(g *game.Game, item *game.StackItem) error {
	z := g.FindCardZoneForEffect(item.SourceCardID)
	if z == nil || z.Kind != game.ZoneGraveyard || !effects.SameGraveyardObject(z, item) {
		return nil
	}
	return effects.NothingIfGone(g.ReturnFromGraveyardToBattlefieldKeyedForEffect(item.SourceCardID, uuid.Nil, true,
		effects.NewContext(g, item).ItemTail(notDeadAfterAllEntered)))
}

// notDeadAfterAllEntered creates the Role attached to the creature once it has
// entered. An on-disk key.
var notDeadAfterAllEntered = effects.EnteredTail("not-dead-after-all/entered", func(ctx *effects.Context, entered uuid.UUID, _ game.TailOutcome) error {
	if !effects.OnBattlefield(ctx.Game, entered) {
		return nil
	}
	return effects.CreateRoleToken{Role: effects.RoleWicked, Host: entered}.Apply(ctx)
})
