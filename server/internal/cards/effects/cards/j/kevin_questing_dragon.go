package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kevin, Questing Dragon — Legendary Creature — Dragon {4}{R}{R}{R}{R}, 8/8
// (Unknown Event playtest, gap7 f061, #6479):
//
//	"Kevin can't be countered, devour 2
//	 Flying, mountainwalk, rampage 2, bushido 2, trample over planeswalkers
//	 Damage can't be prevented.
//	 Players can't gain life.
//	 Whenever Kevin deals combat damage to a player, gain control of target
//	 land that player controls. Untap it."
//
// "Can't be countered" is the spec's CantBeCountered (Balustrade Wurm's); devour
// is Mycoloth's as-enters sacrifice, bushido the shared trigger, and flying,
// mountainwalk, rampage and trample over planeswalkers are printed keywords
// (CR 702.19c for the last). The two statics are Leyline of Punishment's.
// The land is chosen as the trigger goes on the stack, among the lands the
// damaged player controls (Rustmouth Ogre's read), and is taken for good
// (CR 611.2a, no duration) and untapped as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "5eecbb84-0481-45c9-a138-c7faed6846ad",
		Name:                  "Kevin, Questing Dragon",
		Completeness:          effects.CompletenessFull,
		CantBeCountered:       true,
		PrintedKeywords:       []string{"flying", "mountainwalk", "rampage 2", game.KeywordTrampleOverPlaneswalkers},
		Replacements:          []game.ReplacementEffect{effects.Devour("Kevin, Questing Dragon", 2)},
		DamageCantBePrevented: effects.DamageCantBePreventedStatic(),
		CantGainLife:          effects.PlayersCantGainLife(),
		Triggered: []game.TriggeredAbility{
			effects.Bushido(2, "Kevin, Questing Dragon"),
			effects.Targeting(effects.WheneverThisDealsCombatDamageToAPlayer(
				"Kevin, Questing Dragon — gain control of target land that player controls and untap it",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind != game.TargetCard {
							continue
						}
						if err := (effects.GainControl{Target: t.ID, Duration: game.IndefiniteDuration(),
							Label: "Kevin, Questing Dragon — gain control of the land"}).Apply(ctx); err != nil {
							return err
						}
						return effects.UntapTarget{Target: t.ID}.Apply(ctx)
					}
					return nil
				}),
				effects.ControlledByThatPlayer(effects.TargetPermanent("target land that player controls", effects.Land()))),
		},
	})
}
