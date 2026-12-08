package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Good Gamers — Legendary Creature — Human Gamer {X}{U}{R}{W}, 2/2
// (Unknown Event playtest, S82 seam S10-20, #6479):
//
//	"Establishing Shot — At the beginning of your first upkeep, if The Good
//	 Gamers is in the command zone, it deals 2 damage to each opponent.
//	 When The Good Gamers enters, create X tokens that are copies of it. Give
//	 this creature and the tokens unique names.
//	 All damage dealt by this creature to an opponent counts as commander
//	 damage for your commander (including noncombat damage and even if this
//	 isn't your commander)."
//
// Establishing Shot watches from the command zone (TriggeredAbility.Zones, as
// Mr. Wiggles), at the upkeep of its owner's first turn, with the intervening
// "if" asked as the upkeep begins and again as it resolves (CR 603.4).
//
// X is the value announced for the spell (CR 107.3m); a copy or a permanent
// put onto the battlefield has X = 0 and creates nothing, but still names
// itself. The names are owner answer Q28 (b): the engine assigns "The Good
// Gamers", "The Good Gamers 2", … (game.GiveUniqueNamesForEffect), unique
// among the permanents on the battlefield, so the legend rule does not see
// two of them.
//
// The damage clause is game.CardDef.DamageCountsAsYourCommanderDamage: damage
// this permanent deals to an opponent is added to its controller's commander's
// CR 903.10a tally, and a controller with two commanders chooses which as the
// damage is dealt (CR 702.124e). It is a static ability: it counts only while
// the permanent is on the battlefield.
//
// No simplification.
func init() {
	shot := effects.InterveningIfYou("it is your first upkeep and The Good Gamers is in the command zone",
		func(g *game.Game, you uuid.UUID) bool { return g.TurnsBegunFor(you) == 1 },
		effects.AtYourUpkeep("The Good Gamers — Establishing Shot: 2 damage to each opponent",
			func(g *game.Game, item *game.StackItem) error {
				if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneCommand {
					return nil
				}
				return effects.DamageEachOpponent{N: 2}.Apply(effects.NewContext(g, item))
			}))
	shot.Zones = []game.ZoneKind{game.ZoneCommand}
	effects.Register(effects.Spec{
		OracleID:                          "52072751-bceb-40a4-ae37-29ec89faca36",
		Name:                              "The Good Gamers",
		Completeness:                      effects.CompletenessFull,
		DamageCountsAsYourCommanderDamage: true,
		Triggered: []game.TriggeredAbility{
			shot,
			effects.WhenThisEntersWithCastX("The Good Gamers — create X token copies; give them and this creature unique names",
				func(g *game.Game, item *game.StackItem) error {
					self := item.SourceCardID
					if x := item.Params.Amount; x > 0 {
						return effects.CreateTokenCopiesTogether{
							Controller: item.Controller,
							Copies:     []uuid.UUID{self},
							N:          x,
							Then:       game.KeyedTail{Ref: goodGamersNames, Player: item.Controller, Source: self},
						}.Apply(effects.NewContext(g, item))
					}
					g.GiveUniqueNamesForEffect(self, goodGamersName, self, nil)
					return nil
				}),
		},
	})
}

const goodGamersName = "The Good Gamers"

// goodGamersNames names The Good Gamers and the tokens just made. An on-disk
// key: never renamed, never reused.
var goodGamersNames = game.RegisterTail("card/the-good-gamers/unique-names", func(g *game.Game, o game.TailOutcome) error {
	g.GiveUniqueNamesForEffect(o.Tail.Source, goodGamersName, o.Tail.Source, o.IDs)
	return nil
})
