package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Stylish Spellslayer — Legendary Creature — Demon Assassin Performer
// {4}{Z}, 4/4 (Unknown Event playtest, S82 gap8 g034, seam S8-19, #6479):
//
//	"({Z} is rainbow mana, one mana from any source that could add two or
//	 more colors of mana. This card is all colors.)
//	 Each other creature you control gets +1/+1 for each differently named
//	 counter on it plus another +1/+1 for each color it is.
//	 {1}{Z}: Put a style counter on target creature."
//
// The anthem counts, for each other creature you control, the kinds of
// counter on it (each kind with at least one counter is one name) and its
// colours as layer 5 left them (CR 105.2, 613.4c reads after layer 5).
// {Z} is S8-19's rainbow mana.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e8d70392-c848-4867-9ee5-01e568e3fa8d",
		Name:         "The Stylish Spellslayer",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label:    "Each other creature you control gets +1/+1 for each differently named counter on it plus another +1/+1 for each color it is.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID != source.InstanceID && target.Controller == source.Controller && target.IsCreature()
			},
			Apply: func(c *game.Characteristic, target *game.Card, _ *game.Game, _ *game.Card) {
				n := len(c.Colors)
				for _, k := range target.Counters {
					if k > 0 {
						n++
					}
				}
				c.Power += n
				c.Toughness += n
			},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{Z}: Put a style counter on target creature.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{1}{Z}"),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					return effects.AddCounter{Target: t.ID, Kind: "style", N: 1}.Apply(ctx)
				}
				return nil
			},
		}},
	})
}
