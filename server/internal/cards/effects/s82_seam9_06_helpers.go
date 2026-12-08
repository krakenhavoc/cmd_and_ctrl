package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_06_helpers.go — S9-06 (#6479), player resources and
// designations II: the card-side words for player counters that have no
// rule of their own beyond the card that gives them (acorn counters, ❖,
// @), spent through game.PlayerCounterCost, and for the head chef.

// CounterAcorn is the acorn counter on a PLAYER, {A} (Acornelia,
// Fashionable Filcher: "you get {A} (an acorn counter)"). Not the acorn
// counter Chitterspitter puts on itself: that one is on a permanent.
const CounterAcorn = "acorn"

// GetPlayerCounters is "you get N <kind>": N counters of Kind on Player,
// or on the resolving spell or ability's controller when Player is unset,
// through the ADR 0056 window, the controller giving them (CR 120.3's
// placer). GetEnergy's sibling for a player counter with no rule of its
// own. Zero or less gets nothing.
type GetPlayerCounters struct {
	Player uuid.UUID
	Kind   string
	N      int
}

// Apply puts the counters on.
func (e GetPlayerCounters) Apply(ctx *Context) error {
	if e.N <= 0 || e.Kind == "" {
		return nil
	}
	player := e.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	return ctx.Game.AddPlayerCounterByForEffect(ctx.Controller(), player, e.Kind, e.N)
}

// Footprint declares the step: the controller gets N counters.
func (e GetPlayerCounters) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintPlayerCounter, N: e.N, Counter: e.Kind}, e.Player == uuid.Nil && e.N > 0 && e.Kind != ""
}

// PayXPlayerCounters is "Pay X <kind>" as an activated ability's cost
// (Acornelia's "Pay X {A}"): X is announced with the activation (CR
// 107.3a), may not exceed the counters the activator has (CR 118.3), and
// is what the effect reads (Context.X).
func PayXPlayerCounters(kind string) game.AbilityCost {
	return game.AbilityCost{PlayerCounter: &game.PlayerCounterCost{Counter: kind, X: true}}
}

// SpendPlayerCounters is "<N symbols> —" as a cost: spend n counters of
// kind from the activating player (The Merch Booth's "❖ ❖ — …").
func SpendPlayerCounters(kind string, n int) game.AbilityCost {
	return game.AbilityCost{PlayerCounter: &game.PlayerCounterCost{Counter: kind, N: -n}}
}

// YouCastASpellWithArt is "whenever you cast a spell with a <tag> in its
// art" for a fixed Tagger slug (Acornelia's squirrel). An artwork whose
// contents are not known does not trigger it (game.Card.PrintedArtShows).
func YouCastASpellWithArt(tag string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventCast || ev.Actor != source.Controller {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return false
		}
		shows, known := c.PrintedArtShows(tag)
		return known && shows
	}
}

// ASubtypeYouControlEnteredOrDied is "whenever a <subtype> you control
// enters or dies" (Acornelia's Squirrel), the source itself included. The
// entering permanent is read as it is now; the one that died as it last
// existed on the battlefield (CR 603.10a).
func ASubtypeYouControlEnteredOrDied(subtype string) func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if c, ok := EnteredUnderYourControl(ev, source, g, false); ok {
			return c.HasSubtype(source.TextSubtype(subtype))
		}
		dead, ok := DiedCreature(ev, g)
		return ok && LeftUnderControlOf(ev, dead) == source.Controller && LeftAsSubtype(ev, dead, source.TextSubtype(subtype))
	}
}

// CounterMerch is ❖, a counter on a PLAYER with no rule of its own but
// The Merch Booth's ("you get ❖ … Spend ❖ only during your turn").
const CounterMerch = "❖"

// CounterAt is @, a counter on a PLAYER with no rule of its own but Your
// Turn at the Merch Booth's ("each player gets @@@").
const CounterAt = "@"

// WhenYouPlaneswalkToThisAtYourUpkeepOrWheneverYouRollThePlanarDie is
// "When you planeswalk here, at the beginning of your upkeep, and whenever
// you roll the planar die, <effect>" (The Merch Booth): ONE triggered
// ability with three conditions. The planeswalk and upkeep halves are
// WhenYouPlaneswalkToThisAndAtYourUpkeep's (CR 901.11b, CR 901.5, CR 901.6);
// the roll half is any face of a planar die rolled by the planar controller
// (CR 901.9), never chaos an effect makes ensue (CR 311.7).
func WhenYouPlaneswalkToThisAtYourUpkeepOrWheneverYouRollThePlanarDie(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventPlaneswalkTo, game.EventBeginUpkeep, game.EventRollDie},
		func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
			if ev.Kind == game.EventRollDie {
				return ev.PlanarFace != "" && ev.Actor == source.Controller
			}
			return youPlaneswalkedToThisOrYourUpkeep(ev, source, lki, g)
		}, label, effect)
}

// BecomeHeadChef is "you become the head chef" (Ms. Bumbleflower): the
// resolving spell or ability's controller becomes the head chef (game.
// head_chef.go).
type BecomeHeadChef struct{}

// Apply makes the controller the head chef.
func (BecomeHeadChef) Apply(ctx *Context) error {
	return ctx.Game.BecomeHeadChefForEffect(ctx.Controller())
}

// Footprint declares the step: the controller becomes the head chef.
func (BecomeHeadChef) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintHeadChef}, true
}
