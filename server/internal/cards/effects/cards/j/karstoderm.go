package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Karstoderm — Creature — Beast {2}{G}{G}, 0/0 (Darksteel, S82 OLD, #5605):
//
//	"This creature enters with five +1/+1 counters on it.
//	 Whenever an artifact enters, remove a +1/+1 counter from this creature."
//
// The entry counters are a self-replacement through the counter window (CR 614.1c),
// so it is never a 0/0 on the battlefield. The trigger watches any artifact entering,
// whoever controls it, and removes a counter only if there is one and the Karstoderm is
// still the same object.
//
// No simplification.
func init() {
	const label = "Karstoderm enters with five +1/+1 counters on it"
	enters := effects.B10EntersWithCounters(game.CounterPlusOne, 5, label)
	enters.RowLabel = label
	effects.Register(effects.Spec{
		OracleID:     "6025ce2f-d527-457c-866c-cb5c119d0bf4",
		Name:         "Karstoderm",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{enters},
		Triggered: []game.TriggeredAbility{
			effects.WithEntryArtifact(effects.On(game.EventETB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B20ArtifactEntered(ev, g)
			}, "Karstoderm — remove a +1/+1 counter from this creature", func(g *game.Game, item *game.StackItem) error {
				c, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok || effects.SourceIsNewObject(g, item) || !effects.OnBattlefield(g, item.SourceCardID) || c.Counters[game.CounterPlusOne] <= 0 {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: -1}.Apply(effects.NewContext(g, item))
			}), false),
		},
	})
}
