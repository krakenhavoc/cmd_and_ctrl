package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Karona, False God — Legendary Creature — Avatar {1}{W}{U}{B}{R}{G}, 5/5 (Secret
// Lair Drop):
//
//	"Haste
//	 At the beginning of each player's upkeep, that player untaps Karona and gains
//	 control of it.
//	 Whenever Karona attacks, creatures of the creature type of your choice get
//	 +3/+3 until end of turn."
//
// Haste is printed. The upkeep trigger is Karona's own and goes on the stack under
// its current controller at every player's upkeep; as it resolves, the player
// whose upkeep it is untaps it and takes control of it with no duration (CR 611.2a),
// a new timestamp each time (CR 613.7), so the latest taker keeps it. A Karona that
// has left, or come back as a new object, is not taken. The attack trigger asks for
// a creature type as it resolves (Tribal Unity's prompt) and gives +3/+3 until end
// of turn to every creature of that type, any player's, fixed as the answer arrives
// (CR 611.2c); a changeling counts as every type.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9ea1f10c-5ceb-4ac0-84c6-29046dea649a",
		Name:            "Karona, False God",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Kind == game.EventBeginUpkeep && ev.Actor != uuid.Nil
			}, "Karona, False God — that player untaps Karona and gains control of it", effects.OldC002KaronaUpkeep),
			effects.On(game.EventAttack, effects.ThisAttacked, "Karona, False God — creatures of the creature type of your choice get +3/+3 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "Karona, False God — choose a creature type",
						effects.NewContext(g, item).ItemTail(effects.OldC002KaronaTypeChosen))
					return nil
				}),
		},
	})
}
