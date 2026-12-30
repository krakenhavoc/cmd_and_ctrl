package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

const TwistsAndTurnsOracleID = "740aa9d9-91a9-431e-8bf9-1344e5273e27"

// Twists and Turns — Enchantment {G}, the front of a transforming card whose
// back is Mycoid Maze (The Lost Caverns of Ixalan, #4470):
//
//	"If a creature you control would explore, instead you scry 1, then that
//	 creature explores.
//	 When this enchantment enters, target creature you control explores.
//	 When a land you control enters, if you control seven or more lands,
//	 transform this enchantment."
//
// The first line is a CR 614 replacement of the explore action
// (game.RegisterExploreScryKey): it scries 1 and then the creature explores,
// every explore of a creature you control, the one this card's own enters
// ability makes included. Each copy applies once, to what the one before
// it made (CR 614.5), so two copies are two scries. The land trigger's
// intervening "if" (CR 603.4) is read as a land enters under your control
// (the land itself counts) and again as it resolves.
//
// Mycoid Maze:
//
//	"{T}: Add {G}.
//	 {3}{G}, {T}: Look at the top four cards of your library. You may
//	 reveal a creature card from among them and put that card into your hand.
//	 Put the rest on the bottom of your library in a random order."
//
// No simplification.
func init() {
	game.RegisterExploreScryKey(TwistsAndTurnsOracleID)
	effects.Register(effects.Spec{
		OracleID:     TwistsAndTurnsOracleID,
		Name:         "Twists and Turns",
		Completeness: effects.CompletenessFull,
		// Its enters effect explores, and its own replacement makes that
		// explore scry 1 first: the card's one fixed-amount rider (#4978).
		Purpose: game.Purpose{Scry: 1},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Twists and Turns — target creature you control explores", effects.TargetCreatureYouControlExplores),
				effects.TargetCreatureYouControl()),
			effects.WithEntryLand(effects.InterveningIf(twistsAndTurnsSevenLands, effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsLand() && effects.B02CountLandsControlledBy(g, source.Controller) >= 7
			}, "Twists and Turns — transform it if you control seven or more lands", effects.Do(effects.Instruction(func(ctx *effects.Context) error {
				return effects.TransformThis{}.Apply(ctx)
			}))))),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     TwistsAndTurnsOracleID + "#1",
		Name:         "Mycoid Maze",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{G}",
			Label:    "{T}: Add {G}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{G}, {T}: Look at the top four cards of your library. You may reveal a creature card from among them and put that card into your hand. Put the rest on the bottom of your library in a random order.",
			Cost:    effects.Plus(effects.ManaCost("{3}{G}"), effects.TapCost()),
			Purpose: game.Purpose{Tutors: 1, Answers: game.AnswerValue},
			Effect:  effects.LookAtTopThenMayTakeToHand(4, effects.Creature(), 1, "Mycoid Maze — reveal a creature card and put it into your hand"),
		}},
	})
}

// twistsAndTurnsSevenLands is "if you control seven or more lands".
var twistsAndTurnsSevenLands = effects.CondBoard{
	Name: "you control seven or more lands",
	Test: func(ctx *effects.Context) bool {
		return effects.B02CountLandsControlledBy(ctx.Game, ctx.Controller()) >= 7
	},
}
