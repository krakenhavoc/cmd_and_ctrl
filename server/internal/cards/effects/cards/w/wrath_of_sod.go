package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wrath of Sod — Sorcery {2}{G}{W} (Mystery Booster 2 playtest, S82 GAP10,
// seam S10-13 on owner answer Q27 (a), #6479):
//
//	"Put a manabond counter on all creatures. (They lose all other abilities
//	 and become lands with "{T}: Add one mana of this card's color.")"
//
// Each creature on the battlefield as it resolves gets a manabond counter.
// The counter's own effect (effects.CounterManabond, game/counter_statics.go)
// makes whatever permanent bears one a land with no other abilities and
// "{T}: Add one mana of this card's color", for as long as the counter
// stays. "This card's color" is the owner's Q27 reading: a permanent of
// several colours adds one mana of any one of them, a colourless one adds
// {C} (docs/rulings/un-readings.md, Q27). It is filed Full with the reading
// as its one caveat (CaveatIsReading, S82 GAP11 k021).
func init() {
	effects.RegisterManabondCounter()
	effects.Register(effects.Spec{
		OracleID:        "69909846-94f9-4b2c-918f-274ba2aa4279",
		Name:            "Wrath of Sod",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats: []string{
			"Following the owner's reading, a creature turned into a land this way adds one mana of any one of its colors, or {C} if it is colorless.",
		},
		Purpose: game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if !c.IsCreature() {
					continue
				}
				if err := (effects.AddCounter{Target: c.InstanceID, Kind: effects.CounterManabond, N: 1}).Apply(ctx.AsGroupMember()); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
