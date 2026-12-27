package game

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// mana_spend_rider.go — #1547, ADR 0040 amendment 2026-09-24: mana that
// does something WHEN IT IS SPENT.
//
//	Cavern of Souls        "…and that spell can't be countered."
//	Hall of the Bandit Lord "If that mana is spent on a creature spell,
//	                        it gains haste."
//	Pyromancer's Goggles   "When that mana is spent to cast a red
//	                        instant or sorcery spell, copy that spell…"
//	Biophagus              "If this mana is spent to cast a creature
//	                        spell, that creature enters with an
//	                        additional +1/+1 counter on it."
//
// Every one of these is a fact about ONE mana's journey: made by this
// source, then spent on that spell. The pool already carried the first
// half — a ManaToken knows its Source (S15), its spend restrictions
// (#352) and what the source was (#1212) — and #761 made the second half
// a record: StackItem.Paid.Mana is the tokens that actually paid. What
// was missing was a way for the token to CARRY an instruction from the
// first moment to the second.
//
// # A rider is DATA on the token
//
// The same argument ADR 0040 §2 made for restrictions, for the same three
// reasons: a token with a rider sits in a pool across an undo boundary,
// rides the snapshot to disk, and is read back after the source that made
// it has gone. So ManaSpendRider is a kind, a filter in the restriction
// vocabulary, and a few plain fields. The one part that has to be code —
// what a "when that mana is spent" TRIGGER does — is named by a string
// key into a process-lifetime registry the catalog fills at init, exactly
// as a catalog hook is named by an oracle ID. The key survives the
// snapshot; the closure is rebuilt by the new binary.
//
// # It fires at the ONE place a payment becomes a stack object
//
// A rider fires when the token that carries it is spent paying for a
// spell (castSpellLocked) or an activated ability (activateAbilityLocked)
// and its filter admits the object — both sites call
// applyManaSpendRidersLocked right after the item is registered, with the
// SAME spend context the payment itself was solved under. Manual payment
// and the auto-tapper arrive here identically, because the auto-tapper
// only ever puts mana in the pool: a funded pool is spent in either
// payment mode, and the tokens it mints carry the ability's riders
// through the same produceManaLocked body.
//
// Firing stamps Applied on the rider's copy in item.Paid.Mana. That copy
// is the record every reader consults:
//
//   - "can't be countered" — spellCantBeCounteredLocked, the one gate
//     every counter verb asks (#1318's exit primitive sits behind it).
//   - "enters with an additional counter" — applyCastEntryCountersLocked,
//     the one seeding site of the entry event.
//   - "gains haste" — the layer gather below, reading the permanent's
//     Card.Provenance.Mana, which is item.Paid.Mana carried across the
//     entry (CR 400.7d, #1212).
//
// A trigger rider is the one kind that ACTS at the spend: it goes on the
// PendingTriggers queue there, and runStateChecksLocked at the end of the
// cast places it above the spell — CR 603.3, the next time a player would
// receive priority, which is right after CR 601.2i finishes the cast.
//
// # What does NOT fire a rider, deliberately
//
//   - Mana that never entered the pool. A waived payment (an
//     insufficient permissive pool, ForceCast) still spends the share
//     of the cost the pool can pay (#3844), and those tokens' riders
//     fire like any other's; the share paid on paper carried no
//     token, so it has nothing to ride.
//   - A mana ability's own mana cost (a Signet's {1}). There is no stack
//     object to carry an uncounterable flag or to be copied, and no
//     printed rider asks about one.
//   - A pay-unless / ward-style tax (payCostLocked). It spends under the
//     zero context, which no filter admits.
//   - A COPY of a spell. CR 707.10: the copy was not cast, so no mana was
//     spent on it; copiedPaidCost carries no tokens. A Goggles copy is not
//     uncounterable and does not trigger the Goggles again.

// ManaRiderKind names what a rider does once it fires.
type ManaRiderKind string

