package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// New New York — Plane — New Earth (Doctor Who, #5473):
//
//	"At the beginning of combat on your turn, until end of turn, noncreature
//	 artifacts you control become 3/3 Vehicles in addition to their other
//	 types and gain flying, haste, and crew 1.
//	 Whenever chaos ensues, create a Treasure token and a 2/2 white Alien
//	 creature token."
//
// The set of noncreature artifacts is fixed as the trigger resolves (CR
// 611.2c): each gets one layered record at one timestamp (the Vehicle subtype
// in layer 4, the 3/3 base in layer 7b, flying and haste in layer 6) and the
// granted crew ability (Swift Reconfiguration's grant), all until end of turn.
// A Vehicle is no creature until it is crewed.
//
// No simplification.
func init() {
	const crew = "new-new-york/crew-one"
	effects.Register(effects.Spec{
		OracleID:     "4f8cf1ab-1359-44af-a989-dd254fa6c7b5",
		Name:         "New New York",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{Key: crew, Activated: []effects.ActivatedAbility{{
			Label:   "Crew 1",
			Cost:    effects.CrewCost(1),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("New New York"),
		}}, Text: "Crew 1"}},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("New New York — noncreature artifacts you control become 3/3 Vehicles with flying, haste and crew 1 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, c := range effects.MatchingBattlefield(ctx, effects.And(effects.Artifact(), effects.Not(effects.Creature()), effects.YouControl())) {
						if err := (effects.ScopedEffectFor{
							Target: c.InstanceID,
							Mods: append([]game.Mod{
								game.AddSubtypesMod(ctx.TextSubtypes("Vehicle")...),
								game.AddKeywordsMod("flying", "haste"),
							}, game.SetBasePTMods(3, 3)...),
							Duration: effects.DurationUntilEndOfTurn(ctx),
							Label:    "New New York — becomes a 3/3 Vehicle with flying and haste",
						}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
						if err := (effects.GrantAbilitiesFor{Target: c.InstanceID, Keys: []string{crew}, Label: "New New York — crew 1"}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.WheneverChaosEnsues("New New York — create a Treasure token and a 2/2 white Alien creature token",
				effects.Do(
					effects.CreateToken{Template: effects.TreasureToken(), N: 1},
					effects.CreateToken{Template: effects.TokenCard("2/2 white Alien"), N: 1})),
		},
	})
}
