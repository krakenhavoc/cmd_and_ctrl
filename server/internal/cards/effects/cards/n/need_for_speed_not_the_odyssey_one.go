package cardsn

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Need for Speed (Not the Odyssey One) — Enchantment {3}{R} (Unknown
// Event, S82 GAP10 seam S10-08, #6479):
//
//	"Start your engines!
//	 As long as your speed is 1 or higher, creatures you control have haste.
//	 The same is true for speed 2 and higher and trample, speed 3 or higher
//	 and first strike, and speed 4 and higher and super haste. (You may put
//	 a creature with super haste from your hand onto the battlefield tapped
//	 and attacking during your declare attackers step. You may pay its mana
//	 cost any time during your next turn. At the beginning of that turn's
//	 end step, if you haven't paid its mana cost, you lose the game. Wait. 4
//	 and higher?)"
//
// Speed is the engine's (CR 702.179, ADR 0138): Start your engines! and
// the cap at 4. Haste, trample and first strike are layer-6 grants to the
// creatures you control, each switched on by your speed. Super haste is
// what the reminder text says it is: something a creature card in your
// hand uses, so at speed 4 the creature cards in your hand have it
// (SuperHasteToCreaturesInHandAtSpeed, game/super_haste.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0979b529-7427-4d5e-9bc7-6909ad4e8853",
		Name:            "Need for Speed (Not the Odyssey One)",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{effects.StartYourEngines},
		Static: []game.StaticAbility{
			needForSpeedGrant(1, "haste"),
			needForSpeedGrant(2, "trample"),
			needForSpeedGrant(3, "first strike"),
		},
		SpecialActionGrants: []game.SpecialActionGrant{effects.SuperHasteToCreaturesInHandAtSpeed(4)},
	})
}

// needForSpeedGrant is "as long as your speed is <min> or higher,
// creatures you control have <keyword>".
func needForSpeedGrant(min int, keyword string) game.StaticAbility {
	s := effects.KeywordGrant(effects.CreaturesYouControl, keyword)
	s.Label = "As long as your speed is " + strconv.Itoa(min) + " or higher, creatures you control have " + keyword + "."
	applies := s.AppliesTo
	s.AppliesTo = func(target *game.Card, g *game.Game, source *game.Card) bool {
		return effects.YourSpeed(g, effects.SpeedPlayerOf(source)) >= min && applies(target, g, source)
	}
	return s
}
