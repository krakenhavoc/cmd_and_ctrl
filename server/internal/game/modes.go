package game

import (
	"fmt"
	"slices"
	"sort"
	"sync"

	"github.com/google/uuid"
)

// modes.go — modal spells, triggers and activated abilities
// (CR 700.2). A card with "Choose one —" / "Choose two —" text
// declares a ModeSpec: the option labels, how many must be chosen,
// whether the same one may be chosen more than once, and — per
// option — the target clause list that governs the announcement when
// that option is picked.
//
// ONE ModeSpec, THREE owners (#764, ADR 0065 §3): Spec.Modes for a
// spell, TriggeredAbility.Modes for a trigger, and
// effects.ActivatedAbility.Modes for an activated ability. The
// difference between them is only WHEN the choice is made — CR
// 601.2b at announce for a spell, CR 603.3c as the trigger is put on
// the stack (through the mode_pick prompt), CR 602.2b at activation
// — never what is chosen or how it is validated.
//
// Modes ride CastSpellParams.Modes / ActivateAbilityParams.Modes as
// option indexes and land on StackItem.Modes, which since #764 is a
// MULTISET IN ANNOUNCE ORDER: Mystic Confluence choosing its draw
// mode three times is [0, 0, 0], and each occurrence gets its own
// target group through TargetRef.Mode. The catalog reads the choice
// back through effects.Context.HasMode / ModeCount / Modes, or lets
// the engine dispatch each chosen bullet's ModeOption.Effect in
// PRINTED order (CR 608.2c, PrintedModeOrder; the storage order is
// what pairs an occurrence with its targets, the run order is not).

// ModeOption is one bullet of a modal spell or ability.
type ModeOption struct {
	// Label is the oracle bullet, shown verbatim in the picker:
	// "Exile target player's graveyard."
	Label string

	// Targets is the target clause LIST this option adds to the
	// announcement. Nil for untargeted options. A bullet with two
	// clauses ("destroy target artifact and target enchantment") is
	// one spec with a Rest, exactly as a card-level clause list is.
	Targets *TargetSpec

	// Effect is this bullet's body, run at resolution in announce
	// order (CR 608.2c), once per OCCURRENCE — a mode chosen twice
	// under CR 700.2d runs twice. `occurrence` is the index into
	// StackItem.Modes, so the effect reads its own target group
	// (effects.Context.ModeTargets) rather than the item's whole
	// list.
	//
	// Optional. A modal SPELL may leave it nil and branch inside its
	// OnResolve on ctx.HasMode(i) instead — the older shape, still
	// supported, still reading the same data. A modal trigger or
	// activated ability has no OnResolve to branch in, so declaring
	// the bullet's body here is what lets those two be modal without
	// each card hand-writing a switch.
	//
	// Runs under g.mu held in write mode: MUST NOT call public
	// locking mutators. Added by #764.
	Effect func(g *Game, item *StackItem, occurrence int) error

	// Cost is CR 702.172a's Spree: "As an additional cost to cast
	// this spell, pay the costs associated with those modes chosen
	// this way." Brace notation ("{1}{U}"), paid IF AND ONLY IF this
	// bullet is chosen, on top of the spell's own cost and every
	// OTHER chosen bullet's. Empty for an ordinary modal bullet —
	// every modal card before S45 leaves it unset and pays nothing
	// extra for choosing it.
	//
	// Mana only, on purpose: every printed Spree card (Three Steps
	// Ahead, Explosive Derailment, Insatiable Avarice, Caught in the
	// Crossfire and the rest of the cycle) prices its bullets in mana
	// alone. A card-shaped mode cost ("discard a card" per bullet)
	// would need the enumerator's cost-payment search widened to a
	// THIRD axis beside modes and targets, and the flat discard /
	// sacrifice wire lists extended to carry a per-mode slice —
	// neither of which any catalog card asks for yet. Left as a
	// string rather than an *AdditionalCost for the same reason: a
	// mostly-empty struct enforced-empty by a boot panic is worse
	// than the honest field, and swapping the type is the whole of
	// what the future PR would do. Added by ADR 0065's 2026-09-23
	// amendment.
	Cost string

	// Purpose is what this bullet does, as printed amounts (ADR 0126
	// §6): Farewell's "Exile all creatures" is a creature sweep, Izzet
	// Charm's third bullet draws two and discards two. Catalog data for
	// the view; the engine never reads it.
	Purpose Purpose

	// Pawprints is the number of pawprint symbols ({P}, CR 107.18)
	// printed in place of this mode's bullet: Season of Loss's
	// "{P}{P} — Draw a card for each creature that died under your
	// control this turn" is 2. Read only under a ModeSpec.Pawprints
	// budget (CR 700.2i); zero for every bullet-point mode. Catalog
	// data, never persisted: a stack item records the chosen indexes,
	// and the weight is read back off the card. Added by #4786.
	Pawprints int

	// Footprint is what this bullet does, step by step, in the vocabulary
	// the trigger-order independence check reads (ADR 0018's forty-sixth
	// amendment, #8381): the footprint of an untargeted bullet written
	// with effects.ModeSteps whose every step declares one, on a modal
	// triggered row whose own Effect is an empty effects.Do. The check
	// reads the chosen bullets' footprints in printed order (CR 608.2c),
	// as the item will resolve them. Nil means the check cannot describe
	// the bullet, and a batch whose item chose it keeps its prompt.
	//
	// ENGINE-OWNED, like TriggeredAbility.Footprint: the catalog registry
	// derives it as it files each definition (effects.classifyFootprint)
	// and overwrites whatever an option carried. Catalog data, never
	// persisted.
	Footprint []FootprintStep
}

