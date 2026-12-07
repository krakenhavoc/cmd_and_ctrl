package cardsst

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Strixhaven Rivalry — Plane — Arcavios (Unknown Event playtest, S82 seam
// S8-13, #6479):
//
//	"When you planeswalk here, each player enrolls in a Strixhaven college
//	 for as long this plane remains face up.
//	 Whenever you cast a spell that shares a color with your college, put a
//	 +1/+1 counter on up to one target creature.
//	 Whenever chaos ensues, double the number of each kind of counter on any
//	 number of target permanents you control."
//
// Each player, starting with the planar controller and in turn order, picks
// one of the five colleges (Lorehold red-white, Prismari blue-red, Quandrix
// green-blue, Silverquill white-black, Witherbloom black-green) in the open;
// the college is theirs while this plane object stays face up
// (PlaneAffiliationChoice, game.JoinOnPlaneForEffect). "You" is the planar
// controller (CR 901.6). A spell shares a colour with the college when one of
// its colours is one of the college's two (CR 105.4), read as it is cast. The
// chaos ability doubles each kind of counter on each target (CR 701.10e).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f9bcc52c-7482-41aa-869c-ba488a710119",
		Name:         "Strixhaven Rivalry",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Strixhaven Rivalry — each player enrolls in a Strixhaven college", func(g *game.Game, item *game.StackItem) error {
				return effects.PlaneAffiliationChoice{Kind: game.AffiliationCollege}.Apply(effects.NewContext(g, item))
			}),
			effects.Targeting(effects.WheneverYouCast(sharesAColorWithYourCollege(),
				"Strixhaven Rivalry — put a +1/+1 counter on up to one target creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							if err := (effects.AddCounter{Target: t.ID, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
								return err
							}
						}
					}
					return nil
				}), effects.TargetCreature("up to one target creature").WithCount(0, 1)),
			effects.Targeting(effects.WheneverChaosEnsues("Strixhaven Rivalry — double the number of each kind of counter on any number of target permanents you control",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, t := range ctx.LegalTargets() {
						if t.Kind == game.TargetCard {
							if err := effects.B17DoubleCountersOn(ctx, t.ID); err != nil {
								return err
							}
						}
					}
					return nil
				}), effects.TargetPermanent("any number of target permanents you control", effects.YouControl()).WithCount(0, 0)),
		},
	})
}

// sharesAColorWithYourCollege is "a spell that shares a color with your
// college": one of the spell's colours is one of the caster's college's.
// A player with no college shares nothing.
func sharesAColorWithYourCollege() effects.CardPredicate {
	return func(g *game.Game, caster uuid.UUID, c game.Card) bool {
		colors := effects.CollegeColors(g.PlaneAffiliationForEffect(caster, game.AffiliationCollege))
		if colors == "" {
			return false
		}
		for _, col := range c.EffectiveColors() {
			if strings.Contains(colors, col) {
				return true
			}
		}
		return false
	}
}
