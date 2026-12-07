package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Groaaaaag, Hungry Monster — Legendary Creature — Ooze 4/4 {4}{B}{G}
// (Unknown Event playtest, S82 GAP8 batch g029, seam S8-15, #6479):
//
//	"Commander Suspend 4 — {B}{G} (You can suspend this from your hand or
//	 the command zone. If it's your commander, command tax applies to the
//	 suspend. The rest all works like suspend.)
//	 Whenever Groaaaaag, Hungry Monster attacks, you may sacrifice any
//	 number of other creatures. Draw that many cards, gain that much life,
//	 and put that many +1/+1 counters on Groaaaaag."
//
// Commander Suspend is suspend (CR 702.62a) that may also be taken on the
// card in its owner's command zone, where a commander pays the commander
// tax (CR 903.8) on top of {B}{G} and the suspend counts toward the next
// tax (CommanderSuspend). Exiled from the command zone, a commander may
// still be returned there by CR 903.9a, as any commander may.
//
// The attack trigger asks for any number (zero included) of the
// controller's other creatures and sacrifices them together; "that many"
// is the number sacrificed. The counters go on Groaaaaag only while it is
// still the permanent that attacked (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "4000f50b-6155-40ed-a167-c9eab5c7be4c",
		Name:           "Groaaaaag, Hungry Monster",
		Completeness:   effects.CompletenessFull,
		SpecialActions: effects.CommanderSuspend(4, "{B}{G}"),
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Groaaaaag, Hungry Monster — sacrifice any number of other creatures; draw, gain life and grow that much",
				groaaaaagAttack),
		},
	})
}

func groaaaaagAttack(g *game.Game, item *game.StackItem) error {
	self := item.SourceCardID
	return effects.ChoosePermanents{
		Question: "Groaaaaag, Hungry Monster — sacrifice any number of other creatures",
		Keyed:    groaaaaagSacrificed,
		Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
			var out []uuid.UUID
			for _, c := range g.BattlefieldCardsForEffect() {
				if c.Controller == of && c.InstanceID != self && c.IsCreature() {
					out = append(out, c.InstanceID)
				}
			}
			return out, 0, 0
		},
	}.Apply(effects.NewContext(g, item))
}

var groaaaaagSacrificed = effects.RegisterPermanentsPick("prompt-run/groaaaaag-sacrifice", effects.PermanentsDef{
	Sacrifice: true,
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		// "That many" is the number actually sacrificed: a chosen
		// creature still on the battlefield was not.
		still := map[uuid.UUID]bool{}
		for _, c := range ctx.Game.BattlefieldCardsForEffect() {
			still[c.InstanceID] = true
		}
		n := 0
		for _, id := range picked.Cards() {
			if !still[id] {
				n++
			}
		}
		if n == 0 {
			return nil
		}
		if err := (effects.DrawCards{Player: ctx.Controller(), N: n}).Apply(ctx); err != nil {
			return err
		}
		if err := (effects.GainLife{Player: ctx.Controller(), Amount: n}).Apply(ctx); err != nil {
			return err
		}
		if info, ok := ctx.SourcePermanent(); !ok || info.Left {
			return nil
		}
		return ctx.Game.AddCounterByForEffect(ctx.Controller(), ctx.Source(), game.CounterPlusOne, n)
	},
})
