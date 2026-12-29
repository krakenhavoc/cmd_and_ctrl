package effects

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// primitives.go declares the composable effect primitives. Each
// is a plain struct carrying the parameters the effect needs, with
// an Apply(ctx *Context) error method that delegates to the game's
// locked-context API (effect_api.go).
//
// Composition is explicit in per-card Spec files: a card that does
// "deal 3 damage then gain 3 life" sequences two primitives in its
// OnResolve body. The primitives themselves are single-purpose.
//
// Error handling: any Apply that can't complete (target no longer
// exists, player left, etc.) returns an error that the caller
// logs via EventEffectError. The resolution path never crashes on
// a primitive error — partial application is the S14 sandbox posture.

// DealDamage deals `Amount` damage from `Source` to `Target`.
// Target can be either a seated player or a battlefield card; the
// primitive routes to the right path via PlayerByID vs. zone scan.
// Non-positive Amount is a no-op. A Target that no longer resolves
// (player eliminated, card moved off the battlefield) silently
// emits EventEffectError and returns nil so the rest of a composed
// effect can still run.
//
// SourceObject, when set, names the source as an OBJECT rather than a
// card (#1396, CR 400.7) and Source is ignored. Set it when the source
// is a permanent the effect already holds a ref for — the creature a
// trigger was about, `ctx.Trigger().Object.Ref()` — so that a source
// that has left deals its damage with the lifelink and deathtouch it
// had, and a source that left and came back is not mistaken for the new
// object. See game.DealDamageFromObjectForEffect.
type DealDamage struct {
	Source       uuid.UUID
	SourceObject *game.ObjectRef
	Target       uuid.UUID
	Amount       int

	// CantBePrevented is the instruction's own "The damage can't be
	// prevented." (Combust, Pinpoint Avalanche; CR 615.12, ADR 0107 §5).
	// It covers this damage only, not the source's later damage.
	CantBePrevented bool
	// CantBeRedirected is Lava Burst's "or dealt instead to another
	// permanent or player": no redirection replacement applies to it.
	CantBeRedirected bool
}

func (d DealDamage) Apply(ctx *Context) error {
	if d.Amount <= 0 {
		return nil
	}
	if d.CantBePrevented || d.CantBeRedirected {
		return ctx.Game.DealMarkedDamageForEffect(d.Source, d.SourceObject, d.Target, d.Amount,
			game.DamageMarks{CantBePrevented: d.CantBePrevented, CantBeRedirected: d.CantBeRedirected})
	}
	if d.SourceObject != nil {
		return ctx.Game.DealDamageFromObjectForEffect(*d.SourceObject, d.Target, d.Amount)
	}
	if p := ctx.Game.PlayerByIDForEffect(d.Target); p != nil {
		return ctx.Game.DealDamageToPlayerForEffect(d.Source, d.Target, d.Amount)
	}
	if z := ctx.Game.FindCardZoneForEffect(d.Target); z != nil && z.Kind == game.ZoneBattlefield {
		return ctx.Game.DealDamageToCreatureForEffect(d.Source, d.Target, d.Amount)
	}
	return nil
}

// GainLife gives `Player` `Amount` life. Shorthand for
// ChangePlayerLife(+Amount) — present as a named primitive so
// cards read declaratively ("deal 3, gain 3 life" for Helix).
type GainLife struct {
	Player uuid.UUID
	Amount int
}

func (g GainLife) Apply(ctx *Context) error {
	if g.Amount == 0 {
		return nil
	}
	player := g.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), player, g.Amount)
}

// DrawCards draws N cards for `Player`. Non-positive N is a no-op.
// Drawing from an empty library sets the player's AttemptedEmptyDraw
// via the standard drawCardLocked path (CR 704.5b).
type DrawCards struct {
	Player uuid.UUID
	N      int
}

func (d DrawCards) Apply(ctx *Context) error {
	if d.N <= 0 {
		return nil
	}
	player := d.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	return ctx.Game.DrawNForEffect(player, d.N)
}

// DiscardCards removes N cards from `Player`'s hand AT RANDOM
// (CR 701.9b). Cards land in the graveyard known to every seated
// player (public-zone rule).
//
// It is for cards that print "at random" — Burning Inquiry — and for
// nothing else (#651). A discard the player CHOOSES is
// game.QueueDiscardChoiceForEffect, which opens a real prompt over
// their hand and holds the table until it is answered; using this
// primitive for one is a different card, not a simplification of it.
type DiscardCards struct {
	Player uuid.UUID
	N      int
}

func (d DiscardCards) Apply(ctx *Context) error {
	if d.N <= 0 {
		return nil
	}
	player := d.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	return ctx.Game.DiscardRandomForEffect(player, d.N)
}

// MillCards mills the top N cards of `Player`'s library to their
// graveyard. A library holding fewer mills what it has and nobody
// loses for it (CR 701.17b) — only a draw from an empty library does.
type MillCards struct {
	Player uuid.UUID
	N      int
}

func (m MillCards) Apply(ctx *Context) error {
	if m.N <= 0 {
		return nil
	}
	player := m.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	return ctx.Game.MillNForEffect(player, m.N)
}

// DestroyTarget routes a battlefield permanent to its owner's
// graveyard. Wrath-style iteration composes this inside a
// `for _, id := range ctx.CreatureIDs()` loop in the card's
// OnResolve.
type DestroyTarget struct {
	Target uuid.UUID

	// CantBeRegenerated is the clause printed on Mortify, Putrefy,
	// Pongify, Terminate, Snuff Out and the rest: this destruction
	// ignores regeneration shields (CR 701.19c). The shields are not
	// spent — CR 701.19c leaves an ignored one on the permanent.
	//
	// It was cosmetic on every card that printed it until #667 gave
	// the engine a shield to ignore. Set it wherever the oracle text
	// says it; leaving it off a card that prints it is a real bug now.
	CantBeRegenerated bool
}

func (d DestroyTarget) Apply(ctx *Context) error {
	// #1432: "this permanent" after a flicker in response is a new
	// object; see source_object_guard.go.
	if ctx.IsNewSourceObject(d.Target) {
		return nil
	}
	return NothingIfGone(ctx.Game.DestroyPermanentForEffect(d.Target,
		game.DestroyOptions{CantBeRegenerated: d.CantBeRegenerated}))
}

// Regenerate creates one regeneration shield for a permanent
// (CR 701.19a) — "Regenerate target creature", "regenerate it".
//
// The shield replaces the NEXT destruction of that permanent this
// turn: instead of being destroyed it is tapped, all damage is
// removed from it, and it is removed from combat. It is used up doing
// so, it expires at the cleanup step if it is not, and a second
// Regenerate stacks a second shield. Everything about how that works
// is in game/regeneration.go; a card just says this.
//
// What it does NOT save the permanent from: a sacrifice (CR 701.21a),
// zero toughness (CR 704.5f), the legend rule, exile, a bounce, or a
// destruction whose effect says it can't be regenerated
// (CR 701.19c — DestroyTarget.CantBeRegenerated above).
//
// A target that is no longer on the battlefield is a no-op rather
// than an error: CR 701.19b regenerates nothing.
type Regenerate struct {
	Target uuid.UUID
}

func (r Regenerate) Apply(ctx *Context) error {
	if r.Target == uuid.Nil || ctx.IsNewSourceObject(r.Target) { // #1432
		return nil
	}
	if err := ctx.Game.RegenerateForEffect(r.Target); err != nil {
		// The permanent left before the ability resolved. CR 701.19b:
		// regenerating a permanent that is not on the battlefield does
		// nothing, which is not an error the card should report.
		return nil
	}
	return nil
}

// SacrificePermanent sacrifices a battlefield permanent on behalf
// of its controller (CR 701.21). Distinct from DestroyTarget:
// sacrifice ignores indestructible / regeneration and fires
// EventSacrifice as well as the ordinary dies-trigger, which is
// what aristocrats payoffs watch. Added in S21 sub-PR 1.
type SacrificePermanent struct {
	Target uuid.UUID

	// ByItsController marks a "this permanent's controller sacrifices it"
	// (Soul Ransom), which whoever controls the source now carries out.
	// Without it, a source another player gained control of in response is
	// not sacrificed: a player can't sacrifice a permanent they don't
	// control (CR 701.21a). It only matters when Target is the resolving
	// item's own source; a site that names another permanent checks for
	// itself, because "that creature's controller sacrifices it" is as
	// common there as "you sacrifice it".
	ByItsController bool

	// ThenTail is the "if you do" / "for each permanent sacrificed this
	// way" clause for ONE permanent, and `sacrificed` is whether it
	// really left the battlefield. Optional; leave it zero for a plain
	// sacrifice with nothing hanging off it.
	//
	// #993, and the same shape as ExileTarget.ThenTail (#870). A sacrifice
	// is not itself replaceable (CR 701.21a), but the MOVE it makes is
	// an ordinary zone change, so a replacement's window opens and the
	// permanent is still on the battlefield while its question is open
	// (a sacrificed commander is not one: it lands in the graveyard and
	// CR 903.9a asks afterwards, ADR 0115). A clause written on the next line
	// therefore reads "still here, so it was not sacrificed" for a leg
	// that is merely PAUSED and pays out nothing for a sacrifice that
	// does land a beat later.
	//
	// `sacrificed` is sacrificedThisWayLocked's answer: true whenever
	// the permanent left the battlefield, including a commander that
	// took the command zone and a card an "exile it instead"
	// replacement took — only where it went was replaced. Write the
	// clause as something that acts on what it is told, not as the next
	// line of the card.
	//
	// It is a registered tail (#4253 slice 10a), told the permanent as
	// TailOutcome.IDs when it was sacrificed and nothing when it was not
	// (oneWentThisWay reads it), so a table waiting on the sacrifice's
	// prompt is a restore point.
	ThenTail game.KeyedTail
}

// oneWentThisWay is a single-card door's `sacrificed`, `bounced`,
// `tucked` or `exiled` read off its keyed tail (SacrificePermanent.ThenTail,
// BounceToHand.ThenTail): whether the one card went this way (CR 400.7).
func OneWentThisWay(o game.TailOutcome) bool { return len(o.IDs) == 1 }

func (s SacrificePermanent) Apply(ctx *Context) error {
	// #1432: "this permanent" after a flicker in response is a new
	// object; see source_object_guard.go.
	// "If you do" is told no: nothing was sacrificed.
	if ctx.IsNewSourceObject(s.Target) {
		return s.ThenTail.Run(ctx.Game, nil)
	}
	if !s.ByItsController && ctx.SourceControlledByAnother(s.Target) {
		return s.ThenTail.Run(ctx.Game, nil)
	}
	if !s.ThenTail.IsZero() {
		// The source is uuid.Nil for the reason the fire-and-forget form
		// passes none: SacrificePermanentForEffect stamps no source on
		// EventSacrifice, and adding a tail must change the sequencing and
		// nothing else.
		return ctx.Game.SacrificeAllKeyedForEffect(uuid.Nil, []uuid.UUID{s.Target}, s.ThenTail)
	}
	return NothingIfGone(ctx.Game.SacrificePermanentForEffect(s.Target))
}