const (
	// ManaRiderCantBeCountered — "that spell can't be countered"
	// (Cavern of Souls, Delighted Halfling, Boseiju, Who Shelters All).
	// A property of the stack item, read by spellCantBeCounteredLocked.
	// Meaningful on a spell only.
	ManaRiderCantBeCountered ManaRiderKind = "cant_be_countered"

	// ManaRiderHaste — "it gains haste" (Hall of the Bandit Lord): the
	// permanent the spell becomes has haste for as long as it remains
	// that object. Read off Card.Provenance by the layer gather.
	ManaRiderHaste ManaRiderKind = "haste"

	// ManaRiderEntersWithCounters — "that creature enters with an
	// additional +1/+1 counter on it" (Biophagus). CounterKind and
	// Counters say which and how many; seeded onto the entry event with
	// the card's own CR 614.1c clauses, so Doubling Season sees them.
	ManaRiderEntersWithCounters ManaRiderKind = "enters_with_counters"

	// ManaRiderTrigger — "when that mana is spent to cast …, <effect>"
	// (Pyromancer's Goggles, Scaled Nurturer, Path of Ancestry). A
	// triggered ability (CR 603.2) whose effect is registered under
	// Trigger.
	ManaRiderTrigger ManaRiderKind = "trigger"

	// ManaRiderSpellGains — "if that mana is spent on a creature spell,
	// it gains haste until end of turn" (Generator Servant, Carnelian
	// Orb of Dragonkind), and "it gains riot" (Domri, Chaos Bringer).
	// ADR 0109 §11 decision 3: unlike ManaRiderHaste, which is read off
	// the permanent's provenance for as long as it is that object, this
	// one ACTS at the spend. It gives the SPELL the keywords in
	// Keywords — an ability-adding effect on the spell (CR 613.1f),
	// written as a ScopedEffect pinned to it through
	// GrantKeywordsToSpellForEffect — lasting until end of turn when
	// UntilEndOfTurn is set and indefinitely otherwise. A permanent
	// spell hands the record to the permanent it becomes (CR 400.7a),
	// duration and all. Meaningful on a spell only.
	ManaRiderSpellGains ManaRiderKind = "spell_gains"

	// ManaRiderKeepUntilEndOfTurn — "until end of turn, you don't lose
	// this mana as steps and phases end" (Karn, Legacy Reforged;
	// Savage Ventmaw). A MARK, not a spend instruction: it never fires
	// and is read by the step-boundary sweep (mana_keep.go, #2166). It
	// rides the rider slot because every route mana takes into a pool —
	// a mana ability, an effect's AddMana, a colour pick, the snapshot —
	// already carries riders, so the mark needs no second set of plumbing.
	ManaRiderKeepUntilEndOfTurn ManaRiderKind = "keep_until_eot"

	// ManaRiderKeepUntilEndOfCombat — "this mana lasts until end of
	// combat" (firebending, #3172). The same kind of MARK as
	// the one above, read by the same sweep: the token is kept across
	// every step boundary that lands inside the combat phase and is an
	// ordinary token at the first boundary outside it (the postcombat
	// main phase, or the next turn if combat was skipped).
	ManaRiderKeepUntilEndOfCombat ManaRiderKind = "keep_until_eoc"
)

// KnownManaRiderKind reports whether this binary reads a rider of
// `kind`. A token in a pool, a pick, a stack item's payment record or a
// permanent's provenance naming any other kind was written by a newer
// binary, and restore refuses it (ErrUnknownEffectKey) rather than
// spending the mana as if the rider were not there.
func KnownManaRiderKind(kind ManaRiderKind) bool {
	switch kind {
	case ManaRiderCantBeCountered, ManaRiderHaste, ManaRiderEntersWithCounters,
		ManaRiderTrigger, ManaRiderSpellGains, ManaRiderKeepUntilEndOfTurn, ManaRiderKeepUntilEndOfCombat:
		return true
	}
	return false
}

