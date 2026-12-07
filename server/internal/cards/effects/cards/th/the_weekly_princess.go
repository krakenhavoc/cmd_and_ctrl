package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Weekly Princess — {1}{R}{G} Legendary Creature — Human Noble 3/3
// (Unknown Event, GAP7 batch f245, #6479):
//
//	"If it's neither day nor night, it becomes day as The Weekly Princess
//	 enters.
//	 Whenever night becomes day, put a +1/+1 counter on The Weekly Princess.
//	 Then if she has seven or more +1/+1 counters on her, she deals damage
//	 equal to her power to each opponent.
//	 When The Weekly Princess leaves the battlefield, it stops being day or
//	 night."
//
// The as-enters clause and the flip trigger are the day and night cards'
// (CR 731.1a: only a flip counts, not the first designation; "night becomes
// day" is the flip whose new designation is day). The damage is one
// damage event from her to each opponent, with her power read as the effect
// resolves (her last known power if she has gone, CR 608.2h). "Stops being
// day or night" is game.StopBeingDayOrNightForEffect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3088d1ba-a478-4657-8675-195fc4f7d23c",
		Name:         "The Weekly Princess",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.BecomesDayAsEnters(),
		Triggered: []game.TriggeredAbility{
			effects.WheneverNightBecomesDay("The Weekly Princess — put a +1/+1 counter on her, then if she has seven or more, she deals damage equal to her power to each opponent",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.AddCounter{Target: ctx.Source(), Kind: "+1/+1", N: 1}).Apply(ctx); err != nil {
						return err
					}
					if !effects.OnBattlefield(g, ctx.Source()) {
						return nil
					}
					self, ok := g.LookupCardForEffect(ctx.Source())
					if !ok || self.Counters["+1/+1"] < 7 {
						return nil
					}
					return effects.DamageToEachOpponent(g, item, effects.SourcePowerNow(ctx))
				}),
			effects.WhenThisLeaves("The Weekly Princess — it stops being day or night", effects.Do(effects.StopBeingDayOrNight{})),
		},
	})
}
