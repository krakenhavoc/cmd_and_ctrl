package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Autumn Willow and Baron Sengir — Legendary Creature — Avatar Vampire Noble
// {4}{B}{G}, 5/5 (Unknown Event, S82 gap batch f051, #6479):
//
//	"Shroud
//	 Flying
//	 Whenever a creature an opponent controls dies, put a +2/+2 counter on each
//	 Vampire you control that dealt damage to that creature this turn."
//
// Brine Hag's reading of the turn's damage record: the sources that damaged the
// creature, found for the creature that has just died (CR 400.7), each still the
// same permanent on the battlefield, a Vampire and under the trigger's
// controller's control as the ability resolves (CR 608.2b). Combat and
// noncombat damage both count.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "71055b83-85eb-4edf-9f82-19569d123649",
		Name:            "Autumn Willow and Baron Sengir",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"shroud", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				dead, ok := effects.DiedCreature(ev, g)
				return ok && g.IsOpponent(source.Controller, effects.LeftUnderControlOf(ev, dead))
			}, "Autumn Willow and Baron Sengir — put a +2/+2 counter on each Vampire you control that dealt damage to that creature this turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					dead := ctx.Trigger().Event.CardID
					for _, ref := range g.DamageDealersToPermanentThisTurnForEffect(dead) {
						c, ok := g.LookupCardForEffect(ref.ID)
						if !ok || c.ObjectEpoch != ref.Epoch || !effects.OnBattlefield(g, ref.ID) ||
							c.Controller != ctx.Controller() || !c.HasSubtypeWord("Vampire") {
							continue
						}
						if err := (effects.AddCounter{Target: ref.ID, Kind: "+2/+2", N: 1}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				})),
		},
	})
}