// ModeSpec declares a modal spell's or ability's choice.
type ModeSpec struct {
	// Prompt is the header line — "Choose one", "Choose two".
	Prompt string

	Options []ModeOption

	// Min / Max bound the number of options chosen. "Choose one" is
	// 1 / 1; "choose one or both" is 1 / 2; "choose two" is 2 / 2;
	// "choose one or more" is 1 / len(Options); "choose up to one"
	// is 0 / 1.
	Min, Max int

	// Repeatable is CR 700.2d — "you may choose the same mode more
	// than once" (Mystic Confluence, Rootcast Apprenticeship). With
	// it set the announced list is a multiset and each occurrence
	// carries its own targets; without it, a repeated index is
	// ErrInvalidParam at announce, which is what every printed modal
	// card that does not say the words expects. Added by #764.
	Repeatable bool

	// ResolvesEveryMode declares that the spell's OnResolve performs every
	// chosen occurrence itself, in printed order, each from its own target
	// group (S10-10, far_out.go): a spell with text outside its bullets
	// that must run once (Thermal Flux's delayed draw, Bind to Secrecy's
	// spellbook draft). Such a spell is never resolved in per-mode passes.
	// Catalog data, never persisted.
	ResolvesEveryMode bool

	// CountIsX is "Choose X. You may choose the same mode more than
	// once." (#6125, Doomsday Confluence {X}{X}{B}): the number of modes
	// IS the spell's announced X (CR 601.2b announces both, CR 700.2d lets
	// a mode repeat), with no printed ceiling. Min and Max are both X at
	// announce (modeBoundsLocked); X = 0 chooses none. A spell's ModeSpec
	// only, always Repeatable; effects.Register refuses it elsewhere.
	CountIsX bool `json:",omitempty"`

	// RememberAs names each option for a card that remembers which one
	// was chosen (S82 GAP11 seam S11-10, #6479): The Battle of Dragon
	// Brothers' "choose Bolas or Ugin" is {"Bolas", "Ugin"}, and its back
	// face's chapters read the answer. As a triggered ability whose clause
	// declares it is put on the stack with one mode chosen (CR 700.2b),
	// that option's name is written to the source card's
	// Card.RememberedChoice, wherever the card is. Same length as Options,
	// or nil (every other mode clause). Catalog data, never persisted.
	RememberAs []string `json:",omitempty"`

	// RaisedMax / RaisedMin / RaiseMaxIf are a CONDITIONAL mode count
	// (#1590, #1655). While RaiseMaxIf holds, the upper bound is
	// RaisedMax instead of Max, and the lower bound is RaisedMin
	// instead of Min when RaisedMin is set. Three printed shapes:
	//
	//   - "If you control a commander as you cast this spell, you MAY
	//     choose both instead" (Jeska's Will, Flame of Anor): the
	//     maximum rises and Min stays, because one bullet is still a
	//     legal answer. OrUpToIf.
	//   - "If it was kicked, choose both instead" (Depth Defiler), "If
	//     there are four or more card types among cards in your
	//     graveyard, choose both instead" (Prophetic Titan): no "may",
	//     so the MINIMUM rises with it and one bullet is no longer an
	//     answer. InsteadIf, RaisedMin == RaisedMax.
	//   - "If this spell was kicked, choose any number instead"
	//     (Inscription of Ruin): the maximum becomes every bullet and
	//     Min stays. AnyNumberIf.
	//
	// Read through modeBoundsLocked / ModeBoundsForEffect and nowhere
	// else, at the moment the choice is MADE: CR 601.2b's announce for
	// a spell, CR 602.2b's activation, CR 603.3c's mode_pick for a
	// trigger. The answer is recorded in StackItem.Modes and is never
	// re-asked, so a commander that leaves after the announcement
	// changes nothing — "as you cast this spell" is a check, not a
	// duration. The view stamps the same answer per caster onto
	// ModeSpecView.Min / Max, and the bot's enumerator bounds its
	// selections by it, so the picker, the enumerator and the gate
	// cannot disagree.
	//
	// RaiseMaxIf is required with either raise and refused without
	// one; effects.Register panics on a RaisedMax that does not exceed
	// Max, and on a RaisedMin outside Min..RaisedMax. Added by ADR
	// 0065's 2026-09-27 amendment; RaisedMin by its 2026-09-28 one.
	//
	// RaiseMaxIf is a KEY, not a func (ADR 0041 phase 3, #1497): a
	// ModeSpec is reachable from Game through a trigger's paused
	// mode_pick frame, and the closure ratchet
	// (testdata/closure_fields.txt) allows no new func-typed route. The
	// predicate lives in a registry beside this file, registered once
	// at init by ModeCondition / ModeConditionOnAnnouncement, and the
	// spec carries only its name. The field keeps its #1590 name
	// although it now governs the minimum too.
	RaisedMax  int
	RaisedMin  int
	RaiseMaxIf ModeCountCondition

	// NotChosen is "choose one that hasn't been chosen [this turn]"
	// (ADR 0097, #1749): the options this OBJECT's ability has already
	// chosen are withheld from its later choices, for the rest of the
	// turn (ModeMemoryThisTurn) or for as long as the object exists
	// (ModeMemoryEver). The zero value is no restriction.
	//
	// Read through choosableModeOptionsLocked, the one filter every
	// mode path asks, with the ability's identity (ModeAbility); a
	// caller with no identity — a spell — excludes nothing.
	// effects.Register refuses it on a Repeatable spec (CR 700.2d
	// says the opposite) and on a spell's Spec.Modes (no spell prints
	// it, and a spell has no object to remember with). See
	// mode_memory.go.
	NotChosen ModeMemory

	// Escalate is CR 702.120a's "Escalate [cost]": "For each mode you
	// choose beyond the first as you cast this spell, you pay an
	// additional [cost]." Paid (len(modes) - 1) times, in the cast's
	// CR 601.2f cost plan beside the card's own additional cost, so
	// its mana joins the total (AddModeCostMana), its discards ride
	// discard_ids and its taps ride teamwork_ids, all validated by the
	// ONE validator and refused when the caster cannot pay (#2126).
	// Nil for every other modal card. Build it with effects.Escalate /
	// EscalateDiscard / EscalateTapCreature.
	Escalate *EscalateCost

	// AtRandom is CR 700.2's "choose one at random" (Summon: Magus
	// Sisters, #3399): the engine, not a player, picks the mode, as the
	// triggered ability is put on the stack (CR 603.3c) and before its
	// targets are chosen, so the picked bullet's own target clause is
	// what is asked afterwards. The pick is among the bullets that can
	// be taken (one with no legal target can't be chosen), drawn from
	// the keyed random stream so undo and restore replay it.
	//
	// A triggered ability only, with Min == Max == 1 and not
	// Repeatable: no printed activated ability or spell says it, and
	// effects.Register refuses the others. Build it with
	// effects.ChooseOneAtRandom.
	AtRandom bool

	// NotRandomIf is "choose one at random. If <condition>, you choose
	// one instead" (Typhoid Mary, Fractured): while it holds for the
	// ability's controller as the trigger is put on the stack, the pick
	// is theirs, an ordinary mode_pick prompt, and not the engine's.
	// Only with AtRandom (effects.Register refuses it alone). Like
	// RaiseMaxIf it is a registered KEY, not a func, so a ModeSpec
	// carries no closure route from Game.
	NotRandomIf ModeCountCondition

	// UpToCastX is "choose up to X —" where X is the X paid for the
	// spell that became the ability's source (The Ruinous Wrecking
	// Crew, #4617). CR 107.3m: "If an object's enters-the-battlefield
	// triggered ability … refers to X, and the spell that became that
	// object as it resolved had a value of X chosen for any of its
	// costs, the value of X for that ability is the same as the value
	// of X for that spell." The engine reads it off the entering
	// object's CastProvenance.X (Card.CastX), in modeBoundsLocked, as
	// the trigger is put on the stack (CR 603.3c), through
	// ModeCountQuery.X.
	//
	// The upper bound is that X, capped at the printed bullets because
	// no bullet may be chosen twice (CR 700.2d); Max holds the printed
	// ceiling, len(Options), so a reader that never asks
	// modeBoundsLocked still sees a bounded count. The lower bound
	// stays Min, which is 0. At X = 0, and for a permanent that was not
	// cast (a reanimated or blinked one, CR 107.3m's "that spell"), no
	// mode can be chosen, so the ability is removed with no prompt (CR
	// 700.2b, CR 603.3c).
	//
	// A triggered ability that watches only EventETB, never Repeatable,
	// raised, at random or "that hasn't been chosen": effects.Register
	// refuses every other owner and pairing, because CR 107.3m gives
	// only an enters trigger the spell's X. Build it with
	// effects.ChooseUpToX.
	UpToCastX bool

	// UpToCount is "choose up to X —" where X is a count of the board
	// read as the trigger is put on the stack (CR 603.3c): Bumi, King of
	// Three Trials' "the number of Lesson cards in your graveyard". A
	// registered key (RegisterModeCount, mode_up_to_count.go), never a
	// func, for the closure ratchet. Bounded and removed at zero exactly
	// as UpToCastX is; Max holds the printed ceiling, len(Options).
	// A triggered ability only, never beside another count:
	// effects.Register refuses the rest. Build it with
	// effects.ChooseUpToCount.
	UpToCount ModeUpToCount

	// Pawprints is CR 700.2i's budget: "Choose up to five {P} worth of
	// modes" is 5. "While casting such a spell, its controller can
	// choose any number of modes such that the total number of pawprint
	// symbols listed for the chosen modes is not greater than the
	// specified number." So a selection is bounded by the SUM of its
	// occurrences' ModeOption.Pawprints, each repeat counted again (CR
	// 700.2d), and not by how many bullets it has. Zero is a modal card
	// without pawprints.
	//
	// Max is still an upper bound on the count, because every pawprint
	// mode costs at least one {P}: effects.ChooseUpToPawprints sets it
	// to the budget, so a reader that asks only modeBoundsLocked never
	// offers more occurrences than could fit. The weight itself is
	// judged in validateModes (the announce gate) and by
	// WithinPawprints, which the enumerator and the view's picker ask.
	//
	// A spell's modes only (CR 700.2i: "Some modal spells"):
	// effects.Register refuses it on a trigger or an activated ability,
	// on a bullet with no pawprint, and beside a raised or random
	// count. Added by #4786, ADR 0065's 2026-11-02 amendment.
	Pawprints int

	// ExactTotal is "Choose any number of modes that total exactly 4"
	// (Pick Your Poison, S9-12): the budget in Pawprints is a total the
	// selection must reach, not only a ceiling, and each bullet's weight
	// is the number printed in brackets before it ("[2] Create a ...")
	// rather than a {P} count. The weights ride ModeOption.Pawprints, the
	// same field and sum (PawprintsOf), so the enumerator, the view and
	// the gate share one arithmetic; the gate refuses a selection that
	// totals less (TotalReached). A spell's modes only, built with
	// effects.ChooseTotalExactly. Catalog data, never persisted.
	ExactTotal bool `json:",omitempty"`

	// ChosenByOpponent is "An opponent chooses one —" (Fatal Lore,
	// Library of Lat-Nam, Misfortune; #5771, ADR 0065's 2026-11-19
	// amendment). CR 700.2e: "Some spells and abilities specify that a
	// player other than their controller chooses a mode for it. In that
	// case, the other player does so when the spell or ability's
	// controller normally would do so. If there is more than one other
	// player who could make such a choice, the spell or ability's
	// controller decides which of those players will make the choice."
	//
	// So the choice is made AS THE SPELL IS CAST (CR 601.2b), not on
	// resolution, and before its targets (CR 601.2c): Fatal Lore's
	// ruling says the opponent chooses the mode and the caster then
	// chooses the targets. The cast is parked before anything is paid
	// (opponent_mode.go), the shape "target … of an opponent's choice"
	// uses (opponent_target.go): the caster names which opponent when
	// more than one could choose, that opponent answers an ordinary
	// mode_pick, and the caster then picks the chosen bullet's targets.
	// The opponent is recorded on the item (StackItem.ModeChooser), the
	// "that player" of the bullets.
	//
	// A spell's Modes only, a plain one-of with no cost, count or
	// memory: effects.Register refuses the rest, because no printed card
	// has them. Build it with effects.OpponentChoosesOne.
	ChosenByOpponent bool
}

