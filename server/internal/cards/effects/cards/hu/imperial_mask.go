package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Imperial Mask — Enchantment {4}{W} (Future Sight, S82, #5594):
//
//	"When this enchantment enters, if it's not a token, each of your teammates
//	 creates a token that's a copy of this enchantment.
//	 You have hexproof. (You can't be the target of spells or abilities your
//	 opponents control.)"
//
// "You have hexproof" is the player keyword (Witchbane Orb). The entry trigger
// has the intervening "if it's not a token" (CR 603.4), read when it enters and
// again as it resolves, and then each teammate creates a token copy of the
// Mask. This table has no team play (OldD088TeammatesOf), so the trigger
// finds no teammate; the clause is still the printed one and does what the text
// does at a table with teams.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "e4c92768-00a1-450f-8fca-81b28b353bb6",
		Name:           "Imperial Mask",
		Completeness:   effects.CompletenessFull,
		PlayerKeywords: []string{effects.KeywordHexproof},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.CardID == source.InstanceID && !source.IsToken()
			}, "Imperial Mask — if it's not a token, each of your teammates creates a token that's a copy of it",
				func(g *game.Game, item *game.StackItem) error {
					src, ok := g.LookupCardForEffect(item.SourceCardID)
					if !ok || src.IsToken() {
						return nil
					}
					ctx := effects.NewContext(g, item)
					for _, mate := range effects.OldD088TeammatesOf(g, item.Controller) {
						if err := (effects.CreateTokenCopy{Controller: mate, Copy: item.SourceCardID, N: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
