package game

import (
	"maps"
	"slices"

	"github.com/google/uuid"
)

// replacement_modification.go — #7549, ADR 0013 §5a's third exception: a
// CR 616.1 ordering prompt whose applicable effects, on different cards,
// all make the same one change to the event.
//
// Kismet and Thalia, Heretic Cathar both say "enters tapped"; Rest in
// Peace and Leyline of the Void both say "exile it instead"; Furnace of
// Rath and Gisela both double the damage. Every order of such a window
// gives the same event, so the prompt has one answer. The engine can't
// see that by itself: two cards' Replace functions are two closures, and
// #792's identity only covers two copies of one catalog slot. So a card
// DECLARES its modification, as it declares ReplacementEffect.PureCancel,
// and TestReplacementModificationsAreWhatReplaceDoes (cards/effects)
// holds every declaration in the catalog to its Replace.
//
// Leaving it undeclared is always safe and costs a prompt. Declaring it
// on an effect that does anything more is NOT safe: the difference would
// be settled without the affected player being asked.

// ReplacementModificationOp is the kind of change a ReplacementModification
// makes. Catalog data; never written to disk or sent on the wire.
type ReplacementModificationOp uint8

const (
	// modificationNone is the zero value: nothing declared.
	modificationNone ReplacementModificationOp = iota
	// modificationEntersTapped sets EntersTapped on an entry.
	modificationEntersTapped
	// modificationExileInstead sends the move to exile, and does nothing
	// more to the card there: no counter, no "exiled with" link.
	modificationExileInstead
	// modificationAdd adds N to the event's amount.
	modificationAdd
	// modificationMultiply multiplies the event's amount by N.
	modificationMultiply
	// modificationHalve halves the event's amount, rounding down what is
	// left.
	modificationHalve
	// modificationPrevent takes N off the damage, down to none.
	modificationPrevent
	// modificationRedirect deals the whole damage to another recipient,
	// the one Replace finds, and changes nothing else.
	modificationRedirect
	// modificationEntersWithCounters adds N counters of one kind to an
	// entry (#7745): "enters with an additional +1/+1 counter on it".
	modificationEntersWithCounters
	// modificationEntersTappedWithCounters is both at once, printed as one
	// effect (#7931): "enters tapped with two charge counters on it".
	modificationEntersTappedWithCounters
	// modificationAddTokens adds a group of N of one token to a creation
	// (#7946): "those tokens plus an additional Treasure token".
	modificationAddTokens
)

// entersWithCounters reports whether the change makes a permanent enter
// with counters (#8494): it can change the power that entry has.
// entersTapped reports whether m makes the entering permanent enter
// tapped (#8538).
func (m ReplacementModification) entersTapped() bool {
	return m.op == modificationEntersTapped || m.op == modificationEntersTappedWithCounters
}

func (m ReplacementModification) entersWithCounters() bool {
	return m.op == modificationEntersWithCounters || m.op == modificationEntersTappedWithCounters
}

// ReplacementModification is the ONE change a replacement effect makes to
// its event, whatever the board and whatever its source. Two effects with
// the same value are interchangeable on one event. The amount it reads and
// writes is the event's own: the counters placed, the damage dealt, the
// life gained or lost, or each kind of token created.
type ReplacementModification struct {
	op ReplacementModificationOp
	n  int
	// counter is the kind an entry's counters are, for
	// modificationEntersWithCounters and
	// modificationEntersTappedWithCounters only.
	counter string
	// token is the token modificationAddTokens adds. A pointer, so the
	// value stays comparable: two declarations are the same only when
	// they are one catalog slot's.
	token *Card
}

// ModifyEntersTapped declares "enters tapped" (Kismet, Urabrask, and a
// tapland's own).
func ModifyEntersTapped() ReplacementModification {
	return ReplacementModification{op: modificationEntersTapped}
}

// ModifyExileInstead declares a plain "exile it instead" (Rest in Peace,
// Stone of Erech), with no counter, no link and no rider.
func ModifyExileInstead() ReplacementModification {
	return ReplacementModification{op: modificationExileInstead}
}

// ModifyAdd declares "that many plus N" counters, "that much plus N"
// damage or "that much life plus N" (Hardened Scales, Torbran, Leyline of
// Hope), for a printed N.
func ModifyAdd(n int) ReplacementModification {
	return ReplacementModification{op: modificationAdd, n: n}
}

