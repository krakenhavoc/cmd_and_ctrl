package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dragonsoul Prodigy — Creature — Human Monk {2}{R}, 2/2 (Alchemy:
// Tarkir: Dragonstorm; S82 GAP7 batch f187, #6479):
//
//	"Whenever you cast your first Omen spell each turn, conjure a duplicate
//	 of that card onto the battlefield. It gains haste. At the beginning of
//	 the next end step, shuffle it into its owner's library."
//
// "First Omen spell each turn" reads CastTally.OmenSpells (the tally is
// bumped as the spell is cast, so one means this spell is the first, CR
// 601.2i), and the spell must itself be an Omen half (CR 720). The
// duplicate (S7-13) is the card's printed card, the permanent half (CR
// 720.4), conjured onto the battlefield under the controller's control. It
// gains haste with no duration (CR 611.2a), pinned to the object, and a
// delayed trigger at the next end step shuffles it into its owner's library
// if it is still on the battlefield.
//
// No simplification.
func init() {
	const label = "Dragonsoul Prodigy — conjure a duplicate of that card onto the battlefield"
	cast := effects.On(game.EventCast, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
		return effects.YouCast(effects.HasSubtype("Omen"))(ev, source, ch, g) && g.CastTallyFor(ev.Actor).OmenSpells == 1
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		_, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneBattlefield, ctx.Tail(dragonsoulProdigyEntered), item.Params.Object.ID)
		return err
	})
	cast.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "78b2b8ef-912f-433b-9330-b65f11d9b009",
		Name:         "Dragonsoul Prodigy",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{cast},
	})
}

// dragonsoulProdigyEntered is "It gains haste. At the beginning of the next
// end step, shuffle it into its owner's library", told the duplicate once it
// has entered. An on-disk key.
var dragonsoulProdigyEntered = effects.CardTail("s82-gap7-f187/dragonsoul-prodigy-entered", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if !effects.OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (effects.ScopedEffectFor{
			Target:   id,
			Mods:     []game.Mod{game.AddKeywordsMod("haste")},
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
			Label:    "Dragonsoul Prodigy — gains haste",
		}).Apply(ctx); err != nil {
			return err
		}
		if err := (effects.ScheduleDelayedTrigger{
			Label: "Dragonsoul Prodigy — shuffle it into its owner's library",
			Cards: []uuid.UUID{id},
			Body:  dragonsoulProdigyShuffle,
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// dragonsoulProdigyShuffle is the delayed trigger's body: the duplicate, if
// it is still on the battlefield, goes into its owner's library and that
// library is shuffled. An on-disk key.
var dragonsoulProdigyShuffle = game.SimpleDelayedBody("s82-gap7-f187/dragonsoul-prodigy-shuffle", func(g *game.Game, item *game.StackItem) error {
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard || !effects.OnBattlefield(g, t.ID) {
			continue
		}
		c, ok := g.LookupCardForEffect(t.ID)
		if !ok {
			continue
		}
		if err := g.TuckCardsToLibraryKeyedForEffect([]uuid.UUID{t.ID}, game.TuckOptions{}, game.KeyedTail{Ref: effects.ThenShuffle, Player: c.Owner}); err != nil {
			return err
		}
	}
	return nil
})
