package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Throw Shade — Sorcery {1}{B} (Unknown Event, S82 gap7 f079, #6479):
//
//	"Create a 1/1 black and red Shade creature token with haste and "{B}: This
//	 token gets +1/+1 until end of turn." At the beginning of your next end
//	 step, scrifice that token. When you do, it deals damage equal to its power
//	 to target creature an opponent controls."
//
// ("scrifice" is the printed misspelling of "sacrifice".) The token is the
// card's own catalog template (effects.F079ShadeToken). The delayed trigger is
// Giantbaiting's, bound to the token this resolution made and to the
// controller's own turn; if the token has gone by then the trigger does
// nothing and no "when you do" is raised. A sacrifice that happens raises the
// CR 603.12 reflexive trigger (Bolg of the North's shape), which chooses its
// own "target creature an opponent controls" as it goes on the stack; the
// damage is the token's power as it last stood (CR 608.2h), dealt by the token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6e529a01-adbe-49b7-a429-9b3e2894128a",
		Name:         "Throw Shade",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.CreateToken{Template: effects.F079ShadeToken(), N: 1, Then: ctx.ItemTail(throwShadeAtYourEndStep)}.Apply(ctx)
		},
	})
}

// throwShadeAtYourEndStep is "at the beginning of your next end step,
// sacrifice that token", scheduled once the token has entered. An on-disk
// key: never renamed, never reused.
var throwShadeAtYourEndStep = effects.CardTail("then/throw-shade-at-your-end-step", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
		At:                 game.StepEnd,
		Controller:         ctx.Controller(),
		ControllerTurnOnly: true,
		Label:              "Throw Shade — sacrifice the Shade token",
		Cards:              append([]uuid.UUID(nil), o.IDs...),
		Body:               throwShadeSacrificeBody,
	}.Apply(ctx)
})

// throwShadeSacrificeBody is "sacrifice that token. When you do, …": the
// sacrifice, then the reflexive damage trigger when a token really went.
// An on-disk key: never renamed, never reused.
var throwShadeSacrificeBody = game.SimpleDelayedBody("throw-shade/sacrifice", func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard || !effects.OnBattlefield(g, t.ID) {
			continue
		}
		if c, ok := g.LookupCardForEffect(t.ID); !ok || c.Controller != item.Controller {
			continue
		}
		power := effects.B29PowerAsItLastStood(g, t.ID)
		if err := (effects.SacrificePermanent{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
		if effects.OnBattlefield(g, t.ID) {
			continue
		}
		if err := (effects.ReflexiveTrigger{
			Label:  "Throw Shade — the Shade deals damage equal to its power to target creature an opponent controls",
			Cards:  []uuid.UUID{t.ID},
			Params: game.EffectParams{Amount: power},
			Body:   throwShadeDamageBody,
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}).PinsCards(game.ZoneBattlefield)

// throwShadeDamageBody is the reflexive trigger: the victim is the trigger's
// own clause, and the power read when the token was sacrificed rides the
// params.
var throwShadeDamageBody = game.ReflexiveBody("throw-shade/damage",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		ctx := effects.NewContext(g, item)
		sacrificed := ctx.PayloadCards()
		targets := ctx.LegalTargets()
		if len(sacrificed) == 0 || len(targets) == 0 || p.Amount <= 0 {
			return nil
		}
		return effects.DealDamage{Source: sacrificed[0], Target: targets[0].ID, Amount: p.Amount}.Apply(ctx)
	},
	func(uuid.UUID, game.EffectParams) *game.TargetSpec {
		return effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())
	})
