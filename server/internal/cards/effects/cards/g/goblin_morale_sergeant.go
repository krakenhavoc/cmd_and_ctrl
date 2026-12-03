package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Morale Sergeant — Creature — Goblin Soldier {1}{R}, 2/1 (Alchemy:
// Dominaria United, set ydmu; S82 GAP7 batch f184, #6479):
//
//	"Haste
//	 Enlist (As this creature attacks, you may tap a nonattacking creature you
//	 control without summoning sickness. When you do, add its power to this
//	 creature's until end of turn.)
//	 Whenever Goblin Morale Sergeant enlists a nontoken creature, you may
//	 conjure a duplicate of that creature into the top five cards of your
//	 library at random. The duplicate perpetually gets +1/+0 and gains haste."
//
// The enlist event names the tapped creature (EventEnlist.Target). The
// duplicate (S7-13) lands among the top five cards at random (the keyed pick
// stream, so a restore replays it), then perpetually gets +1/+0 (S7-04) and
// gains haste on the card itself.
//
// No simplification.
func init() {
	const label = "Goblin Morale Sergeant — you may conjure a duplicate of the enlisted creature into the top five cards of your library at random"
	t := effects.Optional(effects.On(game.EventEnlist, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.CardID != source.InstanceID {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.Target)
		return ok && c.IsCreature() && !effects.IsToken(c)
	}, label, func(g *game.Game, item *game.StackItem) error {
		if item.Trigger == nil {
			return nil
		}
		ctx := effects.NewContext(g, item)
		_, err := g.ConjureDuplicateForEffect(game.ConjureSpec{
			Player: item.Controller, Source: item.SourceCardID, Zone: game.ZoneLibrary,
			RandomTopN: 5, Then: ctx.Tail(goblinMoraleSergeantDuplicate),
		}, item.Trigger.Event.Target)
		return err
	}), "Conjure a duplicate of the enlisted creature into the top five cards of your library at random?")
	effects.Register(effects.Spec{
		OracleID:        "48481142-181d-4e46-8643-0775f03d6f94",
		Name:            "Goblin Morale Sergeant",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste", game.KeywordEnlist},
		Triggered:       []game.TriggeredAbility{t},
	})
}

// goblinMoraleSergeantDuplicate is "The duplicate perpetually gets +1/+0 and
// gains haste". An on-disk key.
var goblinMoraleSergeantDuplicate = effects.CardTail("s82-gap7-f184/goblin-morale-sergeant-duplicate", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 0)); err != nil {
			return err
		}
		if err := ctx.Game.GainKeywordPerpetuallyForEffect(id, "haste"); err != nil {
			return err
		}
	}
	return nil
})
