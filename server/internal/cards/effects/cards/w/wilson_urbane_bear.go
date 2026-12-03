package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wilson, Urbane Bear — Legendary Creature — Bear Warrior {1}{G}{W}, 3/4 (Alchemy:
// Baldur's Gate, S82 GAP7 f115, #6479):
//
//	"Reach, trample, lifelink
//	 Ward {2}
//	 {1}{G}{W}, Exile Wilson, Urbane Bear from your graveyard: Target creature you control perpetually gains lifelink. Activate only as a sorcery."
//
// Ward {2} is the Ward trigger (Wilson, Refined Grizzly's). The graveyard
// ability exiles this card as a cost, targets a creature you control, and
// at sorcery speed that creature's card perpetually gains lifelink.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d9fdfc38-ef02-4f36-8ad4-6432f2bd7253",
		Name:            "Wilson, Urbane Bear",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach", "trample", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Wilson, Urbane Bear — ward {2}"),
		},
		Activated: []effects.ActivatedAbility{
			effects.Gap7WilsonGraveyardAbility("{1}{G}{W}, Exile Wilson, Urbane Bear from your graveyard: Target creature you control perpetually gains lifelink. Activate only as a sorcery.", "{1}{G}{W}", effects.Gap7F115PerpetualKeyword("lifelink")),
		},
	})
}