// PawprintsOf is the number of pawprint symbols a selection spends
// (CR 700.2i): the sum of each chosen occurrence's ModeOption.Pawprints,
// a repeated mode counted once per occurrence (CR 700.2d). An index
// outside the options counts nothing; validateModes refuses it anyway.
func PawprintsOf(ms *ModeSpec, modes []int) int {
	if ms == nil {
		return 0
	}
	n := 0
	for _, m := range modes {
		if m >= 0 && m < len(ms.Options) {
			n += ms.Options[m].Pawprints
		}
	}
	return n
}

// WithinPawprints reports whether `modes` fits the spec's pawprint
// budget (CR 700.2i). Always true for a spec with no budget, which is
// every modal card without pawprints.
func (ms *ModeSpec) WithinPawprints(modes []int) bool {
	return ms == nil || ms.Pawprints <= 0 || PawprintsOf(ms, modes) <= ms.Pawprints
}

// EscalateCost is the price of CR 702.120a's escalate: what ONE mode
// beyond the first costs. A plain struct of numbers and a string, not an
// AdditionalCost, on purpose: a ModeSpec is reachable from a stack
// item, and AdditionalCost's target-clause fields would add closure
// routes to the restore-point census for components an escalate cost
// can never carry.
type EscalateCost struct {
	// ManaCost is the mana owed per extra mode, brace notation.
	ManaCost string
	// DiscardCards is the cards discarded per extra mode.
	DiscardCards int
	// TapCreatures is the untapped creatures the caster controls that
	// are tapped per extra mode (Collective Effort), any power.
	TapCreatures int
	// Label is the clause as printed ("Escalate {G}").
	Label string
}

