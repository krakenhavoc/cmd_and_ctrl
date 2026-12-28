package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// returned_for_the_turn.go — "Return [a creature card] from your graveyard to
// the battlefield. It gains haste. Exile it at the beginning of the next end
// step", the clause Whip of Erebos, Goryo's Vengeance, Shallow Grave, Moira and Teshar
// and unearth (CR 702.84a) print, some of them with "If it would leave the
// battlefield, exile it instead of putting it anywhere else."

// ReturnedExileInstead is "return it to the battlefield. It gains 'If this
// would leave the battlefield, exile it instead of putting it anywhere else.'"
// (Spirit-Sister's Call, Geth, Realmbreaker): the ReturnFromGraveyard.ThenTail
// of a return with nothing else to do. `name` is the card's name.
func ReturnedExileInstead(ctx *Context, name string) game.KeyedTail {
	return WithWord(ctx.ItemTail(returnedExileInstead), name)
}

// returnedExileInstead is ReturnedExileInstead's body. An on-disk key.
var returnedExileInstead = EnteredTail("returned/exile-instead", func(ctx *Context, entered uuid.UUID, o game.TailOutcome) error {
	if OnBattlefield(ctx.Game, entered) {
		ExileInsteadOfLeavingBattlefield(ctx.Game, entered, ctx.Controller(),
			o.Tail.Word+": if it would leave the battlefield, exile it instead")
	}
	return nil
})

// ReturnedHasteExileYourEndStep is "it gains haste. Exile it at the beginning
// of your next end step" (Puppeteer Clique, Haunted House), a
// ReturnFromGraveyard.ThenTail. The haste has no stated duration, so it lasts
// as long as the creature is that object (CR 611.2a, 400.7). `name` is the
// card's name.
func ReturnedHasteExileYourEndStep(ctx *Context, name string) game.KeyedTail {
	return WithWord(ctx.ItemTail(returnedHasteExileYourEndStep), name)
}

// returnedHasteExileYourEndStep is ReturnedHasteExileYourEndStep's body. An
// on-disk key.
var returnedHasteExileYourEndStep = EnteredTail("returned/haste-and-exile-your-end-step", func(ctx *Context, entered uuid.UUID, o game.TailOutcome) error {
	if !OnBattlefield(ctx.Game, entered) {
		return nil
	}
	if err := (ScopedEffectFor{
		Target:   entered,
		Mods:     []game.Mod{game.AddKeywordsMod("haste")},
		Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), entered),
		Label:    o.Tail.Word + " — it gains haste",
	}).Apply(ctx); err != nil {
		return err
	}
	return ScheduleDelayedTrigger{
		Label:              o.Tail.Word + " — exile it",
		Cards:              []uuid.UUID{entered},
		Body:               ExileListedCardsBody,
		ControllerTurnOnly: true,
	}.Apply(ctx)
})

// ReturnedLinked records the card a permanent's ability returned as that
// permanent's linked one, as the object it became (Diabolic Servitude's "the
// creature put onto the battlefield with this enchantment", Havengul Mystery;
// CR 607.2c, 400.7). A ReturnFromGraveyard.ThenTail over ctx.ItemTail. An
// on-disk key.
var ReturnedLinked = EnteredTail("returned/linked-permanent", func(ctx *Context, entered uuid.UUID, _ game.TailOutcome) error {
	self, hasSelf := ctx.SourceRef()
	if c, ok := BattlefieldCardForEffect(ctx.Game, entered); ok && hasSelf {
		ctx.Game.SetLinkedPermanentForEffect(self.ID, game.ObjectRef{ID: c.InstanceID, Epoch: c.ObjectEpoch})
	}
	return nil
})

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
	noun := "permanent"
	if c, ok := BattlefieldCardForEffect(ctx.Game, entered); ok && c.IsCreature() {
		noun = "creature"
	}
	if err := (GrantKeywordUntilEOT{
		Target:   entered,
		Keywords: []string{"haste"},
		Label:    name + " — the returned " + noun + " has haste",
	}).Apply(ctx); err != nil {
		return err
	}
	if err := (ScheduleDelayedTrigger{
		Label: name + " — exile the returned " + noun,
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
