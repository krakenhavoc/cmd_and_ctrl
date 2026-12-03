package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wilson, Fearsome Bear — Legendary Creature — Bear Warrior {1}{B}{G}, 4/4 (Alchemy:
// Baldur's Gate, S82 GAP7 f115, #6479):
//
//	"Menace, reach, trample
//	 Ward {2}
//	 {1}{B}{G}, Exile Wilson, Fearsome Bear from your graveyard: Target creature you control perpetually gains menace. Activate only as a sorcery."
//
// Ward {2} is the Ward trigger (Wilson, Refined Grizzly's). The graveyard
// ability exiles this card as a cost, targets a creature you control, and
// at sorcery speed that creature's card perpetually gains menace.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "89b71cdd-30d3-4e09-bd38-ff05ea9818b1",
		Name:            "Wilson, Fearsome Bear",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace", "reach", "trample"},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Wilson, Fearsome Bear — ward {2}"),
		},
		Activated: []effects.ActivatedAbility{
			effects.Gap7WilsonGraveyardAbility("{1}{B}{G}, Exile Wilson, Fearsome Bear from your graveyard: Target creature you control perpetually gains menace. Activate only as a sorcery.", "{1}{B}{G}", effects.Gap7F115PerpetualKeyword("menace")),
		},
	})
}