// ManaSpendRider is one "when this mana is spent" instruction riding on a
// ManaToken. Pure data: see the file comment.
type ManaSpendRider struct {
	Kind ManaRiderKind `json:"kind"`

	// When is the spend filter, in the restriction vocabulary
	// (mana_restriction.go) and matched by the same ManaSpendContext
	// method: every tag must hold. Empty admits any spend. An unknown tag
	// admits nothing — a rider that cannot say what it applies to does
	// not fire, which is the weaker direction.
	//
	// Distinct from ManaToken.Restrictions, which decide whether the
	// token may pay AT ALL. Hall of the Bandit Lord's {C} pays for
	// anything and hastes only a creature; Cavern's coloured mana pays
	// only for a creature of the chosen type, and every such spell is
	// uncounterable.
	When []string `json:"when,omitempty"`

	// CounterKind and Counters are ManaRiderEntersWithCounters' payload.
	CounterKind string `json:"counterKind,omitempty"`
	Counters    int    `json:"counters,omitempty"`

	// Count, when set, is the registry key (RegisterManaRiderCount) of
	// a ManaRiderEntersWithCounters rider whose number is not printed
	// but counted as the creature enters — Opal Palace's "a number of
	// additional +1/+1 counters on it equal to the number of times it's
	// been cast from the command zone this game" (ADR 0109 §11
	// decision 5). Counters is then unused. The key rides the token and
	// the snapshot; the function is rebuilt by the binary, exactly as a
	// trigger rider's is.
	Count string `json:"count,omitempty"`

	// Keywords and UntilEndOfTurn are ManaRiderSpellGains' payload:
	// what the spell gains, and for how long.
	Keywords       []string `json:"keywords,omitempty"`
	UntilEndOfTurn bool     `json:"untilEndOfTurn,omitempty"`
	// UntilYourNextTurn is the other printed duration of a
	// ManaRiderSpellGains grant: "it gains hexproof until your next
	// turn" (Jade Orb of Dragonkind, #6088), "your" being the player who
	// cast the spell with the mana (CR 611.2b). Additive within the
	// snapshot version (#522).
	UntilYourNextTurn bool `json:"untilYourNextTurn,omitempty"`
	// SetBasePT is the other payload of a ManaRiderSpellGains rider:
	// "creature spells you spend this mana to cast have their base power
	// and toughness become 4/3" (Andrios, Roaming Explorer, #6479). A
	// layer 7b effect on the spell (CR 613.4b) that the permanent keeps
	// (CR 400.7a). BasePower and BaseToughness are its numbers; it
	// composes with Keywords and the durations above. Additive within the
	// snapshot version (#522).
	SetBasePT     bool `json:"setBasePT,omitempty"`
	BasePower     int  `json:"basePower,omitempty"`
	BaseToughness int  `json:"baseToughness,omitempty"`

	// Trigger is ManaRiderTrigger's registry key (RegisterManaSpendTrigger).
	Trigger string `json:"trigger,omitempty"`

	// Production identifies the ONE production that minted the token —
	// every token one call to produceManaLocked puts in the pool shares
	// it. "When THAT mana is spent" is a statement about the mana one
	// activation made: a Mana Reflection that doubles a Goggles' {R} is
	// still one Goggles activation and still one copy, and a Biophagus
	// {G} doubled is still one extra counter. So riders are deduplicated
	// on it when they fire. Stamped by produceManaLocked; zero on a
	// declaration.
	Production uuid.UUID `json:"production,omitempty"`

	// Applied is set on the copy in StackItem.Paid.Mana when the filter
	// admitted the object the token paid for. It is the record the
	// readers consult; a rider that rode a token onto an object outside
	// its filter stays false and does nothing (Hall mana spent on a
	// sorcery).
	Applied bool `json:"applied,omitempty"`
}

