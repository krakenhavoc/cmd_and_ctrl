package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_if.go — an intervening "if" as a Do step (#3033, ADR 0018's
// #3033 amendment).
//
// "At the beginning of each end step, if you gained 3 or more life this
// turn, draw a card." The condition is checked as the ability triggers
// (the row's AppliesTo) and again as it resolves (CR 603.4), and the
// ability does nothing if it no longer holds. The second check is If:
//
//	Do(If{Cond: CondLifeGained{AtLeast: 3}, Then: []Applier{DrawCards{N: 1}}})
//
// Each Condition is a named value that declares the state it reads
// (game.FootprintCond). If's footprint is that read followed by the
// footprint of every Then step, declared as if it ran: the check
// conflicts the read with any other item that can change that state
// (game.addConditionReadLocked), and treats the guarded steps the way it
// treats the same steps unguarded. A Then step that cannot declare a
// footprint leaves the row without one, as in a plain Do.
//
// A Condition joins only with the argument the check makes for its
// game.FootprintCond: what it reads, and why nothing else can change its
// answer. Its Holds must read nothing more than that.

// Condition is an intervening "if" that If re-checks as the item
// resolves.
type Condition interface {
	// Holds is the condition, read as the item resolves.
	Holds(ctx *Context) bool
	// condition declares the state it reads, as a FootprintCondition
	// step, or false when it cannot.
	Condition() (game.FootprintStep, bool)
}

// If is "if <Cond>, <Then>" inside a triggered ability's effect: the
// Then steps run, in order, only when Cond holds as the item resolves.
type If struct {
	Cond Condition
	Then []Applier
}

func (s If) Apply(ctx *Context) error {
	if s.Cond == nil || !s.Cond.Holds(ctx) {
		return nil
	}
	for _, step := range s.Then {
		if err := step.Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// footprints is If's footprint: the condition's read, then every Then
// step's.
func (s If) footprints() ([]game.FootprintStep, bool) {
	if s.Cond == nil || len(s.Then) == 0 {
		return nil, false
	}
	cond, ok := s.Cond.Condition()
	if !ok {
		return nil, false
	}
	out := []game.FootprintStep{cond}
	for _, step := range s.Then {
		more, ok := StepFootprints(step)
		if !ok {
			return nil, false
		}
		out = append(out, more...)
	}
	return out, true
}

// IfElse is "if <Cond>, <Then>; otherwise <Else>" inside a triggered
// ability's effect, checked only as the item resolves (Scute Swarm's
// "If you control six or more lands, create a token that's a copy of
// Scute Swarm instead", #8708). It is never an intervening "if"
// (CR 603.4): rowInterveningIf reads only If, so the ability always
// resolves and one branch runs.
//
// Its footprint is the condition's read, then every Then step's and
// every Else step's, all declared as if they ran: the check conflicts the
// read with any item that can change that state, and treats both
// branches' steps as it treats the same steps unguarded. A step of either
// branch that cannot declare a footprint leaves the row without one.
type IfElse struct {
	Cond Condition
	Then []Applier
	Else []Applier
}

func (s IfElse) Apply(ctx *Context) error {
	steps := s.Else
	if s.Cond != nil && s.Cond.Holds(ctx) {
		steps = s.Then
	}
	for _, step := range steps {
		if err := step.Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s IfElse) footprints() ([]game.FootprintStep, bool) {
	if s.Cond == nil || len(s.Then)+len(s.Else) == 0 {
		return nil, false
	}
	cond, ok := s.Cond.Condition()
	if !ok {
		return nil, false
	}
	out := []game.FootprintStep{cond}
	for _, step := range append(append([]Applier(nil), s.Then...), s.Else...) {
		more, ok := StepFootprints(step)
		if !ok {
			return nil, false
		}
		out = append(out, more...)
	}
	return out, true
}

// InterveningIf declares a triggered row's CR 603.4 intervening "if"
// for an Effect written by hand: the row's Effect becomes
// Do(If{Cond: cond, Then: [the old Effect]}), so the condition is
// checked as the item resolves, as If always checks it. The row's
// AppliesTo still checks it as the ability triggers.
//
// Declared this way, an optional trigger checks the condition BEFORE
// it asks its CR 603.5 "you may" (#3907, ADR 0197): a condition that
// no longer holds removes the ability with no question
// (game.CatalogTriggerInterveningIf, read by rowInterveningIf). The
// old Effect's own re-check, if it kept one, is then redundant but
// harmless.
//
// An Effect that is itself a Do is not wrapped: its steps become the
// If's Then, Do(If{Cond: cond, Then: its steps}) (#4019). The walk then
// parks between them (do_walk.go), so a later step waits for an earlier
// step's prompt as it would in the Do alone, and the row declares a
// footprint when its steps do (#3033). A hand-written Effect is one step
// and runs whole.
func InterveningIf(cond Condition, t game.TriggeredAbility) game.TriggeredAbility {
	if cond == nil || t.Effect == nil {
		panic("effects.InterveningIf: needs a condition and a declared Effect")
	}
	if steps, ok := DoStepsOf(t.Effect); ok {
		t.Effect = Do(If{Cond: cond, Then: steps})
		return t
	}
	t.Effect = Do(If{Cond: cond, Then: []Applier{runEffect{fn: t.Effect}}})
	return t
}

// runEffect applies a hand-written Effect as one step of a Do.
type runEffect struct{ fn Effect }

func (r runEffect) Apply(ctx *Context) error { return r.fn(ctx.Game, ctx.Item) }

// rowInterveningIf is game.CatalogTriggerInterveningIf: a row whose
// Effect is a Do that opens with an If declares that If's condition.
func rowInterveningIf(t game.TriggeredAbility) func(*game.Game, *game.StackItem) bool {
	steps, ok := DoStepsOf(t.Effect)
	if !ok || len(steps) == 0 {
		return nil
	}
	first, ok := steps[0].(If)
	if !ok || first.Cond == nil {
		return nil
	}
	return func(g *game.Game, item *game.StackItem) bool {
		return first.Cond.Holds(NewContext(g, item))
	}
}

func init() { game.CatalogTriggerInterveningIf = rowInterveningIf }

func CondStep(c game.FootprintCond, n int) game.FootprintStep {
	return game.FootprintStep{Kind: game.FootprintCondition, Cond: c, N: n}
}

// CondLifeGained is "if you gained [N or more] life this turn":
// the item's controller's tally of life gained this turn (The Gaffer,
// Crested Sunmare). AtLeast 0 means 1.
type CondLifeGained struct{ AtLeast int }

func (c CondLifeGained) Holds(ctx *Context) bool {
	return B15LifeGainedThisTurn(ctx.Game, ctx.Controller()) >= max(c.AtLeast, 1)
}

func (c CondLifeGained) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondLifeGained, max(c.AtLeast, 1)), true
}

// CondThisResolution is "if this is the Nth time this ability has
// resolved this turn" (Tannuk, Memorial Ensign, #8534): the engine's
// per-object tally of the item's own row (Game.ResolvedThisTurn, keyed on
// its stack label), which counts the resolution in progress. Only the row
// resolving moves it (game.FootprintCondOwnResolutions). Nth 0 means 1.
//
// It is not an intervening "if" (CR 603.4): it is checked only as the
// item resolves. Write it after the row's first step, never as the first:
// a Do that opens with an If declares that If's condition as the row's
// intervening "if" (rowInterveningIf).
type CondThisResolution struct{ Nth int }

func (c CondThisResolution) Holds(ctx *Context) bool {
	item := ctx.Item
	return item != nil && ctx.Game.ResolvedThisTurn(item.SourceCardID, item.Label) == max(c.Nth, 1)
}

func (c CondThisResolution) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondOwnResolutions, max(c.Nth, 1)), true
}

