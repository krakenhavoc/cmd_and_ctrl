package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// returned_for_the_turn.go — "Return [a creature card] from your graveyard to
// the battlefield. It gains haste. Exile it at the beginning of the next end
// step", the clause Whip of Erebos, Goryo's Vengeance, Shallow Grave and
// unearth (CR 702.84a) print, the first and last with "If it would leave the
// battlefield, exile it instead of putting it anywhere else."

// ReturnForTheTurn puts Target from a graveyard onto the battlefield and does
// the rest of the clause once it has entered. A creature with a choice to make
// as it enters (a Clone's copy, CR 614.12a) pauses the entry, so the rest is
// the entry's tail rather than the next statement: read straight after the
// return, the creature is not on the battlefield yet and would keep its body
// with no haste and nothing to exile it.
type ReturnForTheTurn struct {
	Target uuid.UUID
	// Name is what the effects are labelled with: the card's name, or
	// "Unearth".
	Name string
	// ExileInsteadOfLeaving is the "if it would leave the battlefield"
	// clause (ExileInsteadOfLeavingBattlefield).
	ExileInsteadOfLeaving bool
}

func (r ReturnForTheTurn) Apply(ctx *Context) error {
	// "This card" (unearth) already back as a new object is not the card
	// the ability would return.
	if ctx.IsNewSourceObject(r.Target) {
		return nil
	}
	n := 0
	if r.ExileInsteadOfLeaving {
		n = 1
	}
	return ctx.Game.ReturnFromGraveyardToBattlefieldKeyedForEffect(r.Target, uuid.Nil, false,
		WithWord(WithN(ctx.ItemTail(returnedForTheTurn), n), r.Name))
}

// returnedForTheTurn is ReturnForTheTurn's rest: the tail's Word is the name,
// and N is 1 for the leave-the-battlefield clause. An on-disk key.
var returnedForTheTurn = EnteredTail("returned-for-the-turn/haste-and-exile", func(ctx *Context, entered uuid.UUID, o game.TailOutcome) error {
	if entered == uuid.Nil || !OnBattlefield(ctx.Game, entered) {
		return nil
	}
	name := o.Tail.Word
	if err := (GrantKeywordUntilEOT{
		Target:   entered,
		Keywords: []string{"haste"},
		Label:    name + " — the returned creature has haste",
	}).Apply(ctx); err != nil {
		return err
	}
	if err := (ScheduleDelayedTrigger{
		Label: name + " — exile the returned creature",
		Cards: []uuid.UUID{entered},
		Body:  ExileListedCardsBody,
	}).Apply(ctx); err != nil {
		return err
	}
	if o.Tail.N == 1 {
		ExileInsteadOfLeavingBattlefield(ctx.Game, entered, ctx.Controller(),
			name+": if it would leave the battlefield, exile it instead")
	}
	return nil
})
