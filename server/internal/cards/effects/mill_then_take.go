package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// mill_then_take.go — "mill N cards. You may put a <kind> card from
// among them into your hand", and its wider sibling that ranges over
// the whole graveyard.
//
// Two shapes, and the printed wording is the difference:
//
//   - "from among THEM" (Barrowgoyf, Six) offers only the cards this
//     mill moved. A card that was already in the graveyard is not
//     among them; one Rest in Peace exiled instead is, and is taken from
//     exile (CR 701.17c).
//   - "from YOUR GRAVEYARD" (Overlord of the Balemurk) offers the
//     whole pile, the four cards just milled included. The mill still
//     has to finish first, which is why it is written inside the
//     mill's continuation and not on the line after it.
//
// Both are "you MAY", so both floor the pick at zero: declining is
// always an answer, and a matching card that is not there is not an
// error (CR 608.2c).

// StillFindableMilled reports whether an effect that refers to a milled card
// can still find it: it is in the graveyard, or in exile, the other public zone
// a replacement sends a milled card to (CR 701.17c). A milled commander is in
// one of those two until the effect has resolved (CR 903.9a).
func StillFindableMilled(g *game.Game, id uuid.UUID) bool {
	z := g.FindCardZoneForEffect(id)
	return z != nil && (z.Kind == game.ZoneGraveyard || z.Kind == game.ZoneExile)
}

// MilledIntoGraveyard is the milled cards that were "put into a graveyard this
// way": not the ones a replacement exiled instead.
func MilledIntoGraveyard(g *game.Game, milled []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range milled {
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneGraveyard {
			out = append(out, id)
		}
	}
	return out
}

// MilledPickZone is ChooseCardsPrompt.LiveZone for a pick among milled cards:
// the zone they are all in, or no live re-check when one mill's cards ended up
// in two (Dryad Militant exiles only the instants and sorceries).
func MilledPickZone(g *game.Game, cards []uuid.UUID) game.ZoneKind {
	var kind game.ZoneKind
	for _, id := range cards {
		z := g.FindCardZoneForEffect(id)
		if z == nil || (kind != "" && z.Kind != kind) {
			return ""
		}
		kind = z.Kind
	}
	return kind
}

// PutMilled is ReturnFromGraveyard for a card an effect milled: it moves the
// card from exile when that is where it was put instead (CR 701.17c). Never
// use it for a targeted graveyard card, which is lost once it is exiled.
type PutMilled struct {
	Target     uuid.UUID
	Dest       game.ZoneKind
	Controller uuid.UUID
}

func (p PutMilled) Apply(ctx *Context) error {
	z := ctx.Game.FindCardZoneForEffect(p.Target)
	if z == nil || z.Kind != game.ZoneExile {
		return ReturnFromGraveyard{Target: p.Target, Dest: p.Dest, Controller: p.Controller}.Apply(ctx)
	}
	switch p.Dest {
	case game.ZoneBattlefield:
		return ReturnFromExile{Target: p.Target, Controller: p.Controller}.Apply(ctx)
	case game.ZoneLibrary:
		return ctx.Game.TuckToLibraryForEffect(p.Target, false)
	}
	return ctx.Game.BounceToHandForEffect(p.Target)
}

// DeclineLeaveMilled is the decline label of a cast offered over milled cards.
func DeclineLeaveMilled(g *game.Game, cards []uuid.UUID) string {
	if MilledPickZone(g, cards) == game.ZoneExile {
		return DeclineLeaveInExile
	}
	return DeclineLeaveInGraveyard
}

