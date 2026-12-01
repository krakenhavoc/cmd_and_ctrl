package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Llanowar Empath — Creature — Elf Shaman {3}{G}, 2/2 (Magic Origins, S82 gap
// batch c012, #5549):
//
//	"When this creature enters, scry 2, then reveal the top card of your
//	 library. If it's a creature card, put it into your hand."
//
// Sifter Wurm's scry-then-reveal: the scry's continuation (a registered tail,
// so the prompt is a restore point) reveals the card now on top, after the
// scried cards are put back, and a creature card goes to the hand; anything
// else stays on top. An empty library reveals nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0f71416c-e244-48b4-acbe-2a8ef540db0f",
		Name:         "Llanowar Empath",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 2},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Llanowar Empath — scry 2, then reveal the top card of your library; if it's a creature card, put it into your hand",
				func(g *game.Game, item *game.StackItem) error {
					return effects.Scry{Player: item.Controller, N: 2,
						ThenTail: game.KeyedTail{Ref: llanowarEmpathReveal, Player: item.Controller}}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// llanowarEmpathReveal is the clause after the scry. An on-disk key.
var llanowarEmpathReveal = effects.CardTail("s82-old-c012/llanowar-empath-reveal", func(ctx *effects.Context, _ game.TailOutcome) error {
	var revealed []uuid.UUID
	if err := (effects.RevealTopOfLibrary{
		Player:   ctx.Controller(),
		N:        1,
		Reason:   "Llanowar Empath — reveal the top card of your library",
		Revealed: &revealed,
	}).Apply(ctx); err != nil || len(revealed) == 0 {
		return err
	}
	top, ok := ctx.Game.LookupCardForEffect(revealed[0])
	if !ok || !top.IsCreature() {
		return nil
	}
	return ctx.Game.BounceToHandForEffect(top.InstanceID)
})
