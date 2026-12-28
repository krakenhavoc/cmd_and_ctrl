package effects

import (
	"errors"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_closures_8743.go — closures of dies and leaves-the-battlefield
// triggers (#8743) as Do steps that declare their footprints, so a sweeper
// batch they sit in with items that touch none of what they touch no longer
// asks for an order. Each does what the closure it replaces did.

// PutThisOnBottomOfLibrary is "put it on the bottom of its owner's library"
// on a "when this creature dies" row (Murderous Rider).
type PutThisOnBottomOfLibrary struct{}

func (PutThisOnBottomOfLibrary) Apply(ctx *Context) error {
	return PutDiedThisOnBottomOfLibrary(ctx.Game, ctx.Item)
}

func (PutThisOnBottomOfLibrary) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPutSourceOnLibraryBottom}, true
}

// ReturnThisAs is "return it to the battlefield under its owner's control
// with <N> <Counter> counters on it. It's a <TypeLine>" on a "when this
// creature dies" row (the Enduring cycle, Otherworldly Escort). The entry
// carries the counters and As, the record that sets the types; TypeLine is
// the type line the permanent has once As applies, which the footprint
// declares. The card has to be the graveyard object it became as it died
// (CR 400.7, CR 608.2b).
type ReturnThisAs struct {
	As       game.EntersAs
	TypeLine string
	Counter  string
	N        int
}

func (s ReturnThisAs) Apply(ctx *Context) error {
	src := ctx.Item.SourceCardID
	z := ctx.Game.FindCardZoneForEffect(src)
	if z == nil || z.Kind != game.ZoneGraveyard || !SameGraveyardObject(z, ctx.Item) {
		return nil
	}
	as := s.As
	if s.Counter == "" {
		return ReturnFromGraveyardTogether{Targets: []uuid.UUID{src}, EntersAs: &as}.Apply(ctx)
	}
	return PutCardsFromZoneTogetherWith(ctx, game.ZoneGraveyard, []uuid.UUID{src},
		game.ZoneEntryOptions{EntersWithCounters: map[string]int{s.Counter: s.N}, EntersAs: &as}, game.TailRef{}, 0)
}

func (s ReturnThisAs) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnSourceAs, TokenTypeLine: s.TypeLine, Counter: s.Counter, N: s.N},
		s.TypeLine != "" && (s.Counter == "") == (s.N == 0) && s.N >= 0
}

// ReturnTheDeadCardFaceDown is "return it to the battlefield face down under
// your control" on a dies row (Ashcloud Phoenix): the card the triggering
// death names, a 2/2 creature with no text (CR 708.2a).
type ReturnTheDeadCardFaceDown struct{}

func (ReturnTheDeadCardFaceDown) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	_, err := ctx.Game.ReturnFromGraveyardFaceDownForEffect(ctx.Item.Trigger.Event.CardID, ctx.Item.Controller, false, nil)
	if errors.Is(err, game.ErrCardNotFound) {
		return nil
	}
	return err
}

func (ReturnTheDeadCardFaceDown) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintReturnDeadCardFaceDown}, true
}
