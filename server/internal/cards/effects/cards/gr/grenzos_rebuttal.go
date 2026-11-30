package cardsgr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grenzo's Rebuttal — Sorcery {4}{R}{R} (Conspiracy, #5557):
//
//	"Create a 4/4 red Ogre creature token. Starting with you, each player
//	 chooses an artifact, a creature, and a land from among the permanents
//	 controlled by the player to their left. Destroy each permanent chosen
//	 this way."
//
// The token first. Then, in turn order starting with the caster (CR 101.4),
// each player chooses from the permanents of the player to their left (the
// next living seat in the table's base order) one for each of the three slots,
// one permanent per slot (ADR 0230: an artifact creature is the artifact or
// the creature, not both), as many slots as that board can fill. When every
// player has chosen, everything chosen is destroyed at once.
//
// No simplification.
var grenzosRebuttalSlots = []game.SlotFits{effects.TypeSlot("artifact"), effects.TypeSlot("creature"), effects.TypeSlot("land")}

// grenzosRebuttalLeg is a player's choice: different permanents for the
// three slots. An on-disk key.
var grenzosRebuttalLeg = effects.RegisterSlotLegRule("choose-cards/grenzos-rebuttal-artifact-creature-land", grenzosRebuttalSlots)

// grenzosRebuttalDestroy destroys every permanent chosen. An on-disk key.
var grenzosRebuttalDestroy = game.RegisterPromptRunThen("prompt-run/grenzos-rebuttal-destroy", func(g *game.Game, r game.RunDone) error {
	ids := r.Picks().Cards()
	if len(ids) == 0 {
		return nil
	}
	return g.DestroyPermanentsKeyedForEffect(ids, game.KeyedTail{})
})

func init() {
	effects.Register(effects.Spec{
		OracleID:     "afcfcb74-ee64-4528-8498-2e8109ad5142",
		Name:         "Grenzo's Rebuttal",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.CreateToken{Controller: ctx.Controller(), Template: effects.TokenCard("4/4 red Ogre"), N: 1}).Apply(ctx); err != nil {
				return err
			}
			g := ctx.Game
			var legs []game.ChooseCardsPrompt
			for _, seat := range effects.LivingSeatsStartingWith(g, item.Controller) {
				left := effects.PlayerToTheLeftOf(g, seat)
				leg, ok := effects.SlotLeg(seat, left, item.SourceCardID,
					"Grenzo's Rebuttal — choose an artifact, a creature, and a land (a different permanent for each) from among the permanents of the player to your left; they are destroyed",
					effects.LayeredPermanentsControlledBy(g, left), grenzosRebuttalSlots, grenzosRebuttalLeg, "")
				if ok {
					legs = append(legs, leg)
				}
			}
			if len(legs) == 0 {
				return nil
			}
			return g.ChoosePermanentsInOrderKeyedForEffect(legs, grenzosRebuttalDestroy, item.SourceCardID, game.RunData{Carry: []uuid.UUID{item.Controller}})
		},
	})
}