// ExileTarget moves a card from whichever zone it's in to the
// shared exile zone. Works for battlefield permanents and hand
// / graveyard cards alike.
type ExileTarget struct {
	Target uuid.UUID

	// Then is the "if you do" / "for each card exiled this way"
	// clause for ONE card, and `exiled` is whether the card actually
	// reached exile. Optional; leave it nil for a plain exile with
	// nothing hanging off it.
	//
	// #870: it runs from a CONTINUATION for the reason
	// ExileAllMatching.Then does — the exile opens the CR 614 window,
	// so a replacement may stop to ask and whether it was exiled is
	// not knowable on the next line. `exiled` is false when the window
	// cancelled the move or a replacement sent the card somewhere
	// else (CR 400.7). A commander is exiled like any card; CR 903.9a
	// asks its owner afterwards (ADR 0115). Write the clause as
	// something that acts on what it is told, not as the next line of
	// the card.
	//
	// #4253 slice 9: it is a registered tail (CardTail), told the card as
	// TailOutcome.IDs when it reached exile and nothing when it did not,
	// so a table waiting on the exile's prompt is a restore point.
	ThenTail game.KeyedTail

	// Linked stamps CR 607.2a's "exiled with this" link on the card as
	// it lands in exile (Card.ExiledWith, ADR 0155 §8): the resolving
	// item's source OBJECT. For an exile whose card another ability of
	// the same source reads back ("all creature cards exiled with it",
	// Duplicant's "the last creature card exiled with it"). A source with
	// no object to name exiles with no link.
	Linked bool
}

func (e ExileTarget) Apply(ctx *Context) error {
	// #1432: "this permanent" after a flicker in response is a new
	// object; see source_object_guard.go.
	// Flicker and ExileThenIfItWas route through here.
	if ctx.IsNewSourceObject(e.Target) {
		return e.ThenTail.Run(ctx.Game, nil)
	}
	var link game.ObjectRef
	if e.Linked {
		link, _ = ctx.SourceRef()
	}
	if e.ThenTail.IsZero() {
		if e.Linked {
			return NothingIfGone(ctx.Game.ExileLinkedForEffect(link, e.Target))
		}
		return NothingIfGone(ctx.Game.ExileCardForEffect(e.Target))
	}
	if e.Linked {
		return ctx.Game.ExileLinkedKeyedForEffect(link, []uuid.UUID{e.Target}, e.ThenTail)
	}
	return ctx.Game.ExileCardKeyedForEffect(e.Target, e.ThenTail)
}

// ExileFirstTarget is "exile target <whatever>" with no trailing
// clause: the item's first target if it is a card, or nothing at all
// (CR 608.2b — a target gone by resolution does nothing). Named
// because Haywire Mite, Soul-Guide Lantern and The Legend of Yangchen
// all resolve to exactly this body; call it rather than writing the
// same four lines again.
func ExileFirstTarget(g *game.Game, item *game.StackItem) error {
	if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
		return nil
	}
	return ExileTarget{Target: item.Targets[0].ID}.Apply(NewContext(g, item))
}

// ExileThenIfItWas is "Exile target card from a graveyard. If it was
// a creature card, <clause>" — Cling to Dust, Scavenging Ooze and
// Deluge of the Dead, and the ONE body all three now share (#911).
//
// # Two facts, two moments
//
// The clause reads WHAT THE CARD WAS, which is a question about the
// past: after the move the card is in exile with none of its
// battlefield-era layers, so `Was` is answered BEFORE anything moves
// (CR 608.2h / last-known information). That much the three cards
// already did by hand.
//
// What they did NOT do is wait for the move. `ExileTarget` without a
// `Then` is fire-and-forget: it returns nil when the CR 614 window
// CANCELLED the exile ("cards in graveyards can't be exiled"), when a
// replacement sent the card somewhere else, and when the move merely
// PAUSED on a replacement's prompt. All three paid out
// anyway — life, a +1/+1 counter, a Zombie — for a card that was still
// sitting in its graveyard. So the clause hangs off `ExileTarget.ThenTail`
// and is gated on `exiled`, CR 400.7's reading: the card that ARRIVED
// in exile is the one the effect exiled.
//
// # Why no exile means no clause at all
//
// ADR 0013 §5m left this as a rules question and §5t answers it. "If
// it WAS a creature card" has no referent when nothing was exiled:
// "it" is the card the first sentence moved, and CR 614.10 says an
// event replaced with nothing never happened. So neither branch runs —
// Cling to Dust's `Otherwise` ("you draw a card") is the other half of
// the same conditional, not a separate sentence, and a Cling to Dust
// whose exile was cancelled draws nothing.
//
// That is the line between this primitive and the exile-then-an-
// unconditional-clause family (Swords to Plowshares, Solitude, Path to
// Exile's search), which §5m declared ungated and which stays ungated:
// there the second sentence is about a player, makes no claim about the
// card, and happens either way.
//
// A commander card is exiled like any other: it arrives in exile and
// the clause pays out, and its owner is offered the command zone
// afterwards (CR 903.9a, ADR 0115) — the same answer the batch gives
// "for each card exiled this way".
type ExileThenIfItWas struct {
	Target uuid.UUID

	// Was is the question the clause asks about the card, answered
	// against the card as it was BEFORE the exile. Nil means "any
	// card", which turns this into a plain "exile it; if you do, …".
	// WasCreatureCard is the printed phrase all three cards use.
	Was func(c game.Card) bool

	// Keyed is the clause and Cling to Dust's "Otherwise, you draw a
	// card" (the same conditional's other branch) as one registered tail
	// (IfItWasTail, #4253 slice 10a), so a table waiting on the exile's
	// prompt is a restore point. The clause runs only when the card
	// actually reached exile AND Was said yes; the other branch only when
	// it reached exile and Was said no. Zero is a plain exile.
	Keyed game.TailRef
}

// IfItWasTail registers ExileThenIfItWas's two branches as one keyed tail
// under key (ledgered "tail <key>", an on-disk identity): `then` runs when
// the card reached exile and was what Was asked, `otherwise` (optional)
// when it reached exile and was not. Call it once, from a package-level
// var.
func IfItWasTail(key string, then, otherwise func(ctx *Context) error) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		if !OneWentThisWay(o) {
			return nil
		}
		clause := then
		if o.Tail.N == 0 {
			clause = otherwise
		}
		if clause == nil {
			return nil
		}
		return clause(ctx)
	})
}

// WasCreatureCard is the predicate behind the printed phrase "if it
// was a creature card". Named so the three cards read like their own
// oracle text and so a fourth does not re-derive it.
func WasCreatureCard(c game.Card) bool { return c.IsCreature() }

func (e ExileThenIfItWas) Apply(ctx *Context) error {
	if e.Keyed.Key() == "" {
		// No clause hangs off the exile: a plain exile.
		return ExileTarget{Target: e.Target}.Apply(ctx)
	}
	// The answer to Was, read before the move, rides the tail as its N.
	n := 0
	if c, ok := ctx.Game.LookupCardForEffect(e.Target); ok && (e.Was == nil || e.Was(c)) {
		n = 1
	}
	return ExileTarget{Target: e.Target, ThenTail: WithN(ctx.ItemTail(e.Keyed), n)}.Apply(ctx)
}

// ReturnFromExile puts a card that is currently in exile back onto
// the battlefield — the other half of a flicker, and the primitive
// the catalog was missing entirely before S22 (ExileTarget could
// send a permanent to exile; nothing brought one back).
//
// Controller is who it returns under; leave it zero for "under its
// owner's control", which is what nearly every card says. Set Tapped
// for "return that card to the battlefield tapped".
//
// The returned permanent is a NEW OBJECT with a fresh InstanceID
// (CR 400.7) and re-triggers ETB — both the `Triggered` /
// `EventETB` path and the direct `OnETB` hook. A target that is no
// longer in exile is silently skipped: a delayed return whose card
// moved on in the meantime does nothing rather than erroring. So is a
// token, which can't come back onto the battlefield (CR 111.8): the
// engine's door leaves it in exile (#1872).
//
// This is ONE card. Several cards returned by one instruction enter
// together: use ReturnFromExileTogether.
type ReturnFromExile struct {
	Target     uuid.UUID
	Controller uuid.UUID
	Tapped     bool

	// Counters are the counters it ENTERS with, by kind (#3213, The
	// Darkness Crystal's "with two additional +1/+1 counters on it"):
	// a CR 614.1c "enters with", carried on the entry event, so a
	// counter replacement sees them and an enters trigger finds them.
	Counters map[string]int

	// ThenTail is the rest of the sentence about the permanent that
	// returned (#1327) — Phelia, Exuberant Shepherd's "if it entered
	// under your control, put a +1/+1 counter on Phelia" — as a
	// registered tail (EnteredTail; #4253 slice 6), built with ctx.Tail,
	// ctx.TailN or ctx.ItemTail: a key plus plain data, told the NEW
	// object's ID (CR 400.7), empty when nothing entered. It runs once
	// the entry is complete, which is one action later when the entry
	// stopped to ask something (a returning Clone, a blinked shockland),
	// so never read the result on the next line, and a table waiting on
	// that question is a restore point. Not run when the card is no
	// longer in exile, which is "nothing to return".
	ThenTail game.KeyedTail
}

func (r ReturnFromExile) Apply(ctx *Context) error {
	z := ctx.Game.FindCardZoneForEffect(r.Target)
	if z == nil || z.Kind != game.ZoneExile {
		return nil
	}
	if len(r.Counters) > 0 {
		return ctx.Game.ReturnFromExileWithCountersKeyedForEffect(r.Target, r.Controller, r.Tapped, r.Counters, r.ThenTail)
	}
	if !r.ThenTail.IsZero() {
		return ctx.Game.ReturnFromExileToBattlefieldKeyedForEffect(r.Target, r.Controller, r.Tapped, r.ThenTail)
	}
	_, err := ctx.Game.ReturnFromExileToBattlefieldForEffect(r.Target, r.Controller, r.Tapped)
	return err
}

// Flicker is "exile it, then return it to the battlefield" resolved
// in one go — Y'shtola Rhul, Thassa, Restoration Angel, Ephemerate.
// The permanent is gone for no observable window at all, but it
// still comes back as a new object, so counters and damage fall off
// and every ETB fires again.
//
// The delayed variant ("exile it. At the beginning of the next end
// step, return it") is NOT this: it exiles now and schedules a
// separate delayed trigger for the return — see
// ScheduleDelayedTrigger.
//
// #894: the return is the exile's CONTINUATION, because the exile can
// pause. A commander flickered by the old two-line form was asked about
// the command zone, the return ran with that question still open and
// found nothing in exile to bring back, and the commander landed in
// exile for good a moment later. The return now waits, and it happens
// only if the card really reached exile — a commander that takes the
// command zone stays there, which is the printed outcome rather than a
// stranded card.
type Flicker struct {
	Target     uuid.UUID
	Controller uuid.UUID
	Tapped     bool

	// PlusOneCounters is "with a +1/+1 counter on it" (Spaceshift): the
	// counters the card returns with. They ride the tail's N above the
	// tapped bit, so a tail stacked before this field existed (N 0 or 1)
	// still reads as no counters.
	PlusOneCounters int
}

func (f Flicker) Apply(ctx *Context) error {
	tapped := f.PlusOneCounters << 1
	if f.Tapped {
		tapped |= 1
	}
	return ExileTarget{
		Target:   f.Target,
		ThenTail: WithN(WithCarry(ctx.ItemTail(flickerReturnExiled), f.Target, f.Controller), tapped),
	}.Apply(ctx)
}

