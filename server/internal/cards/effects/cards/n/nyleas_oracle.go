package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nylea's Oracle — Creature — Centaur Druid {G}{G}, 3/1 (Alchemy: Foundations, set yfra; S82 GAP7 batch f137, #6479):
//
//	"When this creature enters, conjure X cards named Nylea's Oracle into
//	 your library, where X is your devotion to green, then shuffle. Then if
//	 there are more cards in your library than your starting deck, creatures
//	 you control get +X/+X and gain haste until end of turn."
//
// X is read once as the ability resolves (devotion counts this creature's
// own {G}{G}). The conjured cards are real cards (CR 400.3); the library is
// shuffled even when X is 0. "Your starting deck" is the number of cards
// the deck held when the game began (Player.StartingDeckSize, S7-06), the
// library size is read after the shuffle, and the creatures pumped are the
// ones you control as the ability resolves (CR 611.2c).
//
// No simplification.
func init() {
	const name = "Nylea's Oracle"
	const label = "Nylea's Oracle — conjure X cards named Nylea's Oracle into your library, then shuffle; if your library is bigger than your starting deck, creatures you control get +X/+X and haste"
	effects.CheckConjure(name, effects.Conjure{Names: []string{name}, Zone: game.ZoneLibrary})
	effects.Register(effects.Spec{
		OracleID:     "3c8580b0-d0b2-478e-b4fa-3203c4579d23",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := effects.DevotionTo(g, item.Controller, ctx.TextColor("G"))
				if x > 0 {
					names := make([]string, x)
					for i := range names {
						names[i] = name
					}
					if err := (effects.Conjure{Names: names, Zone: game.ZoneLibrary, Shuffle: true}).Apply(ctx); err != nil {
						return err
					}
				} else if err := (effects.ShuffleLibrary{}).Apply(ctx); err != nil {
					return err
				}
				p := g.PlayerByIDForEffect(item.Controller)
				if p == nil || p.Library == nil || p.Library.Size() <= p.StartingDeckSize {
					return nil
				}
				match := effects.And(effects.Creature(), effects.YouControl())
				if err := (effects.BoostUntilEOT{Match: match, Power: x, Toughness: x, Label: label}).Apply(ctx); err != nil {
					return err
				}
				return effects.GrantKeywordUntilEOT{Match: match, Keywords: []string{"haste"}, Label: label}.Apply(ctx)
			}),
		},
	})
}