// Empty reports whether the cost demands nothing. Nil-safe.
func (e *EscalateCost) Empty() bool {
	return e == nil || (e.ManaCost == "" && e.DiscardCards == 0 && e.TapCreatures == 0)
}

// additional is the cost as one entry of the cast's payment plan.
func (e *EscalateCost) additional() AdditionalCost {
	return AdditionalCost{ManaCost: e.ManaCost, DiscardCards: e.DiscardCards, TapCreatures: e.TapCreatures, Label: e.Label}
}

// EscalateExtra is how many times the escalate cost is owed for the
// announced modes: one per mode beyond the first (CR 702.120a). Zero
// for a spec without escalate and for one mode or none.
func EscalateExtra(ms *ModeSpec, modes []int) int {
	if ms == nil || ms.Escalate == nil || len(modes) < 2 {
		return 0
	}
	return len(modes) - 1
}

// escalatePayments is the plan entries the escalate cost adds to one
// cast: EscalateExtra copies of the cost, index -2 so they fold into
// neither the optional-cost record nor the mandatory slot.
func escalatePayments(ms *ModeSpec, modes []int) []costPayment {
	n := EscalateExtra(ms, modes)
	if n == 0 {
		return nil
	}
	out := make([]costPayment, n)
	for i := range out {
		out[i] = costPayment{cost: ms.Escalate.additional(), index: -2}
	}
	return out
}

// ModeCountCondition names a registered "if <condition> as you cast
// this spell" predicate for a conditional mode count (#1590). The key
// is unexported, so the only way to hold a non-zero one is
// ModeCondition / ModeConditionOnAnnouncement, which is what makes a
// func literal on a ModeSpec a compile error.
type ModeCountCondition struct{ key string }

// Key is the condition's registry key.
func (c ModeCountCondition) Key() string { return c.key }

// IsZero reports whether no condition is named.
func (c ModeCountCondition) IsZero() bool { return c.key == "" }

// ModeCountQuery is what a conditional mode count's predicate is
// asked about (#1655): who is choosing, and what was announced WITH
// the choice. CR 601.2b announces the modes and the optional
// additional costs in one step — "announce … whether they will pay
// optional costs" — so "if this spell was kicked, choose any number
// instead" is answerable at the same moment as "if you control a
// commander".
type ModeCountQuery struct {
	// Chooser is the player choosing the modes — "you".
	Chooser uuid.UUID

	// OracleID is the catalog key of the card whose OptionalCosts
	// slice is the index space OptionalCosts names. Empty when no
	// optional cost can have been announced.
	OracleID string

	// OptionalCosts are the optional additional costs announced for
	// the object whose modes are being chosen, as positions in the
	// card's OptionalCosts (ADR 0073): CastSpellParams.OptionalCosts
	// for a spell being cast, the spell's PaidCost.OptionalCosts for
	// a "when you cast this spell" trigger (Depth Defiler), and the
	// permanent's CastProvenance for an ability of a permanent that
	// entered kicked.
	OptionalCosts []int

	// X is the value of X the choice reads, for a ModeSpec.UpToCastX
	// count (#4617): the X paid for the spell that became the source,
	// which CR 107.3m hands to that object's enters trigger. Set only
	// by the trigger's mode_pick (queueModePickLocked), and zero
	// everywhere else, which is also CR 107.3m's "the value of X for
	// that permanent is 0" for any other ability of it.
	X int

	// ExtraModes raises the upper bound by this many (CastPermission.
	// ExtraModes, Your Wish Is My Command's "you may choose an additional
	// mode"), capped at the bullets unless they may repeat (CR 700.2d).
	// An unbounded count stays unbounded. Zero for every other choice.
	ExtraModes int

	// ChosenByOpponent marks the choice an opponent makes for the
	// caster's spell (CR 700.2e, opponent_mode.go): the caster is not
	// choosing, so Far Out's "you may choose one or more modes" does not
	// apply to it (S10-10, far_out.go).
	ChosenByOpponent bool
}

