package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kardum, Patron of Flames — Legendary Creature — Demon {2}{R}{R}, 4/3
// (Historic Horizons, S82 GAP7 batch f104, #6479):
//
//	"Haste
//	 Whenever Kardum, Patron of Flames attacks, put a flame counter on it,
//	 then seek a card with mana value equal to the number of flame
//	 counters on it and exile that card face down.
//	 When Kardum dies, put all cards you own exiled with it into your
//	 hand. At the beginning of the end step of your next turn, discard
//	 those cards."
//
// The attack trigger puts the counter on Kardum while it is still the
// creature that attacked, then counts its flame counters as it is now, or
// as it last existed once it has gone (CR 608.2h). The seek (seek.go, seam
// S7-03) picks one card of that mana value from the library at random and
// exiles it face down (CR 406.3a) straight from the library as the seek's
// named zone, linked to this Kardum (CR 607.2a); one that has left exiles
// the card linked to nothing (CR 400.7). No card of that mana value: no
// card is exiled.
//
// The dies trigger reads the cards exiled with Kardum as it last existed,
// keeps those its controller owns, and puts them into their hand. The
// cards that arrived are the payload of a delayed trigger (CR 603.7) at
// the beginning of the end step of the controller's NEXT turn
// (AfterThisTurn, Kav Landseeker's seam), which discards those that are
// still in that hand. Haste is a printed keyword.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b0d26fe5-9669-4ecd-8df7-9c1dc1a12254",
		Name:            "Kardum, Patron of Flames",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Kardum, Patron of Flames — put a flame counter on it, then seek a card with that mana value and exile it face down",
				kardumAttacks),
			effects.WhenThisDies("Kardum, Patron of Flames — put the cards you own exiled with it into your hand; discard them at your next end step",
				kardumDies),
		},
	})
}

// kardumAttacks is the attack trigger as it resolves.
func kardumAttacks(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	still := effects.SourceIsStillThisPermanent(g, item)
	if still {
		if err := (effects.AddCounter{Target: item.SourceCardID, Kind: "flame", N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	info, ok := ctx.SourcePermanent()
	if !ok {
		return nil
	}
	n := info.Counters["flame"]
	ids := effects.SeekPick(ctx, item.Controller, func(c game.Card) bool { return c.ManaValue() == n }, 1)
	link := uuid.Nil
	if still && effects.SourceIsStillThisPermanent(g, item) {
		link = item.SourceCardID
	}
	for _, id := range ids {
		if _, err := g.ExileFaceDownLinkedForEffect(link, item.Controller, id); err != nil {
			return err
		}
	}
	return nil
}

// kardumDies is the dies trigger as it resolves.
func kardumDies(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		if c.Owner == item.Controller {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return g.BounceCardsToHandKeyedForEffect(ids, ctx.ItemTail(kardumDiscardLater))
}

// kardumDiscardLater schedules the discard of the cards that reached the
// hand. An on-disk key: never renamed, never reused.
var kardumDiscardLater = effects.CardTail("kardum-patron-of-flames/discard-those-cards-next-turn", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.ScheduleDelayedTrigger{
		Label:              "Kardum, Patron of Flames — discard those cards",
		ControllerTurnOnly: true,
		AfterThisTurn:      true,
		Cards:              o.IDs,
		Body:               kardumDiscardThoseCards,
	}.Apply(ctx)
})

// kardumDiscardThoseCards discards the listed cards (the delayed trigger's
// payload, on the fired item's Targets) still in the trigger's controller's
// hand. An on-disk key: never renamed, never reused.
var kardumDiscardThoseCards = game.SimpleDelayedBody("kardum-patron-of-flames/discard-those-cards", func(g *game.Game, item *game.StackItem) error {
	inHand := map[uuid.UUID]bool{}
	for _, id := range effects.AllHandCardIDs(g, item.Controller) {
		inHand[id] = true
	}
	var ids []uuid.UUID
	for _, ref := range item.Targets {
		if ref.Kind == game.TargetCard && inHand[ref.ID] {
			ids = append(ids, ref.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return g.DiscardCardsKeyedForEffect(item.Controller, ids, item.SourceCardID, game.KeyedTail{})
})