// ScheduleDelayedTrigger registers a CR 603.7 delayed triggered
// ability: "at the beginning of the next end step, <do X>". The
// instruction sits on the Game rather than on any card — the spell
// that created it is usually in a graveyard by the time it fires —
// and goes on the stack when the named step begins, so every player
// gets a response window before it resolves.
//
// "Next" needs no bookkeeping: the queue is drained on step ENTRY,
// so an ability scheduled during an end step waits for the following
// one. That is observable — a blink cast in an opponent's end step
// returns the permanent a whole turn later.
//
// Cards is the payload, stamped onto the fired stack item's Targets;
// the body reads it back from item.Targets. What the trigger DOES is a
// registered key (Body) plus plain Params — data, so the trigger
// survives a Clone, an undo and a restore point alike.
type ScheduleDelayedTrigger struct {
	// At is the step whose beginning fires the trigger. Zero means
	// game.StepEnd — "the next end step" is the overwhelmingly
	// common case.
	At game.Step

	// Label is the stack-overlay copy, phrased like a trigger's:
	// "Waterbender's Restoration — return the exiled creatures".
	Label string

	// Controller is who controls the delayed ability. Zero means the
	// controller of the effect scheduling it (CR 603.7d).
	Controller uuid.UUID

	// ControllerTurnOnly is "at the beginning of YOUR next <step>"
	// (Plasm Capture's first main phase) as opposed to "the next turn's
	// <step>" (Arcane Denial's upkeep, which the very next player's
	// upkeep satisfies). Leave it false unless the printed text says
	// "your".
	ControllerTurnOnly bool

	// TurnOf is "at the beginning of THAT PLAYER's next <step>": the
	// trigger waits for a step of the named player's turn (The Eternal
	// Wanderer's +1 returns an opponent's card on the opponent's end
	// step, #1538). The delayed ability stays controlled by whoever's
	// effect scheduled it (CR 603.7d), so this never stands in for
	// Controller. Zero means any turn, subject to ControllerTurnOnly.
	TurnOf uuid.UUID

	// Cards is the instance IDs the effect acts on.
	Cards []uuid.UUID

	// Body is what the trigger does when its stack item resolves: a
	// registered body (delayed_bodies.go, ADR 0041 phase 3, #1497).
	// A game.BodyRef, not a function, so a func literal here does not
	// compile — which is what keeps a waiting delayed trigger data, and
	// its table a restore point.
	Body game.BodyRef

	// Params is the body's plain data — what a closure used to capture.
	Params game.EffectParams

	// OnExtraTurn binds the trigger to one extra turn: the ref
	// TakeExtraTurn queued. "At the beginning of THAT turn's end step"
	// (Final Fortune). Zero is unbound.
	OnExtraTurn int

	// OnPhase binds the trigger to one phase of THIS turn: the id
	// game.AddPhasesForEffect returned for an added combat, "at the
	// beginning of THAT combat" (ADR 0188 Decision 5; use
	// AddPhases.AtThatCombat). Zero is unbound. The engine stamps the
	// turn and refuses an id that cannot still begin.
	OnPhase int

	// EachThisTurn is "at the beginning of EACH <step> this turn"
	// (Full Throttle's "each combat this turn"): the trigger fires at
	// every matching step for the rest of the turn instead of once, and
	// ends at cleanup whether or not it fired (CR 603.7b, a stated
	// duration).
	EachThisTurn bool

	// AfterThisTurn is "on your next turn" read strictly (Kav Landseeker):
	// the trigger skips the turn it was scheduled in, even when that is the
	// controller's own and the step has not begun yet. Pair with
	// ControllerTurnOnly.
	AfterThisTurn bool

	// PayToCancel is "… unless they pay {N} before that step" (#6220):
	// the player it names may pay the cost any time they have priority
	// while the trigger waits, and then it never fires. Pair it with
	// TurnOf for "their next <step>".
	PayToCancel *game.PayToCancel
}

func (s ScheduleDelayedTrigger) Apply(ctx *Context) error {
	controller := s.Controller
	if controller == uuid.Nil {
		controller = ctx.Controller()
	}
	at := s.At
	if at == "" {
		at = game.StepEnd
	}
	dt := game.DelayedTrigger{
		Controller:         controller,
		SourceCardID:       ctx.Source(),
		Label:              s.Label,
		At:                 at,
		ControllerTurnOnly: s.ControllerTurnOnly,
		TurnOf:             s.TurnOf,
		Cards:              s.Cards,
		Body:               s.Body,
		Params:             s.Params,
		OnExtraTurn:        s.OnExtraTurn,
		OnPhaseID:          s.OnPhase,
		AfterThisTurn:      s.AfterThisTurn,
		PayToCancel:        s.PayToCancel,
	}
	if s.EachThisTurn {
		d := ctx.Game.UntilEndOfTurnDuration()
		dt.Duration = &d
	}
	ctx.Game.ScheduleDelayedTriggerForEffect(dt)
	return nil
}

// BounceToHand returns a card to its owner's hand. Used by
// Unsummon-style effects.
type BounceToHand struct {
	Target uuid.UUID

	// ThenTail is the "then …" / "if you do" clause for ONE card, and
	// `bounced` is whether the card actually reached a hand. Optional;
	// leave it zero for a plain bounce with nothing hanging off it.
	//
	// #993, and the same shape as ExileTarget.ThenTail (#870). A hand is a
	// CR 903.9 destination, so every bounce can pause: a commander
	// returned to its owner's hand stops to ask them about the command
	// zone, and a clause written on the next line runs with the
	// permanent still on the battlefield and the question still open.
	// Chain of Vapor asked its controller to sacrifice a land while
	// they were already being asked something else.
	//
	// `bounced` is CR 400.7's reading: false when the window cancelled
	// the move, when a replacement sent the card somewhere else, and
	// when a commander took the command zone — it left, but not to a
	// hand. A clause that is NOT gated on the move (the common case for
	// a bounce: "then that permanent's controller may …" is a sentence
	// about a player) simply ignores the argument and gets the ordering
	// for free.
	//
	// It is a registered tail (#4253 slice 10a), told the card as
	// TailOutcome.IDs when it reached a hand and nothing when it did not
	// (oneWentThisWay reads it).
	ThenTail game.KeyedTail
}

func (b BounceToHand) Apply(ctx *Context) error {
	// #1432: "this permanent" after a flicker in response is a new
	// object; see source_object_guard.go.
	if ctx.IsNewSourceObject(b.Target) {
		return b.ThenTail.Run(ctx.Game, nil)
	}
	if !b.ThenTail.IsZero() {
		return ctx.Game.BounceCardsToHandKeyedForEffect([]uuid.UUID{b.Target}, b.ThenTail)
	}
	return NothingIfGone(ctx.Game.BounceToHandForEffect(b.Target))
}

// TapTarget taps a battlefield card. No effect if the card is not
// on the battlefield.
type TapTarget struct {
	Target uuid.UUID
}

func (t TapTarget) Apply(ctx *Context) error {
	if ctx.IsNewSourceObject(t.Target) { // #1432
		return nil
	}
	if !OnBattlefield(ctx.Game, t.Target) {
		// Gone by resolution: a target that left (CR 608.2b), or the
		// source of a "tap this creature" ability that has died. There
		// is nothing to tap, so the instruction does nothing.
		return nil
	}
	// The tap is the effect controller's instruction: Event.TappedBy names
	// them, for "whenever you tap an untapped creature an opponent controls".
	return ctx.Game.TapTargetForEffectBy(t.Target, ctx.Controller())
}

