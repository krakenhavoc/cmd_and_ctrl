package cardsch

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chronicler of Worship — Creature — Human Monk {1}{G}, 1/1 (Alchemy:
// Kamigawa, S82 GAP7 f205, #6479):
//
//	"When Chronicler of Worship enters the battlefield, put a random Shrine
//	 card from among the top seven cards of your library into your hand. It
//	 perpetually gains "This spell costs {1} less to cast." Then shuffle.
//	 {T}: Add one mana of any color."
//
// The Shrine is chosen by the keyed pick stream among the top seven cards (a
// Shrine read as the card is now); it goes to your hand unrevealed, gains the
// perpetual cost reduction (S7-04's ModPerpetualCostLess) and the library is
// shuffled, whether or not a Shrine was found.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c30c5fa9-6d90-4a51-aef3-003c357401ac",
		Name:         "Chronicler of Worship",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Chronicler of Worship — put a random Shrine card from among the top seven cards of your library into your hand; it perpetually costs {1} less; then shuffle",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					you := ctx.Controller()
					if p := ctx.Game.PlayerByIDForEffect(you); p != nil && p.Library != nil {
						cards := p.Library.Cards
						var shrines []uuid.UUID
						for i := len(cards) - 1; i >= 0 && i >= len(cards)-7; i-- {
							if cards[i].HasSubtype("Shrine") {
								shrines = append(shrines, cards[i].InstanceID)
							}
						}
						if len(shrines) > 0 {
							id := ctx.Game.ChooseAtRandomForEffect(effects.RandomDraw(ctx), shrines, 1)[0]
							if err := ctx.Game.TakeFromLibraryToHandKeyedForEffect(you, []uuid.UUID{id}, game.KeyedTail{}); err != nil {
								return err
							}
							if err := effects.PerpetuallyModifyCard(ctx, id, game.PerpetualCostLessMod(1)); err != nil {
								return err
							}
						}
					}
					return ctx.Game.ShuffleLibraryForEffect(you)
				}))),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|B|R|G}",
			Label:    "{T}: Add one mana of any color.",
		}},
	})
}
