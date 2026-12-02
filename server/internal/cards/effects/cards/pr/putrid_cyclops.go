package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Putrid Cyclops — Creature — Zombie Cyclops {2}{B}, 3/3 (Future Sight, #5594):
//
//	"When this creature enters, scry 1, then reveal the top card of your
//	 library. This creature gets -X/-X until end of turn, where X is that
//	 card's mana value."
//
// Sifter Wurm's scry-then-reveal: the scry's continuation (a registered tail)
// reveals the card now on top and reads its mana value from the library (a
// land is 0); the Cyclops then gets -X/-X until end of turn. An empty library
// reveals nothing and X is 0. If the Cyclops has left the battlefield by then
// the shrink has nothing to shrink.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8bcb0f45-902d-41d6-a10c-60bc27befd30",
		Name:         "Putrid Cyclops",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Putrid Cyclops — scry 1, then reveal the top card of your library; this creature gets -X/-X until end of turn, X that card's mana value",
				func(g *game.Game, item *game.StackItem) error {
					return effects.Scry{Player: item.Controller, N: 1,
						ThenTail: game.KeyedTail{Ref: putridCyclopsReveal, Player: item.Controller}}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// putridCyclopsReveal is the clause after the scry. An on-disk key.
var putridCyclopsReveal = effects.CardTail("putrid-cyclops/reveal-shrink", func(ctx *effects.Context, _ game.TailOutcome) error {
	card, mv, err := effects.RevealTopReadingManaValue(ctx, "Putrid Cyclops — reveal the top card of your library")
	if err != nil || card == uuid.Nil || mv <= 0 {
		return err
	}
	src := ctx.Source()
	if !effects.OnBattlefield(ctx.Game, src) {
		return nil
	}
	return effects.BoostUntilEOT{Target: src, Power: -mv, Toughness: -mv, Label: "Putrid Cyclops — -X/-X"}.Apply(ctx)
})
