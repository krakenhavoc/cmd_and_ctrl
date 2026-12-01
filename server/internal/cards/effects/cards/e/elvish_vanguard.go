package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elvish Vanguard — Creature — Elf Warrior {1}{G}, 1/1 (Secret Lair Drop):
//
//	"Whenever another Elf enters, put a +1/+1 counter on this creature."
//
// Kavu Monarch's trigger over any other Elf, whoever controls it (CR 603.6a),
// with the creature type read as it enters and through the source's own text
// (CR 612.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4163aa30-7e3d-424f-b003-f4a300f0071e",
		Name:         "Elvish Vanguard",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.CardID == source.InstanceID {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.IsCreature() && c.HasSubtype(source.TextSubtype("Elf"))
			}, "Elvish Vanguard — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
