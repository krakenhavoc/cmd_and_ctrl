package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Showdown of the Supers — Plane — Earth (Unknown Event playtest, S82 seam
// S8-13, #6479):
//
//	"When you planeswalk here, each player secretly chooses to be a Super
//	 Hero or a Super Villain for as long as this plane is face up, then the
//	 choices are revealed.
//	 Whenever a creature a Super Hero controls attacks a Super Villain, it
//	 gets +2/+0 and gains first strike until end of turn.
//	 Whenever a Super Villain commits a crime, each Super Hero loses 2 life."
//
// The secret choice is the secret choice round over the two roles, asked of
// each player starting with the planar controller and revealed together; the
// role lasts while this plane object stays face up (PlaneAffiliationChoice,
// game.JoinOnPlaneForEffect). Both other abilities watch every player, not
// only the planar controller. "Attacks a Super Villain" is an attack on that
// player (CR 508.1b); the attacker's controller is a Super Hero as it
// attacks. A crime is the targeting announcement CR 700.13 defines
// (YouCommittedCrime's event), by a player who is a Super Villain; every
// Super Hero then loses 2 life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "17a5861d-db84-4b45-9ced-79ce590cbb72",
		Name:         "Showdown of the Supers",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("Showdown of the Supers — each player secretly chooses to be a Super Hero or a Super Villain", func(g *game.Game, item *game.StackItem) error {
				return effects.PlaneAffiliationChoice{Kind: game.AffiliationSuper, Values: []string{effects.SuperHero, effects.SuperVillain}, Secret: true,
					Question: "Showdown of the Supers — secretly choose to be a Super Hero or a Super Villain"}.Apply(effects.NewContext(g, item))
			}),
			effects.On(game.EventAttack, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return g.PlaneAffiliationForEffect(ev.Actor, game.AffiliationSuper) == effects.SuperHero &&
					g.PlayerByIDForEffect(ev.Target) != nil &&
					g.PlaneAffiliationForEffect(ev.Target, game.AffiliationSuper) == effects.SuperVillain
			}, "Showdown of the Supers — it gets +2/+0 and gains first strike until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					ctx := effects.NewContext(g, item)
					attacker := item.Trigger.Event.CardID
					if err := (effects.BoostUntilEOT{Target: attacker, Power: 2, Label: "Showdown of the Supers — +2/+0"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Target: attacker, Keywords: []string{"first strike"}, Label: "Showdown of the Supers — first strike"}.Apply(ctx)
				}),
			effects.On(game.EventBecomesTarget, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return ev.CrimeCommitted && g.PlaneAffiliationForEffect(ev.Actor, game.AffiliationSuper) == effects.SuperVillain
			}, "Showdown of the Supers — each Super Hero loses 2 life",
				func(g *game.Game, item *game.StackItem) error {
					for _, p := range effects.PlayersInTurnOrderFrom(g, item.Controller) {
						if g.PlaneAffiliationForEffect(p, game.AffiliationSuper) != effects.SuperHero {
							continue
						}
						if err := g.ChangePlayerLifeForEffect(item.SourceCardID, p, -2); err != nil {
							return err
						}
					}
					return nil
				}),
		},
	})
}
