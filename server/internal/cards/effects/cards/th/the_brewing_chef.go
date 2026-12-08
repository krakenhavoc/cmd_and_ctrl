package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Brewing Chef — Legendary Creature — Human Chef {2}{G}{W}{U}, 3/3
// (Unknown Event playtest, S82 gap8 g024, seam S8-12, #6479):
//
//	"When The Brewing Chef enters, look at the top six cards of your
//	 library. You may reveal a card from among them that creates a token
//	 and put it into your hand. Put the rest on the bottom of your library
//	 in a random order.
//	 Creature tokens you control get +1/+1 for each differently named token
//	 you control."
//
// "A card that creates a token" is S8-12's fact of the card's oracle text
// (game.CreatesAToken: an instruction to create a token, reminder text
// included, so an investigate card creates a Clue), read through its oracle
// ID. Monumental Henge's look-and-reveal does the rest.
//
// The anthem counts the different names among the tokens you control (CR
// 201.2: two objects are differently named when they share no name); a
// face-down token has no name and is not counted. It applies to creature
// tokens only, itself never (it is not a token).
//
// No simplification.
func init() {
	const name = "The Brewing Chef"
	effects.Register(effects.Spec{
		OracleID:     "46a87237-ff14-4b74-ba7f-ad21ab5ee837",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — look at the top six cards; you may reveal one that creates a token and put it into your hand",
				func(g *game.Game, item *game.StackItem) error {
					player := item.Controller
					return effects.TakeFromLibraryToHand{
						Player:   player,
						Cards:    g.LookAtTopOfLibraryForEffect(player, 6),
						Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return game.CreatesAToken(c) },
						Max:      1,
						Optional: true,
						Label:    name + " — you may reveal a card that creates a token and put it into your hand",
						Key:      effects.TakeRevealRestBottomRandom,
					}.Apply(effects.NewContext(g, item))
				}),
		},
		Static: []game.StaticAbility{{
			Label:    "Creature tokens you control get +1/+1 for each differently named token you control.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.Controller == source.Controller && target.IsToken() && target.IsCreature()
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
				n := effects.DifferentlyNamedTokensControlledBy(g, source.Controller)
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}
