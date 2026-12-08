package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// BicycleElementalOracle is Bicycle Elemental's oracle ID.
const BicycleElementalOracle = "0c4c37e4-3764-4b12-88ac-bb95a626b08f"

// Bicycle Elemental — Artifact Creature — Elemental {2}{U}, 2/2 (S82 GAP9
// seam S9-16, #6479):
//
//	"As this creature enters, choose a word.
//	 Each card in your hand with the chosen word in its name, type line,
//	 and/or rules text has cycling {2}. ({2}, Discard that card: Draw a
//	 card.)
//	 Whenever you cycle a card, put a +1/+1 counter on this creature."
//
// The word is S8-35's letters-only word (the owner's Q17 (a)), with no
// minimum length. The grant is Jo Grant's (a zone grant of cycling over
// the hand), reaching the cards whose name, type line or Oracle text has
// the word as a whole word (effects.CardHasWordInNameTypeOrText). Before
// a word is chosen no card has it. Any cycling, granted or printed,
// triggers the third ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     BicycleElementalOracle,
		Name:         "Bicycle Elemental",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseWordAsEnters("Bicycle Elemental — choose a word", 1),
		Grants: []effects.AbilityGrant{{
			Key:       "bicycle-elemental/cycling",
			Zone:      game.ZoneHand,
			Activated: []effects.ActivatedAbility{effects.Cycling("{2}")},
			Text:      "Cycling {2}",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilitiesInZone(game.ZoneHand, func(card *game.Card, _ *game.Game, source *game.Card) bool {
				return source != nil && card.Owner == source.Controller && effects.CardHasWordInNameTypeOrText(card, effects.ChosenWordOf(source))
			}, "bicycle-elemental/cycling"),
				"Each card in your hand with the chosen word in its name, type line, and/or rules text has cycling {2}."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCycle("Bicycle Elemental — put a +1/+1 counter on this creature", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