// ModifyMultiply declares "N times that many" counters or tokens, or "N
// times that much" damage or life (Doubling Season, Furnace of Rath, Rhox
// Faithmender), for a printed N.
func ModifyMultiply(n int) ReplacementModification {
	return ReplacementModification{op: modificationMultiply, n: n}
}

// ModifyHalve declares "half that much, rounded down" (Ghosts of the
// Innocent) and "prevent half that damage, rounded up" (Gisela, Blade of
// Goldnight): what is left is the same.
func ModifyHalve() ReplacementModification {
	return ReplacementModification{op: modificationHalve}
}

// ModifyPrevent declares "prevent N of that damage" (Orbs of Warding), for
// a printed N.
func ModifyPrevent(n int) ReplacementModification {
	return ReplacementModification{op: modificationPrevent, n: n}
}

// ModifyRedirect declares a static redirection of the whole damage
// (effects.StaticRedirection). It says what Replace changes, the recipient,
// and not which one: Apply can't make it, and two of them are never the
// same modification in play (interchangeable).
func ModifyRedirect() ReplacementModification {
	return ReplacementModification{op: modificationRedirect}
}

// ModifyEntersWithCounters declares "enters with N additional counters of
// that kind on it" (Bramblewood Paragon, Metallic Mimic), or a permanent's
// own unconditional "enters with N counters on it" (Kalonian Hydra, #7931),
// for a printed N and kind, added to whatever the entry already carries
// (#7745).
func ModifyEntersWithCounters(counter string, n int) ReplacementModification {
	return ReplacementModification{op: modificationEntersWithCounters, n: n, counter: counter}
}

// ModifyEntersTappedWithCounters declares "enters tapped with N counters of
// that kind on it" as one effect (Vivid Creek, Skyshroud Behemoth), for a
// printed N and kind (#7931).
func ModifyEntersTappedWithCounters(counter string, n int) ReplacementModification {
	return ReplacementModification{op: modificationEntersTappedWithCounters, n: n, counter: counter}
}

// ModifyAddTokens declares "those tokens plus N additional <token>": a new
// group of n of the printed token, appended to the creation, whatever it
// already makes (Xorn's Treasure, Peregrin Took's Food) (#7946). Declare it
// only for a token its controller is plainly better off having more of:
// the CR 616.1 prompt's suggestion counts it as a gain. It never counts
// toward skipping the prompt (interchangeable).
func ModifyAddTokens(token Card, n int) ReplacementModification {
	return ReplacementModification{op: modificationAddTokens, n: n, token: &token}
}

// Redirects reports whether m is a redirection of the whole damage.
func (m ReplacementModification) Redirects() bool { return m.op == modificationRedirect }

// Declared reports whether m says anything.
func (m ReplacementModification) Declared() bool { return m.op != modificationNone }

// changesAmount reports whether m is arithmetic on the event's amount, as
// opposed to a change that applying twice leaves as it was.
func (m ReplacementModification) changesAmount() bool {
	switch m.op {
	case modificationAdd, modificationMultiply, modificationHalve, modificationPrevent:
		return true
	}
	return false
}

// Apply makes the declared change to ev, and reports whether ev is an
// event it can change. It is what a declaration means: the catalog test
// compares a card's Replace against it, and the apply-loop uses it on a
// copy of the event to ask whether an effect would still apply.
func (m ReplacementModification) Apply(ev *ReplacementEvent) bool {
	if ev == nil {
		return false
	}
	switch m.op {
	case modificationEntersTapped:
		if ev.Kind != RepEventMove {
			return false
		}
		ev.EntersTapped = true
		return true
	case modificationEntersWithCounters:
		if ev.Kind != RepEventMove {
			return false
		}
		ev.AddCounterAtETB(m.counter, m.n)
		return true
	case modificationEntersTappedWithCounters:
		if ev.Kind != RepEventMove {
			return false
		}
		ev.EntersTapped = true
		ev.AddCounterAtETB(m.counter, m.n)
		return true
	case modificationExileInstead:
		if !isExitMove(ev.Kind) {
			return false
		}
		ev.NewZone = ZoneExile
		ev.NewZoneOwner = uuid.Nil
		return true
	case modificationAddTokens:
		if ev.Kind != RepEventCreateTokens || m.token == nil {
			return false
		}
		ev.TokenGroups = append(ev.TokenGroups, TokenGroup{Template: *m.token, Count: m.n})
		return true
	}
	if m.changesAmount() {
		return m.applyAmount(ev)
	}
	return false
}

