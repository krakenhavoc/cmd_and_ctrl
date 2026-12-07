package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Second Stage of Magic Design — Enchantment {2}{U} (Unknown Event
// playtest, S82 gap8 g024, seam S8-12, #6479):
//
//	"Whenever you cast a spell with a keyword or ability word, if it doesn't
//	 share a keyword or ability word with a permanent you control or a card
//	 in your graveyard, draw a card. (Keywords and ability words include
//	 abilities like flying, flashback, and landfall.)"
//
// A spell's keywords and ability words are those of its oracle text (S8-12,
// Scryfall's keyword list: keyword abilities, keyword actions such as scry,
// and ability words such as landfall) and any it was given; a permanent's
// also include what its layers grant it (SpellSharesNoKeywordWithYourBoard).
// The "if" is an intervening if (CR 603.4): checked as the spell is cast and
// again as the trigger resolves, against the spell as it then is.
//
// No simplification.
func init() {
	const name = "Second Stage of Magic Design"
	trig := effects.On(game.EventCast, effects.YouCast(func(g *game.Game, you uuid.UUID, c game.Card) bool {
		return effects.SpellSharesNoKeywordWithYourBoard(g, you, c)
	}), name+" — draw a card", effects.Do(effects.DrawCards{N: 1}))
	trig.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, name+" — draw a card")
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "951f6b64-81f6-438a-a28e-dfdab127d20c",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(effects.CondBoard{Name: "the spell shares no keyword or ability word with your permanents or graveyard", Test: func(ctx *effects.Context) bool {
				c, ok := ctx.Game.LookupCardForEffect(ctx.Item.Params.Object.ID)
				return ok && effects.SpellSharesNoKeywordWithYourBoard(ctx.Game, ctx.Controller(), c)
			}}, trig),
		},
	})
}
