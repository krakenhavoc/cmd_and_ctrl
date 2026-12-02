package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Moriok Rigger — Creature — Human Rogue Rigger {2}{B}, 2/2 (Fifth Dawn,
// #5604):
//
//	"Whenever an artifact is put into a graveyard from the battlefield, you
//	 may put a +1/+1 counter on this creature."
//
// Any player's artifact, a token included (it is put there before it
// ceases to exist), read as it last stood (CR 603.10a). The counter goes on
// the Rigger only while it is still the same permanent.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9364b5bc-3e78-4b9d-9993-0081bbe2eef6",
		Name:         "Moriok Rigger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B23ArtifactPutIntoGraveyardFromBattlefield(ev, g)
			}, "Moriok Rigger — you may put a +1/+1 counter on this creature", func(g *game.Game, item *game.StackItem) error {
				if !effects.OnBattlefield(g, item.SourceCardID) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 1}.Apply(effects.NewContext(g, item))
			}), "Moriok Rigger — put a +1/+1 counter on this creature?"),
		},
	})
}