// ManaSpendTrigger is the code half of a ManaRiderTrigger: what the
// "when that mana is spent" ability does. Registered once per card at
// init (RegisterManaSpendTrigger) and looked up by key when the rider
// fires, so the token itself never holds a closure.
type ManaSpendTrigger struct {
	// Label is the triggered ability's stack label.
	Label string

	// Condition narrows the filter where the tag vocabulary cannot say
	// it — Path of Ancestry's "a creature spell that shares a creature
	// type with your commander". Evaluated at the spend, against the
	// object paid for; nil means the When tags are the whole filter.
	//
	// Runs under g.mu held for write; read-only.
	Condition func(g *Game, controller uuid.UUID, paidFor Card) bool

	// Effect is the ability's effect. The item it receives has
	// Controller = the player who spent the mana, SourceCardID = the
	// permanent that made it (which may be gone), and Payload[0] = the
	// spell or ability the mana paid for, as a TargetCard ref — "copy
	// THAT SPELL" is a Payload read, not a target (it does not target,
	// CR 115.10), so a spell countered in response is still named.
	//
	// Same contract as every triggered effect: read everything off the
	// item and the *Game handed in; capture nothing.
	Effect func(g *Game, item *StackItem) error

	// Targets, when set, is the ability's own target clause (#5403):
	// The Myriad Pools' "up to one other target permanent you control".
	// It is chosen as the trigger is put on the stack (CR 603.3d), by
	// the same walk a reflexive trigger's or a TargetedDelayedBody's
	// clause takes, and the chosen targets are the item's Targets; the
	// spell the mana paid for is still Payload[0]. "Other" is the
	// permanent that made the mana, the trigger's source.
	//
	// Must build a fresh spec on every call and capture nothing: it is
	// called when the trigger is announced and again when a restored
	// item or prompt re-derives its clause from the registry key.
	Targets func() *TargetSpec

	// Footprint is what the ability does, for the trigger-order check
	// (ADR 0018's amendment of 2026-12-25 for #8157), read the way a
	// delayed trigger's body declaration is (delayed_footprint.go). It is
	// the registry's to set: effects.WhenManaSpent derives it from an
	// Effect that is a Do of footprinted steps, as a catalog row's is
	// derived (classifyFootprint), and never a card file. Empty declares
	// nothing. A trigger with a target clause never has one.
	Footprint []FootprintStep
}

var manaSpendTriggers = struct {
	sync.RWMutex
	byKey map[string]ManaSpendTrigger
}{byKey: map[string]ManaSpendTrigger{}}

// RegisterManaSpendTrigger registers the code half of a "when that mana
// is spent" rider under `key`. Called from catalog init; panics on an
// empty key, a nil Effect or a duplicate, because each of those is a
// card-file bug that would otherwise surface as a rider that silently
// never fires.
func RegisterManaSpendTrigger(key string, t ManaSpendTrigger) {
	if key == "" {
		panic("game: RegisterManaSpendTrigger with an empty key")
	}
	if t.Effect == nil {
		panic(fmt.Sprintf("game: mana spend trigger %q has no Effect", key))
	}
	if t.Targets != nil && len(t.Footprint) > 0 {
		panic(fmt.Sprintf("game: mana spend trigger %q has a target clause and a footprint", key))
	}
	t.Footprint = append([]FootprintStep(nil), t.Footprint...)
	manaSpendTriggers.Lock()
	defer manaSpendTriggers.Unlock()
	if _, dup := manaSpendTriggers.byKey[key]; dup {
		panic(fmt.Sprintf("game: mana spend trigger %q registered twice", key))
	}
	manaSpendTriggers.byKey[key] = t
}

// ManaSpendTriggerFor returns the registered trigger for `key`.
func ManaSpendTriggerFor(key string) (ManaSpendTrigger, bool) {
	manaSpendTriggers.RLock()
	defer manaSpendTriggers.RUnlock()
	t, ok := manaSpendTriggers.byKey[key]
	return t, ok
}

// ManaRiderCount is the code half of a counted ManaRiderEntersWithCounters
// rider (ManaSpendRider.Count): Opal Palace's "if you spend this mana to
// cast your commander, it enters with a number of additional +1/+1
// counters on it equal to the number of times it's been cast from the
// command zone this game". Registered once per card at init
// (RegisterManaRiderCount) and looked up by key, so the token never
// holds a closure.
type ManaRiderCount struct {
	// Condition narrows the filter where the tag vocabulary cannot say
	// it — "your commander". Evaluated at the spend, against the spell
	// paid for, exactly as ManaSpendTrigger.Condition is; nil means the
	// When tags are the whole filter.
	//
	// Runs under g.mu held for write; read-only.
	Condition func(g *Game, controller uuid.UUID, paidFor Card) bool

	// Count is the number of counters, read as the permanent ENTERS
	// (CR 614.1c): `controller` is the player who spent the mana and
	// `entering` the resolving spell's card. Zero or less adds none.
	//
	// Runs under g.mu held for write; read-only.
	Count func(g *Game, controller uuid.UUID, entering Card) int
}

var manaRiderCounts = struct {
	sync.RWMutex
	byKey map[string]ManaRiderCount
}{byKey: map[string]ManaRiderCount{}}