// OptionalCostTimes counts how many times the optional cost keyed
// `key` was announced — OptionalCostTimesPaid without needing a Card.
func (q ModeCountQuery) OptionalCostTimes(key string) int {
	return optionalCostTimesFor(q.OracleID, q.OptionalCosts, key)
}

// Kicked is CR 702.33's "if it was kicked": kicker or multikicker
// announced at least once.
func (q ModeCountQuery) Kicked() bool {
	return q.OptionalCostTimes(KickerKey)+q.OptionalCostTimes(MultikickerKey) > 0
}

var modeCountConditions = struct {
	sync.RWMutex
	byKey map[string]func(g *Game, q ModeCountQuery) bool
}{byKey: map[string]func(g *Game, q ModeCountQuery) bool{}}

// ModeCondition registers a conditional-mode-count predicate over the
// board under `key` and returns its name — "if you control a
// commander". Call it once, from a package-level var in the file that
// uses it. Panics on an empty key, a nil predicate or a duplicate,
// each of which is a card-file bug that would otherwise ship a mode
// count that never rises.
//
// The predicate is read-only and runs under g.mu, so it must not call
// a public locking accessor; `chooser` is the player choosing the
// modes — "you" in "if you control a commander".
func ModeCondition(key string, fn func(g *Game, chooser uuid.UUID) bool) ModeCountCondition {
	if fn == nil {
		return ModeConditionOnAnnouncement(key, nil)
	}
	return ModeConditionOnAnnouncement(key, func(g *Game, q ModeCountQuery) bool { return fn(g, q.Chooser) })
}

// ModeConditionOnAnnouncement registers a predicate that may also read
// what was announced with the choice — "if this spell was kicked"
// (#1655). Same contract and same panics as ModeCondition.
func ModeConditionOnAnnouncement(key string, fn func(g *Game, q ModeCountQuery) bool) ModeCountCondition {
	if key == "" {
		panic("game: ModeCondition with an empty key")
	}
	if fn == nil {
		panic(fmt.Sprintf("game: mode condition %q has no predicate", key))
	}
	modeCountConditions.Lock()
	defer modeCountConditions.Unlock()
	if _, dup := modeCountConditions.byKey[key]; dup {
		panic(fmt.Sprintf("game: mode condition %q registered twice", key))
	}
	modeCountConditions.byKey[key] = fn
	return ModeCountCondition{key: key}
}

// holds evaluates the named condition. An unknown or zero key holds
// for nobody — the printed bound, the weaker reading.
func (c ModeCountCondition) holds(g *Game, q ModeCountQuery) bool {
	if c.key == "" {
		return false
	}
	modeCountConditions.RLock()
	fn, ok := modeCountConditions.byKey[c.key]
	modeCountConditions.RUnlock()
	return ok && fn(g, q)
}

// OrUpToIf declares the "you MAY choose N instead" count on a spec
// built by one of the catalog constructors — "choose one; if you
// control a commander as you cast this spell, you may choose both
// instead" is ChooseOne(…).OrUpToIf(2, effects.YouControlACommander).
// Mutates and returns the spec so a card file reads like its oracle
// text, the way TargetSpec.WithCount does.
func (ms *ModeSpec) OrUpToIf(n int, cond ModeCountCondition) *ModeSpec {
	ms.RaisedMax, ms.RaiseMaxIf = n, cond
	return ms
}

// InsteadIf declares the "choose N instead" count with no "may" —
// "If it was kicked, choose both instead" is
// ChooseOne(…).InsteadIf(2, effects.WasKicked). The minimum rises
// with the maximum, so one bullet is no longer an answer (#1655).
func (ms *ModeSpec) InsteadIf(n int, cond ModeCountCondition) *ModeSpec {
	ms.RaisedMax, ms.RaisedMin, ms.RaiseMaxIf = n, n, cond
	return ms
}

// ChosenByYouInsteadIf declares "If <condition>, you choose one instead"
// on a spec built by effects.ChooseOneAtRandom: while the condition
// holds as the trigger is put on the stack, its controller picks the
// mode (NotRandomIf).
func (ms *ModeSpec) ChosenByYouInsteadIf(cond ModeCountCondition) *ModeSpec {
	ms.NotRandomIf = cond
	return ms
}

// AnyNumberIf declares "choose any number instead" / "choose one or
// more instead": the maximum becomes every printed bullet and the
// minimum stays (#1655).
func (ms *ModeSpec) AnyNumberIf(cond ModeCountCondition) *ModeSpec {
	ms.RaisedMax, ms.RaiseMaxIf = len(ms.Options), cond
	return ms
}