// CondLifeLost is "if you lost [N or more] life this turn".
// AtLeast 0 means 1.
type CondLifeLost struct{ AtLeast int }

func (c CondLifeLost) Holds(ctx *Context) bool {
	return B18LifeLostThisTurn(ctx.Game, ctx.Controller()) >= max(c.AtLeast, 1)
}

func (c CondLifeLost) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondLifeLost, max(c.AtLeast, 1)), true
}

// CondCardsDrawn is "if you've drawn [N or more] cards this turn": the
// item's controller's tally of cards drawn this turn (Lake-town
// Toymaker). AtLeast 0 means 1.
type CondCardsDrawn struct{ AtLeast int }

func (c CondCardsDrawn) Holds(ctx *Context) bool {
	return ctx.Game.TurnTallyFor(ctx.Controller()).CardsDrawn >= max(c.AtLeast, 1)
}

func (c CondCardsDrawn) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondCardsDrawn, max(c.AtLeast, 1)), true
}

// CondCreatureDied is "if a creature died under
// your control this turn" (Faramir, Field Commander).
type CondCreatureDied struct{}

func (CondCreatureDied) Holds(ctx *Context) bool {
	return aCreatureDiedUnderYourControlThisTurn(ctx.Game, ctx.Controller())
}

func (CondCreatureDied) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondCreatureDied, 0), true
}

// CondCitysBlessing is "if you have the city's blessing"
// as it resolves (Deadeye Brawler, Mausoleum Harpy).
type CondCitysBlessing struct{}

func (CondCitysBlessing) Holds(ctx *Context) bool {
	return YouHaveTheCitysBlessing(ctx.Game, ctx.Controller())
}

func (CondCitysBlessing) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondCitysBlessing, 0), true
}

// CondNoSpellsCast is "if you cast no spells this turn" (Edgar,
// Moonlit Sovereign).
type CondNoSpellsCast struct{}

