package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Volatile Chimera — Creature — Elemental Chimera {2}{R}, 3/2 (Conspiracy:
// Take the Crown, #5540):
//
//	"Before you shuffle your deck to start the game, you may reveal this
//	 card from your deck and exile three or more creature cards you
//	 drafted that aren't in your deck.
//	 {1}{R}: Choose a card at random you exiled with cards named Volatile
//	 Chimera. This creature becomes a copy of that card, except it has
//	 this ability."
//
// The first line is DraftPregameExile with "three or more" (none, or at
// least three; game/draft_pregame.go, #6102). The ability picks one such
// card still in exile at random as it resolves and makes the Chimera an
// indefinite copy of it (CR 707.2) that grants itself this ability back
// (CR 707.9a), as Mizzium Transreliquat does, so it can do it again.
// Outside a draft nothing was exiled and the ability does nothing (#5724's
// blank value).
//
// No simplification.
const volatileChimeraGrant = "volatile-chimera/this-ability"

var volatileChimeraAbility = effects.ActivatedAbility{
	Label:   "{1}{R}: Choose a card at random you exiled with cards named Volatile Chimera. This creature becomes a copy of that card, except it has this ability.",
	Cost:    effects.ManaCost("{1}{R}"),
	Purpose: game.Purpose{Answers: game.AnswerValue},
	Effect: func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		picked := effects.RandomPick(ctx, effects.DraftExiledWithName(g, item.Controller, "Volatile Chimera"), 1)
		if len(picked) == 0 {
			return nil
		}
		return effects.BecomeCopy{
			Targets:  []uuid.UUID{ctx.Source()},
			Of:       picked[0],
			Duration: effects.CopyIndefinite,
			Except:   func(v *game.PrintedValues) { v.GrantAbility(volatileChimeraGrant) },
			Label:    "Volatile Chimera — becomes a copy",
		}.Apply(ctx)
	},
}

func init() {
	effects.Register(effects.Spec{
		OracleID:          "f343e5c8-7c43-4c97-b922-2002c7ab51ab",
		Name:              "Volatile Chimera",
		Completeness:      effects.CompletenessFull,
		DraftPregameExile: effects.CreaturePregame(3),
		Grants: []effects.AbilityGrant{{
			Key:       volatileChimeraGrant,
			Text:      "{1}{R}: Choose a card at random you exiled with cards named Volatile Chimera. This creature becomes a copy of that card, except it has this ability.",
			Activated: []effects.ActivatedAbility{volatileChimeraAbility},
		}},
		Activated: []effects.ActivatedAbility{volatileChimeraAbility},
	})
}
