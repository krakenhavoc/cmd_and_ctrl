package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Louvaq, the Aberrant — Legendary Creature — Mutant {2}{G}{U}, 3/4
// (Mystery Booster 2 playtest, S82 S9-20, #6479):
//
//	"Protection from modified creatures (Modified creatures have a power,
//	 toughness, or ability different than their printed versions.)
//	 At the beginning of each player's end step, you may put a +1/+1
//	 counter on target creature that player controls."
//
// The protection is the engine's quality (game.ProtectionFromModifiedCreatures,
// modified.go): the reminder text is the definition, so a creature with a
// counter, an anthem, an Equipment's bonus, a granted or lost ability or a
// copy of another card is modified, and one that is exactly its printed self
// (its own text included) is not. The trigger is every player's end step;
// its target is a creature the player whose end step it is controls, chosen
// as it goes on the stack (CR 603.3d), and the counter is optional (CR
// 603.5). Note the counter makes that creature modified.
//
// No simplification.
func init() {
	const label = "Louvaq, the Aberrant — you may put a +1/+1 counter on target creature that player controls"
	effects.Register(effects.Spec{
		OracleID:        "6068fe7b-2b44-4472-a001-e35dfe52251e",
		Name:            "Louvaq, the Aberrant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.ProtectionFromModifiedCreatures},
		Triggered: []game.TriggeredAbility{effects.Targeting(effects.Optional(
			effects.On(game.EventBeginEndStep, func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true }, label,
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							return effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
						}
					}
					return nil
				}),
			"Put a +1/+1 counter on the target creature?"),
			effects.TargetCreature("target creature that player controls", func(g *game.Game, _ uuid.UUID, c game.Card) bool {
				return len(g.Seats) > 0 && c.Controller == g.Seats[g.Turn.ActiveSeat].ID
			}))},
	})
}
