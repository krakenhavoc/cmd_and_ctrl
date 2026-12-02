package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kinsbaile Borderguard — Creature — Kithkin Soldier {1}{W}{W}, 1/1 (Morningtide, #5592):
//
//	"This creature enters with a +1/+1 counter on it for each other Kithkin you
//	 control.
//	 When this creature dies, create a 1/1 white Kithkin Soldier creature token
//	 for each counter on it."
//
// Éomer's entry counters counted over the other Kithkin its controller controls
// as it enters (CR 614.1c), and Hangarback Walker's dies trigger reading the
// counters it had as it last existed (CR 603.10, 608.2h): every kind of counter,
// not only +1/+1, counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b420d983-4edf-4cc1-b442-af2b67e49c76",
		Name:         "Kinsbaile Borderguard",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B19EntersWithCountersCounted(game.CounterPlusOne, func(g *game.Game, src *game.Card) int {
				n := 0
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == src.Controller && c.InstanceID != src.InstanceID && c.HasSubtype(src.TextSubtype("Kithkin")) {
						n++
					}
				}
				return n
			}, "Kinsbaile Borderguard enters with a +1/+1 counter on it for each other Kithkin you control"),
		},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventLTB},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.CardDied(ev, source)
			},
			Key: "Kinsbaile Borderguard — create a Kithkin Soldier token for each counter on it",
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				info, _ := ctx.TriggeringPermanent()
				n := 0
				for _, c := range info.Counters {
					n += c
				}
				if n <= 0 {
					return nil
				}
				return effects.CreateToken{Controller: item.Controller, Template: effects.TokenCard("1/1 white Kithkin Soldier"), N: n}.Apply(ctx)
			},
		}},
	})
}