func (m ReplacementModification) applyAmount(ev *ReplacementEvent) bool {
	if m.op == modificationPrevent && ev.Kind != RepEventDamage {
		return false
	}
	switch ev.Kind {
	case RepEventCounter:
		ev.CounterDelta = m.amount(ev.CounterDelta)
	case RepEventDamage:
		ev.DamageAmount = m.amount(ev.DamageAmount)
	case RepEventLife:
		// "Gain that much life plus 1", "twice that much life" (#7930).
		// The delta is signed: a doubler doubles a loss as it does a gain,
		// and an adder's own AppliesTo says which of the two it watches.
		if m.op != modificationMultiply && m.op != modificationAdd {
			return false
		}
		ev.LifeDelta = m.amount(ev.LifeDelta)
	case RepEventCreateTokens:
		// "Those tokens plus one more" names a token of its own, so an
		// adder is never a plain change to a creation.
		if m.op != modificationMultiply {
			return false
		}
		ev.MultiplyTokens(m.n)
	default:
		return false
	}
	return true
}

func (m ReplacementModification) amount(x int) int {
	switch m.op {
	case modificationAdd:
		return x + m.n
	case modificationMultiply:
		return x * m.n
	case modificationHalve:
		return x / 2
	case modificationPrevent:
		return max(x-m.n, 0)
	}
	return x
}

// modificationProbe is a copy of ev whose amount can be changed without
// touching ev. Everything else is shared, and is only read.
func (ev *ReplacementEvent) modificationProbe() *ReplacementEvent {
	probe := *ev
	probe.TokenGroups = append([]TokenGroup(nil), ev.TokenGroups...)
	if ev.EntersWithCounters != nil {
		// An entry's counters are added through it (#7745).
		probe.EntersWithCounters = maps.Clone(ev.EntersWithCounters)
	}
	if ev.damageTail != nil {
		// A redirection writes the new recipient's kind through it.
		tail := *ev.damageTail
		probe.damageTail = &tail
	}
	return &probe
}

// interchangeable reports whether a gathered effect is nothing more than
// the modification it declares, as the apply-loop would run it: it asks no
// question, owes nothing afterwards and carries no rule of its own about
// when it applies. An effect a card has on its own entry
// (the self-replacement ID range) and one flagged SelfReplacement are
// left out: they keep their place in the prompt, unless it is an entry's
// plain change (changesEntryPlainly).
func (a activeReplacement) interchangeable() bool {
	e := a.effect
	if !e.Modification.Declared() || asksItsOwnQuestion(e) || e.EntryController != nil {
		return false
	}
	if e.Modification.op == modificationAddTokens {
		return false // #7946: only the suggestion plays a token adder out
	}
	if e.SelfReplacement || (a.id >= selfReplacementIDBase && a.id < scopedReplacementIDBase) {
		return false
	}
	return !e.Prevention && !e.RedirectsDamage && !e.ActsOnItsSource && !e.Preemptive &&
		!e.ThenInstead && e.Then.Key() == ""
}

// sameDeclaredModificationLocked reports whether every gathered effect
// declares the SAME modification, so every order gives one event and the
// CR 616.1 prompt has one answer (#7549).
//
// Equal arithmetic is not quite enough when it changes the amount: an
// effect that reads the amount ("if a source would deal exactly 2 damage",
// Mijo, the Bull) can stop applying once another has changed it, and then
// the order decides whether it applies (CR 616.1f). So each effect is asked
// again on the event as 1, 2, … of the others would leave it, and one that
// would drop out sends the window to the prompt.
//
// Caller must hold g.mu.
func (g *Game) sameDeclaredModificationLocked(ev *ReplacementEvent, applicable []activeReplacement) bool {
	if len(applicable) < 2 {
		return false
	}
	want := applicable[0].effect.Modification
	for _, a := range applicable {
		if a.effect.Modification != want || !a.interchangeable() {
			return false
		}
	}
	if !want.changesAmount() {
		return true
	}
	probe := ev.modificationProbe()
	for range len(applicable) - 1 {
		if !want.Apply(probe) {
			return false
		}
		if probe.CounterDelta == 0 && probe.DamageAmount == 0 && probe.LifeDelta == 0 && probe.Kind != RepEventCreateTokens {
			return true // halved to nothing: what is left of the order changes nothing
		}
		for _, a := range applicable {
			if a.effect.AppliesTo != nil && !a.effect.AppliesTo(probe, g, a.source) {
				return false
			}
		}
	}
	return true
}

