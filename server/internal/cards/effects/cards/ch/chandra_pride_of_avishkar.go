package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chandra, Pride of Avishkar — Legendary Planeswalker — Chandra {3}{R}{R},
// loyalty 4 (Mystery Booster playtest, S82 GAP7 batch f238, seam S7-22,
// #6479):
//
//	"Gruulfriends — Chandra, Pride of Avishkar can be your commander. If she
//	 is, a Nissa card can also be your commander.
//	 +1: Create a 3/1 red Elemental creature token, then Elementals you
//	 control gain haste until end of turn.
//	 −2: Chandra deals 3 damage to target creature or planeswalker.
//	 −7: You get an emblem with "Once during each of your turns, you may
//	 cast a spell without paying its mana cost.""
//
// Gruulfriends is a deck-construction rule (CR 903.3a): the deck checker
// accepts Chandra as a commander and a Nissa card beside her
// (deck/commander_variants.go).
//
// The +1 makes the token and then gives haste to every Elemental its
// controller controls as it resolves, the new one among them; the set is
// fixed then (CR 611.2c). The −2 is Chandra, Bold Pyromancer's −3 for 3.
// The emblem's offer is a free granted alternative cost for any spell,
// from any zone it may be cast from, once in each of its owner's turns
// (CastASpellFreeOnceEachOfYourTurns); X is 0 (CR 107.3b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "729728c8-24d4-4995-b0d5-abcd49601f4c",
		Name:            "Chandra, Pride of Avishkar",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 4,
		Emblem: &effects.EmblemSpec{
			Label:                   "Chandra, Pride of Avishkar emblem",
			Text:                    "Once during each of your turns, you may cast a spell without paying its mana cost.",
			GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.CastASpellFreeOnceEachOfYourTurns()},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Create a 3/1 red Elemental creature token, then Elementals you control gain haste until end of turn.",
				Cost:    effects.LoyaltyCost(1),
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1},
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.CreateToken{Template: effects.TokenCard("3/1 red Elemental"), N: 1}).Apply(ctx); err != nil {
						return err
					}
					for _, c := range effects.SubtypePermanentsYouControl(g, item.Controller, ctx.TextSubtype("Elemental")) {
						if err := (effects.GrantKeywordUntilEOT{Target: c.InstanceID, Keywords: []string{"haste"}, Label: "Chandra, Pride of Avishkar — haste"}).Apply(ctx); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Label:   "−2: Chandra deals 3 damage to target creature or planeswalker.",
				Cost:    effects.LoyaltyCost(-2),
				Targets: effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
				Purpose: game.Purpose{Targets: game.ForTargets(effects.DamageToTarget(0, 3))},
				Effect:  effects.DealDamageToTheTarget(3),
			},
			{
				Label:  "−7: You get an emblem with \"Once during each of your turns, you may cast a spell without paying its mana cost.\"",
				Cost:   effects.LoyaltyCost(-7),
				Effect: effects.Do(effects.CreateEmblem{}),
			},
		},
	})
}