// UntapEachLegalTarget is "Untap target land" / "Untap two target
// lands" as a whole effect: every target still legal as it resolves
// (CR 608.2b) is untapped, in announce order. Deserted Temple, Ley
// Weaver.
func UntapEachLegalTarget(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if err := (UntapTarget{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// UntapTarget untaps a battlefield card. No effect if the card is not
// on the battlefield.
type UntapTarget struct {
	Target uuid.UUID
}

func (u UntapTarget) Apply(ctx *Context) error {
	if ctx.IsNewSourceObject(u.Target) { // #1432
		return nil
	}
	// "Untap this" after this permanent has left the battlefield: the
	// card in its new zone is a new object (CR 400.7) and nothing can
	// be untapped, so the instruction does nothing. Goblin
	// Sharpshooter's own death fires its "whenever a creature dies,
	// untap this creature" (the trigger looks back, CR 603.10a), and
	// the untap resolved into an effect error (ADR 0126's catalog
	// soak). A chosen target that left is already illegal (CR 608.2b);
	// the same guard covers any other caller that hands this an ID no
	// longer on the battlefield. TapTarget has the same guard.
	if !OnBattlefield(ctx.Game, u.Target) {
		return nil
	}
	return ctx.Game.UntapTargetForEffect(u.Target)
}

// CounterTarget counters a spell or ability on the stack. Routes
// spell items to their owner's graveyard by default; ability items
// cease to exist. `StackID` is the StackItem.ID (equal to the
// card's InstanceID for spells, a synthetic UUID for abilities).
//
// Dest overrides a countered SPELL's destination (#1230) — Devious
// Cover-Up's "exile it instead of putting it into its owner's
// graveyard" is Dest: game.ZoneRef{Kind: game.ZoneExile}; Remand's
// hand and Memory Lapse's library top are the same shape with a
// different Kind. The zero value (Dest.Kind == "") keeps the historic
// graveyard default. Meaningless for a countered ABILITY, which
// CR 701.6b simply ceases to exist wherever it was.
type CounterTarget struct {
	StackID uuid.UUID
	Dest    game.ZoneRef
}

// Apply counters the item. A stack object that has already left (countered or resolved in
// response, #2612) is not an error: there is nothing to counter, so the
// instruction does nothing (CR 608.2b), as CopySpell does for a spell
// that has gone.
func (c CounterTarget) Apply(ctx *Context) error {
	var err error
	if c.Dest.Kind == "" {
		err = ctx.Game.CounterTargetForEffect(c.StackID)
	} else {
		err = ctx.Game.CounterTargetToZoneForEffect(c.StackID, c.Dest)
	}
	if errors.Is(err, game.ErrCardNotOnStack) {
		return nil
	}
	return err
}

// ReturnSpellToHand returns a spell on the stack to its owner's hand
// WITHOUT countering it (CR 701.6 does not apply): a spell printed
// "can't be countered" is unaffected, and nothing watching "whenever
// a spell is countered" fires. CounterTarget's sibling rather than a
// mode of it — Reprieve, and the second half of Narset's Reversal
// once CopySpell has made the copy.
type ReturnSpellToHand struct {
	StackID uuid.UUID
}

func (r ReturnSpellToHand) Apply(ctx *Context) error {
	// #2620: a spell that already left the stack in response: nothing to
	// return (CR 608.2b), as CounterTarget does since #2612.
	err := ctx.Game.ReturnSpellToHandForEffect(r.StackID)
	if errors.Is(err, game.ErrCardNotOnStack) {
		return nil
	}
	return err
}

// ExileTargetSpell exiles a spell from the stack WITHOUT countering it
// (#1318) — CounterTarget's and ReturnSpellToHand's third sibling, on
// the same engine body: a spell that can't be countered is exiled all
// the same, nothing keyed to "countered" fires, and the spell's stack
// record goes with it.
//
// ThenTail, if set, is told whether the spell actually reached exile,
// once the move has settled — a commander spell's owner may send it to
// the command zone instead (CR 903.9), and "it becomes plotted" (Aven
// Interrupter) has nothing to plot then. It is a registered tail (#4253,
// CardTail), told the spell as TailOutcome.IDs when it reached exile and
// nothing when it did not (a spell that already left the stack in
// response is not an error), so a prompt the exit pauses on is a restore
// point. A zero ThenTail is no continuation.
type ExileTargetSpell struct {
	StackID  uuid.UUID
	ThenTail game.KeyedTail
}

func (e ExileTargetSpell) Apply(ctx *Context) error {
	return ctx.Game.ExileSpellKeyedForEffect(e.StackID, e.ThenTail)
}

// PlotExiled makes a card already in exile plotted (CR 702.170c/d):
// its owner may cast it without paying its mana cost during their main
// phase while the stack is empty, on any later turn, for as long as it
// stays in exile. A card not in exile is left alone.
type PlotExiled struct {
	Card uuid.UUID
}

func (p PlotExiled) Apply(ctx *Context) error {
	var source uuid.UUID
	if ctx.Item != nil {
		source = ctx.Item.SourceCardID
	}
	ctx.Game.PlotExiledCardForEffect(p.Card, source)
	return nil
}

// CounterAllMatching counters every spell on the stack matching
// Match — the "change 'target' in its text to 'each'" an overloaded
// counterspell applies to its own printed "counter target spell"
// (CR 702.96, Counterflux).
//
// The set is snapshotted once, before anything is countered — CR
// 608.2's "objects as they existed when the spell began resolving" —
// so a spell that leaves the stack as a side effect of an earlier
// counter in the same sweep is neither double-counted nor able to
// dodge by leaving mid-resolution, and nothing that arrives after the
// sweep began is swept up with it.
type CounterAllMatching struct {
	Match CardPredicate
}

func (c CounterAllMatching) Apply(ctx *Context) error {
	if c.Match == nil || ctx.Game.Stack == nil {
		return nil
	}
	caster := ctx.Controller()
	reader := ctx.TextReader()
	var ids []uuid.UUID
	for _, card := range ctx.Game.Stack.Cards {
		if c.Match(ctx.Game, caster, game.ThroughTextOf(reader, card)) {
			ids = append(ids, card.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (CounterTarget{StackID: id}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// AddCounter places (or removes, via negative N) N `Kind` counters
// on `Target`. Target can be in any zone — the primitive does not
// gate on card type. Used by The Wandering Emperor's OnETB hook
// to stamp starting loyalty.
type AddCounter struct {
	Target uuid.UUID
	Kind   string
	N      int
}

// nothingIfGone is the CR 608.2b rule for a one-object instruction (#2620):
// when the object it names no longer exists — a token that died while
// its trigger waited, a card that left the zone the instruction reads —
// the instruction does nothing. Only ErrCardNotFound is absorbed; an
// illegal parameter or any other failure still surfaces, because those
// mean the CARD is wrong rather than that the table moved on.
func NothingIfGone(err error) error {
	if errors.Is(err, game.ErrCardNotFound) {
		return nil
	}
	return err
}

func (a AddCounter) Apply(ctx *Context) error {
	// #1432: "this permanent" after a flicker in response is a new
	// object; see source_object_guard.go.
	// Removal (N < 0) is the same act on the same object.
	if ctx.IsNewSourceObject(a.Target) {
		return nil
	}
	// #3667: "this creature" sacrificed or killed in response is a new
	// object in another zone (CR 400.7); the instruction does nothing
	// (CR 608.2b).
	if ctx.SourceLeftBattlefield(a.Target) {
		return nil
	}
	err := ctx.Game.AddCounterForEffect(a.Target, a.Kind, a.N)
	// #2611: a target that no longer exists anywhere — a token that
	// died, or one that left in response — has nothing to take the
	// counter. CR 608.2b: the instruction does nothing; it is not an
	// effect error. A card that merely changed zones is still found.
	if errors.Is(err, game.ErrCardNotFound) {
		return nil
	}
	return err
}

// CreateToken puts N copies of `Template` on the battlefield under
// `Controller`'s control. Each token gets a fresh InstanceID and
// is publicly known to every seated player. The template's Owner /
// Controller / InstanceID / Counters / KnownBy are overwritten —
// callers only populate the "printed" fields (Name, TypeLine,
// Power, Toughness).
//
// The template is a DESCRIPTION in the effect's text ("a 2/2 black
// Zombie creature token"), so its colour and type words are read
// through that text as the token is made (Context.TextToken, CR 612.2,
// #4005). A copy is not a description: createTokenCopies makes one.
type CreateToken struct {
	Controller uuid.UUID
	Template   game.Card
	N          int
	// Then is what the text says next about the tokens ("That token gains
	// haste until end of turn"), as CreateTokenCopy.Then: WithTheTokens for
	// the common sentences.
	Then game.KeyedTail
}

func (c CreateToken) Apply(ctx *Context) error {
	controller := c.Controller
	if controller == uuid.Nil {
		controller = ctx.Controller()
	}
	if !c.Then.IsZero() {
		return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
			Controller: controller,
			Source:     ctx.Source(),
			Groups:     []game.TokenGroup{{Template: ctx.TextToken(c.Template), Count: c.N}},
		}, c.Then)
	}
	return ctx.Game.CreateTokenForEffect(controller, ctx.TextToken(c.Template), c.N)
}

// createTokenCopies is CreateToken for a template that is a COPY of an
// object (CR 707.2): copiable values, which no text change reaches, so
// they are not read through the creating effect's text. An exception
// the copy effect prints ("except it's a 1/1 white Spirit") is applied
// to the template by the caller, through its text.
func CreateTokenCopies(ctx *Context, controller uuid.UUID, tmpl game.Card, n int) error {
	if controller == uuid.Nil {
		controller = ctx.Controller()
	}
	return ctx.Game.CreateTokenForEffect(controller, CopiedToken(tmpl), n)
}

// copiedToken names a token template that is a copy of an object
// (CR 707.2) where it is handed to the game's creation methods: no word
// of the creating effect's text, so never read through it. An identity;
// it exists so TestTokenDescriptionsReadThroughText can tell a copy from
// a description.
func CopiedToken(tmpl game.Card) game.Card { return tmpl }

// ruleDefinedToken names a token template the rules define rather than
// the card's text: a keyword's token (living weapon's Germ, job select's
// Hero, incubate's Incubator, whose only spelling on the card is
// reminder text) and a predefined token (CR 111.10: a Treasure, a Food,
// a Role), whose name is the whole of what the text says. It is never
// read through that text. An identity, like copiedToken.
func RuleDefinedToken(tmpl game.Card) game.Card { return tmpl }

// ReturnFromGraveyard moves a card from a graveyard to `Dest`
// (typically ZoneHand, occasionally ZoneBattlefield for
// reanimation). Target must currently be in a graveyard.
type ReturnFromGraveyard struct {
	Target uuid.UUID
	Dest   game.ZoneKind

	// Controller is who the card lands under the control of, and is
	// meaningful only for Dest == ZoneBattlefield. Zero value means
	// "its owner", which is right for "return target creature card
	// FROM YOUR GRAVEYARD" (Zombify) and wrong for "put target
	// creature card from A GRAVEYARD onto the battlefield UNDER YOUR
	// CONTROL" (Reanimate) — set it to ctx.Controller() for the
	// second. Reanimating an opponent's creature and handing it back
	// to the opponent is the failure mode this field exists to stop.
	Controller uuid.UUID

	// Tapped stamps the CR 614 entry with EntersTapped when Dest ==
	// ZoneBattlefield (#1284) — Reassembling Skeleton, Drownyard
	// Temple: "Return this card from your graveyard to the
	// battlefield tapped." Matches SearchLibrary.TappedOnEntry's
	// shape one primitive over. Meaningless for any other Dest.
	Tapped bool

	// Transformed returns a double-faced card with its back face up —
	// "return it to the battlefield tapped and transformed under its
	// owner's control" (the Ojer gods, CR 712.14a, #1900). Only
	// meaningful for Dest == ZoneBattlefield. A card with no permanent
	// back face is left where it is, never returned front face up.
	Transformed bool

	// Counters is the "with three time counters on it" clause: counters
	// the permanent enters with (CR 614.1c). Only read when Transformed
	// is set; a plain return names none today.
	Counters map[string]int

	// AttachedTo is the host the returning effect names for a back face
	// that is an Aura: "return this card to the battlefield transformed
	// under your control attached to target opponent" (Radiant Grace,
	// Vengeful Strangler; #5677). The Aura enters attached and its
	// controller is not asked CR 303.4f's question; a host it can't
	// legally enchant leaves the card in the graveyard (CR 303.4i). Only
	// read when Transformed is set, and then Tapped and Counters are not.
	AttachedTo game.TargetRef

	// Flipped returns a flip card flipped — "return it to the
	// battlefield flipped" (Homura, Human Ascendant, CR 110.5b, ADR 0151
	// decision 6). Only meaningful for Dest == ZoneBattlefield. A card
	// that is not a flip card is left where it is.
	Flipped bool

	// AsAura returns the card as an Aura: "return it to the battlefield.
	// It's an Aura enchantment with enchant …" (Harold and Bob, First
	// Numens; ADR 0154's 2026-10-23 amendment). The controller chooses
	// what it enchants as it enters (CR 303.4f) from the card's own
	// Spec.ReturnedAura clause, and with no legal host it stays in the
	// graveyard (CR 303.4g). Only meaningful for Dest == ZoneBattlefield;
	// a card with no Aura form is left where it is.
	AsAura bool

	// ThenTail is the rest of the sentence about the card that returned
	// ("it gains haste", "exile it at the beginning of the next end step"),
	// a registered tail (EnteredTail) as ReturnFromExile's is, told the
	// permanent, or uuid.Nil when nothing entered. A card that asks
	// something as it enters (a Clone, a shockland, an Aura with two hosts)
	// is still in the graveyard on the line after Apply, so never write the
	// rest there. Only read for a plain return to the battlefield.
	ThenTail game.KeyedTail
}

func (r ReturnFromGraveyard) Apply(ctx *Context) error {
	if r.AsAura {
		_, err := ctx.Game.ReturnFromGraveyardAsAuraForEffect(r.Target, r.Controller, r.Tapped)
		return NothingIfGone(err)
	}
	if r.Flipped {
		_, err := ctx.Game.ReturnFromGraveyardFlippedForEffect(r.Target, r.Controller, r.Tapped)
		return NothingIfGone(err)
	}
	if r.Transformed && r.AttachedTo.Kind != "" {
		_, err := ctx.Game.ReturnFromGraveyardTransformedAttachedForEffect(r.Target, r.Controller, r.AttachedTo)
		return NothingIfGone(err)
	}
	if r.Transformed {
		_, err := ctx.Game.ReturnFromGraveyardTransformedForEffect(r.Target, r.Controller, r.Tapped, r.Counters)
		return NothingIfGone(err)
	}
	if !r.ThenTail.IsZero() && r.Dest == game.ZoneBattlefield {
		return NothingIfGone(ctx.Game.ReturnFromGraveyardToBattlefieldKeyedForEffect(r.Target, r.Controller, r.Tapped, r.ThenTail))
	}
	if r.Tapped {
		return NothingIfGone(ctx.Game.ReturnFromGraveyardTappedForEffect(r.Target, r.Dest, r.Controller, true))
	}
	return NothingIfGone(ctx.Game.ReturnFromGraveyardUnderControlForEffect(r.Target, r.Dest, r.Controller))
}

// SearchLibrary looks through `Player`'s library for up to `Limit`
// cards matching `Predicate`, moves them to `Dest`, optionally
// reveals them to all seated players (via KnownBy), and optionally
// shuffles the library afterwards.
//
// S22: the SEARCHER chooses. When the library holds more matches
// than Limit, the search names a quality (so it may find nothing, CR
// 701.23b, #3053), the clause is a "you may search", or a Validate
// constraint is in play, the engine queues a search prompt and this
// primitive returns immediately; the cards move when the searcher
// answers. It stays synchronous only where the rules force the take —
// an unconditional "a card" against a library of that many.
//
// That asynchrony is why `Then` exists: anything the card does AFTER
// the search ("then shuffle" aside) has to run in the continuation,
// not on the line below the Apply call. Fabled Passage's "untap that
// land" and Gamble's random discard are the two shapes.
type SearchLibrary struct {
	Player    uuid.UUID
	Predicate func(game.Card) bool
	Dest      game.ZoneKind
	Limit     int
	Reveal    bool
	Shuffle   bool
	// TappedOnEntry stamps Card.Tapped = true on fetched permanents
	// headed for the battlefield. Matches the literal card text on
	// Cultivate / Path to Exile / Solemn Simulacrum — land enters
	// tapped even when not otherwise specified by the destination.
	// Only meaningful when Dest == ZoneBattlefield.
	//
	// It is the FETCHING effect's tapped clause, not the fetched
	// card's. Since S22 the fetched card's own enters-tapped
	// replacement runs too (#263), and the two are OR-ed.
	TappedOnEntry bool
	// EntersWithCounters are the counters a fetched permanent enters
	// with, keyed by counter name — Neoform's "put that card onto the
	// battlefield with an additional +1/+1 counter on it" (#2098).
	// Seeded onto the entry event, so they are there as the permanent
	// enters and go through the CR 614 counter pipeline. Only
	// meaningful when Dest == ZoneBattlefield.
	EntersWithCounters map[string]int
	// Optional is "you MAY search" — Assassin's Trophy, Path to Exile,
	// Solemn Simulacrum. Forces the prompt so the searcher can decline
	// the card AND the shuffle. It is NOT how a card gets "fail to
	// find": any search with a Predicate (a stated quality, CR
	// 701.23b) already offers "find nothing", even against exactly one
	// match, and an "up to N" one lets the count come out short. Set
	// Optional only when the printed text says "you may search", or the
	// search is unconditional and optional (#3053).
	Optional bool
	// UpTo is "search your library for UP TO N cards" with NO stated
	// quality (#3053) — the one place "up to" has to be said, because
	// an unconditional search must otherwise find N (CR 701.23d). A
	// search with a Predicate already allows fewer and needs no flag.
	UpTo bool
	// Reason is the prompt banner. Name the card.
	Reason string
	// Rule is a legality check on the picked SET, for clauses no
	// per-card predicate can express — Myriad Landscape's "two basic
	// land cards that share a land type" — as data (#4253 slice 5): a
	// registered set rule (search_rules.go, or game.RegisterSearchRule)
	// and the number it reads, so a table waiting on the search prompt is
	// a restore point.
	Rule game.SearchRule
	// ThenTail is the rest of the effect (#4253 slice 4): a registered
	// tail (CardTail, or game.RegisterTail), told the cards actually found
	// as TailOutcome.IDs, with the effect's controller and source card
	// filled in where the card left Player and Source zero. It runs inline
	// when no prompt was needed and from the resolve path when one was. A
	// battlefield search whose fetched permanent stops for an entry
	// question (a fetchland's shockland) is then a restore point while it
	// waits.
	ThenTail game.KeyedTail
	// Source is the card that caused the search — prompt context.
	Source uuid.UUID
	// ToTop is the "... then shuffle and put that card ON TOP"
	// clause the one-mana tutors print (Enlightened, Worldly,
	// Mystical, Vampiric, Imperial Seal). Set it with
	// Dest: game.ZoneLibrary. The card never leaves the library; it
	// is placed after the shuffle, which is what makes the clause
	// mean anything.
	ToTop bool
	// Depth is where ToTop puts the card: "then shuffle and put that
	// card THIRD from the top" is Depth 3 (Long-Term Plans). Zero is
	// the top. Meaningful only with ToTop.
	Depth int
	// LibraryOwner is the seat whose library is actually searched,
	// when that is not Player (#1230) — Bribery's "search TARGET
	// OPPONENT's library", where the caster (Player) chooses and the
	// found card enters under the caster's control, but the pile
	// scanned and shuffled is the named opponent's. Zero means "the
	// same as Player", which is every search before Bribery.
	LibraryOwner uuid.UUID
	// Unbounded is "search your library for ANY NUMBER of … cards"
	// (Ugin, Eye of the Storms) — a real choice from zero up to every
	// match, never a forced take-all. Limit is ignored when set.
	Unbounded bool
	// FaceDown exiles the taken cards face down (CR 406.3a) when
	// Dest is game.ZoneExile. The zero value, game.FaceDownNone, is
	// an ordinary face-up exile.
	FaceDown game.FaceDownKind
	// AlsoGraveyard is "search your library AND/OR GRAVEYARD" (#3217 —
	// Finale of Devastation, Tower Winder, Ajani's Aid). The picker
	// offers matches from both zones, marked by zone. "And/or" lets the
	// searcher choose their zones, so the floor is unchanged: a stated
	// quality may still find nothing even with a match in the graveyard.
	// The searcher is asked which zones they search before any card is
	// shown (#4519), and the library is shuffled — "If you search your
	// library this way, shuffle" — if and only if they chose it; see
	// game.SearchLibrarySpec.AlsoGraveyard. Set Shuffle as the card
	// prints it; the answer decides whether the library was searched.
	// OntoBattlefieldIfSubtype is game.SearchLibrarySpec's (#5406): with
	// Dest ZoneHand and Limit 1, a found card of this subtype is put onto
	// the battlefield instead — Celestial Reunion's "if the revealed card
	// is the chosen type".
	OntoBattlefieldIfSubtype string

	AlsoGraveyard bool
	// AlsoGraveyardAndHand is "search that player's GRAVEYARD, HAND, AND
	// library" (#3988, Kotose, the Silent Spider): the library owner's
	// graveyard and hand are searched beside the library in one prompt,
	// marked by zone. All three are named, so the library is always
	// searched and shuffled; the searcher looks at the whole hand. See
	// game.SearchLibrarySpec.AlsoGraveyardAndHand.
	AlsoGraveyardAndHand bool
	// AlsoHand is "search your hand and/or library" (Last Light of Durin's
	// Day): your hand is searched beside the library in one prompt, marked
	// by zone, and asks the zones first as AlsoGraveyard does (#4519): a
	// search of the hand alone does not shuffle. See
	// game.SearchLibrarySpec.AlsoHand.
	AlsoHand bool
	// BothZones, with AlsoHand, is "search your hand AND library" (Grizzled
	// Huntmaster, S82 #6479): both zones are searched, no zone question is
	// asked, and the library is always shuffled. See
	// game.SearchLibrarySpec.BothZones.
	BothZones bool
	// TakeAll is "search … for ALL cards with the same name" on an
	// AlsoGraveyardAndHand search (#4033, Eradicate and the rest of the
	// extraction family): every graveyard match is found, a public zone
	// having no fail to find, and the searcher picks any number from the
	// hand and the library. See game.SearchLibrarySpec.TakeAll.
	TakeAll bool
	// EntersAttachedTo is "put that card onto the battlefield ATTACHED
	// TO …" (Light-Paws, #3158): the found Aura enters attached to it,
	// and one that can't legally enchant it stays in the library
	// (CR 303.4i). Leave it zero otherwise; a found Aura then chooses
	// what it enchants as it enters (CR 303.4f).
	EntersAttachedTo game.TargetRef
	// LinkTo is "exiled with <this>" (CR 607.2a): the exiled cards are
	// linked to this permanent object, and with FaceDown set to
	// game.FaceDownHidden its controller may look at them. See
	// game.SearchLibrarySpec.LinkTo.
	LinkTo game.PermissionCardRef
	// FirstEnters is game.SearchLibrarySpec.FirstEntersUnderControlOf
	// (#5507): the first card taken enters under this player's control,
	// the rest under the searcher's.
	FirstEnters uuid.UUID
	// MoreFinds is game.SearchLibrarySpec's: this is the first find of one
	// search whose cards go to different places, and ThenTail makes the
	// next one (NextFind).
	MoreFinds bool
}

// NextFind is a later find of the search that o's tail follows
// (SearchLibrary.MoreFinds): one search, announced and shuffled once. A tail
// that ends the search when the find before it found nothing reads o.IDs as
// well as o.Amount: a prompt saved before MoreFinds existed reports no Amount.
func NextFind(o game.TailOutcome, spec game.SearchLibrarySpec) game.SearchLibrarySpec {
	spec.Player, spec.Source, spec.FoundBefore = o.Tail.Player, o.Tail.Source, o.Amount
	return spec
}

// thenTail is ThenTail with the effect's controller and source card filled
// in where the card left them zero.
func (s SearchLibrary) thenTail(source uuid.UUID) game.KeyedTail {
	if s.ThenTail.IsZero() {
		return game.KeyedTail{}
	}
	t := s.ThenTail
	if t.Player == uuid.Nil {
		t.Player = s.Player
	}
	if t.Source == uuid.Nil {
		t.Source = source
	}
	return t
}

func (s SearchLibrary) Apply(ctx *Context) error {
	source := s.Source
	if source == uuid.Nil && ctx != nil {
		source = ctx.Source()
	}
	// "Search your library for a Plains card": the land type is a word
	// of the searching object's text, so the predicate reads it as that
	// text now says it (CR 612.2) when the predicate asks through
	// HasSubtypeWord / HasColorWord.
	pred := s.Predicate
	reader := ctx.TextReader()
	if reader != nil && pred != nil {
		printed := pred
		pred = func(c game.Card) bool { return printed(game.ThroughTextOf(reader, c)) }
	}
	return ctx.Game.SearchLibraryThenForEffect(game.SearchLibrarySpec{
		Player:               s.Player,
		Source:               source,
		Pred:                 pred,
		Dest:                 s.Dest,
		Limit:                s.Limit,
		Reveal:               s.Reveal,
		Shuffle:              s.Shuffle,
		TappedOnEntry:        s.TappedOnEntry,
		EntersWithCounters:   s.EntersWithCounters,
		Optional:             s.Optional,
		UpTo:                 s.UpTo,
		Reason:               s.Reason,
		Rule:                 s.Rule.ThroughTextOf(reader),
		ThenTail:             s.thenTail(source),
		ToTop:                s.ToTop,
		Depth:                s.Depth,
		LibraryOwner:         s.LibraryOwner,
		Unbounded:            s.Unbounded,
		FaceDown:             s.FaceDown,
		AlsoGraveyard:        s.AlsoGraveyard,
		AlsoGraveyardAndHand: s.AlsoGraveyardAndHand,
		AlsoHand:             s.AlsoHand,
		BothZones:            s.BothZones,
		MoreFinds:            s.MoreFinds,
		TakeAll:              s.TakeAll,
		EntersAttachedTo:     s.EntersAttachedTo,
		LinkTo:               s.LinkTo,
		// #5406
		OntoBattlefieldIfSubtype: s.OntoBattlefieldIfSubtype,
		// #5507
		FirstEntersUnderControlOf: s.FirstEnters,
	})
}

// PayUnless queues the CR 118.12 "unless that player pays <Cost>"
// prompt for Chooser. The calling effect has already resolved;
// what remains is the payer's decision, which arrives later via
// resolve_choice. On "no" — or "yes" without the mana in pool +
// untapped sources — Else runs against a Context rebuilt from the
// asking item, so it can read Controller / Source the way the outer
// effect did. Used by Rhystic Study, Smothering Tithe, Esper Sentinel.
// Added in S19 sub-PR 6.
//
// Else is a REGISTERED decline (PayUnlessElse, #4256), and Carry the
// plain data it is handed: the prompt holds no closure, so a table
// waiting on the payer is a restore point. Zero is a decline that does
// nothing.
type PayUnless struct {
	Chooser  uuid.UUID
	Cost     string
	Question string
	Else     game.PayUnlessElse
	Carry    []uuid.UUID
}

// PayUnlessElse registers a keyed pay-unless decline under `key`, an
// on-disk identity (never renamed, never reused, ledgered "payunless
// <key>"). Call it once, from a package-level var. The body runs against
// a Context bound to a copy of the asking item rebuilt from data the
// prompt carries (game.AskedItem: its controller, source card and source
// object with its epoch, targets, triggering event, X and modes), because
// the item itself has long resolved by the time the payer answers (and a
// restore does not carry it). A prompt queued without one gets a stand-in
// with the controller and the source card. r.Carry is the card's own Carry.
func PayUnlessElse(key string, body func(ctx *Context, r game.PayUnlessAnswer) error) game.PayUnlessElse {
	return game.RegisterPayUnlessElse(key, payUnlessBranch(body))
}

// PayUnlessBranches registers both branches of a keyed pay-unless under
// one `key` (#4264): `onPay` runs once the payment has been made ("you
// may pay. If you do", echo's event) and `onDecline` when it has not.
// Either may be nil, but not both. The key is an on-disk identity (never
// renamed, never reused, ledgered "payunless <key>"), and the bodies run
// as PayUnlessElse's do. The one handle serves PayUnless.Else,
// UpkeepPayUnless.Else, MayPay.Then, GuardedPayUnless.Else and
// CounterUnlessPaid.Then. Call it once, from a package-level var.
func PayUnlessBranches(key string, onPay, onDecline func(ctx *Context, r game.PayUnlessAnswer) error) game.PayUnlessElse {
	var pay, decline game.PayUnlessFunc
	if onPay != nil {
		pay = payUnlessBranch(onPay)
	}
	if onDecline != nil {
		decline = payUnlessBranch(onDecline)
	}
	return game.RegisterPayUnlessBranches(key, pay, decline)
}

// payUnlessBranch adapts a card-side branch (a *Context body) to the
// engine's registered one. The asking effect's controller rides first on
// the prompt's Carry, and the card's own Carry follows it.
func payUnlessBranch(body func(ctx *Context, r game.PayUnlessAnswer) error) game.PayUnlessFunc {
	return func(g *game.Game, r game.PayUnlessAnswer) error {
		// A prompt that carried the asking item as data (#4264) lets the
		// branch read its event, targets, X and source object.
		ctx, carry := AskedContext(g, r.Item, r.Chooser, r.Source, r.Carry)
		r.Carry = carry
		return body(ctx, r)
	}
}

// USE UpkeepPayUnless FOR "AT THE BEGINNING OF YOUR UPKEEP, PAY OR
// ELSE". It is the same CR 118.12 prompt, and the difference is the
// whole of #997: a pay-unless the ACTIVE player owes during their OWN
// upkeep must stop the table while it is unanswered, because the rest
// of the turn is what hangs on the answer. A card that writes that
// clause out of PayUnless gets the Rhystic Study latitude instead and
// the table can take the turn with the question still open. Stasis
// and Pact of Negation did exactly that.

func (p PayUnless) Apply(ctx *Context) error {
	if p.Else.Key() == "" {
		// Nothing hangs off the answer.
		return ctx.Game.QueuePayUnlessForEffect(p.Chooser, ctx.Source(), p.Cost, p.Question)
	}
	return ctx.Game.QueuePayUnlessPromptKeyedForEffect(game.PayUnlessKeyedPrompt{
		Chooser: p.Chooser, Source: ctx.Source(), Cost: p.Cost, Question: p.Question,
		Then: p.Else, Carry: append([]uuid.UUID{ctx.Controller()}, p.Carry...),
		Asked: game.NewAskedItem(ctx.Item),
	})
}

// UpkeepPayUnless is "at the beginning of your upkeep, pay <Cost> or
// <consequence>" — Stasis's "sacrifice Stasis unless you pay {U}",
// Pact of Negation's "pay {3}{U}{U}. If you don't, you lose the
// game", and every cumulative upkeep (CR 702.24).
//
// It is PayUnless with the halt the shape needs and cannot be trusted
// to ask for. The prompt is addressed to the player whose upkeep it
// is, about their own permanent or their own survival, so the table
// must not leave the step while it is unanswered (CR 117.3, CR
// 500.2). The engine derives that from the cursor rather than from a
// flag on the card (Game.QueueUpkeepPayUnlessForEffect,
// game/upkeep_pay_unless.go): #567 shipped the flag, and the two
// cards written afterwards with the same sentence printed on them
// both missed it.
//
// The step is read off the cursor when the prompt is queued, so the
// same primitive is right for a beginning-of-end-step pay-or-else; it
// is named for the family every printed card of it belongs to.
type UpkeepPayUnless struct {
	// Chooser is the player asked to pay — the permanent's
	// controller, which is who the printed clause always means. Zero
	// is the item's controller.
	Chooser uuid.UUID

	// Cost is the printed payment ("{U}", "{3}{U}{U}"). With an Action
	// it is the payment's words ("Discard a card"), never parsed.
	Cost string

	// Action is a payment that is not mana: discard N cards or
	// sacrifice N permanents of a type (ADR 0108 §5). Nil for mana.
	Action *game.PayAction

	// Question is the prompt header.
	Question string

	// LifeCost is life paid WITH a mana Cost as one payment (#6189):
	// Infernal Darkness' "Cumulative upkeep—Pay {B} and 1 life". Zero
	// for every other payment.
	LifeCost int

	// SpendPurpose is what the mana payment is for (#6189):
	// game.SpendPurposeCumulativeUpkeep on a cumulative upkeep, so
	// Snowfall's upkeep-only mana may pay it. Zero for every other
	// upkeep pay-unless.
	SpendPurpose game.ManaSpendPurpose

	// Else is the "or else" (sacrifice the permanent, lose the game) and
	// what runs once the payment has been made (echo's "echo cost is
	// paid" event) as REGISTERED branches (PayUnlessBranches, #4264). The
	// decline runs on "no" and on a "yes" the chooser cannot fund,
	// exactly as PayUnless's does. Carry is the plain data they are
	// handed: the prompt holds no closure, so a table waiting on the payer
	// is a restore point, and it holds its step as ever.
	Else  game.PayUnlessElse
	Carry []uuid.UUID
}

func (p UpkeepPayUnless) Apply(ctx *Context) error {
	// Zero is the item's controller, the form a Do row writes and the
	// only one with a footprint (upkeep_pay_unless_footprint.go).
	if p.Chooser == uuid.Nil {
		p.Chooser = ctx.Controller()
	}
	prompt := game.UpkeepPayUnlessPrompt{
		Chooser:      p.Chooser,
		Source:       ctx.Source(),
		Cost:         p.Cost,
		Action:       p.Action,
		Question:     p.Question,
		LifeCost:     p.LifeCost,
		SpendPurpose: p.SpendPurpose,
	}
	if p.Else.Key() != "" {
		prompt.Then = p.Else
		prompt.Carry = append([]uuid.UUID{ctx.Controller()}, p.Carry...)
		prompt.Asked = game.NewAskedItem(ctx.Item)
	}
	return ctx.Game.QueueUpkeepPayUnlessForEffect(prompt)
}

// CounterUnlessPaid is "counter <StackID> unless its controller pays
// <Cost>" — Daze, Dazzling Denial, Izzet Charm's first mode, Mystic
// Confluence's first mode, Spell Stutter, and ward's mana leg.
//
// USE THIS RATHER THAN PayUnless WITH A CounterTarget DECLINE. It is
// the same CR 118.12 prompt, and the difference is the whole of #951:
// a pay-unless whose decline counters an object on the stack must
// stop the table while it is unanswered, because resolving that
// object answers the question by doing it. The engine derives the
// halt from the guarded object (Game.QueueCounterUnlessPaidForEffect,
// game/counter_unless_paid.go); a card that hand-rolls the shape out
// of PayUnless gets the Rhystic Study latitude instead and the spell
// resolves for free. Six cards did exactly that before this existed.
//
// It also absorbs the two checks every one of those six spelled out:
// an object that has already left the stack raises no prompt at all
// (there is nothing to counter and so nothing to charge for), and the
// decline re-checks before countering.
type CounterUnlessPaid struct {
	// StackID is the object to counter — the "that spell".
	StackID uuid.UUID

	// Cost is the printed payment ("{1}", "{2}").
	Cost string

	// Question is the prompt header.
	Question string

	// Chooser overrides "its controller", which is what the engine
	// reads off the guarded object when this is left zero. Ward sets
	// it: CR 702.21a asks the player who cast the spell that targeted
	// the warded permanent, and the trigger captured that player when
	// the targeting event fired.
	Chooser uuid.UUID

	// Then is the clause printed after "If they do" — Assimilate
	// Essence's "you incubate 2" (#3591) — as REGISTERED branches
	// (PayUnlessBranches, #4264). It runs only after the cost was
	// actually paid, against a context bound to the resolving spell, so
	// Controller() is the caster and not the payer. A payer who says
	// "Pay" and cannot fund it has declined: the object is countered and
	// this does not run. Carry is the plain data it is handed: the prompt
	// holds no closure, so a table waiting on the payer is a restore
	// point. Zero for every card whose payment simply lets the object
	// resolve; the engine keys that one itself.
	Then  game.PayUnlessElse
	Carry []uuid.UUID

	// Dest overrides where a spell countered this way goes (#5236), as
	// CounterTarget's Dest does (#1230): Syncopate's and No More Lies's
	// "if that spell is countered this way, exile it instead of putting
	// it into its owner's graveyard" is Dest: game.ZoneRef{Kind:
	// game.ZoneExile}. The zero value keeps the graveyard. Exile is the
	// one destination the engine has keyed (game.CounterUnlessPaidPrompt
	// .Dest), so the prompt stays a restore point; any other is refused,
	// as is a Dest beside a Then.
	Dest game.ZoneRef
}

func (c CounterUnlessPaid) Apply(ctx *Context) error {
	prompt := game.CounterUnlessPaidPrompt{
		StackItem: c.StackID,
		Chooser:   c.Chooser,
		Source:    ctx.Source(),
		Cost:      c.Cost,
		Question:  c.Question,
		Dest:      c.Dest,
	}
	if c.Then.Key() != "" {
		prompt.Then = c.Then
		prompt.Carry = append([]uuid.UUID{ctx.Controller()}, c.Carry...)
		prompt.Asked = game.NewAskedItem(ctx.Item)
	}
	return ctx.Game.QueueCounterUnlessPaidForEffect(prompt)
}

// GuardedPayUnless is "<do something to> <StackID> unless its
// controller pays <Cost>" for a consequence that is NOT a counter —
// Divert's "change the target of target spell with a single target
// unless that spell's controller pays {2}" (#2365).
//
// It is CounterUnlessPaid with the decline swapped out, and it keeps
// everything that makes that primitive right: the payer's answer
// comes before anything else resolves (the engine halts the table
// while StackID is on the stack), an object that has already left
// the stack raises no prompt, and Else re-checks before it runs.
// A plain PayUnless with the same decline lets the targeted spell
// resolve while the question is open, so the "or else" lands on a
// spell that has already done its work.
//
// Else runs against a context bound to the same stack item, with
// Controller() being the resolving spell's controller — Divert's
// controller, who picks the new target.
type GuardedPayUnless struct {
	StackID  uuid.UUID
	Cost     string
	Question string

	// Chooser overrides "its controller", as CounterUnlessPaid's does.
	Chooser uuid.UUID

	// Else is the consequence as REGISTERED branches (PayUnlessBranches,
	// #4264), and Carry the plain data it is handed (the guarded object
	// rides game.PayUnlessAnswer.Guards): the prompt holds no closure, so
	// a table waiting on the payer is a restore point. Required: with none
	// this is a CounterUnlessPaid and should be written as one.
	Else  game.PayUnlessElse
	Carry []uuid.UUID
}

func (p GuardedPayUnless) Apply(ctx *Context) error {
	if p.Else.Key() == "" {
		return fmt.Errorf("%w: GuardedPayUnless with no registered consequence (PayUnlessBranches)", game.ErrInvalidParam)
	}
	return ctx.Game.QueueCounterUnlessPaidForEffect(game.CounterUnlessPaidPrompt{
		StackItem: p.StackID,
		Chooser:   p.Chooser,
		Source:    ctx.Source(),
		Cost:      p.Cost,
		Question:  p.Question,
		Then:      p.Else,
		Carry:     append([]uuid.UUID{ctx.Controller()}, p.Carry...),
		Asked:     game.NewAskedItem(ctx.Item),
	})
}

// EachPlayerSacrifices is "each player sacrifices a creature" (Fleshbag
// Marauder), "each other player sacrifices a creature" (Grave Pact) or
// "each opponent sacrifices a creature" (Butcher of Malakir) — CR
// 701.21a.
//
// Every affected player chooses their own, so this asks each player
// rather than picking for them; that is the whole rules content of the
// card, and it is why the effect is not targeted. A creature with
// hexproof or protection is still a legal choice, and the effect
// resolves whether or not anyone has a creature.
//
// The players choose one at a time in APNAP order, each seeing the
// earlier choices, and every chosen permanent is sacrificed together
// after the last (CR 101.4, 608.2e; ADR 0175's ordered collector,
// #3664). A player with exactly one candidate is not asked.
//
// Set ExceptController for "each OTHER player" / "each opponent".
// Leave Match nil for "a permanent"; pass Creature() for the usual
// "a creature".
type EachPlayerSacrifices struct {
	// ExceptController skips the effect's controller — the
	// difference between Grave Pact ("each other player") and
	// Fleshbag Marauder ("each player", you included).
	ExceptController bool

	// OpponentsOnly is "each opponent sacrifices": the controller and
	// every player who isn't their opponent are skipped (CR 102.3, a
	// teammate at a Two-Headed Giant or Emperor table is not an opponent;
	// ADR 0248 §6, #9940). At a free-for-all table it asks the same
	// players ExceptController does. It implies ExceptController.
	OpponentsOnly bool

	// Match narrows what may be chosen. Nil means any permanent.
	Match CardPredicate

	// Label is the picker's banner copy: "a creature".
	Label string

	// Keyed is the clause printed after the edict — "if you sacrificed
	// a creature this way, …", "then you draw a card" — as a REGISTERED
	// continuation (RegisterEdictThen, #4290). Optional; leave it unset for
	// an edict with nothing hanging off it, which is most of them.
	//
	// #1019, and the same shape as SacrificePermanent.Then (#993). The
	// prompts are a QUESTION per seat and return how many seats were
	// asked, so a clause written on the next line pays out before
	// anybody has chosen anything. This one runs once every asked seat
	// has answered AND the permanents they named have finished moving
	// — so a sacrificed commander's CR 903.9 prompt holds it too.
	//
	// `sacrificed` carries one entry per seat that was ASKED, in APNAP
	// ask order, with the permanents that really left the battlefield
	// (game.PromptedSacrifices). A commander that took the command
	// zone is in it; a leg the CR 614 window cancelled is not. Write
	// the clause as something that acts on what it is told.
	//
	// The collection holds no closure (ADR 0175 amendment of 2026-10-26),
	// so a table waiting on any seat's choice is a restore point.
	Keyed EdictThen
}

func (e EachPlayerSacrifices) Apply(ctx *Context) error {
	except := uuid.Nil
	if e.ExceptController {
		except = ctx.Controller()
	}
	var spec *game.TargetSpec
	if e.Match != nil {
		spec = SacrificeSpec(e.Label, e.Match)
	}
	label := e.Label
	if label == "" {
		label = "a permanent"
	}
	if e.OpponentsOnly {
		// The collector asks them in APNAP order whatever order they come in.
		opponents := OpponentsInTurnOrder(ctx.Game, ctx.Controller())
		if !e.Keyed.Run.Valid() {
			ctx.Game.PlayersSacrificeForEffect(ctx.Source(), opponents, spec, "Sacrifice "+label)
			return nil
		}
		return ctx.Game.PlayersSacrificeThenKeyedForEffect(ctx.Source(), opponents, spec, "Sacrifice "+label, e.Keyed.Run, ctx.RunData(nil))
	}
	if !e.Keyed.Run.Valid() {
		ctx.Game.EachPlayerSacrificesForEffect(ctx.Source(), except, spec, "Sacrifice "+label)
		return nil
	}
	return ctx.Game.EachPlayerSacrificesThenKeyedForEffect(ctx.Source(), except, spec, "Sacrifice "+label, e.Keyed.Run, ctx.RunData(nil))
}

// Scry is "scry N" (CR 701.22) — look at the top N cards of your
// library, then put any number on the bottom and the rest back on top
// in any order.
//
// The whole effect is a choice, so this queues a prompt rather than
// doing anything to the library: nothing moves until the player
// answers. A scry with an empty library is not an error and queues
// nothing.
//
// Scry is "look at", not "reveal" — only the scrying player sees the
// cards. The engine handles that; a card's effect never needs to.
type Scry struct {
	Player uuid.UUID
	N      int

	// ThenTail is the rest of the effect, for a card whose text says
	// "Scry N, THEN ..." (Preordain: "Scry 2, then draw a card"). It
	// runs once the player has put the cards back, so the card left on
	// top is the card drawn.
	//
	// Anything after "then" MUST go here rather than after this
	// primitive returns. Apply only queues the prompt, so a draw
	// written as the next statement happens BEFORE the player has
	// chosen — a different card, and it also leaves the prompt
	// unanswerable, because the drawn card is no longer in the library
	// for the reorder to put back.
	//
	// It is a registered tail (#4253 slice 3, game.RegisterTail), so the
	// scry prompt is a restore point.
	ThenTail game.KeyedTail
}

// lookAtTail is ThenTail with the scrying player and the source card filled
// in where the card left them zero (#4253 slice 4).
func (s Scry) lookAtTail(player, source uuid.UUID) game.KeyedTail {
	return tailDefaults(s.ThenTail, player, source)
}

// tailDefaults gives a tail a Player and Source where it has none.
func tailDefaults(t game.KeyedTail, player, source uuid.UUID) game.KeyedTail {
	if t.Player == uuid.Nil {
		t.Player = player
	}
	if t.Source == uuid.Nil {
		t.Source = source
	}
	return t
}

func (s Scry) Apply(ctx *Context) error {
	player := s.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	ctx.Game.ScryKeyedForEffect(player, ctx.Source(), s.N, s.lookAtTail(player, ctx.Source()))
	return nil
}

// Surveil is "surveil N" (CR 701.25) — look at the top N cards of
// your library, then put any number of them into your graveyard and
// the rest back on top in any order.
//
// Scry with the bottom-of-library leg replaced by the graveyard, and
// that replacement is the entire reason the keyword exists: a card
// binned by a surveil is somewhere you can reanimate, delve or escape
// it from, not buried under the rest of your deck.
//
// Like Scry, the whole effect is a choice, so Apply queues a prompt
// and nothing moves until the player answers. A surveil with an empty
// library is not an error and queues nothing.
//
// Surveil is "look at", not "reveal" — only the surveilling player
// sees the cards. The engine handles that; a card's effect never
// needs to.
type Surveil struct {
	Player uuid.UUID
	N      int

	// ThenTail is the rest of the effect, for a card whose text says
	// "Surveil N, THEN ...", a registered tail as Scry.ThenTail is. It
	// runs once the player has put the cards back, so it sees the
	// library and graveyard the player chose.
	//
	// The same warning as Scry.ThenTail applies, for the same reason:
	// anything after "then" MUST go here rather than after this
	// primitive returns. Apply only queues the prompt, so a draw
	// written as the next statement happens BEFORE the player has
	// chosen — and also leaves the prompt unanswerable, because the
	// drawn card is no longer in the library to put back.
	ThenTail game.KeyedTail
}

// lookAtTail is Scry.lookAtTail for a surveil.
func (s Surveil) lookAtTail(player, source uuid.UUID) game.KeyedTail {
	return tailDefaults(s.ThenTail, player, source)
}

func (s Surveil) Apply(ctx *Context) error {
	player := s.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	ctx.Game.SurveilKeyedForEffect(player, ctx.Source(), s.N, s.lookAtTail(player, ctx.Source()))
	return nil
}

// thenDrawACard is "then draw a card" after a look-at (Opt, Preordain,
// Consider): Tail.Player draws one. An on-disk key (#4253 slice 3).
var ThenDrawACard = game.RegisterTail("then/draw-a-card", func(g *game.Game, o game.TailOutcome) error {
	return g.DrawNForEffect(o.Tail.Player, 1)
})

// LookAtTop is "look at the top N cards of your library, then put
// them back in any order" — Ponder, Sensei's Divining Top,
// Soothsaying.
//
// The scry family's third member and the one with no away lane: every
// card goes back on top, and the only decision is the order. That
// still has to be a real prompt, because a card whose text is "put
// them back in any order" and whose implementation puts them back in
// the order they were is a blank.
//
// Like Scry and Surveil, Apply only queues the prompt — nothing moves
// until the player answers, and an empty library queues nothing.
type LookAtTop struct {
	Player uuid.UUID
	N      int

	// ThenTail is the rest of the effect, for "... then draw a card"
	// (Ponder). Same warning as Scry.ThenTail: it MUST go here, not on
	// the line after Apply, or the draw happens before the player has
	// decided which card is on top — which is the entire point of
	// the card. It is a registered tail (#4301; game.RegisterTail,
	// Context.Tail), so the look-at prompt is a restore point.
	ThenTail game.KeyedTail
}

func (l LookAtTop) Apply(ctx *Context) error {
	player := l.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	ctx.Game.LookAtTopKeyedForEffect(player, ctx.Source(), l.N, tailDefaults(l.ThenTail, player, ctx.Source()))
	return nil
}

// ShuffleLibrary is "shuffle your library" as an instruction in its
// own right — Soothsaying's {3}{U}{U}, Blood Moon-era library
// resets — rather than the "then shuffle" tail of a search, which
// rides SearchLibrary.Shuffle.
//
// Not a no-op even when nothing was searched for: shuffling is how a
// player answers an opponent's Sensei's Divining Top or their own
// bad scry, and the engine clears every KnownBy in the zone, so the
// knowledge really does dissolve.
type ShuffleLibrary struct {
	// Player is whose library is shuffled. Zero means the
	// controller of the effect.
	Player uuid.UUID
}

func (s ShuffleLibrary) Apply(ctx *Context) error {
	player := s.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	return ctx.Game.ShuffleLibraryForEffect(player)
}

// MillToZone is MillCards generalised: it moves cards off the top of
// a library into a destination zone and hands the caller back what
// moved.
//
// Three things it can express that MillCards cannot:
//
//   - "Exile the top N cards of your library" — To: game.ZoneExile.
//     That is not a mill, and the engine emits an ordinary zone move
//     rather than EventMill for it, so mill payoffs stay out of it.
//   - "... until a creature card is put into their graveyard" — Until
//     ends the run after the first card it accepts, and the card that
//     ends it still moves.
//   - "... then do something with the cards milled this way" — ThenTail
//     receives them in the order they came off the library. Diffing
//     the graveyard afterwards would be wrong the moment anything
//     else put a card there during the same resolution.
//
// The zero value of To is ZoneGraveyard, so MillToZone{Player: p, N:
// 3} is exactly MillCards.
type MillToZone struct {
	Player uuid.UUID
	N      int

	// To is ZoneGraveyard (the default, an ordinary mill) or
	// ZoneExile. Anything else is rejected rather than guessed at.
	To game.ZoneKind

	// Until, when set, ends the run after the first LANDED list it
	// returns true for. With Until set, N <= 0 means "no limit but the
	// library", which is how an unbounded mill is written — and, since
	// #1161, how a run whose only bound is a landed COUNT is written
	// too: "until a creature card or X cards have been put into their
	// graveyard this way, whichever comes first" is ONE predicate with
	// both conditions in it, UntilAny(UntilCard(…), UntilCount(x)).
	//
	// A landed count is not N. N is the mill AMOUNT the instruction
	// names (CR 701.17b), the number Bruvac the Grandiloquent doubles,
	// and it would be spent on a card a replacement diverted on the
	// way; a bound that counts arrivals is the clause, and a card the
	// CR 614 window sent elsewhere costs it nothing.
	//
	// #1176: a run with an Until is a REPEATED one-card mill, not one
	// mill of many cards — "mills a card, then repeats this process
	// until …" gives one instruction and repeats it. Each repetition
	// opens its own CR 614 window on its own amount, so a mill-amount
	// replacement doubles each of them (Helm of Obedience at X=3 with
	// Bruvac out mills four cards, as in paper), and the clause is
	// asked BETWEEN repetitions, with everything that has landed. With
	// Until set, N > 0 caps the number of REPETITIONS; no card in the
	// catalog uses it, because a bound a card prints is a clause
	// (UntilCount).
	//
	// A run with an Until is always SEQUENCED, whatever Then says: the
	// clause is about cards that have arrived, so the mill waits for
	// each one rather than routing every leg on one line (Apply picks
	// the form). Nothing is lost by it — the fire-and-forget form's
	// returned list is discarded here anyway — and what it buys is a
	// run that cannot walk past a leg paused on a prompt and keep
	// milling.
	//
	// `landed` is the cards that have actually reached To so far, top
	// of the library first, and it is never empty when the clause is
	// asked. #1159: a card the CR 614 window sent somewhere else —
	// "if a card would be put into a graveyard from anywhere, exile
	// it instead" — was never put into To (a milled commander was: its
	// owner's CR 903.9a offer comes afterwards, ADR 0115), so it is not in the list and does not end the
	// run. It counts arrivals (CR 400.7), unlike the list a plain mill
	// tells ThenTail.
	//
	// Write it as a question about the WHOLE list, not as an
	// accumulator over successive calls: the engine may ask it again
	// for the same prefix when an undo replays the answer to a CR
	// 903.9 prompt, and a closure counting as it goes would be wrong
	// the second time.
	//
	// #4253 slice 9: the clause is a registered stop clause
	// (game.RegisterMillUntil) and the number it reads, so a run is data
	// and a table waiting on one of its legs is a restore point.
	// UntilNonland, UntilLand, UntilLegendary, UntilTotalManaValueOf and
	// UntilCreatureOrCount (route_batch_tails.go) are the shapes the
	// catalog needs.
	Until game.MillUntil

	// ThenTail is the "for each card milled this way" clause, told the
	// instance IDs of the milled cards in library order (top first).
	// Optional; leave it zero for a mill with nothing hanging off it.
	//
	// #893: it runs from a CONTINUATION, for the reason
	// ExileTarget.ThenTail and DestroyAllMatching.Then do — a mill opens
	// the CR 614 window per card, so a replacement may stop to ask
	// and what was milled is not knowable on the next line. Write the
	// clause as something that acts on what it is told, not as the next
	// line of the card.
	//
	// A card a replacement exiled instead (Rest in Peace) is told too: it was
	// milled, and the clause can find it in exile (CR 701.17c), so find it
	// with StillFindableMilled and move it with PutMilled (mill_then_take.go).
	// A card that prints "put into your graveyard this way" keeps only
	// MilledIntoGraveyard. An Until run and To: ZoneExile are told only what
	// reached To.
	//
	// #4253 slice 9: it is a registered tail (CardTail), told the cards
	// milled this way as TailOutcome.IDs, so a table waiting on a milled
	// card's prompt is a restore point.
	ThenTail game.KeyedTail
}

func (m MillToZone) Apply(ctx *Context) error {
	if m.N <= 0 && m.Until.IsZero() {
		// A mill of nothing is still an answer. A caller sequencing
		// several mills through the continuation has to be told, or it
		// waits forever — the rule runRouteTailLocked follows for every
		// terminal outcome of a routed move.
		return m.ThenTail.Run(ctx.Game, nil)
	}
	dest := m.To
	if dest == "" {
		dest = game.ZoneGraveyard
	}
	player := m.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	if !m.ThenTail.IsZero() && m.Until.IsZero() && dest == game.ZoneGraveyard {
		return ctx.Game.MillToZoneKeyedMovedForEffect(player, m.N, dest, m.ThenTail)
	}
	if m.ThenTail.IsZero() && m.Until.IsZero() {
		// Nothing is waiting on the list and nothing is watching what
		// lands, so the mill stays fire-and-forget: every card is
		// routed on this line and a replacement's prompt lands its own
		// card later without holding the rest of the mill up.
		_, err := ctx.Game.MillToZoneForEffect(player, m.N, dest)
		return err
	}
	// An Until with nothing hanging off it still SEQUENCES (#1161): the
	// clause is answered about cards that have arrived, and only the
	// continuation form waits for them.
	return ctx.Game.MillToZoneKeyedForEffect(player, m.N, dest, m.Until, m.ThenTail)
}

// ExileTopFaceDown is "exile the top N cards of your library face
// down" (CR 406.3) — Necropotence.
//
// A sibling of MillToZone{To: game.ZoneExile} and deliberately not a
// flag on it, because the two differ in the thing that matters about
// an exile: who can read the card. An ordinary exile is public, so
// the engine marks every seat a knower and the wire ships the name.
// A face-down exile is readable by nobody, so the card's knowledge
// set is cleared and game.Card.FaceDown is set — the client draws a
// card back, and the controller finds out what they bought when the
// card reaches their hand, exactly as in paper.
//
// Exiling from an empty library moves nothing. It is NOT a draw, so
// it does not set up the CR 704.5b loss the way running the library
// out to a draw does.
type ExileTopFaceDown struct {
	// Player is whose library is exiled from. Zero means the
	// controller of the effect.
	Player uuid.UUID

	// N is how many cards come off the top.
	N int

	// ThenTail, when set, is the clause that acts on the cards that left
	// ("Put that card into your hand at the beginning of your next end
	// step", Necropotence). It runs once the whole batch is done with the
	// instance IDs that landed in exile, top card first, and runs from the
	// answer when a leg paused on a prompt (a CR 616.1 ordering of
	// replacements, a CR 903.9 choice). It also runs with an empty list when
	// nothing was exiled (an empty library), so check the length.
	//
	// This replaced an `Exiled *[]uuid.UUID` out-parameter (#4259), which
	// read the list at the end of Apply. A paused batch had not landed yet,
	// so the list came back empty and Necropotence never scheduled the
	// return of its card. Diffing the exile zone afterwards would be wrong
	// the moment anything else exiled a card during the same resolution, so
	// the cards come from the batch, not the zone.
	//
	// It is a registered tail (#4253 slice 3, ExileTopFaceDownThen), told
	// the cards that landed as TailOutcome.IDs, so a leg's prompt is a
	// restore point.
	ThenTail game.KeyedTail
}

// ExileTopFaceDownThen registers a keyed ExileTopFaceDown.ThenTail body
// under `key`, an on-disk identity (never renamed, never reused,
// ledgered "tail <key>"). The body runs against a Context bound to a
// stand-in for the exiling item: its controller and its source card.
// Call it once, from a package-level var, and pass the result as
// ExileTopFaceDown.ThenTail.Ref.
func ExileTopFaceDownThen(key string, body func(ctx *Context, exiled []uuid.UUID) error) game.TailRef {
	return game.RegisterTail(key, func(g *game.Game, o game.TailOutcome) error {
		return body(KeyedContext(g, o.Tail.Player, o.Tail.Source), o.IDs)
	})
}

// thenTail is ThenTail with the exiling item's controller and source
// filled in where the card left them zero.
func (e ExileTopFaceDown) thenTail(ctx *Context) game.KeyedTail {
	t := e.ThenTail
	if t.IsZero() {
		return t
	}
	if t.Player == uuid.Nil {
		t.Player = ctx.Controller()
	}
	if t.Source == uuid.Nil {
		t.Source = ctx.Source()
	}
	return t
}

func (e ExileTopFaceDown) Apply(ctx *Context) error {
	if e.N <= 0 {
		return e.thenTail(ctx).Run(ctx.Game, nil)
	}
	player := e.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	return ctx.Game.ExileTopFaceDownKeyedForEffect(player, e.N, e.thenTail(ctx))
}

// RevealCards is "reveal" (CR 701.20): show the named cards to every
// player at the table, and let them all remember it.
//
// The counterpart to Scry / Surveil / LookAtTop, and the difference
// is the whole reason it is a separate primitive rather than a flag.
// Those three are LOOK AT — the engine marks the chooser alone a
// knower and the wire redacts the cards for every other seat. This
// one marks every seat, and additionally announces the reveal on
// GameView.Reveals, so the other players are TOLD it happened rather
// than left to notice a card had quietly become readable.
//
// Nothing moves. A reveal is not a zone change, so "reveal the top
// card of your library and put it into your hand" is this primitive
// followed by BounceToHand, in that order — which is also what makes
// the table see the card in the zone it was revealed from.
//
// Cards that are no longer findable are skipped rather than erroring:
// a reveal is a look, and a look at something that has left is
// nothing.
type RevealCards struct {
	// Player is whose cards are shown. Zero means the controller of
	// the effect.
	Player uuid.UUID

	// Cards are the instance IDs to reveal, in the order the table
	// should see them.
	Cards []uuid.UUID

	// Reason is the one-line label the client banner shows, written
	// the way the card is written — "Fact or Fiction — reveal the top
	// five cards of your library".
	Reason string
}

func (r RevealCards) Apply(ctx *Context) error {
	if len(r.Cards) == 0 {
		return nil
	}
	player := r.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	ctx.Game.RevealForEffect(game.RevealSpec{
		Player: player,
		Source: ctx.Source(),
		Reason: r.Reason,
		Cards:  r.Cards,
	})
	return nil
}

// RevealTopOfLibrary is "reveal the top N cards of your library" —
// Dark Confidant's upkeep flip, and the half of Fact or Fiction that
// happens before anybody has to make a decision.
//
// The cards stay on the library; Revealed hands back what they were
// so the rest of the card's text can act on them. Re-reading the
// library afterwards to find out would be wrong the moment anything
// else touched it during the same resolution, and once the card has
// moved there is no other way to name it.
//
// A short library reveals what it has, an empty one reveals nothing,
// and neither is an error. Revealing is not drawing: running the
// library out this way does not set up the CR 704.5b loss.
type RevealTopOfLibrary struct {
	// Player is whose library is revealed from. Zero means the
	// controller of the effect.
	Player uuid.UUID

	// N is how many cards come off the top. Non-positive is a no-op.
	N int

	// Reason is the banner label — see RevealCards.Reason.
	Reason string

	// Revealed, when non-nil, is filled with the instance IDs that
	// were revealed, top card first.
	Revealed *[]uuid.UUID
}

func (r RevealTopOfLibrary) Apply(ctx *Context) error {
	if r.N <= 0 {
		return nil
	}
	player := r.Player
	if player == uuid.Nil {
		player = ctx.Controller()
	}
	ids := ctx.Game.RevealTopOfLibraryForEffect(player, ctx.Source(), r.N, r.Reason)
	if r.Revealed != nil {
		*r.Revealed = ids
	}
	return nil
}

// SacrificeThisIfStillOnBattlefield is the trigger body for the
// commonest half-sentence in the format: "…, sacrifice it."
//
// It is a function rather than a primitive struct because it takes
// nothing — the permanent doing the sacrificing is the trigger's own
// source, read off the resolving item.
//
// The battlefield check is load-bearing rather than defensive. A
// trigger resolves after everything that was put on the stack above
// it, so between "when this becomes the target" and this body the
// permanent can have been bounced, exiled or destroyed; CR 701.21a
// says a sacrifice does nothing at all for a permanent its controller
// no longer controls, and a resolution that cannot do its job must
// not wedge the stack.
func SacrificeThisIfStillOnBattlefield(g *game.Game, item *game.StackItem) error {
	if z := g.FindCardZoneForEffect(item.SourceCardID); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	return SacrificePermanent{Target: item.SourceCardID}.Apply(NewContext(g, item))
}

// flickerReturnExiled is a flicker's return of the card that reached exile
// (#4253 slice 9): the card and the controller it returns under ride the
// carry, and N is 1 for "tapped".
var flickerReturnExiled = CardTail("flicker/return-exiled", func(ctx *Context, o game.TailOutcome) error {
	exiled := len(o.IDs) == 1
	f := Flicker{Target: o.Tail.Carry[0], Controller: o.Tail.Carry[1], Tapped: o.Tail.N&1 == 1, PlusOneCounters: o.Tail.N >> 1}

	if !exiled {
		return nil
	}
	var counters map[string]int
	if f.PlusOneCounters > 0 {
		counters = map[string]int{game.CounterPlusOne: f.PlusOneCounters}
	}
	return ReturnFromExile{Target: f.Target, Controller: f.Controller, Tapped: f.Tapped, Counters: counters}.Apply(ctx)
})
