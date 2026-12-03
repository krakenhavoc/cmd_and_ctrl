package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Proud Parent — Legendary Enchantment — Background {1}{W} (Unknown Event, S82
// gap7 f067, #6479):
//
//	"Commander creature spells you cast gain offspring 2 as you cast them.
//	 Tokens created this way aren't legendary. (You may pay an additional 2
//	 generic mana as you cast a commander creature spell. If you do, when that
//	 creature enters, create a 1/1 token copy of it.)"
//
// Zinnia's granted offspring (CR 702.175a) over commander creature spells (a
// spell that is a commander, CR 903.3), under a key of its own whose entry trigger
// makes a 1/1 token copy that isn't legendary (CR 707.9b). The spell gains the
// keyword as it is cast, so the token is made even if Proud Parent has left by
// then.
//
// No simplification.
func init() {
	game.RegisterGrantedOptionalEntryTrigger(grantedOffspringNotLegendaryKey, game.TriggeredAbility{
		Keyword: effects.OffspringKey,
		Watches: []game.EventKind{game.EventETB},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.CardID == source.InstanceID
		},
		Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
			return game.NewKeyedTriggeredItem(source, source.Name+" — offspring: create a 1/1 token copy of it that isn't legendary",
				grantedOffspringNotLegendaryTokenBody, game.EffectParams{})
		},
	})
	gr := effects.SpellsYouCastHave("Commander creature spells you cast gain offspring {2} as you cast them. Tokens created this way aren't legendary.",
		effects.And(effects.Creature(), effects.ACommander()), game.AdditionalCost{
			Optional: true,
			Key:      grantedOffspringNotLegendaryKey,
			ManaCost: "{2}",
			Label:    "Offspring {2}",
		})
	gr.EachSource = true
	effects.Register(effects.Spec{
		OracleID:             "56b032f7-27d7-4bc9-9cdd-9824c9dbacf5",
		Name:                 "Proud Parent",
		Completeness:         effects.CompletenessFull,
		GrantedOptionalCosts: []game.GrantedOptionalCost{gr},
	})
}

// grantedOffspringNotLegendaryKey is the key of the granted offspring cost, as
// recorded on PaidCost.GrantedOptional and CastProvenance.GrantedOptional. An
// on-disk identity: never renamed, never reused.
const grantedOffspringNotLegendaryKey = "granted-offspring-not-legendary"

// grantedOffspringNotLegendaryTokenBody is "create a token that's a copy of it,
// except it's 1/1" and not legendary. An on-disk key.
var grantedOffspringNotLegendaryTokenBody = game.SimpleDelayedBody("offspring/granted-token-not-legendary", func(g *game.Game, item *game.StackItem) error {
	return effects.CreateTokenCopy{
		Controller: item.Controller,
		Copy:       item.SourceCardID,
		N:          1,
		Except: func(t *game.Card) {
			effects.OffspringOneOne(t)
			t.TypeLine = effects.RemoveLegendaryFromTypeLine(t.TypeLine)
		},
	}.Apply(effects.NewContext(g, item))
})
