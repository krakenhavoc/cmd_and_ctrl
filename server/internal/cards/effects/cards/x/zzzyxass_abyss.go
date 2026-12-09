package cardsx

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zzzyxas's Abyss — Enchantment {1}{B}{B} (Unhinged, S82 GAP7 f272, #6479):
//
//	"At the beginning of your upkeep, destroy all nonland permanents with the
//	 first name alphabetically among nonland permanents."
//
// The first name is worked out once, as the ability resolves, over every
// nonland permanent's name as the layers give it (compared without regard to
// case, as alpha strike does); then every nonland permanent with exactly that
// name is destroyed together (CR 701.8). Tokens have names, so they count.
// With no nonland permanent (never true while this Abyss is on the
// battlefield, which is one) nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0f863bb9-d73a-485b-b620-fb23510ff6d1",
		Name:         "Zzzyxas's Abyss",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Zzzyxas's Abyss — destroy all nonland permanents with the first name alphabetically among nonland permanents",
				func(g *game.Game, item *game.StackItem) error {
					first, ok := "", false
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.IsLand() {
							continue
						}
						names := game.ObjectNames(c)
						// S11-14: a permanent with all card names has the
						// first card name of the card database among them.
						if game.HasAllCardNames(c) {
							if all := game.CatalogCardNamesForEffect(game.CatalogCardFilter{}); len(all) > 0 {
								names = append(names, all[0])
							}
						}
						for _, n := range names {
							n = strings.ToLower(strings.TrimSpace(n))
							if n != "" && (!ok || n < first) {
								first, ok = n, true
							}
						}
					}
					if !ok {
						return nil
					}
					return effects.DestroyAllMatching{Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
						return !c.IsLand() && game.PermanentHasName(c, first)
					}}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