// RegisterManaRiderCount registers the code half of a counted
// enters-with-counters rider under `key`. Called from catalog init;
// panics on an empty key, a nil Count or a duplicate, for the reasons
// RegisterManaSpendTrigger gives.
func RegisterManaRiderCount(key string, c ManaRiderCount) {
	if key == "" {
		panic("game: RegisterManaRiderCount with an empty key")
	}
	if c.Count == nil {
		panic(fmt.Sprintf("game: mana rider count %q has no Count", key))
	}
	manaRiderCounts.Lock()
	defer manaRiderCounts.Unlock()
	if _, dup := manaRiderCounts.byKey[key]; dup {
		panic(fmt.Sprintf("game: mana rider count %q registered twice", key))
	}
	manaRiderCounts.byKey[key] = c
}

// ManaRiderCountFor returns the registered count for `key`.
func ManaRiderCountFor(key string) (ManaRiderCount, bool) {
	manaRiderCounts.RLock()
	defer manaRiderCounts.RUnlock()
	c, ok := manaRiderCounts.byKey[key]
	return c, ok
}

// manaRiderDispatchBody is "mana-rider/dispatch" (ADR 0041 P9, #1497,
// tier 4): the one tier-2 body every mana-spend-rider trigger's item
// carries, re-deriving the per-card ManaSpendTrigger from Params.Name —
// the same manaSpendTriggers key ManaSpendTriggerFor already reads, and
// already an on-disk identity (ManaRider.Trigger rides the snapshot on
// the paying token). An unknown key is the same "weaker than printed"
// posture applyManaSpendRidersLocked already takes for one, rather than
// a refusal: the rider registry is its own append-only vocabulary, not
// the tier-2 ledger's.
var manaRiderDispatchBody = DelayedBody("mana-rider/dispatch", func(g *Game, item *StackItem, p EffectParams) error {
	t, ok := ManaSpendTriggerFor(p.Name)
	if !ok {
		return nil
	}
	return t.Effect(g, item)
})

// manaRiderItem is the stack item of an untargeted "when that mana is
// spent" trigger: controlled by the player who spent the mana, sourced
// from the permanent that made it, keyed under manaRiderDispatchBody by
// its registry key, with the spell or ability the mana paid for as
// Payload[0].
func manaRiderItem(source, controller uuid.UUID, label, key string, paidFor uuid.UUID) *StackItem {
	params := EffectParams{Name: key}
	return &StackItem{
		Kind:         StackItemTriggered,
		Controller:   controller,
		Owner:        controller,
		SourceCardID: source,
		Label:        label,
		Payload:      []TargetRef{{Kind: TargetCard, ID: paidFor}},
		Body:         manaRiderDispatchBody.Key(),
		Params:       params,
		Effect:       bodyEffect(manaRiderDispatchBody.Key(), params),
	}
}

// ManaRiderItemForTest is manaRiderItem, for the footprint conformance
// test, which resolves the item the engine makes.
func ManaRiderItemForTest(source, controller uuid.UUID, key string, paidFor uuid.UUID) *StackItem {
	t, _ := ManaSpendTriggerFor(key)
	return manaRiderItem(source, controller, t.Label, key, paidFor)
}