func (CondNoSpellsCast) Holds(ctx *Context) bool {
	return ctx.Game.CastTallyFor(ctx.Controller()).Total == 0
}

func (CondNoSpellsCast) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondNoSpellsCast, 0), true
}

// CondMonarch is "if you're the monarch" (Ginger, Queen of
// Sweets).
type CondMonarch struct{}

func (CondMonarch) Holds(ctx *Context) bool {
	return YoureTheMonarch(ctx.Game, ctx.Controller())
}

func (CondMonarch) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondMonarch, 0), true
}

// CondFewerCountersOnThis is "if this permanent has fewer than N <Kind>
// counters on it" (Runaway Steam-Kin): false once the source has left
// the battlefield.
type CondFewerCountersOnThis struct {
	Kind string
	N    int
}

func (c CondFewerCountersOnThis) Holds(ctx *Context) bool {
	src := ctx.Source()
	card, ok := ctx.Game.LookupCardForEffect(src)
	return ok && OnBattlefield(ctx.Game, src) && card.Counters[c.Kind] < c.N
}

func (c CondFewerCountersOnThis) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondSource, c.N), c.Kind != "" && c.N > 0
}

// CondThisUntapped is "if this permanent is untapped" (Howling Mine,
// #7984), read off the source as it resolves, or as it last existed once
// it has left (CR 608.2h, #9113): untapped, it still holds.
type CondThisUntapped struct{}

func (CondThisUntapped) Holds(ctx *Context) bool {
	src, ok := ctx.SourcePermanent()
	return ok && !src.Tapped
}

func (CondThisUntapped) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondSource, 0), true
}

// CondManaSpentExceedsThis is increment's "if this permanent is a creature
// and the amount of mana spent to cast that spell is greater than this
// creature's power or this creature's toughness" (CR 702.191a): the mana
// spent is the item's Params.Amount, and the size is the source's as the
// item resolves. False once the source has left or come back as a new
// object (CR 400.7).
type CondManaSpentExceedsThis struct{}

func (CondManaSpentExceedsThis) Holds(ctx *Context) bool {
	if !SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
		return false
	}
	self, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	return ok && incrementExceeds(self, ctx.Item.Params.Amount)
}

func (CondManaSpentExceedsThis) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondSourceSize, 0), true
}

// CondPowerAtLeast is "if you control a creature with
// power N or greater" (Garruk's Uprising, Bugenhagen): current power,
// counters and anthems included.
type CondPowerAtLeast struct{ N int }

func (c CondPowerAtLeast) Holds(ctx *Context) bool {
	return B24ControlsCreatureWithPowerAtLeast(ctx.Game, ctx.Controller(), c.N)
}

func (c CondPowerAtLeast) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondBoard, c.N), c.N > 0
}

// CondBoard is an intervening "if" about the permanents on the
// battlefield that has no name of its own: Field of the Dead's seven land
// names, Lux Artillery's thirty counters. Test may read only the
// permanents on the battlefield (through the layers), the item's
// controller, source and triggering event, and this turn's event log; it
// declares a read of the whole battlefield (game.FootprintCondBoard). It
// never reads a life total or a hand: the check takes a gain or a draw to
// change no board condition, so a condition that reads one is a
// CondPlayers (footprint_players.go, #7660).
type CondBoard struct {
	// Name says what it checks, for a reader of the card file.
	Name string
	Test func(ctx *Context) bool
}

func (c CondBoard) Holds(ctx *Context) bool { return c.Test != nil && c.Test(ctx) }

func (c CondBoard) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondBoard, 0), c.Test != nil
}

// CondGreatestArtifact is an intervening "if" about which player controls
// the artifact with the greatest mana value among every artifact on the
// battlefield (Padeem, Consul of Innovation's upkeep draw, #10049): Test
// may read only the artifacts on the battlefield, any player's, their mana
// values and controllers, through the layers. A CondBoard that narrow
// says so, so a token whose mana value can't top or tie the greatest one
// doesn't conflict with it.
type CondGreatestArtifact struct {
	// Name says what it checks, for a reader of the card file.
	Name string
	Test func(ctx *Context) bool
}

func (c CondGreatestArtifact) Holds(ctx *Context) bool { return c.Test != nil && c.Test(ctx) }

func (c CondGreatestArtifact) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondGreatestArtifact, 0), c.Test != nil
}

// CondLands is an intervening "if" about the lands the item's controller
// controls and nothing else (Field of the Dead's seven names): Test may
// read only those lands, through the layers. A CondBoard that narrow says
// so, so an item that changes no land doesn't conflict with it.
type CondLands struct {
	// Name says what it checks, for a reader of the card file.
	Name string
	Test func(ctx *Context) bool
}

func (c CondLands) Holds(ctx *Context) bool { return c.Test != nil && c.Test(ctx) }

func (c CondLands) Condition() (game.FootprintStep, bool) {
	return CondStep(game.FootprintCondLands, 0), c.Test != nil
}
