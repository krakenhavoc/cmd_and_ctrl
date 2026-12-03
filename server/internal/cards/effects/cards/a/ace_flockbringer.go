package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ace Flockbringer — Creature — Bird Scout {1}{W}{U}, 3/3 (Alchemy: Bloomburrow,
// set yblb; S82 GAP7 batch f183, #6479):
//
//	"Flying
//	 Whenever you cast a creature spell without flying, conjure a duplicate of
//	 it into your hand. The duplicate perpetually gains flying. This ability
//	 triggers only once each turn."
//
// The spell is read through its layered characteristics as it is cast (a
// spell with flying from another source does not trigger). "Only once each
// turn" is the source's per-turn trigger tally (B11TriggeredThisTurn). The
// duplicate (S7-13) is made from the spell's card, so it is the card and its
// perpetual changes, and gains flying perpetually (S7-04).
//
// No simplification.
func init() {
	const label = "Ace Flockbringer — conjure a duplicate of that creature spell into your hand; it perpetually gains flying"
	noFlyer := effects.And(effects.Creature(), effects.WithoutKeyword("flying"))
	cast := effects.YouCast(noFlyer)
	t := effects.On(game.EventCast, func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return cast(ev, source, lki, g) && !effects.B11TriggeredThisTurn(g, source.InstanceID, label)
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, ctx.Tail(aceFlockbringerFlying), item.Params.Object.ID)
		return err
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:        "1d15c566-d96d-454d-a4fe-eea8e6aed415",
		Name:            "Ace Flockbringer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{t},
	})
}

// aceFlockbringerFlying is "The duplicate perpetually gains flying". An
// on-disk key.
var aceFlockbringerFlying = effects.PerpetualKeywordOnDuplicates("s82-gap7-f183/ace-flockbringer-flying", "flying")
