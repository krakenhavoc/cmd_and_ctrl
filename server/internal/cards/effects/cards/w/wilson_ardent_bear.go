package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wilson, Ardent Bear — Legendary Creature — Bear Warrior {1}{R}{G}, 2/3 (Alchemy:
// Baldur's Gate, S82 GAP7 f115, #6479):
//
//	"Double strike, reach, trample
//	 Ward {2}
//	 {1}{R}{G}, Exile Wilson, Ardent Bear from your graveyard: Target creature you control perpetually gains double strike. Activate only as a sorcery."
//
// Ward {2} is the Ward trigger (Wilson, Refined Grizzly's). The graveyard
// ability exiles this card as a cost, targets a creature you control, and
// at sorcery speed that creature's card perpetually gains double strike.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2221d975-b782-4959-a02d-f4b24eae793a",
		Name:            "Wilson, Ardent Bear",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike", "reach", "trample"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Wilson, Ardent Bear — ward {2}"),
		},
		Activated: []effects.ActivatedAbility{
			effects.Gap7WilsonGraveyardAbility("{1}{R}{G}, Exile Wilson, Ardent Bear from your graveyard: Target creature you control perpetually gains double strike. Activate only as a sorcery.", "{1}{R}{G}", effects.Gap7F115PerpetualKeyword("double strike")),
		},
	})
}
