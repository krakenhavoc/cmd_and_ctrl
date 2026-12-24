package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Goblin Sparring Grounds — Legendary Land (Unknown Event, S82 gap8 g003,
// #6479):
//
//	"The Goblin Sparring Grounds enters tapped.
//	 {T}: Add {B} or {R}. If this mana is spent to cast a Goblin spell, you get
//	 an experience counter.
//	 {B}{R}: Until end of turn, The Goblin Sparring Grounds becomes a Goblin
//	 creature in addition to its other types and gains "This creature's power and
//	 toughness are each equal to the number of experience counters you have."
//	 The Goblin Sparring Grounds can be your commander."
//
// The mana is Gilanra's rider shape: one mana of either colour, and when it is
// spent to cast a Goblin spell (CR 106.6 style restriction on the rider, not on
// the mana) its spender gets an experience counter. The animation is
// Svogthos's: a bundle holding the gained power-and-toughness ability, a
// power-and-toughness setting ability (layer 7b, as a granted bundle's static
// must be: ADR 0093 Decision 10) read for the permanent's controller as the
// layers apply, so a creature land with no experience
// counters is 0/0 and dies to state-based actions, as printed. "Can be your
// commander" is read from the card's text by the deck checker
// (deck/commander_variants.go); in the game, Spec.LandCommander lets it, as a
// commander, be played from the command zone as the turn's land play, paying
// its commander tax (S82 GAP9, owner answer Q24 (a)).
//
// No simplification.
func init() {
	const grantKey = "the-goblin-sparring-grounds/pt-from-experience"
	const text = "This creature's power and toughness are each equal to the number of experience counters you have."
	effects.Register(effects.Spec{
		OracleID:       "20f917f4-4430-4d91-8b31-8473a8f0baea",
		Name:           "The Goblin Sparring Grounds",
		Completeness:   effects.CompletenessFull,
		LandCommander:  true,
		ReadsManaSpent: game.ReadsPoolManaOnly,
		Replacements:   []game.ReplacementEffect{effects.SelfEntersTapped()},
		Grants: []effects.AbilityGrant{{
			Key: grantKey,
			Static: []game.StaticAbility{{
				Label:    text,
				Layer:    game.Layer7PT,
				SubLayer: game.SubLayer7B_Set,
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return source != nil && target.InstanceID == source.InstanceID
				},
				Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
					n := effects.ExperienceCounters(g, source.Controller)
					c.Power, c.Toughness = n, n
				},
			}},
			Text: text,
		}},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{B|R}",
			Label:    "Add {B} or {R}",
			SpendRiders: []game.ManaSpendRider{effects.WhenManaSpent("The Goblin Sparring Grounds", game.ManaSpendTrigger{
				Label:  "The Goblin Sparring Grounds — you get an experience counter",
				Effect: effects.YouGetAnExperienceCounter,
			}, effects.ManaRestrictCast, game.ManaRestrictSubtype("Goblin"))},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}{R}: Until end of turn, The Goblin Sparring Grounds becomes a Goblin creature in addition to its other types and gains \"" + text + "\"",
			Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
			Cost:    effects.ManaCost("{B}{R}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				self := item.SourceCardID
				if !effects.OnBattlefield(g, self) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return effects.GrantAbilitiesFor{
					Target: self,
					Keys:   []string{grantKey},
					Also: []game.Mod{
						game.AddTypesMod("Creature"),
						game.AddSubtypesMod(ctx.TextSubtypes("Goblin")...),
					},
					Label: "The Goblin Sparring Grounds — becomes a Goblin creature until end of turn",
				}.Apply(ctx)
			},
		}},
	})
}
