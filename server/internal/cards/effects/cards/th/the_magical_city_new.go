package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Magical City, New — Legendary Land (Unknown Event, S82 GAP9 h041,
// owner answer Q24 (a), #6479):
//
//	"The Magical City, New enters the battlefield tapped.
//	 {T}: Add {W}, {U}, or {R}. When this mana is spent to cast a legendary
//	 spell, put a +1/+1 counter on this land.
//	 {4}: The Magical City, New becomes a 1/1 white, blue, and red Human
//	 Artist creature until end of turn.
//	 The Magical City, New can be your Commander. (Commander tax still
//	 applies.)"
//
// The enters-tapped clause is the CR 614 self-replacement. The mana's rider
// is a spend trigger (The Goblin Sparring Grounds' shape) filtered to a
// legendary spell, and it puts the counter on the land that made the mana.
// The {4} animation sets its colours and adds the two creature types until
// end of turn; it is still a land, and the +1/+1 counters it has carry onto
// its 1/1 base (layer 7a, then 7c).
//
// "Can be your Commander" is read from the card's text by the deck checker;
// in the game, Spec.LandCommander lets it, as a commander, be played from
// the command zone as the turn's land play, paying its commander tax (the
// owner's reading of "Commander tax still applies", Q24 (a)), and it returns
// to the command zone as any commander does.
//
// No simplification.
func init() {
	const name = "The Magical City, New"
	effects.Register(effects.Spec{
		OracleID:       "72516e21-c236-40dc-a2b0-0161ce0d0255",
		Name:           name,
		Completeness:   effects.CompletenessFull,
		LandCommander:  true,
		ReadsManaSpent: game.ReadsPoolManaOnly,
		Replacements:   []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U|R}",
			Label:    "Add {W}, {U}, or {R}",
			SpendRiders: []game.ManaSpendRider{effects.WhenManaSpent(name, game.ManaSpendTrigger{
				Label:  name + " — put a +1/+1 counter on this land",
				Effect: effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1}),
			}, effects.ManaRestrictCast, effects.ManaRestrictSupertype("Legendary"))},
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}: " + name + " becomes a 1/1 white, blue, and red Human Artist creature until end of turn",
			Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
			Cost:    effects.ManaCost("{4}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return effects.ScopedEffectFor{
					Target: item.SourceCardID,
					Mods: append([]game.Mod{
						game.AddTypesMod("Creature"),
						game.AddSubtypesMod(ctx.TextSubtypes("Human", "Artist")...),
						game.SetColorsMod(ctx.TextColors("W", "U", "R")...),
					}, game.SetBasePTMods(1, 1)...),
					Duration: effects.DurationUntilEndOfTurn(ctx),
					Label:    name + " — a 1/1 white, blue, and red Human Artist creature until end of turn",
				}.Apply(ctx)
			},
		}},
	})
}
