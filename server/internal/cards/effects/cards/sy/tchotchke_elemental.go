package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// knickknackCounter is Tchotchke Elemental's counter, a free-form kind.
const knickknackCounter = "knickknack"

// Tchotchke Elemental — Creature — Elemental {G}, 1/1 (Unfinity):
//
//	"Whenever you create a token or put a counter or a sticker on another
//	 permanent, put a knickknack counter on this creature. Use a unique
//	 item that completely fits on this creature for each knickknack
//	 counter.
//	 This creature gets +1/+1 for each knickknack counter on it."
//
// One ability with three conditions (CR 603.2): a token created under your
// control (EventTokenCreated), a counter you put on a permanent other than
// this one (EventCounterPlaced, whose Actor is the placer and whose Amount
// rises; a removal is not a "put"), and a sticker you place on another
// permanent (EventStickerPlaced). The knickknack counters this creature
// puts on itself are counters on this permanent, not another, so they
// never retrigger it. The item that "completely fits on this creature" is
// the table's own prop for counting the counters; the game state is the
// counters and the layer 7c pump, which re-reads the count on every layer
// pass.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2c25ee6d-36aa-4237-90ac-5a2a6874d5a1",
		Name:         "Tchotchke Elemental",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventTokenCreated, game.EventCounterPlaced, game.EventStickerPlaced},
				tchotchkeElementalCondition,
				"Tchotchke Elemental — put a knickknack counter on this creature",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					return effects.AddCounter{Target: item.SourceCardID, Kind: knickknackCounter, N: 1}.Apply(effects.NewContext(g, item))
				}),
		},
		Static: []game.StaticAbility{{
			Label:     "This creature gets +1/+1 for each knickknack counter on it.",
			Layer:     game.Layer7PT,
			SubLayer:  game.SubLayer7C_Modify,
			AppliesTo: effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				n := source.Counters[knickknackCounter]
				c.Power += n
				c.Toughness += n
			},
		}},
	})
}

// tchotchkeElementalCondition is the three triggers' shared test.
func tchotchkeElementalCondition(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Actor != source.Controller {
		return false
	}
	switch ev.Kind {
	case game.EventTokenCreated:
		return true
	case game.EventCounterPlaced:
		return ev.Target != source.InstanceID && effects.CounterPlacementDelta(ev, g) > 0 && onTheBattlefield(g, ev.Target)
	case game.EventStickerPlaced:
		return ev.CardID != source.InstanceID && onTheBattlefield(g, ev.CardID)
	}
	return false
}

// onTheBattlefield reports whether the card is a permanent now.
func onTheBattlefield(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && z.Kind == game.ZoneBattlefield
}