// ManaSpendFootprintTriggers lists the registered "when that mana is
// spent" triggers that declare a footprint, for the conformance test.
func ManaSpendFootprintTriggers() []string {
	manaSpendTriggers.RLock()
	defer manaSpendTriggers.RUnlock()
	var out []string
	for k, t := range manaSpendTriggers.byKey {
		if len(t.Footprint) > 0 {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// manaRiderTargetedDispatchBody is "mana-rider/dispatch-targeted"
// (#5403): manaRiderDispatchBody's twin for a trigger whose
// registration has a target clause (ManaSpendTrigger.Targets). It is a
// TargetedDelayedBody, so the clause is announced as the instance goes
// on the stack (CR 603.3d) and re-derived on restore from Params.Name,
// the registry key the rider already carries. An on-disk key: never
// renamed, never reused.
var manaRiderTargetedDispatchBody = TargetedDelayedBody("mana-rider/dispatch-targeted",
	func(g *Game, item *StackItem, p EffectParams) error {
		t, ok := ManaSpendTriggerFor(p.Name)
		if !ok {
			return nil
		}
		return t.Effect(g, item)
	},
	func(_ uuid.UUID, p EffectParams) *TargetSpec {
		t, ok := ManaSpendTriggerFor(p.Name)
		if !ok || t.Targets == nil {
			return nil
		}
		return t.Targets()
	})

// copyManaRiders returns a fresh backing array for a rider list (and for
// each rider's filter), or nil for an empty one — copyRestrictions' twin
// and for its reason: the catalog's slice is process-lifetime and shared
// by every instance of the card, while a token is game state.
func copyManaRiders(rs []ManaSpendRider) []ManaSpendRider {
	if len(rs) == 0 {
		return nil
	}
	out := make([]ManaSpendRider, len(rs))
	for i, r := range rs {
		out[i] = r
		out[i].When = copyRestrictions(r.When)
		out[i].Keywords = copyRestrictions(r.Keywords)
	}
	return out
}

// stampProduction returns the ability's riders as one production's:
// fresh backing arrays, and one Production id shared by all of them.
// Nil in, nil out, and no id is minted for nothing.
func stampProduction(rs []ManaSpendRider) []ManaSpendRider {
	out := copyManaRiders(rs)
	if len(out) == 0 {
		return nil
	}
	id := uuid.New()
	for i := range out {
		out[i].Production = id
	}
	return out
}

// clone deep-copies a token: its restriction list and its riders. Every
// place a token is copied into another home — the pool across undo, the
// payment record, the permanent's provenance, the snapshot — goes through
// here, so a new slice field on ManaToken is one edit, not six.
func (t ManaToken) clone() ManaToken {
	out := t
	if len(t.Restrictions) > 0 {
		out.Restrictions = append([]string(nil), t.Restrictions...)
	}
	out.Riders = copyManaRiders(t.Riders)
	return out
}

// cloneManaTokens deep-copies a token slice, nil for an empty one.
func cloneManaTokens(ts []ManaToken) []ManaToken {
	if len(ts) == 0 {
		return nil
	}
	out := make([]ManaToken, len(ts))
	for i, t := range ts {
		out[i] = t.clone()
	}
	return out
}

// applyManaSpendRidersLocked fires every rider on the tokens that paid
// for `item`, against `ctx` — the spend context the payment was solved
// under — and `paidFor`, the object itself (the spell's card, or the
// ability's source).
//
// Stamps Applied on each admitted rider's copy in item.Paid.Mana and
// queues one trigger per admitted trigger rider per production. An
// OnPaper payment fires the riders of the tokens its pool did pay
// (#3844), and nothing when it paid none.
//
// Caller must hold g.mu in write mode, with `item` already registered
// in StackMeta.
func (g *Game) applyManaSpendRidersLocked(item *StackItem, ctx ManaSpendContext, paidFor Card) {
	if item == nil || len(item.Paid.Mana) == 0 {
		return
	}
	fired := map[uuid.UUID]map[string]bool{}
	for ti := range item.Paid.Mana {
		tok := &item.Paid.Mana[ti]
		for ri := range tok.Riders {
			r := &tok.Riders[ri]
			if !ctx.allows(r.When) {
				continue
			}
			if r.Kind == ManaRiderTrigger {
				t, ok := ManaSpendTriggerFor(r.Trigger)
				if !ok {
					// A key this binary does not know — a snapshot from
					// a build that had the card. Weaker than printed.
					continue
				}
				if t.Condition != nil && !t.Condition(g, item.Controller, paidFor) {
					continue
				}
				// Deduplicate on the production: one activation's mana
				// is one "that mana", however many tokens it became.
				seen := fired[r.Production]
				if seen == nil {
					seen = map[string]bool{}
					fired[r.Production] = seen
				}
				if r.Production != uuid.Nil && seen[r.Trigger] {
					r.Applied = true
					continue
				}
				seen[r.Trigger] = true
				r.Applied = true
				// ADR 0041 P9 (#1497, tier 4): the four WhenManaSpent
				// cards have no catalog row for this item, so it is
				// keyed directly under "mana-rider/dispatch" — one
				// body, re-looking up t.Effect by Params.Name (the
				// SAME registry key, ManaSpendTriggerFor already reads)
				// rather than a per-card key, since the registry
				// already IS the append-only identity a rider's
				// ManaRider.Trigger field carries in the snapshot.
				params := EffectParams{Name: r.Trigger}
				if t.Targets != nil {
					g.dispatchTargetedManaSpendTriggerLocked(tok.Source, item, t, params)
					continue
				}
				g.queueHarvestedTriggerLocked(manaRiderItem(tok.Source, item.Controller, t.Label, r.Trigger, item.ID))
				continue
			}
			if r.Kind == ManaRiderEntersWithCounters && r.Count != "" {
				c, ok := ManaRiderCountFor(r.Count)
				if !ok {
					// A key this binary does not know. Weaker than
					// printed, as for an unknown trigger key.
					continue
				}
				if c.Condition != nil && !c.Condition(g, item.Controller, paidFor) {
					continue
				}
			}
			if r.Kind == ManaRiderSpellGains {
				// One production is one "that mana": a doubled {C}{C}
				// from one Generator Servant gives the spell haste
				// once. The grant is the effect, so it happens here,
				// at the spend (ADR 0109 §11 decision 3).
				if r.Production != uuid.Nil {
					seen := fired[r.Production]
					if seen == nil {
						seen = map[string]bool{}
						fired[r.Production] = seen
					}
					if seen[string(ManaRiderSpellGains)] {
						r.Applied = true
						continue
					}
					seen[string(ManaRiderSpellGains)] = true
				}
				r.Applied = true
				g.manaRiderSpellGainsLocked(tok.Source, item, paidFor, *r)
				continue
			}
			r.Applied = true
		}
	}
}

// dispatchTargetedManaSpendTriggerLocked puts a targeted "when that
// mana is spent" trigger on its way to the stack (#5403). Its target
// clause is announced as it is put on the stack (CR 603.3d), which is
// the reflexive dispatch's walk: the same prompt, the same CR 603.3d
// removal when a required clause has nothing to choose, and the same
// restorable announcement frame, keyed by manaRiderTargetedDispatchBody
// with the rider's registry key as Params.Name. The source is the
// permanent that made the mana, as for the untargeted kind, and so is
// "other"; the spell or ability paid for rides as Payload[0].
//
// Caller must hold g.mu in write mode.
func (g *Game) dispatchTargetedManaSpendTriggerLocked(source uuid.UUID, paidFor *StackItem, t ManaSpendTrigger, params EffectParams) {
	ev := Event{
		Kind:   EventCast,
		Actor:  paidFor.Controller,
		Source: source,
		Label:  t.Label,
	}
	g.dispatchReflexiveTriggerLocked(source, paidFor.Controller, g.sourceObjectRefLocked(source), ReflexiveTrigger{
		Label:   t.Label,
		Payload: []TargetRef{{Kind: TargetCard, ID: paidFor.ID}},
		Body:    manaRiderTargetedDispatchBody,
		Params:  params,
	}, ev)
}

// manaRiderSpellGainsLocked gives the spell `paidFor` the rider's
// keywords — "it gains haste until end of turn". An ability-adding
// effect on a spell (CR 613.1f) from the mana ability that made the
// mana, written through the same call "that spell gains rebound" uses,
// so it is data, the stack keyword pass applies it, and a permanent
// spell hands it to the permanent with its duration (CR 400.7a).
//
// Nothing for an ability: "on a creature spell" never admits one, and
// GrantKeywordsToSpellForEffect refuses anything that is not a spell.
//
// Caller must hold g.mu (write).
func (g *Game) manaRiderSpellGainsLocked(source uuid.UUID, item *StackItem, paidFor Card, r ManaSpendRider) {
	if item == nil || item.Kind != StackItemSpell || (len(r.Keywords) == 0 && !r.SetBasePT) {
		return
	}
	d := IndefiniteDuration()
	switch {
	case r.UntilEndOfTurn:
		d = g.UntilEndOfTurnDuration()
	case r.UntilYourNextTurn:
		d = g.UntilYourNextTurnDuration(item.Controller)
	}
	if len(r.Keywords) > 0 {
		label := "that spell gains " + strings.Join(r.Keywords, ", ")
		g.GrantKeywordsToSpellForEffect(source, paidFor.InstanceID, r.Keywords, d, label)
	}
	if r.SetBasePT {
		g.SetSpellBasePTForEffect(source, paidFor.InstanceID, r.BasePower, r.BaseToughness, d,
			fmt.Sprintf("that spell's base power and toughness become %d/%d", r.BasePower, r.BaseToughness))
	}
}

// ridersApplied reports whether any token that paid for `item` carries an
// applied rider of `kind`.
func ridersApplied(mana []ManaToken, kind ManaRiderKind) bool {
	for _, t := range mana {
		for _, r := range t.Riders {
			if r.Applied && r.Kind == kind {
				return true
			}
		}
	}
	return false
}

// SpellCantBeCounteredByMana reports whether the mana that paid for this
// stack item made it uncounterable — Cavern of Souls, Delighted Halfling,
// Boseiju. Exported for the view and for tests; the engine's own gate is
// spellCantBeCounteredLocked, which asks this.
func (item *StackItem) SpellCantBeCounteredByMana() bool {
	return item != nil && item.Kind == StackItemSpell && ridersApplied(item.Paid.Mana, ManaRiderCantBeCountered)
}

// riderEntryCountersLocked folds the applied ManaRiderEntersWithCounters
// riders on `item`'s payment into the entry event — one grant per
// production, so a doubled Biophagus {G} is still one additional
// counter. A counted rider (Opal Palace, ManaSpendRider.Count) is
// counted here, as the permanent enters; a key this binary does not
// register adds nothing.
//
// Caller must hold g.mu (write).
func (g *Game) riderEntryCountersLocked(ev *ReplacementEvent, item *StackItem) {
	if ev == nil || item == nil {
		return
	}
	seen := map[uuid.UUID]bool{}
	for _, t := range item.Paid.Mana {
		for _, r := range t.Riders {
			if !r.Applied || r.Kind != ManaRiderEntersWithCounters || r.CounterKind == "" {
				continue
			}
			n := r.Counters
			if r.Count != "" {
				c, ok := ManaRiderCountFor(r.Count)
				if !ok {
					continue
				}
				entering, _ := g.cardInZoneLocked(g.Stack, ev.CardID)
				n = c.Count(g, item.Controller, entering)
			}
			if n <= 0 {
				continue
			}
			if r.Production != uuid.Nil {
				if seen[r.Production] {
					continue
				}
				seen[r.Production] = true
			}
			ev.AddCounterAtETB(r.CounterKind, n)
		}
	}
}

// manaRiderContinuousEffectsLocked is the layer-6 half of
// ManaRiderHaste: one self-only keyword grant per permanent whose
// provenance says an applied haste rider paid for the spell it was.
//
// Gathered like any other continuous effect rather than folded into the
// printed baseline, so "loses all abilities" with a later timestamp still
// takes the haste away (CR 613.7). Built fresh each pass from data on the
// card, which is what lets it survive the snapshot: nothing is
// registered, so there is no closure for the continuation census to
// count. The timestamp is the permanent's own — the effect began when the
// spell became it.
//
// Not `live`: the effect was created by a mana ability that has long
// since resolved, not by a static ability of the permanent, so removing
// the permanent's abilities must not silence it as a SOURCE (it strips
// the keyword in layer 6 instead, which is the rule).
//
// Caller must hold g.mu in write mode (the layer pass).
func (g *Game) manaRiderContinuousEffectsLocked() []ContinuousEffect {
	if g.Battlefield == nil {
		return nil
	}
	var out []ContinuousEffect
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		if !ridersApplied(src.Provenance.Mana, ManaRiderHaste) {
			continue
		}
		id := src.InstanceID
		out = append(out, staticContinuousEffect{
			ability: StaticAbility{
				Layer: Layer6Ability,
				// One fixed creature gains haste, whatever it has.
				KeywordBlind: true,
				AppliesTo: func(target *Card, _ *Game, _ *Card) bool {
					return target != nil && target.InstanceID == id
				},
				Apply: func(ch *Characteristic, _ *Card, _ *Game, _ *Card) {
					if !containsKeyword(ch.Abilities, "haste") {
						ch.Abilities = append(ch.Abilities, "haste")
					}
				},
			},
			source:    src,
			timestamp: src.layerTimestamp(),
		})
	}
	return out
}
