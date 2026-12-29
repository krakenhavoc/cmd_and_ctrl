package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lim-Dûl the Necromancer — Legendary Creature — Human Wizard {5}{B}{B}, 4/4
// (Time Spiral, #5596):
//
//	"Whenever a creature an opponent controls dies, you may pay {1}{B}. If you
//	 do, return that card to the battlefield under your control. If it's a
//	 creature, it's a Zombie in addition to its other creature types.
//	 {1}{B}: Regenerate target Zombie."
//
// The trigger watches an opponent's creature dying (as it last existed, CR
// 603.10a). The payment is asked as the trigger resolves (Cemetery Puca's
// MayPay); once paid, the card returns together under the controller's control
// (Dread Slaver's return), if it is still in the graveyard as the same object
// (CR 400.7), and a creature becomes a Zombie in addition, for as long as it is
// that permanent. A token that died is gone and returns nothing. The
// regeneration is Black Poplar Shaman's, for Zombies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "820052b3-d217-4b30-acc4-fa5af7465e9e",
		Name:         "Lim-Dûl the Necromancer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, effects.B33OpponentsCreatureDiedWhen,
				"Lim-Dûl the Necromancer — you may pay {1}{B}: return that card to the battlefield under your control as a Zombie in addition",
				func(g *game.Game, item *game.StackItem) error {
					return effects.MayPay{
						Chooser:  item.Controller,
						Cost:     "{1}{B}",
						Question: "Pay {1}{B}: return the creature that died to the battlefield under your control?",
						Then:     limDulPaid,
					}.Apply(effects.NewContext(g, item))
				})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{B}: Regenerate target Zombie.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.ManaCost("{1}{B}"),
			Targets: effects.TargetPermanent("target Zombie", effects.HasSubtype("Zombie")),
			Effect:  effects.RegenerateTheTargetPermanent,
		}},
	})
}

// limDulPaid is the paid half, keyed: the card that died returns under the
// controller's control, a Zombie in addition if it is a creature. An on-disk
// key: never renamed, never reused.
var limDulPaid = effects.PayUnlessBranches("pay-unless/limdul-return-as-zombie",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		if ctx.Item == nil || ctx.Item.Trigger == nil {
			return nil
		}
		dead := ctx.Item.Trigger.Event.CardID
		if dead == uuid.Nil || !effects.DiedCardStillInGraveyard(ctx, dead) {
			return nil
		}
		return effects.ReturnFromGraveyardTogether{
			Targets:    []uuid.UUID{dead},
			Controller: ctx.Item.Controller,
			ThenTail:   limDulZombie,
		}.Apply(ctx)
	}, nil)

var limDulZombie = effects.TogetherTail("limdul/zombie",
	func(ctx *effects.Context, entered []uuid.UUID, _ int) error {
		for _, id := range entered {
			c, ok := ctx.Game.LookupCardForEffect(id)
			if !ok || !c.IsCreature() {
				continue
			}
			if err := (effects.ScopedEffectFor{
				Target:   id,
				Mods:     []game.Mod{game.AddSubtypesMod(ctx.TextSubtypes("Zombie")...)},
				Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
				Label:    "Lim-Dûl the Necromancer — it is a Zombie in addition to its other creature types",
			}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	})
