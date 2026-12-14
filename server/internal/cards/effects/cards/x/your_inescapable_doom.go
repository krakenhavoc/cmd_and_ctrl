package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Inescapable Doom — Ongoing Scheme (DCI promo, GAP7 batch f214,
// seam S7-19, ADR 0231):
//
//	"(An ongoing scheme remains face up.)
//	 At the beginning of your end step, put a doom counter on this
//	 scheme, then this scheme deals damage equal to the number of doom
//	 counters on it to the opponent with the highest life total among
//	 your opponents. If two or more players are tied for highest life
//	 total, you choose one."
//
// The counter goes on the face-up scheme (CR 314.7: "this scheme" is the
// source in the command zone), and the damage is the count on it after
// that. The opponent is read as the ability resolves; a tie asks the
// archenemy among the tied opponents. Nothing abandons it, so it stays
// face up for the rest of the game (CR 904.11).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c54101eb-8c10-420d-8172-d5985f348463",
		Name:         "Your Inescapable Doom",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Your Inescapable Doom — put a doom counter on this scheme, then it deals that much damage to the opponent with the highest life total",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.AddCounterToSchemeForEffect(item.SourceCardID, yourInescapableDoomCounter, 1)
					tied := yourInescapableDoomHighest(ctx)
					switch len(tied) {
					case 0:
						return nil
					case 1:
						return yourInescapableDoomDeal(ctx, tied[0])
					}
					return effects.ChoosePlayer{
						Only:     tied,
						Question: "Your Inescapable Doom — choose the opponent tied for the highest life total",
						Purpose:  game.ControlForHarm,
						ThenKey:  yourInescapableDoomChosen,
					}.Apply(ctx)
				}),
		},
	})
}

const yourInescapableDoomCounter = "doom"

// yourInescapableDoomHighest is the opponents tied for the highest life
// total among the controller's opponents.
func yourInescapableDoomHighest(ctx *effects.Context) []uuid.UUID {
	var out []uuid.UUID
	best := 0
	for _, id := range ctx.Opponents() {
		p := ctx.Game.PlayerByIDForEffect(id)
		if p == nil {
			continue
		}
		switch {
		case len(out) == 0 || p.Life > best:
			out, best = []uuid.UUID{id}, p.Life
		case p.Life == best:
			out = append(out, id)
		}
	}
	return out
}

// yourInescapableDoomDeal deals damage equal to the doom counters on the
// scheme to `opp`. A scheme no longer face up has none (it is a new
// object).
func yourInescapableDoomDeal(ctx *effects.Context, opp uuid.UUID) error {
	c, ok := ctx.Game.FaceUpSchemeForEffect(ctx.Source())
	if !ok || opp == uuid.Nil {
		return nil
	}
	return effects.DealDamage{Source: c.InstanceID, Target: opp, Amount: c.Counters[yourInescapableDoomCounter]}.Apply(ctx)
}

// yourInescapableDoomChosen is the tie broken. An on-disk key: never
// renamed, never reused.
var yourInescapableDoomChosen = effects.ChoosePlayerThen("option-pick/your-inescapable-doom-chosen",
	func(ctx *effects.Context, chosen uuid.UUID, _ []uuid.UUID) error {
		return yourInescapableDoomDeal(ctx, chosen)
	})
