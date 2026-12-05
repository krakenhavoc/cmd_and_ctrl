package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Geist of Regret — Creature — Spirit {4}{U}, 5/5 (Alchemy: Innistrad, S82
// GAP7 f205, #6479):
//
//	"Flying
//	 When Geist of Regret enters the battlefield, put a random instant card
//	 from your library into your graveyard. Then put a random sorcery card
//	 from your library into your graveyard.
//	 Whenever you cast an instant or sorcery spell from your graveyard, copy
//	 that spell. You may choose new targets for the copy."
//
// Each card is chosen by the keyed pick stream among the matching cards of
// your library; the sorcery step waits for the instant's move. A library
// with no instant (or no sorcery) moves nothing for that sentence. The copy
// is Double Vision's (CopyTheTriggeringSpellWithNewTargets): made from
// last-known information if the spell has left the stack (CR 608.2h), with
// new targets the copy's controller may choose (CR 707.10c). "From your
// graveyard" is a spell you cast from a graveyard holding your own cards.
//
// No simplification.
func init() {
	mill := func(match func(game.Card) bool) effects.Applier {
		return effects.Instruction(func(ctx *effects.Context) error {
			you := ctx.Controller()
			ids := effects.RandomLibraryCards(ctx, you, match, 1)
			if len(ids) == 0 {
				return nil
			}
			return ctx.Game.PutCardsIntoGraveyardKeyedForEffect([]uuid.UUID{ids[0]}, game.KeyedTail{})
		})
	}
	effects.Register(effects.Spec{
		OracleID:        "c8fac933-b378-47e0-8f99-8b09b55b6403",
		Name:            "Geist of Regret",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Geist of Regret — put a random instant card from your library into your graveyard, then a random sorcery card",
				effects.Do(mill(func(c game.Card) bool { return c.IsInstant() }), mill(func(c game.Card) bool { return c.IsSorcery() }))),
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if source == nil || ev.Actor != source.Controller {
					return false
				}
				item := g.StackItemForEffect(ev.CardID)
				if item == nil || item.CastFromZone != game.ZoneGraveyard {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && c.Owner == source.Controller && (c.IsInstant() || c.IsSorcery())
			}, "Geist of Regret — copy that spell; you may choose new targets for the copy", effects.CopyTheTriggeringSpellWithNewTargets),
		},
	})
}
