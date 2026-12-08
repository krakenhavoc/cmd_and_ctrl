package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Keeper of Favorite Cards — Legendary Creature — Human Soldier {2}{W}, 2/3
// (Unknown Event playtest, S82 seam S10-20, #6479):
//
//	"Whenever The Keeper of Favorite Cards enters or attacks, choose a nonland
//	 card name and add it to your favorites list for this game. (You can have
//	 limitless favorites.)
//	 Your favorite creatures get +1/+0.
//	 Whenever you cast one of your favorite noncreature spells, create a 1/1
//	 white Soldier creature token."
//
// The favorites list is the player's own (game.Player.Favorites, favorites.go,
// the buddy list's shape): it outlasts the Keeper, and only the Keeper's own
// statics and triggers read it. The name is chosen on S8-12's nonland
// card-name prompt (checked against the card database, CR 201.4b-d), as
// resolution of the trigger.
//
// "Your favorite creatures" are the creatures with a name on your favorites
// list, whoever controls them: the possessive is on "favorite", as in "one of
// your favorite noncreature spells". "One of your favorite noncreature spells"
// is a noncreature spell you cast whose name (either half of a split card) is on
// the list.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f58ed542-11cb-421a-a635-ab37cc19dc66",
		Name:         "The Keeper of Favorite Cards",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("The Keeper of Favorite Cards — choose a nonland card name and add it to your favorites list",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					g.QueueCardNameChoiceKeyedNonlandForEffect(ctx.Controller(), ctx.Source(),
						"The Keeper of Favorite Cards — choose a nonland card name for your favorites list", ctx.ItemTail(keeperAddsAFavorite))
					return nil
				}),
			effects.WheneverYouCast(keeperFavoriteNoncreatureSpell, "The Keeper of Favorite Cards — create a 1/1 white Soldier creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Soldier"), N: 1})),
		},
		Static: []game.StaticAbility{{
			Label:    "Your favorite creatures get +1/+0.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.IsCreature() && game.IsFavoritePermanent(*target, g.FavoritesForEffect(source.Controller))
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Power++
			},
		}},
	})
}

// keeperAddsAFavorite adds the chosen name (the tail's Word) to the
// controller's favorites list. An on-disk key: never renamed, never reused.
var keeperAddsAFavorite = effects.CardTail("card-name/the-keeper-of-favorite-cards", func(ctx *effects.Context, o game.TailOutcome) error {
	ctx.Game.AddFavoriteForEffect(ctx.Controller(), ctx.Source(), o.Tail.Word)
	return nil
})

// keeperFavoriteNoncreatureSpell is "one of your favorite noncreature spells".
func keeperFavoriteNoncreatureSpell(g *game.Game, caster uuid.UUID, c game.Card) bool {
	return !c.IsCreature() && game.IsFavoriteSpell(c, g.FavoritesForEffect(caster))
}