// modeBoundsLocked is the lower and upper bound on how many options
// may be picked from `ms` for the choice `q` describes: the raised
// bounds while the spec's condition holds, Min / Max otherwise
// (#1590, #1655). A hi of 0 still means unbounded, as Max always has,
// with one exception: an UpToCastX spec's hi is q.X capped at its
// bullets (#4617), and a 0 there means no mode can be chosen.
// queueModePickLocked, its one reader, removes the ability on it
// (CR 700.2b) before any 0 could be taken for "unbounded".
//
// Caller must hold g.mu.
func (g *Game) modeBoundsLocked(ms *ModeSpec, q ModeCountQuery) (lo, hi int) {
	if ms == nil {
		return 0, 0
	}
	lo, hi = g.modeBoundsBeforeExtraLocked(ms, q)
	// S10-10: Far Out widens the count to "one or more" (far_out.go).
	lo, hi = g.farOutBoundsLocked(ms, q, lo, hi)
	if q.ExtraModes > 0 && hi > 0 {
		hi += q.ExtraModes
		if !ms.Repeatable && hi > len(ms.Options) {
			hi = len(ms.Options)
		}
	}
	return lo, hi
}

// modeBoundsBeforeExtraLocked is modeBoundsLocked before
// ModeCountQuery.ExtraModes.
//
// Caller must hold g.mu.
func (g *Game) modeBoundsBeforeExtraLocked(ms *ModeSpec, q ModeCountQuery) (lo, hi int) {
	if ms.CountIsX {
		// #6125: "Choose X" — exactly the announced X, uncapped, since
		// the modes may repeat (CR 700.2d).
		return max(q.X, 0), max(q.X, 0)
	}
	if ms.upToX() {
		// CR 107.3m for a cast X, CR 603.3c for a counted one (both
		// set q.X in queueModePickLocked); CR 700.2d caps it at the
		// printed bullets.
		return ms.Min, min(max(q.X, 0), len(ms.Options))
	}
	if ms.RaisedMax > ms.Max && ms.RaiseMaxIf.holds(g, q) {
		return max(ms.Min, ms.RaisedMin), ms.RaisedMax
	}
	return ms.Min, ms.Max
}

// ModeBoundsForEffect is modeBoundsLocked on the *ForEffect surface,
// for the callers already under g.mu that must quote the same bounds
// the announce gate enforces — the bot's move enumerator and the
// protocol projection (#1590, #1655).
func (g *Game) ModeBoundsForEffect(ms *ModeSpec, q ModeCountQuery) (lo, hi int) {
	return g.modeBoundsLocked(ms, q)
}

// modeQueryForSourceLocked is the ModeCountQuery for a choice made on
// behalf of `source` — a trigger's mode_pick or an activated ability.
// The optional costs are the source's own announcement: the spell's
// PaidCost while it is on the stack (a "when you cast this spell"
// trigger — Depth Defiler), the permanent's CastProvenance once it has
// entered (#1655).
//
// Caller must hold g.mu.
func (g *Game) modeQueryForSourceLocked(source Card, chooser uuid.UUID) ModeCountQuery {
	q := ModeCountQuery{Chooser: chooser, OracleID: CatalogKey(source)}
	if item, ok := g.StackMeta[source.InstanceID]; ok && item != nil && item.Kind == StackItemSpell {
		q.OptionalCosts = item.Paid.OptionalCosts
		return q
	}
	q.OptionalCosts = source.Provenance.OptionalCosts
	return q
}

// ModeQueryForSourceForEffect is modeQueryForSourceLocked on the
// *ForEffect surface, for the enumerator's and the view's
// activated-ability rows, which must ask the question the activation
// gate asks.
func (g *Game) ModeQueryForSourceForEffect(source Card, chooser uuid.UUID) ModeCountQuery {
	return g.modeQueryForSourceLocked(source, chooser)
}

// CatalogModeSpec is the catalog hook the effects package wires at
// init. Nil, or a nil return, means the card isn't modal.
var CatalogModeSpec func(oracleID string) *ModeSpec

// ModeSpecFor returns the structured modes for a card, or nil.
func ModeSpecFor(oracleID string) *ModeSpec {
	if CatalogModeSpec == nil || oracleID == "" {
		return nil
	}
	return CatalogModeSpec(oracleID)
}

// validateModes is the announce-time gate for a modal announcement:
// every index must name an option, none may repeat unless the spec
// is Repeatable (CR 700.2d), and the count must fall within
// lo..hi, the bounds modeBoundsLocked quoted for this announcement
// (#1590, #1655 — the spec's own Min / Max unless a conditional mode
// count raised them). A nil spec (non-catalog card, or a catalog card that
// isn't modal) keeps the S13.1 free-form behaviour: any indexes the
// client sends are recorded for opponents to see and players resolve
// by hand.
func validateModes(spec *ModeSpec, lo, hi int, modes []int) error {
	if spec == nil {
		return nil
	}
	seen := make(map[int]bool, len(modes))
	for _, m := range modes {
		if m < 0 || m >= len(spec.Options) {
			return ErrInvalidParam
		}
		if seen[m] && !spec.Repeatable {
			return ErrInvalidParam
		}
		seen[m] = true
	}
	if len(modes) < lo || (hi > 0 && len(modes) > hi) {
		return ErrInvalidParam
	}
	// #6125: "Choose X" is exactly X, and X = 0 is a real bound of none
	// rather than the open count a zero Max means elsewhere.
	if spec.CountIsX && len(modes) != hi {
		return ErrInvalidParam
	}
	// CR 700.2i (#4786): a pawprint spell is bounded by the {P} its
	// chosen modes spend, not only by how many there are.
	if !spec.WithinPawprints(modes) {
		return ErrInvalidParam
	}
	// S9-12: "that total exactly 4" — a short total is refused too.
	if !spec.TotalReached(modes) {
		return ErrInvalidParam
	}
	return nil
}

// TotalReached reports whether `modes` reaches an ExactTotal spec's
// total (Pick Your Poison's "total exactly 4"). Always true for any other
// spec, so a caller may ask it of every selection.
func (ms *ModeSpec) TotalReached(modes []int) bool {
	return ms == nil || !ms.ExactTotal || PawprintsOf(ms, modes) == ms.Pawprints
}

