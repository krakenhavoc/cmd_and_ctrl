package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// May the Mana Be with You — Sorcery {3} (Unknown Event, S82 gap7 f171,
// #6479):
//
//	"Demonstrate (When you cast this spell, you may copy it. If you do,
//	 choose an opponent to also copy it.)
//	 Choose two basic land types. Create the appropriate Shockland token.
//	 (For example, if you choose Island and Swamp, you'd get a Watery Grave
//	 token.)"
//
// The ten pairs of basic land types each name one of the ten shocklands,
// and the token is that land as a token, from its printed record
// (NamedCardToken): its land types, its mana ability and its "As this land
// enters, you may pay 2 life. If you don't, it enters tapped." Whoever
// controls the resolving spell or copy chooses and creates.
func init() {
	effects.CheckNamedCardTokens("May the Mana Be with You", mayTheManaShocklandNames()...)
	effects.Register(effects.Spec{
		OracleID:     "9007b1ae-5938-41cf-a190-76c514c3c253",
		Name:         "May the Mana Be with You",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Triggered:    []game.TriggeredAbility{effects.Demonstrate()},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			opts := make([]game.ChoiceOption, 0, len(mayTheManaShocklands))
			for _, s := range mayTheManaShocklands {
				opts = append(opts, game.ChoiceOption{Label: s.types})
			}
			ctx.Game.QueueOptionPickForEffect(game.OptionPickPrompt{
				Chooser:  item.Controller,
				Source:   ctx.Source(),
				Question: "May the Mana Be with You — choose two basic land types",
				Options:  opts,
				ThenKey:  mayTheManaChosen,
			})
			return nil
		},
	})
}

// mayTheManaShocklands pairs each two basic land types with the shockland
// that has them.
var mayTheManaShocklands = []struct{ types, land string }{
	{"Plains and Island", "Hallowed Fountain"},
	{"Plains and Swamp", "Godless Shrine"},
	{"Plains and Mountain", "Sacred Foundry"},
	{"Plains and Forest", "Temple Garden"},
	{"Island and Swamp", "Watery Grave"},
	{"Island and Mountain", "Steam Vents"},
	{"Island and Forest", "Breeding Pool"},
	{"Swamp and Mountain", "Blood Crypt"},
	{"Swamp and Forest", "Overgrown Tomb"},
	{"Mountain and Forest", "Stomping Ground"},
}

func mayTheManaShocklandNames() []string {
	out := make([]string, 0, len(mayTheManaShocklands))
	for _, s := range mayTheManaShocklands {
		out = append(out, s.land)
	}
	return out
}

// mayTheManaChosen creates the chosen pair's Shockland token for the
// chooser. An on-disk key.
var mayTheManaChosen = game.RegisterOptionPickThen("option-pick/may-the-mana-be-with-you-shockland", func(g *game.Game, r game.OptionPicked) error {
	if r.Option == nil {
		return nil
	}
	for _, s := range mayTheManaShocklands {
		if s.types == r.Option.Label {
			_, err := g.CreateTokensForEffect(r.Chooser, effects.CopiedToken(effects.NamedCardToken(s.land)), 1, game.TokenEntryOptions{})
			return err
		}
	}
	return nil
})