// PutMilledIntoHand puts each picked milled card into its owner's hand.
func PutMilledIntoHand(ctx *Context, picked []uuid.UUID) error {
	for _, id := range picked {
		if err := (PutMilled{Target: id, Dest: game.ZoneHand}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// PutMilledIntoHandThen is PutMilledIntoHand for an effect that goes on to read
// what was taken: ReturnToHandThen for cards an effect milled, from exile too
// when that is where one was put (CR 701.17c).
func PutMilledIntoHandThen(g *game.Game, picked []uuid.UUID, then game.KeyedTail) error {
	var ids []uuid.UUID
	for _, id := range picked {
		if StillFindableMilled(g, id) {
			ids = append(ids, id)
		}
	}
	return g.BounceCardsToHandKeyedForEffect(ids, then)
}

// mayTakeOneFromAmongThem is "you may put a <match> card from among
// them into your hand", asked of the resolving effect's controller.
//
// `milled` is MillToZone.ThenTail's list, in library order.
func MayTakeOneFromAmongThem(ctx *Context, milled []uuid.UUID, match CardPredicate, question string) error {
	player := ctx.Controller()
	var candidates []uuid.UUID
	for _, id := range milled {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || !match(ctx.Game, player, c) {
			continue
		}
		if !StillFindableMilled(ctx.Game, id) {
			continue
		}
		candidates = append(candidates, id)
	}
	return MayTakeOneIntoYourHand(ctx, candidates, question)
}

// mayTakeOneFromYourGraveyard is "you may return a <match> card from
// your graveyard to your hand" — the same prompt over the whole pile
// rather than over one mill's output.
func MayTakeOneFromYourGraveyard(ctx *Context, match CardPredicate, question string) error {
	player := ctx.Controller()
	p := ctx.PlayerByID(player)
	if p == nil || p.Graveyard == nil {
		return nil
	}
	var candidates []uuid.UUID
	for _, c := range p.Graveyard.Cards {
		if match(ctx.Game, player, c) {
			candidates = append(candidates, c.InstanceID)
		}
	}
	return MayTakeOneIntoYourHand(ctx, candidates, question)
}

// mayTakeOneIntoYourHand queues the shared prompt: pick at most one of
// `candidates` (cards in a graveyard, or milled cards) and move it to its
// owner's hand.
//
// Nothing to offer queues nothing. A floor of zero with an empty
// candidate list would be a prompt whose only answer is "none", which
// is a click the player had no choice about and, on a card that mills
// every combat, one per attack.
//
// The pick is keyed (#4253): the asking item rides the prompt as data, so a
// table waiting on it is a restore point and the continuation runs against a
// Context rebuilt from that item.
func MayTakeOneIntoYourHand(ctx *Context, candidates []uuid.UUID, question string) error {
	return TakeOneIntoYourHand(ctx, candidates, question, 0)
}

// takeOneIntoYourHand is mayTakeOneIntoYourHand with the floor named:
// 0 is "you may return a card", 1 is "return a card" (Ghostly Dancers).
func TakeOneIntoYourHand(ctx *Context, candidates []uuid.UUID, question string, min int) error {
	if len(candidates) == 0 {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: question,
		Cards:    candidates,
		Min:      min,
		Max:      1,
		LiveZone: MilledPickZone(ctx.Game, candidates),
		ThenKey:  takeOneIntoHandPick,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
}

// takeOneIntoHandPick is the card chosen to return to hand, keyed (#4253),
// shared by every "you may return a card from your graveyard to your hand"
// pick that goes through takeOneIntoYourHand.
var takeOneIntoHandPick = AskedPick("choose-cards/take-one-from-graveyard-into-hand", func(ctx *Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return PutMilled{Target: r.Picked[0], Dest: game.ZoneHand}.Apply(ctx)
})

// MillThenMayTakeOne is "mill N cards. You may put a <kind> card from among
// them into your hand" as a Do step (Six, #10346). Then is the card's own
// registered tail, run over the milled cards, so the key a saved game names
// stays the card's. It must do nothing but MayTakeOneFromAmongThem over
// them.
//
// Its footprint is game.FootprintMillMayTakeToHand: the mill, and a pick
// among the public cards it moved that may put one into the hand.
type MillThenMayTakeOne struct {
	N    int
	Then game.TailRef
}

func (s MillThenMayTakeOne) Apply(ctx *Context) error {
	return MillToZone{N: s.N, ThenTail: ctx.ItemTail(s.Then)}.Apply(ctx)
}

func (s MillThenMayTakeOne) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintMillMayTakeToHand, N: s.N}, s.N > 0 && s.Then.Key() != ""
}
