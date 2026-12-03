package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hamza, Might of the Yathan — Legendary Creature — Elephant Warrior
// {2}{W}{B}{G}, 5/6 (Alchemy: Tarkir: Dragonstorm, S82 GAP7 batch f112,
// #6479):
//
//	"Whenever a creature you control is turned face up, it endures X, where
//	 X is that creature's toughness.
//	 Landfall — Whenever a land you control enters, seek a creature card and
//	 manifest it."
//
// X is the turned-up creature's toughness as it is face up, read as the
// trigger resolves. Endure (CR 701.6x, endure_n.go) puts X +1/+1 counters on
// it or creates an X/X Spirit, at its controller's choice. The landfall seek
// (seek.go, seam S7-03) takes one creature card at random and manifests it
// straight from the library.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a06a5a46-612e-4cd2-8a21-3857ace4b1f9",
		Name:         "Hamza, Might of the Yathan",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventTurnedFaceUp, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.Controller == source.Controller && c.IsCreature()
			}, "Hamza, Might of the Yathan — it endures X, where X is its toughness",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					if ctx.Item.Trigger == nil {
						return nil
					}
					id := ctx.Item.Trigger.Event.CardID
					c, ok := ctx.Game.LookupCardForEffect(id)
					if !ok {
						return nil
					}
					return effects.EndureN(ctx, id, c.CurrentToughness(), "Hamza, Might of the Yathan")
				}))),
			effects.Landfall("Hamza, Might of the Yathan — seek a creature card and manifest it",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.S82F112SeekOnto(ctx, func(c game.Card) bool { return c.IsCreature() }, 1,
						game.ZoneEntryOptions{FaceDown: game.FaceDownManifested})
				}))),
		},
	})
}
