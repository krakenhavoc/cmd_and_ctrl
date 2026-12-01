package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sludge Strider — Artifact Creature — Insect {1}{W}{U}{B} 3/3 (Conflux, #5587):
//
//	"Whenever another artifact you control enters or leaves the battlefield,
//	 you may pay {1}. If you do, target player loses 1 life and you gain 1
//	 life."
//
// One printed trigger, two conditions (OnAny over ETB and LTB). The target
// is chosen as the trigger goes on the stack (CR 603.3d), so it is carried
// to the payment prompt. A leaving artifact is read as it last existed
// (CR 603.10a): its types and its controller as it left, whatever zone it
// went to. A token counts; a Sludge Strider leaving does not trigger itself.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fe0d73b6-39eb-49cc-932b-f443d7638176",
		Name:         "Sludge Strider",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.OnAny([]game.EventKind{game.EventETB, game.EventLTB}, sludgeStriderArtifact,
				"Sludge Strider — pay {1}: target player loses 1 life and you gain 1 life",
				sludgeStriderOffer), effects.TargetPlayer("target player")),
		},
	})
}

// sludgeStriderArtifact is "another artifact you control enters or leaves the
// battlefield".
func sludgeStriderArtifact(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.CardID == source.InstanceID {
		return false
	}
	switch ev.Kind {
	case game.EventETB:
		_, ok := effects.EnteredUnderYourControl(ev, source, g, true)
		if !ok {
			return false
		}
		c, found := g.LookupCardForEffect(ev.CardID)
		return found && c.IsArtifact()
	case game.EventLTB:
		c, found := g.LookupCardForEffect(ev.CardID)
		return found && effects.LeftAsType(ev, c, "artifact") && effects.LeftUnderControlOf(ev, c) == source.Controller
	}
	return false
}

func sludgeStriderOffer(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	target := effects.TargetedPlayer(ctx)
	return effects.MayPay{
		Chooser:  item.Controller,
		Cost:     "{1}",
		Question: "Sludge Strider — pay {1} to make target player lose 1 life and gain 1 life?",
		Then:     sludgeStriderPaid,
		Carry:    []uuid.UUID{target},
	}.Apply(ctx)
}

// sludgeStriderPaid is the paid half, keyed: the target player loses 1 life,
// then the payer gains 1 life. An on-disk key: never renamed, never reused.
var sludgeStriderPaid = effects.PayUnlessBranches("pay-unless/s82-old-c021-sludge-strider-drain",
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) > 0 && r.Carry[0] != uuid.Nil {
			if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), r.Carry[0], -1); err != nil {
				return err
			}
		}
		return effects.GainLife{Player: ctx.Controller(), Amount: 1}.Apply(ctx)
	}, nil)
