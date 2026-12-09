package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Fish Brewer — Legendary Creature — Human Wizard {4}{U}, 4/4 (Unknown
// Event, S82 GAP11 k005, #6479):
//
//	"When The Fish Brewer enters the battlefield or attacks, create a 1/1
//	 Fish creature token that's all colors.
//	 If another permanent entering the battlefield causes a triggered
//	 ability of a permanent you control to trigger, tap any number of Fish
//	 you control. That ability triggers an additional time for each Fish
//	 tapped this way."
//
// The Fish token is defined in full by the card's own text (Q18 (a)): a
// 1/1 Fish creature that is all five colours, with no abilities.
//
// The second ability is a CR 603.2d count modifier that asks first (S11-05,
// game/trigger_tap_ask.go): as an ability of a permanent its controller
// controls triggers because another permanent entered, they choose any
// number of their untapped Fish to tap, and the ability triggers once more
// for each one tapped. The question holds the trigger batch, so the extra
// instances are ordered with the rest (CR 603.3b). The Fish Brewer
// entering itself is not "another permanent".
//
// No simplification.
func init() {
	const oracle = "5e5264df-4dd5-4068-b828-0b33ec4d4636"
	effects.DefineTokenByText(fishBrewerFish, oracle)
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "The Fish Brewer",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("The Fish Brewer — create a 1/1 Fish creature token that's all colors",
				func(g *game.Game, item *game.StackItem) error {
					return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(effects.TokenCard(fishBrewerFish)), 1)
				}),
		},
		TriggerDoublers: []game.TriggerDoubler{{
			Label:            "The Fish Brewer",
			RowLabel:         "Abilities of your permanents that trigger when another permanent enters trigger an additional time for each Fish you tap.",
			PerTappedSubtype: "Fish",
			Applies: func(g *game.Game, q game.TriggerDoublingQuery) bool {
				return !q.FromSpell && q.SourceIsPermanent && q.HasSubject && effects.IsEntering(q.Event) &&
					q.Subject != q.Doubler.InstanceID && q.SourceLKI.Controller == q.DoublerLKI.Controller
			},
		}},
	})
}

// fishBrewerFish is the Fish token row, defined by The Fish Brewer's text.
const fishBrewerFish = "1/1 white and blue and black and red and green Fish"
