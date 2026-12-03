package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f118_helpers.go — S82 GAP7 batches f118 to f121 (#6479): the
// shared vocabulary of the perpetual-change cards that need a choice among
// permanents or cards, and a card's type change (seam S7-04).

// Gap7FirstPickThen registers, under `key`, the continuation of a pick of one
// card: `apply` runs on the card chosen, and nothing runs when none was.
func Gap7FirstPickThen(key string, apply func(g *game.Game, id uuid.UUID) error) game.ChooseCardsThen {
	return game.RegisterChooseCardsThen(key, func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		return apply(g, r.Picked[0])
	})
}

// Gap7ChooseAmong is "choose <one of these>": the controller picks one of the
// cards `candidates` lists as the ability resolves (a choice, not a target).
// With exactly one candidate nobody is asked and `apply` runs on it; with none
// nothing happens. `liveZone` is the zone they are in. `key` is the pick's
// on-disk identity ("choose-cards/<card>-<what>"): never renamed, never reused.
// Call it once, from a package-level var or an init.
func Gap7ChooseAmong(key, question string, liveZone game.ZoneKind, candidates func(g *game.Game, item *game.StackItem) []uuid.UUID, apply func(g *game.Game, id uuid.UUID) error) Effect {
	then := Gap7FirstPickThen(key, apply)
	return func(g *game.Game, item *game.StackItem) error {
		ids := candidates(g, item)
		switch len(ids) {
		case 0:
			return nil
		case 1:
			return apply(g, ids[0])
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    item.Controller,
			FromPlayer: item.Controller,
			Source:     item.SourceCardID,
			Question:   question,
			Cards:      ids,
			Min:        1,
			Max:        1,
			ThenKey:    then,
			LiveZone:   liveZone,
			AnyOwner:   true,
		})
		return nil
	}
}

// Gap7PerpetuallyBecomesOnly is "<card> perpetually becomes a(n) <type>. (It
// loses all other card types.)": every card type the card has now except
// `cardType` is removed, and `cardType` is added, as one change at one
// timestamp.
func Gap7PerpetuallyBecomesOnly(ctx *Context, id uuid.UUID, cardType string) error {
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	var drop []string
	for _, t := range c.Effective().Types {
		if t != cardType {
			drop = append(drop, t)
		}
	}
	mods := []game.Mod{game.AddTypesMod(cardType)}
	if len(drop) > 0 {
		mods = append(mods, game.RemoveTypesMod(drop...))
	}
	return PerpetuallyModifyCard(ctx, id, mods...)
}
