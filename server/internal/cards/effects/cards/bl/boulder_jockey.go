package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boulder Jockey — Creature — Goblin {2}{R}{D}, 4/4 (Mystery Booster 2
// playtest, S82 seam S10-15, #6479):
//
//	"({D} is a land drop. You may give up one potential land drop this
//	 turn to pay for {D}.)
//	 Whenever Boulder Jockey attacks, you may pay {D}. If you do, create a
//	 3/3 colorless Construct artifact creature token named Boulder that's
//	 tapped and attacking. Sacrifice that token at the beginning of the
//	 next end step."
//
// The {D} in its mana cost is ParsedCost.LandDrops: the cast gives up one
// of the land plays the caster has left this turn, and is refused when
// none is left (game/land_drop_cost.go). The attack trigger's "you may pay
// {D}" is the same payment on a may-pay prompt (LandDropPayment), offered
// only while a land play is left. The Boulder is defined by this text
// (SelfDefinedTokens); it is put onto the battlefield attacking (CR
// 506.3c), so it fires no attack trigger, and its controller picks what it
// attacks when there is more than one choice, the Jockey's defender first.
// "That token" is each token the creation made, and each is sacrificed at
// the beginning of the next end step as the object it is then (CR 603.7c).
//
// No simplification.
func init() {
	boulderJockeyBoulder = effects.SelfDefinedTokenRow(boulderJockeyBoulderKey, boulderJockeyOracle)
	effects.Register(effects.Spec{
		OracleID:     boulderJockeyOracle,
		Name:         boulderJockeyName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks(boulderJockeyName+" — pay {D} for an attacking Boulder", boulderJockeyAttacks),
		},
	})
}

const (
	boulderJockeyOracle     = "e8b11347-69ea-4703-9625-c998b45a198a"
	boulderJockeyName       = "Boulder Jockey"
	boulderJockeyBoulderKey = "3/3 colorless Construct artifact creature named Boulder"
)

var boulderJockeyBoulder game.Card

// boulderJockeyPaid is the paid half, keyed: the Boulder, tapped and
// attacking, preferring the creature the Jockey attacked.
var boulderJockeyPaid = effects.PayUnlessBranches("pay-unless/boulder-jockey-boulder",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		attacked := uuid.Nil
		if ctx.Item != nil && ctx.Item.Trigger != nil {
			attacked = ctx.Item.Trigger.Event.Target
		}
		return effects.CreateTokensAttackingYourChoice{
			Template: boulderJockeyBoulder,
			N:        1,
			Tapped:   true,
			Prefer:   attacked,
			Label:    boulderJockeyName,
			Tail:     game.KeyedTail{Ref: boulderJockeySacrifice},
		}.Apply(ctx)
	}, nil)

// boulderJockeySacrifice is the token's tail, keyed: sacrifice it at the
// beginning of the next end step.
var boulderJockeySacrifice = effects.AttackingTokensThen("attacking-tokens/boulder-jockey-sacrifice",
	func(ctx *effects.Context, created []uuid.UUID, _ game.KeyedTail) error {
		for _, id := range created {
			if err := effects.SacrificeAtNextEndStep(ctx, id, boulderJockeyName+" — sacrifice the Boulder"); err != nil {
				return err
			}
		}
		return nil
	})

func boulderJockeyAttacks(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	return effects.MayPay{
		Chooser:    ctx.Controller(),
		Pay:        effects.LandDropPayment(1),
		Question:   "Pay {D} (give up a land drop this turn) to create a 3/3 Boulder that's tapped and attacking?",
		InThisStep: true,
		Then:       boulderJockeyPaid,
	}.Apply(ctx)
}
