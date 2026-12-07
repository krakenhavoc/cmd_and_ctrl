package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mirrored Lotus — Artifact {0} (Mystery Booster 2 playtest, S8-23):
//
//	"Reflect {0} (As this enters, each opponent may pay {0}. When they
//	 do, they create a token copy of this except it lacks this ability.)
//	 {T}, Exile Mirrored Lotus: Add three mana of any one color."
//
// Reflect is the card's "as this enters" clause (CR 614.12): each
// opponent in turn order is asked whether to pay {0} (paying nothing is
// still a choice, so it is asked). For each who does, a reflexive
// trigger (CR 603.12) goes on the stack, controlled by the Lotus's
// controller, and creates a token copy of the Lotus under that
// opponent's control. The copy leaves the reflect clause out of its
// copiable values (effects.ExceptLacksOwnAbility with
// game.AbilitySlotAsEnters, CR 707.9b), so the token, and any copy of
// it, asks nobody. The token copies the Lotus as it is, or as it last
// existed if it has left by then (CR 608.2h). The mana ability exiles
// the Lotus as a cost, as Black Tulip's does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "446a4d60-fb4e-4f43-a34c-3c4fa34608a8",
		Name:         "Mirrored Lotus",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			sctx := effects.KeyedContext(ctx.Game, card.Controller, card.InstanceID)
			return mirroredLotusAsk(sctx, effects.OpponentsInTurnOrder(ctx.Game, card.Controller))
		},
		ManaAbilities: []effects.ManaAbility{{
			Zones:    []game.ZoneKind{game.ZoneBattlefield},
			Cost:     effects.ManaAbilityCost{Tap: true, ExileSelf: true},
			Produced: effects.OneColorOfAmount(3),
			Label:    "{T}, Exile Mirrored Lotus: Add three mana of any one color.",
		}},
	})
}

const (
	mirroredLotusPay  = "Pay {0} (you create a token copy of it)"
	mirroredLotusPass = "Don't pay"
)

// mirroredLotusAsk asks the first of `opps` whether they pay {0}.
func mirroredLotusAsk(ctx *effects.Context, opps []uuid.UUID) error {
	for len(opps) > 0 && ctx.Game.PlayerByIDForEffect(opps[0]) == nil {
		opps = opps[1:]
	}
	if len(opps) == 0 {
		return nil
	}
	return effects.PickOption{
		Player:   opps[0],
		Question: "Mirrored Lotus — reflect {0}: pay {0}?",
		Options:  []game.ChoiceOption{{Label: mirroredLotusPass}, {Label: mirroredLotusPay}},
		ThenKey:  mirroredLotusAnswered,
		Carry:    opps,
	}.Apply(ctx)
}

// mirroredLotusAnswered makes the reflexive trigger for a payer and asks
// the next opponent. An on-disk key. Carry: the opponent asked, then the
// ones still to ask.
// Declared apart from its registration: it and mirroredLotusAsk refer to
// each other.
var mirroredLotusAnswered game.OptionPickThen

func init() {
	mirroredLotusAnswered = effects.OptionPickThen("option-pick/mirrored-lotus-reflect", mirroredLotusAnswer)
}

func mirroredLotusAnswer(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Carry) == 0 {
		return nil
	}
	if r.Index == 1 {
		if err := (effects.ReflexiveTrigger{
			Label:   "Mirrored Lotus — reflect: create a token copy of it, except it lacks reflect",
			Players: []uuid.UUID{r.Carry[0]},
			Body:    mirroredLotusReflectBody,
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return mirroredLotusAsk(ctx, r.Carry[1:])
}

// mirroredLotusReflectBody is "they create a token copy of this except it
// lacks this ability". An on-disk key.
var mirroredLotusReflectBody = game.ReflexiveBody("mirrored-lotus/reflect", effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, p := range ctx.Payload() {
		if p.Kind != game.TargetPlayer || g.PlayerByIDForEffect(p.ID) == nil {
			continue
		}
		return effects.CreateTokenCopy{
			Controller: p.ID,
			Copy:       ctx.Source(),
			N:          1,
			Except:     effects.ExceptLacksOwnAbility(game.AbilitySlotAsEnters, 0),
		}.Apply(ctx)
	}
	return nil
}), nil)
