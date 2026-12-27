package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// No One Will Hear Your Cries — Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f223, seam S7-19, #6479):
//
//	"When you set this scheme in motion, each opponent chooses a creature they
//	 control, then sacrifices the rest."
//
// Single Combat's choice, over the archenemy's opponents only: every opponent
// with two or more creatures chooses one (all choices made before any
// sacrifice, in turn order), then the creatures not chosen are sacrificed
// together. An opponent with one creature or none keeps theirs.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "acf4c0ab-be1a-4da0-b209-88825a8fd4f1",
		Name:         "No One Will Hear Your Cries",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerEdictOf(game.EdictOpponents, effects.WhenYouSetThisSchemeInMotion("No One Will Hear Your Cries — each opponent chooses a creature they control, then sacrifices the rest",
				func(g *game.Game, item *game.StackItem) error {
					var legs []game.ChooseCardsPrompt
					var asked []uuid.UUID
					for _, seat := range effects.ApnapPlayers(g) {
						if !g.IsOpponent(item.Controller, seat) {
							continue
						}
						ids := effects.PermanentsControlledByMatching(g, seat, effects.Creature())
						if len(ids) <= 1 {
							continue
						}
						asked = append(asked, seat)
						legs = append(legs, game.ChooseCardsPrompt{
							Chooser:    seat,
							FromPlayer: seat,
							Source:     item.SourceCardID,
							Question:   "No One Will Hear Your Cries — choose a creature you control; you sacrifice the rest",
							Cards:      ids,
							Min:        1,
							Max:        1,
							Zone:       game.ZoneBattlefield,
							ThenKey:    game.ChooseCardsRunLeg,
						})
					}
					if len(legs) == 0 {
						return nil
					}
					_, err := g.ChooseCardsRunThenKeyedForEffect(legs, noOneWillHearYourCriesSacrifice, item.SourceCardID, effects.NewContext(g, item).RunData(asked))
					return err
				})),
		},
	})
}

// noOneWillHearYourCriesSacrifice sacrifices every creature the asked seats
// control that they did not keep, as one simultaneous exit. An on-disk key:
// never renamed, never reused.
var noOneWillHearYourCriesSacrifice = effects.RunThen("prompt-run/no-one-will-hear-your-cries-sacrifice", func(ctx *effects.Context, r game.RunDone) error {
	kept := map[uuid.UUID]bool{}
	for _, id := range r.Picks().Cards() {
		kept[id] = true
	}
	var rest []uuid.UUID
	for _, seat := range r.Carry {
		for _, id := range effects.PermanentsControlledByMatching(ctx.Game, seat, effects.Creature()) {
			if !kept[id] {
				rest = append(rest, id)
			}
		}
	}
	if len(rest) == 0 {
		return nil
	}
	return ctx.Game.SacrificeAllKeyedForEffect(r.Source, rest, game.KeyedTail{})
})
