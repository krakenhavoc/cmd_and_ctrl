package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Princess Twilight Sparkle — Legendary Creature — Alicorn {W}{U}, 2/2
// (My Little Pony promos, GAP8 seam S8-16, #6479):
//
//	"Flying
//	 Other Alicorns, Horses, Pegasi, Ponies, and Unicorns you control get +1/+1.
//	 {W}{U}{B}{R}{G}: If you control Applejack, Fluttershy, Pinkie Pie,
//	 Rainbow Dash, and Rarity, everypony wins the game."
//
// The anthem is a layer 7c static over the other creatures of the five
// types its controller controls; a changeling counts as each type the
// CR 205.3m list names (CR 702.73a), which Alicorn is not. The condition
// is read as the ability resolves (part of the effect, as Helm of
// Kaldra's is): each of the five names must be a permanent you control,
// read through the layered view. "Everypony" is every player still in
// the game: they all win at once (CR 104.2b, S8-16's shared outcome); a
// player a "can't win the game" effect stops doesn't, the others still
// do.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f430f7b6-6392-4921-a20b-38fa542a49c1",
		Name:            "Princess Twilight Sparkle",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Alicorn", "Horse", "Pegasus", "Pony", "Unicorn"}, Others: true, YoursOnly: true}, 1, 1),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}{U}{B}{R}{G}: If you control Applejack, Fluttershy, Pinkie Pie, Rainbow Dash, and Rarity, everypony wins the game.",
			Cost:    effects.ManaCost("{W}{U}{B}{R}{G}"),
			Effect:  princessTwilightSparkleEverypony,
			Purpose: game.Purpose{Answers: game.AnswerValue}, // ADR 0142: winning the game answers no opponent's spell
		}},
	})
}

var princessTwilightSparkleFriends = []string{"Applejack", "Fluttershy", "Pinkie Pie", "Rainbow Dash", "Rarity"}

func princessTwilightSparkleEverypony(g *game.Game, item *game.StackItem) error {
	for _, name := range princessTwilightSparkleFriends {
		if len(effects.PermanentsYouControlNamed(g, item.Controller, name)) == 0 {
			return nil
		}
	}
	return effects.EveryPlayerWinsTheGame(effects.NewContext(g, item))
}
