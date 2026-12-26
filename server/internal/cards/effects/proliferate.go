package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// proliferate.go — the Proliferate primitive (CR 701.34):
//
//	"Choose any number of permanents and/or players with counters on
//	 them, then give each another counter of each kind already
//	 there."
//
// The rule is one choice and one application. game.ProliferateForEffect
// is the application — and, since #976, the CR 614 window on the
// keyword ACTION, so "if you would proliferate, proliferate twice
// instead" (Tekuthal, Inquiry Dominus) is a replacement the primitive
// needs to know nothing about.
//
// THE CHOICE IS THE PLAYER'S (#2525). Proliferate{} with no lists asks
// game.ProliferateChoosingKeyedForEffect, which queues a
// PendingChoiceProliferate once the window has settled: a multi-select
// over every permanent and player that has a counter, with the
// engine's beneficial pick suggested (game.ProliferateSuggestionForEffect
// — everything of yours a counter helps, everything of theirs one
// hurts). That is what a player takes nearly every time, so it is the
// default, but it is no longer the only answer: a player can now
// decline a counter — "put another -1/-1 counter on my own persist
// creature to stop it coming back", or leave a Stun counter off a
// permanent — which the old auto-pick could not.
//
// Because the choice is a prompt, a proliferate PAUSES the effect that
// asked for it. Anything the card says after "proliferate" goes in
// Proliferate.Then, which runs once every proliferate of the settled
// count has been answered (or at once when there is nothing to choose),
// never on the next line of the card's OnResolve — see Steady Progress,
// whose "draw a card" would otherwise be drawn while the player is
// still deciding.

// Proliferate gives each chosen permanent and player one more counter
// of each kind already on it.
//
// With Cards and Players both nil the proliferating player is asked.
// A card that knows exactly what it wants (or a test) sets them
// explicitly and no prompt is queued; an explicitly empty, non-nil
// slice means "choose nothing", which is a legal proliferate.
type Proliferate struct {
	// Controller is the player proliferating. Zero value means the
	// effect's controller, which is what every printed proliferate
	// wants.
	Controller uuid.UUID

	// Cards / Players are an explicit choice. Nil for both means
	// "ask the player".
	Cards   []uuid.UUID
	Players []uuid.UUID

	// ThenTail is the rest of the sentence after "proliferate", a
	// registered tail (#4253 slice 10b). It runs with the game lock held,
	// once the proliferate is finished. A proliferate the player chooses
	// is keyed from the prompt to the last counter, so a table waiting on
	// the choice is a restore point.
	ThenTail game.KeyedTail
}

func (p Proliferate) Apply(ctx *Context) error {
	controller := p.Controller
	if controller == uuid.Nil {
		controller = ctx.Controller()
	}
	if p.Cards == nil && p.Players == nil {
		return ctx.Game.ProliferateChoosingKeyedForEffect(controller, ctx.Source(), p.ThenTail)
	}
	if err := ctx.Game.ProliferateForEffect(controller, ctx.Source(), p.Cards, p.Players); err != nil {
		return err
	}
	return p.ThenTail.Run(ctx.Game, nil)
}

// thenProliferateAgain is "proliferate N more times", each asked once the
// one before it is answered (Tam, Mindful First-Year; Tromell, Seymour's
// Butler): Tail.N is how many are still owed, Tail.Player proliferates and
// Tail.Source is the card. An on-disk key: never renamed, never reused.
// Registered from init: the body names its own key again.
var ThenProliferateAgain game.TailRef

func init() {
	ThenProliferateAgain = game.RegisterTail("then/proliferate-again", func(g *game.Game, o game.TailOutcome) error {
		return ProliferateTimesKeyed(g, o.Tail.Player, o.Tail.Source, o.Tail.N)
	})
}

// proliferateTimesKeyed proliferates n times in a row for `player`, each one
// asked once the one before it is answered, with the rest as data.
func ProliferateTimesKeyed(g *game.Game, player, source uuid.UUID, n int) error {
	if n <= 0 {
		return nil
	}
	var rest game.KeyedTail
	if n > 1 {
		rest = game.KeyedTail{Ref: ThenProliferateAgain, Player: player, Source: source, N: n - 1}
	}
	return g.ProliferateChoosingKeyedForEffect(player, source, rest)
}

// WheneverYouProliferate is "Whenever you proliferate, <effect>" (Ezuri,
// Stalker of Spheres; Scheming Aspirant), off game.EventProliferate
// (#5653): one trigger per finished proliferate, after its counters have
// landed, so "proliferate twice" triggers it twice. A proliferate that
// chose nothing still triggers it (CR 701.34a: "any number" includes
// none). Wrap it in InGraveyard for an ability that works from the
// graveyard (Voidwing Hybrid).
func WheneverYouProliferate(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventProliferate, ByYou, label, effect)
}

// BeneficialProliferateChoice is the pick a proliferate suggests on
// `controller`'s behalf (game.ProliferateSuggestionForEffect). Kept
// under this name for the tests and for any card that wants to hand a
// beneficial pick to Proliferate.Cards / Players explicitly.
//
// Only things that already have at least one counter can be chosen
// (CR 701.34a), so an empty board or a board with no counters on it
// returns two empty lists and the proliferate is a legal no-op.
func BeneficialProliferateChoice(g *game.Game, controller uuid.UUID) (cards []uuid.UUID, players []uuid.UUID) {
	return g.ProliferateSuggestionForEffect(controller)
}

// Footprint declares a plain proliferate (#8464): the item's controller
// chooses as it resolves, with nothing after it. An explicit choice, a
// different proliferating player or a tail is left undescribed.
func (p Proliferate) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintProliferate}, p.Controller == uuid.Nil && p.Cards == nil && p.Players == nil && p.ThenTail.IsZero()
}
