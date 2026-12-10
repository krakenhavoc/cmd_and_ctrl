package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Karn — Vanguard (Vanguard series, hand +1, life +6):
//
//	"Each noncreature artifact you control is an artifact creature with power
//	 and toughness each equal to its mana value."
//
// Two layered statics of a vanguard, working from its owner's command zone (CR
// 902.7, ADR 0232), over each artifact its owner controls that is not a
// creature: the creature type is added in layer 4 and the power and toughness
// set in layer 7b at its mana value (an X in a cost counts as 0, CR 202.3e), as
// Karn, the Great Creator's +1 does for one artifact. They are read live, so a
// noncreature artifact that enters is a creature at once and one that stops
// being one (it leaves, or is a creature of its own) no longer is. A creature
// artifact is not touched, and a token that is no copy has mana value 0 and so
// is a 0/0 that dies. The set of artifacts is fixed where the effect first
// applies (CR 613.6, layer 4), before its own creature type is added, so the
// later layer 7b pass reads the printed type line, not the creature it has
// become. No simplification.
func init() {
	plain := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller && target.IsArtifact() && !target.PrintedIsCreature()
	}
	typeStatic := game.StaticAbility{
		Label:     "Each noncreature artifact you control is an artifact creature.",
		Layer:     game.Layer4Type,
		AppliesTo: plain,
		Apply:     effects.AddTheCreatureTypeOnce,
	}
	ptStatic := game.StaticAbility{
		Label:     "Each noncreature artifact you control has power and toughness each equal to its mana value.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7B_Set,
		AppliesTo: plain,
		Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
			mv := target.ManaValue()
			c.Power, c.Toughness = mv, mv
		},
	}
	effects.Register(effects.Spec{
		OracleID:     "1cd1c251-a813-49d9-a8f7-5e6c977902e6",
		Name:         "Karn",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{typeStatic, ptStatic},
	})
}
