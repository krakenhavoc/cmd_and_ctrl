package cardss

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Saji's Torrent — Instant {1}{U} (Astral, digital):
//
//	"Tap X creatures, where X is a number from 0 to 5 chosen at random."
//
// X is drawn from the keyed pick stream as the spell resolves, each whole
// number from 0 to 5 equally likely. Nothing is targeted: the caster then
// chooses that many untapped creatures on the battlefield, anyone's (as many as
// there are, if fewer), and they become tapped. With X of 0 or no untapped
// creature nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b487435d-1988-4752-a505-1d500c025311",
		Name:         "Saji's Torrent",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRestrict},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			x := effects.OldF092RandomBetween(ctx.Game, item.Controller, item.SourceCardID, 0, 5)
			var untapped []uuid.UUID
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.IsCreature() && !c.Tapped {
					untapped = append(untapped, c.InstanceID)
				}
			}
			n := min(x, len(untapped))
			if n <= 0 {
				return nil
			}
			ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
				Chooser:  item.Controller,
				Source:   item.SourceCardID,
				Question: "Saji's Torrent — tap " + strconv.Itoa(n) + " creatures",
				Cards:    untapped,
				Min:      n,
				Max:      n,
				LiveZone: game.ZoneBattlefield,
				ThenKey:  effects.OldF092TapChosenCreatures,
				Asked:    game.NewAskedItem(item),
			})
			return nil
		},
	})
}