// ModeCount is how many times option i was chosen (CR 700.2d).
func ModeCount(modes []int, i int) int {
	n := 0
	for _, m := range modes {
		if m == i {
			n++
		}
	}
	return n
}

// castClauseSources is the (card-level spec, mode spec) pair that
// governs a cast of this card. Exactly one is non-nil for a catalog
// card that targets: effects.Register refuses a card declaring both,
// and the modal path derives its clause list per chosen occurrence
// through AnnouncedClauses.
func castClauseSources(oracleID string) (*TargetSpec, *ModeSpec) {
	if spec := TargetSpecFor(oracleID); spec != nil {
		return spec, nil
	}
	return nil, ModeSpecFor(oracleID)
}

// castTargetSpecForItem is the clause list a SPELL item on the stack
// was announced under, for the callers that still want one spec
// rather than the step list: the CR 707.10 copy re-target's fallback
// when the copied item carries no clause list of its own (#2622 walks
// every step; see copyStepsFor) and the S22 alternative-cost rewrite.
//
// For a modal item it returns the first chosen option that targets,
// which is what the copy path did before per-mode targets existed.
func castTargetSpecForItem(oracleID string, item *StackItem) *TargetSpec {
	if item == nil {
		return TargetSpecFor(oracleID)
	}
	spec, ms := castClauseSources(oracleID)
	if spec == nil && ms != nil {
		for _, m := range item.Modes {
			if m >= 0 && m < len(ms.Options) && ms.Options[m].Targets != nil {
				spec = ms.Options[m].Targets
				break
			}
		}
	}
	alt := AlternativeCostByKey(oracleID, item.AltCost)
	if alt == nil {
		// S11-03: a perpetually gained mutate is no printed offer.
		alt = grantedMutateOffer(item.AltCost)
	}
	spec = TargetSpecUnderAlternativeCost(spec, alt)
	// ADR 0089 §3: the same rewrite the announce path applied, so a
	// restored or copied promised Long River's Pull is still judged
	// under "target spell".
	return TargetSpecUnderOptionalCosts(spec, OptionalCostsFor(oracleID), item.Paid.OptionalCosts)
}

// PrintedModeOrder is the order a modal spell or ability's chosen
// modes are carried out: the occurrence indexes of `modes`, sorted by
// option (the order the modes are WRITTEN on the card) with repeats of
// one option keeping their announce order (CR 608.2c, CR 700.2d). The
// stored StackItem.Modes stays in announce order, because an
// occurrence's index is what pairs it with its target group
// (TargetRef.Mode); only the order the bodies RUN in is printed order.
// The owner decided this on 2026-09-30 (#1653, ADR 0065 §3 amendment).
func PrintedModeOrder(modes []int) []int {
	occs := make([]int, len(modes))
	for i := range occs {
		occs[i] = i
	}
	sort.SliceStable(occs, func(a, b int) bool { return modes[occs[a]] < modes[occs[b]] })
	return occs
}

// runChosenModeEffectsLocked runs each chosen bullet's ModeOption
// Effect in PRINTED order, once per occurrence (CR 608.2c, and CR
// 700.2d for a repeated mode), whatever order the modes were announced
// in. A nil Effect means the card resolves its modes inside its own
// OnResolve instead, which is the older and still-supported shape.
//
// A bullet that leaves a prompt open holds the bullets after it until
// the prompt is answered (#2789, mode_walk.go).
//
// Caller must hold g.mu in write mode.
//
// `key` is the catalog key a spell's `ms` was read from, kept with a
// parked walk so a restore reads the same bullets; empty for an ability.
func (g *Game) runChosenModeEffectsLocked(item *StackItem, ms *ModeSpec, key string) {
	if item == nil || ms == nil {
		return
	}
	g.runModeOccurrencesLocked(item, ms, key, PrintedModeOrder(item.Modes))
}

// choosableModeOptionsLocked lists the option indexes a chooser may
// pick right now: every option, minus those the ability `ab` has
// already chosen under the spec's NotChosen restriction (ADR 0097),
// minus those whose clause list cannot be filled from the current
// board (CR 603.3d — an option with no legal target is not on offer).
// `src` names the spell or ability doing the choosing, because whether
// a clause is fillable depends on the source under CR 702.16b as well
// as on the chooser (#662). `ab` is the zero ModeAbility for a spell,
// which excludes nothing.
//
// The used modes are dropped FIRST, so the harvest check, the
// mode_pick prompt, the activation gate, the enumerator and the view
// all see an exhausted ability the same way.
//
// Caller must hold g.mu.
func (g *Game) choosableModeOptionsLocked(src TargetSource, ms *ModeSpec, ab ModeAbility) []int {
	if ms == nil {
		return nil
	}
	used := g.modesChosenLocked(ms, ab)
	out := make([]int, 0, len(ms.Options))
	for i, o := range ms.Options {
		if slices.Contains(used, i) {
			continue
		}
		if o.Targets != nil && g.anyClauseUnfillableLocked(src, AnnouncedClauses(o.Targets, nil, nil)) {
			continue
		}
		out = append(out, i)
	}
	return out
}

// ModeLabels is the oracle bullet of each chosen mode of this item,
// in the order they will be carried out (printed order, CR 608.2c) and
// with repeats — what the stack overlay shows instead of a row of
// indexes. Empty for a non-modal item and for
// one whose ModeSpec could not be re-derived after a restore.
func (s *StackItem) ModeLabels() []string {
	if s == nil || s.modeSpec == nil || len(s.Modes) == 0 {
		return nil
	}
	out := make([]string, 0, len(s.Modes))
	for _, occ := range PrintedModeOrder(s.Modes) {
		m := s.Modes[occ]
		if m < 0 || m >= len(s.modeSpec.Options) {
			continue
		}
		out = append(out, s.modeSpec.Options[m].Label)
	}
	return out
}

