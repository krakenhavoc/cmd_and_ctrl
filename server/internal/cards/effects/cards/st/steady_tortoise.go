package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Steady Tortoise // Harried Dash — an Adventure card (CR 715, Alchemy:
// Wilds of Eldraine, S82 GAP7 f133, #6479):
//
//	Steady Tortoise — Creature — Turtle {4}{G}, 3/3
//	  "Ward {2}
//	   Whenever you attack, Steady Tortoise perpetually gets +1/+1. This
//	   ability also triggers if Steady Tortoise is in exile."
//	Harried Dash — Sorcery — Adventure {R}
//	  "Create a 1/1 white Rabbit creature token. It gains haste until end
//	   of turn."
//
// "Whenever you attack" is one trigger per attack declaration (Hollowmurk
// Siege's Abzan mode), from the battlefield and from exile (CR 113.6, the
// owner is "you" there, CR 108.4); the +1/+1 is the card's own perpetual
// change (S7-04), so it keeps growing while it waits on its Adventure. The
// Adventure half makes the Rabbit and gives it haste until end of turn
// (Rootwire Amalgam's token), registered under the "#1" key.
//
// No simplification.
func init() {
	const oracle = "5ff9d055-c7e4-4015-8403-9801516a2605"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Steady Tortoise",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Steady Tortoise — ward {2}"),
			effects.OncePerBatch(effects.Gap7PerpetualSelfWhere(game.EventAttack,
				func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.AttackDeclaredByYou(ev, source.Controller)
				},
				"Steady Tortoise — this creature perpetually gets +1/+1",
				[]game.Mod{game.ModifyPTMod(1, 1)}, game.ZoneExile)),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Harried Dash",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			ids, err := ctx.Game.CreateTokensForEffect(ctx.Controller(), ctx.TextToken(effects.TokenCard("1/1 white Rabbit")), 1, game.TokenEntryOptions{})
			if err != nil {
				return err
			}
			for _, id := range ids {
				if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"haste"},
					Label: "Harried Dash — the Rabbit gains haste until end of turn"}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
