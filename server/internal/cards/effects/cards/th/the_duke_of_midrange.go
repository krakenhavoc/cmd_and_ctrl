package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Duke of Midrange — Legendary Creature — Lhurgoyf Wizard {2}{B}{R}{G},
// */1+* (Unknown Event, S82 gap7 batch f074, #6479):
//
//	"When The Duke of Midrange enters the battlefield, choose one of
//	 Thoughtseize, Lightning Bolt, or Abrupt Decay. Cast a copy of the chosen
//	 card without paying its mana cost.
//	 The Duke of Midrange's power is equal to the number of card types among
//	 cards in all graveyards and its toughness is equal to that number plus 1."
//
// The size is Tarmogoyf's characteristic-defining ability (Pyrogoyf's code).
// The choice is made as the trigger resolves, and the copy is made outside
// the game from the named card's Oracle record and cast during the
// resolution for {0} (CR 707.13, 707.12, 608.2g; Garth One-Eye's seam); a
// copy nobody casts ceases to exist.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "98d7a603-e9df-47fc-921c-974e29c5af8b",
		Name:         "The Duke of Midrange",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "Power is equal to the number of card types among cards in all graveyards, and its toughness is that number plus 1.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7A_CDA,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID
			},
			Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, _ *game.Card) {
				n := game.DistinctCardTypesInAllGraveyards(g)
				c.Power = n
				c.Toughness = n + 1
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Duke of Midrange — choose Thoughtseize, Lightning Bolt or Abrupt Decay and cast a copy of it",
				func(g *game.Game, item *game.StackItem) error {
					options := make([]game.ChoiceOption, len(dukeOfMidrangeNames))
					for i, n := range dukeOfMidrangeNames {
						options[i] = game.ChoiceOption{Label: n}
					}
					return effects.PickOption{
						Question: "The Duke of Midrange — choose one of Thoughtseize, Lightning Bolt, or Abrupt Decay",
						Options:  options,
						ThenKey:  dukeOfMidrangeChosen,
						WithItem: true,
						Words:    dukeOfMidrangeNames,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var dukeOfMidrangeNames = effects.CheckNamedCardCopies("The Duke of Midrange",
	[]string{"Thoughtseize", "Lightning Bolt", "Abrupt Decay"})

// dukeOfMidrangeChosen makes the copy of the chosen card and offers its free
// cast. An on-disk key: never renamed, never reused.
var dukeOfMidrangeChosen = effects.OptionPickThen("option-pick/the-duke-of-midrange-card", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil {
		return nil
	}
	name := r.Option.Label
	if r.Index >= 0 && r.Index < len(r.Words) {
		name = r.Words[r.Index]
	}
	// A caster who has left the game makes no copy (ErrPlayerNotFound).
	_, _ = ctx.Game.CopyNamedCardAndOfferCastForEffect(game.CardCopyOffer{
		Player:           ctx.Controller(),
		Source:           ctx.Source(),
		SourceName:       "The Duke of Midrange",
		Cost:             "{0}",
		Timing:           game.TimingFlash,
		DuringResolution: true,
	}, name)
	return nil
})
