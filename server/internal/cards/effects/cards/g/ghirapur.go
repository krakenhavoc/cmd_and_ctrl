package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ghirapur — Plane — Avishkar (March of the Machine Commander, S82 gap7
// f001, #6479):
//
//	"At the beginning of combat on your turn, until end of turn, each
//	 noncreature, non-Vehicle artifact you control becomes a 5/3 Vehicle in
//	 addition to its other types and gains trample, haste, and crew 2.
//	 Whenever chaos ensues, return target noncreature artifact card from your
//	 graveyard to your hand."
//
// New New York's shape (a plane, ADR 0216 §6): the set of noncreature,
// non-Vehicle artifacts is fixed as the trigger resolves (CR 611.2c), and
// each gets one layered record at one timestamp (the Vehicle subtype in
// layer 4, trample and haste in layer 6, the 5/3 base in layer 7b) and the
// granted crew ability, all until end of turn. A Vehicle is no creature
// until it is crewed (CR 301.7). The chaos ability (CR 311.7) targets a
// card in the planar controller's graveyard.
//
// No simplification.
func init() {
	const crew = "ghirapur/crew-two"
	effects.Register(effects.Spec{
		OracleID:     "a7c6b72c-f9ec-4048-8e4c-99210e4e7b85",
		Name:         "Ghirapur",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{Key: crew, Activated: []effects.ActivatedAbility{{
			Label:   "Crew 2",
			Cost:    effects.CrewCost(2),
			Purpose: game.Purpose{Answers: game.AnswerAnimate},
			Effect:  effects.CrewEffect("Ghirapur"),
		}}, Text: "Crew 2"}},
		Triggered: []game.TriggeredAbility{
			effects.AtBeginningOfYourCombat("Ghirapur — each noncreature, non-Vehicle artifact you control becomes a 5/3 Vehicle with trample, haste and crew 2 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					for _, c := range effects.MatchingBattlefield(ctx, effects.And(effects.Artifact(), effects.Not(effects.Creature()), effects.Not(effects.HasSubtype("Vehicle")), effects.YouControl())) {
						if err := (effects.ScopedEffectFor{
							Target: c.InstanceID,
							Mods: append([]game.Mod{
								game.AddSubtypesMod(ctx.TextSubtypes("Vehicle")...),
								game.AddKeywordsMod("trample", "haste"),
							}, game.SetBasePTMods(5, 3)...),
							Duration: effects.DurationUntilEndOfTurn(ctx),
							Label:    "Ghirapur — becomes a 5/3 Vehicle with trample and haste",
						}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
						if err := (effects.GrantAbilitiesFor{Target: c.InstanceID, Keys: []string{crew}, Label: "Ghirapur — crew 2"}).Apply(ctx.AsGroupMember()); err != nil {
							return err
						}
					}
					return nil
				}),
			effects.Targeting(effects.WheneverChaosEnsues("Ghirapur — return target noncreature artifact card from your graveyard to your hand", effects.ReturnTargetCardToHand),
				effects.TargetCardInGraveyard("target noncreature artifact card from your graveyard", effects.YouOwn(), effects.Artifact(), effects.Noncreature())),
		},
	})
}