// maxCommutingEntryEffects bounds the orders commutingEntryModificationsLocked
// and commutingAmountModificationsLocked play (6! = 720), as the suggestion
// does.
const maxCommutingEntryEffects = 6

// commutesOnEntry reports whether m is a change to an entry that no other
// such change can undo or read: entering tapped, or extra counters added.
func (m ReplacementModification) commutesOnEntry() bool {
	return m.op == modificationEntersTapped || m.op == modificationEntersWithCounters ||
		m.op == modificationEntersTappedWithCounters
}

// commutingEntryModificationsLocked reports whether every gathered effect
// on an entry declares a change that commutes with the others, so every
// order gives one event and the CR 616.1 prompt has one answer (#7745):
// Authority of the Consuls' "enters tapped" beside Bramblewood Paragon's
// extra +1/+1 counter, or Metallic Mimic's beside the Paragon's.
//
// Setting a flag and adding counters commute, but an effect can still
// stop applying once another has changed the entry (CR 616.1f), and then
// the order decides whether it applies. So every order is played on a
// copy of the event (everyOrderAppliesLocked), and one that would be
// skipped in some order sends the window to the prompt.
//
// Caller must hold g.mu.
func (g *Game) commutingEntryModificationsLocked(ev *ReplacementEvent, applicable []activeReplacement) bool {
	if ev == nil || ev.Kind != RepEventMove || len(applicable) < 2 || len(applicable) > maxCommutingEntryEffects {
		return false
	}
	// #7931: the entering permanent's own effects need a closer look.
	if g.ownEntryWindowMovesLocked(ev, applicable) {
		return false
	}
	for _, a := range applicable {
		if !a.changesEntryPlainly() {
			return false
		}
	}
	return g.everyOrderAppliesLocked(ev, applicable)
}

// commutingAmountModificationsLocked reports whether every gathered effect
// is a declared multiplier, or every one a declared flat adder, of the
// event's amount, so every order gives one amount and the CR 616.1 prompt
// has one answer (#7929): Twinflame Tyrant's "double that damage" beside
// Fiery Emancipation's "triple that damage" is six times the damage
// whichever is applied first, and Torbran's +2 beside Tor Wauki's +1 is
// three more either way. A multiplier beside an adder does not commute and
// still prompts, as does anything that prevents or redirects (not
// interchangeable).
//
// An effect that reads the amount can stop applying once another has
// changed it (CR 616.1f; Mijo, the Bull's "exactly 2"), so every order is
// played on a copy of the event, as for an entry, and one that would be
// skipped in some order sends the window to the prompt.
//
// Caller must hold g.mu.
func (g *Game) commutingAmountModificationsLocked(ev *ReplacementEvent, applicable []activeReplacement) bool {
	if ev == nil || len(applicable) < 2 || len(applicable) > maxCommutingEntryEffects {
		return false
	}
	op := applicable[0].effect.Modification.op
	if op != modificationMultiply && op != modificationAdd {
		return false
	}
	for _, a := range applicable {
		if a.effect.Modification.op != op || !a.interchangeable() {
			return false
		}
	}
	// Apply says whether the modification has a meaning for this event at
	// all (an adder on a token creation has none).
	if !applicable[0].effect.Modification.Apply(ev.modificationProbe()) {
		return false
	}
	return g.everyOrderAppliesLocked(ev, applicable)
}

// everyOrderAppliesLocked plays every order of the effects' declared
// modifications on a copy of the event, asking each effect's AppliesTo as
// the order reaches it, and reports whether every effect applies in every
// order. Every effect must be declared, and there are at most
// maxCommutingEntryEffects of them.
//
// Caller must hold g.mu.
func (g *Game) everyOrderAppliesLocked(ev *ReplacementEvent, applicable []activeReplacement) bool {
	order := make([]int, 0, len(applicable))
	var walk func() bool
	walk = func() bool {
		if len(order) == len(applicable) {
			probe := ev.modificationProbe()
			for _, i := range order {
				a := applicable[i]
				if a.effect.AppliesTo != nil && !a.effect.AppliesTo(probe, g, a.source) {
					return false
				}
				a.effect.Modification.Apply(probe)
			}
			return true
		}
		for i := range applicable {
			if slices.Contains(order, i) {
				continue
			}
			order = append(order, i)
			if !walk() {
				return false
			}
			order = order[:len(order)-1]
		}
		return true
	}
	return walk()
}