// ModePurposes is the declared purpose of each chosen mode of this item,
// one per entry of Modes and in its order, which is the order a target's
// Mode counts in (ModeLabels is in printed order). The zero Purpose where a
// mode declares none. Nil where ModeLabels is.
func (s *StackItem) ModePurposes() []Purpose {
	if s == nil || s.modeSpec == nil || len(s.Modes) == 0 {
		return nil
	}
	out := make([]Purpose, len(s.Modes))
	for i, m := range s.Modes {
		if m >= 0 && m < len(s.modeSpec.Options) {
			out[i] = s.modeSpec.Options[m].Purpose
		}
	}
	return out
}

// SetModeSpecForTest gives a hand-built stack item the ModeSpec its
// announcement would have carried, so a test outside this package can
// read ModeLabels (#7918).
func (s *StackItem) SetModeSpecForTest(ms *ModeSpec) { s.modeSpec = ms }

// ChoosableModeOptionsForEffect is choosableModeOptionsLocked on the
// *ForEffect surface: which of a ModeSpec's options the spell or
// ability `src` could take right now, for callers already under g.mu
// — the bot's move enumerator and the protocol projection. `ab` names
// the ability whose "hasn't been chosen" memory applies; the zero
// value (a spell) excludes nothing.
func (g *Game) ChoosableModeOptionsForEffect(src TargetSource, ms *ModeSpec, ab ModeAbility) []int {
	return g.choosableModeOptionsLocked(src, ms, ab)
}

// EnoughChoosableModes reports whether `n` takeable options can fill a
// selection of Min. A Repeatable spec (CR 700.2d) needs only ONE — it
// may take the same bullet Min times, which is the whole point of
// Mystic Confluence's "choose three, you may choose the same mode
// more than once" with two of its bullets unfillable.
func EnoughChoosableModes(n int, ms *ModeSpec) bool {
	if ms == nil || n == 0 {
		return false
	}
	if ms.Repeatable {
		return true
	}
	return n >= ms.Min
}

// EscalatePayableExtraForEffect is the most modes beyond the first
// `playerID` could pay escalate's non-mana half for right now (CR
// 702.120a): the cards in hand other than the spell itself divided by
// the discards per mode, the untapped creatures divided by the taps per
// mode, whichever is smaller, capped at one fewer than the spell's most
// modes. Mana is deliberately not asked — CR 601.2g lets the caster
// activate mana abilities after announcing, the posture
// AdditionalCostBranchPayableLocked takes. -1 for a spec without
// escalate.
//
// ONE function, read by the view's `modes.escalate.max_extra` and
// matched by what the bot enumerator and CastSpell enforce, so no mode
// count is offered that cannot be paid (#2126).
//
// Caller must hold g.mu (read or write).
func (g *Game) EscalatePayableExtraForEffect(playerID, castID uuid.UUID, ms *ModeSpec) int {
	if ms == nil || ms.Escalate == nil {
		return -1
	}
	best := max(min(ms.Max, len(ms.Options))-1, 0)
	e := ms.Escalate
	if e.DiscardCards > 0 {
		p := g.playerByIDLocked(playerID)
		if p == nil {
			return 0
		}
		n := 0
		for _, c := range p.Hand.Cards {
			if c.InstanceID != castID {
				n++
			}
		}
		best = min(best, n/e.DiscardCards)
	}
	if e.TapCreatures > 0 {
		best = min(best, len(g.TapCreaturesOptionsForEffect(playerID))/e.TapCreatures)
	}
	return best
}

// AddModeCostMana is CR 702.172a's Spree, the mana half: the sum of
// every CHOSEN mode's own Cost, added into `cost` at CR 601.2f beside
// AdditionalCostMana (ADR 0073 §3) — the same point in the
// precedence and the same reason. Thalia taxes a Spree spell once for
// the whole announced total, and the cast path, the bot enumerator
// and the auto-tap preview must price one mode selection identically
// (#544), so there is exactly one walk of this arithmetic.
//
// A nil ModeSpec, or one where no chosen option carries a Cost,
// changes nothing — every modal card that predates S45 reprices to
// the exact number it always did.
//
// `modes` is a MULTISET in announce order (CR 700.2d): a repeated
// option pays its Cost once per occurrence, which is correct by
// construction since the loop walks the multiset rather than a set of
// distinct indices.
func AddModeCostMana(cost ParsedCost, ms *ModeSpec, modes []int) (ParsedCost, error) {
	if ms == nil {
		return cost, nil
	}
	// CR 702.120a: escalate's mana, once per mode beyond the first.
	if n := EscalateExtra(ms, modes); n > 0 && ms.Escalate.ManaCost != "" {
		add, err := ParseCost(ms.Escalate.ManaCost)
		if err != nil {
			return cost, fmt.Errorf("%w for %s: %w", ErrUnparseableCost, ms.Escalate.Label, err)
		}
		for range n {
			cost.Generic += add.Generic
			cost.Required = append(cost.Required, add.Required...)
			cost.XSlots += add.XSlots
			cost.HasPhyrexian = cost.HasPhyrexian || add.HasPhyrexian
			cost.HasSnow = cost.HasSnow || add.HasSnow
		}
	}
	for _, m := range modes {
		if m < 0 || m >= len(ms.Options) || ms.Options[m].Cost == "" {
			continue
		}
		add, err := ParseCost(ms.Options[m].Cost)
		if err != nil {
			return cost, fmt.Errorf("%w for %s: %w", ErrUnparseableCost, ms.Options[m].Label, err)
		}
		cost.Generic += add.Generic
		cost.Required = append(cost.Required, add.Required...)
		cost.XSlots += add.XSlots
		cost.HasPhyrexian = cost.HasPhyrexian || add.HasPhyrexian
		cost.HasSnow = cost.HasSnow || add.HasSnow
	}
	return cost, nil
}
