package game

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

// designations.go is the engine's ONE gate on a printed ability —
// ADR 0071. A DESIGNATION is a marker a permanent has on the
// battlefield that is not a counter, not a characteristic and not
// copiable, and whose only job is to switch some of the permanent's
// own printed abilities on:
//
//	CR 716.2   a Class's LEVEL      "as long as this Class is level N or greater, it has …"
//	CR 719.3   a Case being SOLVED  "Solved — [ability]"
//	CR 721.2   a station THRESHOLD  "as long as this has N or more charge counters, it has …"
//	CR 709.5   a Room's UNLOCKED    a locked door has no rules text at all
//	           DOOR                 (built by ADR 0103, #1756)
//	CR 614.12  a CHOSEN OPTION      "choose Khans or Dragons. • Khans — …"
//	           (anchor word)        (#1572, ADR 0071 amendment 2026-09-27)
//
// Four printed mechanics, one sentence. So one field, one predicate,
// one place — and nowhere else in the engine asks the question.
//
// # Where the gate is evaluated, and why it is only there
//
// ADR 0046 made `CatalogAbilityKey` the single question "what
// abilities does this object have right now", because the CR 613.1f
// bug it fixed was structural: the catalog was consulted at USE time,
// from wherever the use happened, so a seventh caller could
// reintroduce it for free. ADR 0069 put face-down suppression at
// `CatalogKey`, the one place a Card becomes a catalog key, for the
// same reason.
//
// A designation gate is that question again — it is "does this object
// have this ability right now" with a different reason for the answer
// — so it is evaluated at the same seam: the four accessors below,
// which sit directly on top of those two key functions and are the
// only way the engine turns an OBJECT into the abilities it has.
//
//	StaticAbilitiesForCard     the layer pass, the emblem gather, the hand-size probe
//	TriggersForCard            the trigger harvester, the LTB harvest, the
//	                           simultaneous-exit harvest, #925's declared-zone
//	                           walk (trigger_zones.go), the Saga final chapter
//	ActivatedAbilitiesForCard  activation, the legal enumerator, the view  (activated.go)
//	CostModifiersForCard       the cast pricer                            (cost_modifier.go)
//
// An inactive ability is simply NOT IN THE LIST the object hands
// back. There is no second filter anywhere — the layer pass never
// sees a level-3 anthem on a level-1 Class, the harvester never
// matches a solved Case's trigger before it is solved, the enumerator
// never offers a bot an ability the engine would refuse (the #544
// invariant), and the wire never renders one.
//
// # What the gate deliberately does NOT do
//
// It does not know about zones, the stack, or a spell being cast. A
// designation is battlefield state (CR 400.7 clears all of it), and
// off the battlefield every gate but DesignationAlways is false by
// construction — a Class in a graveyard is level 1 with none of its
// later abilities, which is CR 113.6 falling out for free.
//
// It does not re-check at resolution. An activated ability that was
// legal when it was announced resolves even if the permanent lost the
// designation in response (CR 602.1b: an activation instruction is
// not part of the effect), and a trigger that fired stays on the
// stack (CR 603.2). Both are the existing behaviour for every other
// reason an ability can stop existing, and neither needed code here.
//
// # The per-slot Catalog* hooks stay
//
// Two dozen test files stub CatalogStaticAbilities / CatalogTriggers /
// CatalogActivatedAbilities individually to inject catalog behaviour
// without importing the effects package (carddef.go's header has the
// history). The accessors below read THROUGH those hooks, so a stub
// still works and the gate still applies to what the stub returns.

// DesignationKind is which designation an ability's gate names.
type DesignationKind uint8

const (
	// DesignationAlways is the zero value: no gate, the ability is
	// always present. Every ability in the catalog that does not
	// declare otherwise.
	DesignationAlways DesignationKind = iota

	// DesignationClassLevel is CR 716.2's "as long as this Class is
	// level N or greater". N is the level the ability is printed
	// against.
	DesignationClassLevel

	// DesignationCaseSolved is CR 719.3's "Solved — [ability]".
	DesignationCaseSolved

	// DesignationChargeCounters is CR 721.2a's "{N+}": as long as
	// this permanent has N or more charge counters. N is the
	// threshold printed to the left of the bar.
	//
	// It reads the count LIVE, which is the one behavioural
	// difference from a Saga's lore ratchet: a Spacecraft that loses
	// charge counters loses the abilities again, because CR 721.2a is
	// a continuous "as long as", not an event.
	DesignationChargeCounters

	// DesignationHarnessed is CR 701.64's "harnessed" designation:
	// "∞ — [Ability]" (CR 702.186b) means "as long as this permanent
	// is harnessed, it has [ability]". #1321.
	DesignationHarnessed

	// DesignationDoorUnlocked is CR 709.5's locked half — an ability
	// printed on a Room's door exists only while that door is
	// unlocked.
	//
	// Built by ADR 0103 (#1756): Active reads Card.Unlocked, the
	// unlock special action and UnlockDoorForEffect set it.
	DesignationDoorUnlocked

	// DesignationChosenOption is CR 614.12's anchor-word form: "As
	// this enters, choose Khans or Dragons. • Khans — [ability]
	// • Dragons — [ability]". The ability printed after an anchor word
	// exists only while that word is the permanent's chosen option
	// (Card.ChosenOption), so a Siege has exactly one of its two
	// abilities once its controller has answered, and neither in the
	// window before (#1572). Option is the anchor word.
	//
	// Not a designation in CR 701's sense — nothing names a chosen
	// option one — but exactly the thing this gate exists to ask:
	// per-permanent battlefield state, not copiable, cleared by CR
	// 400.7, whose only job is to switch one of the permanent's own
	// printed abilities on. See ADR 0071's 2026-09-27 amendment.
	DesignationChosenOption

	// DesignationMonstrous is CR 701.37b's "monstrous" designation:
	// "As long as this creature is monstrous, it has hexproof and
	// indestructible" (Fleecemane Lion). Set by the monstrosity
	// keyword action (MonstrosityForEffect) and kept until the
	// permanent leaves the battlefield. ADR 0071 amendment, #1700.
	// Appended rather than slotted beside Harnessed so no existing
	// kind's value moves.
	DesignationMonstrous

	// DesignationRingTempted is CR 701.54c's "as long as the Ring has
	// tempted that player N or more times": an ability of the Ring
	// emblem exists while the emblem's count (Card.RingTemptations) is
	// N or greater (ADR 0114 §2). The one gate read off an object in
	// the command zone rather than on the battlefield, which is why the
	// count lives on the emblem: the gate stays an object-only
	// question. Appended so no existing kind's value moves.
	DesignationRingTempted

	// DesignationSaddled is CR 702.171's "saddled" designation:
	// "As long as this Mount is saddled, it has …". Set by
	// SaddleForEffect (a Mount's saddle ability, or a spell or
	// ability that makes it saddled) and kept only until the turn
	// ends or the Mount leaves the battlefield — the one gate whose
	// designation is turn-scoped (ADR 0071 amendment 2026-10-08,
	// #2695). Appended so no existing kind's value moves.
	DesignationSaddled

	// DesignationRenowned is CR 702.112b's "renowned" designation:
	// "As long as this creature is renowned, it has menace" (Goblin
	// Glory Chaser). Set by a renown trigger's resolution (renown.go)
	// and kept until the permanent leaves the battlefield. ADR 0071
	// amendment 2026-10-09, #2049. Appended so no existing kind's value
	// moves.
	DesignationRenowned

	// DesignationHasntDealtCombatDamage is "as long as it hasn't dealt
	// combat damage yet" (Ruric Thar, Magecrusher, #3172): the ability
	// exists until the permanent has dealt combat damage, and not again
	// until it is a new object. The one gate that is satisfied by the
	// ABSENCE of a mark (Card.DealtCombatDamage). Appended so no existing
	// kind's value moves.
	DesignationHasntDealtCombatDamage

	// DesignationHasntDealtDamage is "as long as it hasn't dealt damage
	// yet" (Karakyk Guardian): DesignationHasntDealtCombatDamage for
	// damage of any kind, read off the ABSENCE of Card.DealtDamage.
	// Appended so no existing kind's value moves.
	DesignationHasntDealtDamage

	// DesignationChosenOptionAmong is DesignationChosenOption for "As
	// this enters, choose two abilities for it to gain" (Ano'thr,
	// Equipment Commander, S8-33 #6479): the prompt offers each allowed
	// combination as one answer, its words joined by
	// ChosenOptionSeparator, and the ability printed after a word exists
	// while that word is one of the chosen answer's parts. Option is the
	// word. Appended so no existing kind's value moves.
	DesignationChosenOptionAmong

	// DesignationNoted is the anchor-word gate for a permanent that makes
	// several as-enters choices, "choose one for each of the following"
	// (Catch of the Day, S82 GAP6): the ability printed after a word
	// exists while that word is among the permanent's notes (Card.Notes,
	// written by QueueNoteOptionAsEntersForEffect). DesignationChosenOption
	// holds one answer; this holds one per question. Option is the word.
	// Appended so no existing kind's value moves.
	DesignationNoted
)

// ChosenOptionSeparator joins the words of one answer that chooses
// several of a permanent's options at once (DesignationChosenOptionAmong).
const ChosenOptionSeparator = " + "

// DoorSide names which half of a Room a DesignationDoorUnlocked gate
// is printed on (CR 709.5a). Meaningless for every other kind.
type DoorSide uint8

const (
	// DoorNone is the zero value — not a door gate.
	DoorNone DoorSide = iota
	DoorLeft
	DoorRight
)

// Designation is the gate on one printed ability. The zero value is
// "no gate", which is what every ability in the catalog that does not
// declare one gets, so the field costs existing cards nothing.
type Designation struct {
	// Kind is which designation this gate names.
	Kind DesignationKind

	// N is the threshold for the two counted kinds — the class level
	// (CR 716.2) or the charge-counter count (CR 721.2). Both are
	// "N or greater", never "exactly N": a level-3 Class keeps its
	// level-2 abilities, and a Spacecraft at 9 charge counters has
	// everything printed at 7+.
	N int

	// Door is which half of a Room a DoorUnlocked gate is printed on.
	Door DoorSide

	// Option is the anchor word a ChosenOption gate is printed after —
	// "Khans", "Temur". Compared exactly against Card.ChosenOption,
	// which the as-enters prompt stamps from the same card's own
	// option list, so the two spellings cannot drift. Empty for every
	// other kind.
	Option string
}

// Active reports whether this gate is satisfied by the object right
// now — THE predicate, and the only place any of the four rules is
// read.
//
// It takes a Card and nothing else. No *Game, no lock, no zone: that
// is what lets it be called from inside the layer pass, whose
// AppliesTo predicates must stay passive or the recompute recurses
// (see the note on Card.Effective in card.go), and from the trigger
// harvester, which runs it once per declared ability per battlefield
// card per event.
func (d Designation) Active(c Card) bool {
	switch d.Kind {
	case DesignationAlways:
		return true
	case DesignationClassLevel:
		return ClassLevelOf(c) >= d.N
	case DesignationCaseSolved:
		return c.Solved
	case DesignationChargeCounters:
		return c.Counters[CounterCharge] >= d.N
	case DesignationHarnessed:
		return c.Harnessed
	case DesignationMonstrous:
		return c.Monstrous
	case DesignationSaddled:
		return c.Saddled
	case DesignationRenowned:
		return c.Renowned
	case DesignationHasntDealtCombatDamage:
		return !c.DealtCombatDamage
	case DesignationHasntDealtDamage:
		return !c.DealtDamage
	case DesignationNoted:
		// An unanswered question notes nothing, so before its answer the
		// permanent has none of that question's abilities.
		return d.Option != "" && NotedIn(c.Notes, d.Option)
	case DesignationRingTempted:
		return c.RingTemptations >= d.N
	case DesignationChosenOption:
		// An unanswered prompt ("") matches no anchor word, so a
		// Siege has NEITHER ability before its controller chooses —
		// never both, which would be the stronger-than-printed
		// direction.
		return d.Option != "" && c.ChosenOption == d.Option
	case DesignationChosenOptionAmong:
		// As DesignationChosenOption: an unanswered prompt switches
		// nothing on.
		if d.Option == "" || c.ChosenOption == "" {
			return false
		}
		for _, part := range strings.Split(c.ChosenOption, ChosenOptionSeparator) {
			if part == d.Option {
				return true
			}
		}
		return false
	case DesignationDoorUnlocked:
		// CR 709.5: a locked half has no rules text, so an ability
		// printed on a door exists only while that door is unlocked
		// (ADR 0103). Card.Unlocked is battlefield state, so off the
		// battlefield every door ability is absent (CR 113.6).
		return c.Unlocked.Has(d.Door)
	}
	return false
}

// IsGate reports whether this designation actually gates anything —
// false for the zero value. Used by the ability filters to skip the
// copy entirely for the overwhelming majority of cards.
func (d Designation) IsGate() bool { return d.Kind != DesignationAlways }

// ClassLevel builds a CR 716.2 gate: the ability exists while the
// Class is level n or greater.
func ClassLevel(n int) Designation {
	return Designation{Kind: DesignationClassLevel, N: n}
}

// CaseSolved builds a CR 719.3 gate: the ability exists while the
// Case is solved.
func CaseSolved() Designation { return Designation{Kind: DesignationCaseSolved} }

// ChargeCounters builds a CR 721.2a "{n+}" gate: the ability exists
// while the permanent has n or more charge counters.
func ChargeCounters(n int) Designation {
	return Designation{Kind: DesignationChargeCounters, N: n}
}

// Harnessed builds a CR 701.64 / 702.186b gate: the ability exists
// while the permanent is harnessed.
func Harnessed() Designation { return Designation{Kind: DesignationHarnessed} }

// DoorUnlocked builds a CR 709.5 gate: the ability, printed on that
// door of a Room, exists while the door is unlocked (ADR 0103).
func DoorUnlocked(door DoorSide) Designation {
	return Designation{Kind: DesignationDoorUnlocked, Door: door}
}

// Monstrous builds a CR 701.37b gate: the ability exists while the
// permanent is monstrous (#1700).
func Monstrous() Designation { return Designation{Kind: DesignationMonstrous} }

// RenownedGate builds a CR 702.112b gate: the ability exists while the
// permanent is renowned (#2049). Named for its kind rather than
// Renowned, which is the Card field.
func RenownedGate() Designation { return Designation{Kind: DesignationRenowned} }

// HasntDealtCombatDamage builds the gate for "as long as this creature
// hasn't dealt combat damage yet" (#3172).
func HasntDealtCombatDamage() Designation {
	return Designation{Kind: DesignationHasntDealtCombatDamage}
}

// HasntDealtDamage builds the gate for "as long as this creature hasn't
// dealt damage yet" (Karakyk Guardian).
func HasntDealtDamage() Designation {
	return Designation{Kind: DesignationHasntDealtDamage}
}

// SaddledGate builds a CR 702.171 gate: the ability exists while the
// Mount is saddled (#2695). Named for its kind rather than Saddled,
// which is the Card field.
func SaddledGate() Designation { return Designation{Kind: DesignationSaddled} }

// ChosenOptionIs builds a CR 614.12 anchor-word gate: the ability
// exists while `option` is the permanent's chosen option (#1572).
func ChosenOptionIs(option string) Designation {
	return Designation{Kind: DesignationChosenOption, Option: option}
}

// ChosenOptionAmong builds the gate for one ability of a "choose two
// abilities for it to gain" list: the ability exists while `option` is
// one of the words of the permanent's chosen answer (S8-33).
func ChosenOptionAmong(option string) Designation {
	return Designation{Kind: DesignationChosenOptionAmong, Option: option}
}

// NotedIs builds the gate for an ability printed after one answer of a
// "choose one for each of the following" as-enters choice: it exists while
// `option` is among the permanent's notes (S82 GAP6).
func NotedIs(option string) Designation {
	return Designation{Kind: DesignationNoted, Option: option}
}

// ClassLevelOf is the permanent's current Class level (CR 716.2b): a
// Class permanent with no level designation is level 1, so the zero
// value of Card.ClassLevel reads as 1.
//
// Answers 1 for every permanent in the game, Class or not, which is
// harmless: only an ability that declares a ClassLevel gate ever asks,
// and only a Class prints one.
func ClassLevelOf(c Card) int {
	if c.ClassLevel < 1 {
		return 1
	}
	return c.ClassLevel
}

// ClassSubtype is the subtype that makes an enchantment a Class
// (CR 716.1), and CaseSubtype the one that makes it a Case
// (CR 719.1). Lowercase, like SagaSubtype: HasSubtype folds case.
const (
	ClassSubtype = "class"
	CaseSubtype  = "case"
)

// IsClass and IsCase read the EFFECTIVE subtypes, so a permanent an
// effect turned into a Class counts and one whose types were
// overwritten does not — the same reading IsSaga takes, and for the
// same reason.
//
// They exist for the WIRE, not for the gate: a designation gate asks
// about the level or the flag, never about the type line, so a Class
// that stopped being a Class keeps whatever level it had. What these
// answer is "should the client show a level badge on this card",
// which is a question about what the permanent is right now.
func IsClass(c Card) bool { return IsClassPtr(&c) }
func IsCase(c Card) bool  { return IsCasePtr(&c) }

// IsClassPtr and IsCasePtr are IsClass and IsCase without the receiver
// copy (#2113).
func IsClassPtr(c *Card) bool { return hasSubtype(c, ClassSubtype) }
func IsCasePtr(c *Card) bool  { return hasSubtype(c, CaseSubtype) }

// activeOnly drops the entries whose gate the object does not satisfy
// — THE filter, shared by all four accessors.
//
// Returns the input slice unchanged when nothing is gated, which is
// every card in the catalog but a handful, so the hot paths allocate
// nothing. The catalog's slices are built once at Register and never
// mutated, so handing the original back is safe (see CardDef).
func activeOnly[T any](c *Card, all []T, gate func(T) Designation) []T {
	gated := false
	for i := range all {
		if gate(all[i]).IsGate() {
			gated = true
			break
		}
	}
	if !gated {
		return all
	}
	out := make([]T, 0, len(all))
	for i := range all {
		if gate(all[i]).Active(*c) {
			out = append(out, all[i])
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// StaticAbilitiesForCard is the static abilities a permanent
// contributes to the layer engine right now: its catalog entry's
// statics, minus those whose designation gate is unsatisfied.
//
// CatalogKey, not CatalogAbilityKey, and deliberately: the layer pass
// resets every effective characteristic to printed before it gathers,
// so there is nothing for the removal accessor to read yet — see the
// note in activeStaticAbilitiesLocked. CR 613.1f silencing happens
// per bucket, in applyBucketLocked, and this gate is orthogonal to it.
func StaticAbilitiesForCard(c Card) []StaticAbility { return staticAbilitiesOf(&c) }

// staticAbilitiesOf is StaticAbilitiesForCard without the copy: Card
// is over a kilobyte and this is asked per permanent per walk (#1498).
func staticAbilitiesOf(c *Card) []StaticAbility {
	if CatalogStaticAbilities == nil {
		return nil
	}
	key := catalogKeyOf(c)
	if key == "" {
		return nil
	}
	return activeOnly(c, c.withoutPTCDA(CatalogStaticAbilities(key)), func(a StaticAbility) Designation {
		return a.ActiveWhen
	})
}

// TriggersForCard is the triggered abilities a permanent has right
// now: its catalog entry's triggers, minus those a CR 613.1f
// ability-removing effect took away (CatalogAbilityKey) and minus
// those whose designation gate is unsatisfied.
//
// Off the battlefield this degrades to the printed list, which is
// what the LKI harvest and the from-stack cascade scan want.
func TriggersForCard(c Card) []TriggeredAbility { return triggersOf(&c) }

// triggersOf is TriggersForCard without the copy: the trigger harvest
// asks it once per battlefield permanent per event (#1498).
//
// ADR 0155's 2026-11-05 amendment: after the object's own triggers come
// the rows a borrow lent it ("has all … triggered abilities of …", Koh,
// the Face Stealer), read off its layered characteristic, so every
// harvest, the state-trigger walk and the views see a lent trigger as
// the object's own. An object with no borrow pays one nil test.
func triggersOf(c *Card) []TriggeredAbility {
	own := ownTriggersOf(c)
	if len(layeredBorrows(c)) == 0 {
		return own
	}
	lent := borrowedTriggersOf(c)
	if len(lent) == 0 {
		return own
	}
	return append(append(make([]TriggeredAbility, 0, len(own)), own...), lent...)
}

// ownTriggersOf is triggersOf without the lent half: the triggered
// abilities the object has of its own, printed, granted or derived from
// its keywords. A borrow lends from this list (lentTriggerRowsOf), and
// re-lends a lender's lent rows as the entries they are.
func ownTriggersOf(c *Card) []TriggeredAbility {
	// #706: keyword triggers the engine derives from the ability LIST
	// rather than from the catalog — prowess (prowess.go). Read off the
	// effective abilities, so a printed, token or granted instance all
	// count, one trigger per instance (CR 702.108b), and an object
	// with no key at all (an uncatalogued Monastery Swiftspear, a Monk
	// token) still has them.
	keyword := keywordTriggersFor(c)
	// CR 702.168a / CR 701.58a, ADR 0069 decision 3 and ADR 0082
	// decision 8: a DISGUISED or CLOAKED object has ward {2}. It belongs
	// to the face-down STATE, not to the card underneath, so it is added
	// here and not read from the catalog, which CR 708.2a silences.
	// Triggers other effects grant the object (Sixth Sense) follow it,
	// and an effect that takes all its abilities takes the ward too (CR
	// 613.1f, Darksteel Mutation).
	if c.FaceDown && !c.lostAllAbilities() { // faceDownWardLocked's own first test; skips the copy
		keyword = append(keyword, faceDownWardLocked(*c)...)
	}
	// #3867, CR 702.99a: one cipher trigger per card encoded on it,
	// derived from the layer-6 grant so each knows its own card.
	keyword = append(keyword, cipherTriggersFor(c)...)
	// #4455 / CR 702.62a: suspend an effect gave an exiled card (Kang
	// Prime) is the keyword's two exile-zone triggers, derived here from the
	// marker so the card file writes neither.
	if c.SuspendGranted {
		keyword = append(keyword, SuspendUpkeepTrigger(), SuspendLastCounterTrigger())
	}
	// #5458: a countdown an effect gave an exiled card (Uvilda, Dean of
	// Perfection) is two exile-zone triggers of the same shape, derived
	// from the marker (exile_countdown.go).
	if c.ExileCountdown.Active() {
		keyword = append(keyword, exileCountdownTriggers(c.ExileCountdown)...)
	}
	// #5428, CR 702.175a: the enters trigger of a keyword a permanent
	// gave this object's spell as it was cast (offspring from Zinnia,
	// Valley's Voice), one per payment, read off its cast record.
	if len(c.Provenance.GrantedOptional) > 0 {
		keyword = append(keyword, grantedEntryTriggersFor(c)...)
	}
	printed := catalogTriggerRowsOf(c)
	if len(keyword) == 0 {
		return printed
	}
	return append(keyword, printed...)
}

// catalogTriggerRowsOf is the catalog half of ownTriggersOf: the rows of
// the object's ability key (its own and its grants', minus CR 613.1f
// removals), through its designation gate. Every row here has a catalog
// identity, which is what a borrow lends by (lentTriggerRowsOf).
func catalogTriggerRowsOf(c *Card) []TriggeredAbility {
	if CatalogTriggers == nil {
		return nil
	}
	key := catalogAbilityKeyOf(c)
	if key == "" {
		return nil
	}
	return activeOnly(c, CatalogTriggers(key), func(t TriggeredAbility) Designation {
		return t.ActiveWhen
	})
}

// TriggersForKey is TriggersForCard for a harvest that holds a
// last-known-information snapshot rather than a live card: the LTB
// path, which has already decided its own key and already read
// AbilitiesRemoved off the snapshot (CR 603.10).
//
// The gate still applies, and it applies to the SNAPSHOT: a Case that
// was solved when it died has its solved dies-trigger, and one that
// was not does not. That is the same rule the LKI check next to it
// enforces for ability removal, read off the same object.
func TriggersForKey(key string, lki Card) []TriggeredAbility {
	if CatalogTriggers == nil || key == "" {
		return nil
	}
	return activeOnly(&lki, CatalogTriggers(key), func(t TriggeredAbility) Designation {
		return t.ActiveWhen
	})
}

// CostModifiersForCard is the "spells cost {N} more / less" statics a
// permanent contributes right now, gate applied. Fortune Teller's
// Talent's level-3 reduction is the card that needs it.
func CostModifiersForCard(c Card) []CostModifier { return costModifiersOf(&c) }

// costModifiersOf is CostModifiersForCard without the copy: Card is
// over a kilobyte and this is asked per permanent per walk (#1498).
func costModifiersOf(c *Card) []CostModifier {
	if CatalogCostModifiers == nil {
		return nil
	}
	key := catalogAbilityKeyOf(c)
	if key == "" {
		return nil
	}
	return activeOnly(c, CatalogCostModifiers(key), func(m CostModifier) Designation {
		return m.ActiveWhen
	})
}

// --- the designations themselves ------------------------------------

// SetClassLevelForEffect sets a Class permanent's level (CR 716.2)
// and announces it. The one writer of Card.ClassLevel outside the
// snapshot restore.
//
// The level is a DESIGNATION, not a counter: it is not in
// Card.Counters, so nothing proliferates it, doubles it, or pays a
// counter-removal cost with it, and none of those rules needed a
// clause here to say so.
//
// Levels only ever go UP on a printed card ("this Class's level
// becomes N", activated only at N-1), but nothing here enforces a
// direction — an effect that set a lower level would be honoured,
// which is the conservative reading of a rule no card exercises.
//
// Caller must hold g.mu in write mode.
func (g *Game) SetClassLevelForEffect(cardID uuid.UUID, level int) error {
	card := findBattlefieldCard(g, cardID)
	if card == nil {
		return ErrCardNotFound
	}
	if level < 1 {
		return ErrInvalidParam
	}
	if card.ClassLevel == level {
		return nil
	}
	card.ClassLevel = level
	g.EmitEvent(Event{
		Kind:   EventClassLevel,
		Actor:  card.Controller,
		Source: cardID,
		CardID: cardID,
		Target: cardID,
		Amount: level,
	})
	return nil
}

// SolveCaseForEffect marks a Case solved (CR 719.3) and announces it.
//
// Idempotent, and that matters: a solved Case STAYS solved while it
// is on the battlefield (CR 719.3b), so a second "to solve" trigger
// that somehow resolves must not re-announce and must not re-fire
// whatever watches EventCaseSolved.
//
// Caller must hold g.mu in write mode.
func (g *Game) SolveCaseForEffect(cardID uuid.UUID) error {
	card := findBattlefieldCard(g, cardID)
	if card == nil {
		return ErrCardNotFound
	}
	if card.Solved {
		return nil
	}
	card.Solved = true
	g.EmitEvent(Event{
		Kind:   EventCaseSolved,
		Actor:  card.Controller,
		Source: cardID,
		CardID: cardID,
		Target: cardID,
	})
	return nil
}

// IsSolved reports whether the named battlefield permanent is a
// solved Case. False for anything not on the battlefield, which is
// CR 400.7 — a Case that left is a new object and is not solved.
//
// Caller must hold g.mu.
func (g *Game) IsSolved(cardID uuid.UUID) bool {
	card := findBattlefieldCard(g, cardID)
	return card != nil && card.Solved
}

// ClassLevelFor is the current level of the named battlefield
// permanent, or 0 when it is not on the battlefield. Read by the
// level-up ability's CR 716.2a condition and by the wire view.
//
// Zero rather than 1 for "not found" on purpose: the caller asking is
// asking about a permanent, and "there is no permanent" is not
// "level 1".
//
// Caller must hold g.mu.
func (g *Game) ClassLevelFor(cardID uuid.UUID) int {
	card := findBattlefieldCard(g, cardID)
	if card == nil {
		return 0
	}
	return ClassLevelOf(*card)
}

// HarnessForEffect marks a permanent harnessed (CR 701.64a: "if this
// permanent isn't harnessed, it becomes harnessed") and announces it.
// The one writer of Card.Harnessed outside the snapshot restore.
//
// Idempotent, and that matters exactly as it does for
// SolveCaseForEffect: CR 701.64a is worded as "if … isn't", so
// activating "Harness [this permanent]" a second time (nothing stops
// it — CR 701.64a is an effect, not a legality restriction) must not
// re-announce and must not re-fire whatever watches EventHarnessed.
//
// Caller must hold g.mu in write mode.
func (g *Game) HarnessForEffect(cardID uuid.UUID) error {
	card := findBattlefieldCard(g, cardID)
	if card == nil {
		return ErrCardNotFound
	}
	if card.Harnessed {
		return nil
	}
	card.Harnessed = true
	g.EmitEvent(Event{
		Kind:   EventHarnessed,
		Actor:  card.Controller,
		Source: cardID,
		CardID: cardID,
		Target: cardID,
	})
	return nil
}

// IsHarnessed reports whether the named battlefield permanent is
// harnessed. False for anything not on the battlefield, which is
// CR 400.7 — a permanent that left is a new object and is not
// harnessed.
//
// Caller must hold g.mu.
func (g *Game) IsHarnessed(cardID uuid.UUID) bool {
	card := findBattlefieldCard(g, cardID)
	return card != nil && card.Harnessed
}

// MonstrosityForEffect is the CR 701.37a keyword action "Monstrosity
// N": "If this permanent isn't monstrous, put N +1/+1 counters on it
// and it becomes monstrous." ADR 0071 amendment, #1700. The one
// writer of Card.Monstrous outside the snapshot restore.
//
// Three rules, each a line below:
//
//   - The "isn't monstrous" check is made HERE, at resolution, not at
//     activation. CR 701.37a is an "if", not an activation
//     restriction, so a second activation is legal and simply does
//     nothing — including one activated in response to the first,
//     which finds the permanent already monstrous when it resolves.
//     No counters, no event, no second trigger (CR 701.37c).
//   - The counters go through the CR 614 pipeline, placed by the
//     permanent's controller, so a Doubling Season or a Hardened
//     Scales applies — and, when both do, the CR 616 ordering prompt
//     pauses the placement. The designation and the event are the
//     continuation, so a trigger never sees the creature before its
//     counters are on it.
//   - The event carries N, the ANNOUNCED amount, not the number that
//     landed. "X" in "when this creature becomes monstrous, … X" is
//     the X of the monstrosity instruction (CR 701.37c; Polukranos's
//     ruling), so a doubled placement does not double the trigger.
//
// It becomes monstrous even when the counters are replaced away
// entirely (CR 614.10 / a "can't have counters" effect): the
// instruction's second half is not conditional on the first. N below
// zero is treated as zero.
//
// A permanent that is not on the battlefield does nothing and is not
// an error: the ability's source left in response, which is ordinary
// play, and CR 701.37b says only permanents can become monstrous.
//
// Caller must hold g.mu in write mode.
func (g *Game) MonstrosityForEffect(cardID uuid.UUID, n int) error {
	card := findBattlefieldCard(g, cardID)
	if card == nil || card.Monstrous {
		return nil
	}
	if n < 0 {
		n = 0
	}
	placer := card.Controller
	// #4253 slice 3: the continuation is a registered tail, so an
	// ordering prompt over the counters is a restore point.
	return g.AddCounterByKeyedForEffect(placer, cardID, CounterPlusOne, n, KeyedTail{Ref: tailBecomeMonstrous, Source: cardID, N: n})
}

// tailBecomeMonstrous is "it becomes monstrous" (CR 701.37a), once the
// counters have landed. An on-disk key.
var tailBecomeMonstrous = RegisterTail("engine/become-monstrous", func(g *Game, o TailOutcome) error {
	cardID, n := o.Tail.Source, o.Tail.N
	// Re-find: the placement may have paused on a CR 616 prompt, and
	// the permanent pointer is not stable across an action.
	c := findBattlefieldCard(g, cardID)
	if c == nil || c.Monstrous {
		return nil
	}
	c.Monstrous = true
	g.EmitEvent(Event{
		Kind:   EventBecameMonstrous,
		Actor:  c.Controller,
		Source: cardID,
		CardID: cardID,
		Target: cardID,
		Amount: n,
	})
	return nil
})

// IsMonstrous reports whether the named battlefield permanent is
// monstrous. False for anything not on the battlefield — CR 400.7, a
// permanent that left is a new object and is not monstrous.
//
// Caller must hold g.mu.
func (g *Game) IsMonstrous(cardID uuid.UUID) bool {
	card := findBattlefieldCard(g, cardID)
	return card != nil && card.Monstrous
}

// MountSubtype is the creature type that can be saddled (CR 702.171).
const MountSubtype = "Mount"

// SaddleForEffect makes a Mount saddled until end of turn (CR
// 702.171) — the resolution of a Mount's own saddle ability and of
// every card that says "target Mount … becomes saddled" (Guidelight
// Matrix, Alacrian Armory, Kolodin). ADR 0071 amendment 2026-10-08,
// #2695. The one writer of Card.Saddled outside the snapshot restore.
//
// saddlers are the creatures tapped to pay for the saddle ability, each
// as the object it was when it tapped; nil for a Mount that a spell or
// ability saddled. They are appended to any already recorded this turn,
// because CR 702.171c asks about "creatures that saddled it this
// turn", and a Mount can be saddled twice.
//
// Three rules, each a line below:
//
//   - Only a Mount on the battlefield can become saddled (CR
//     702.171b). Anything else is a quiet no-op, not an error: the
//     ability's source left in response, or the card says "if it's a
//     Mount" and it is not (Alacrian Armory on a Vehicle).
//   - The event fires only when the Mount was NOT already saddled, so a
//     "whenever this becomes saddled" trigger (Stubborn Burrowfiend:
//     "for the first time each turn") cannot see a second saddle.
//     The saddlers are still recorded on the second.
//   - EventBecameSaddled bumps the layer version (layer_listener.go),
//     so "as long as it's saddled" statics switch on.
//
// Caller must hold g.mu in write mode.
func (g *Game) SaddleForEffect(cardID uuid.UUID, saddlers []ObjectRef) {
	c := findBattlefieldCard(g, cardID)
	if c == nil || !c.HasSubtype(MountSubtype) {
		return
	}
	if len(saddlers) > 0 {
		c.SaddledBy = append(append([]ObjectRef(nil), c.SaddledBy...), saddlers...)
	}
	if c.Saddled {
		return
	}
	c.Saddled = true
	g.EmitEvent(Event{
		Kind:   EventBecameSaddled,
		Actor:  c.Controller,
		Source: cardID,
		CardID: cardID,
		Target: cardID,
	})
}

// IsSaddled reports whether the named battlefield permanent is
// saddled. False for anything off the battlefield — CR 400.7.
//
// Caller must hold g.mu.
func (g *Game) IsSaddled(cardID uuid.UUID) bool {
	c := findBattlefieldCard(g, cardID)
	return c != nil && c.Saddled
}

// CrewRecord is one creature tapped to pay one crew or saddle cost
// (CR 702.122b-c, CR 702.171c; ADR 0186 §1). Both sides are OBJECTS, as
// they were when the cost was paid, so the record outlives the Vehicle or
// Mount and the creature alike.
type CrewRecord struct {
	// Saddle is false for a crew cost, true for a saddle cost.
	Saddle bool `json:"saddle,omitempty"`
	// Permanent is the Vehicle or Mount whose ability was activated.
	Permanent ObjectRef `json:"permanent"`
	// Creature is the creature that was tapped to pay.
	Creature ObjectRef `json:"creature"`
}

// recordCrewLocked appends one CrewRecord to the turn's tally. A fresh
// slice every time, never an append into shared capacity: the undo clone
// holds this backing array too (#1238's reason, as exertLocked).
//
// Caller must hold g.mu in write mode.
func (g *Game) recordCrewLocked(saddle bool, permanent, creature ObjectRef) {
	crews := make([]CrewRecord, len(g.TurnTally.Crews))
	copy(crews, g.TurnTally.Crews)
	g.TurnTally.Crews = append(crews, CrewRecord{Saddle: saddle, Permanent: permanent, Creature: creature})
}

// noteCrewAbilityResolvedLocked is CR 702.122e's moment: `item`, an
// activated ability that has just resolved, was a crew ability, so its
// Vehicle "becomes crewed" (#5671). The ability is known by its catalog
// row (a cost with a crew component), read through the item's ability
// ref, so a copy of a crew ability counts (CR 707.10) and so does one
// restored from a snapshot. Nothing happens unless the Vehicle is still
// on the battlefield as the object the ability came from: a Vehicle that
// left has no ability to trigger, and one that came back is a new object
// whose crew ability this was not (CR 400.7).
//
// The resolution is appended to TurnTally.BecameCrewed (a fresh slice,
// for recordCrewLocked's reason) and said as EventBecameCrewed, whose
// Amount is the object's count this turn.
//
// Caller must hold g.mu in write mode.
func (g *Game) noteCrewAbilityResolvedLocked(item *StackItem) {
	if item == nil || item.Kind != StackItemActivated || item.Params.Ability == nil {
		return
	}
	row, _, outcome := resolveActivatedAbilityRef(*item.Params.Ability)
	if outcome == abilityRefLost || row.Cost.Crew <= 0 {
		return
	}
	ref := item.SourceObject
	c := findBattlefieldCard(g, item.SourceCardID)
	if c == nil || ref.ID != c.InstanceID || ref.Epoch != c.ObjectEpoch {
		return
	}
	crewed := make([]ObjectRef, len(g.TurnTally.BecameCrewed))
	copy(crewed, g.TurnTally.BecameCrewed)
	g.TurnTally.BecameCrewed = append(crewed, ref)
	n := 0
	for _, r := range g.TurnTally.BecameCrewed {
		if r == ref {
			n++
		}
	}
	g.EmitEvent(Event{
		Kind:   EventBecameCrewed,
		Actor:  item.Controller,
		Source: c.InstanceID,
		CardID: c.InstanceID,
		Target: c.InstanceID,
		Amount: n,
	})
}

// CrewRecordsForEffect is every creature tapped this turn to pay a crew
// cost (saddle false) or a saddle cost (saddle true) of the object
// `permanent` names, in payment order, departed creatures included. The
// permanent is named by ObjectRef and never looked up, so the answer
// survives the Vehicle or Mount leaving the battlefield; a permanent that
// left and came back is a new object with a different epoch and has no
// records (CR 400.7). The result is the caller's own slice.
//
// Caller must hold g.mu.
func (g *Game) CrewRecordsForEffect(permanent ObjectRef, saddle bool) []CrewRecord {
	var out []CrewRecord
	for _, r := range g.TurnTally.Crews {
		if r.Saddle == saddle && r.Permanent == permanent {
			out = append(out, r)
		}
	}
	return out
}

// CreaturesThatCrewedForEffect is "creatures that crewed it this turn"
// (CR 702.122c) for the Vehicle object `permanent` names: the distinct
// creatures from its crew records that are still on the battlefield as
// the same objects, in first-payment order. A creature that left, or left
// and came back, is a new object that crewed nothing (CR 400.7).
//
// Caller must hold g.mu.
func (g *Game) CreaturesThatCrewedForEffect(permanent ObjectRef) []uuid.UUID {
	return g.creaturesStillHereLocked(g.CrewRecordsForEffect(permanent, false))
}

// CreaturesThatSaddledForEffect is "creatures that saddled it this turn"
// (CR 702.171c) for the Mount object `permanent` names, read the same
// way. One fallback: with no saddle record at all for that object, and
// the Mount still on the battlefield as that object, Card.SaddledBy
// answers instead — a game restored mid-turn from a file written before
// the records existed (ADR 0186 §1).
//
// Caller must hold g.mu.
func (g *Game) CreaturesThatSaddledForEffect(permanent ObjectRef) []uuid.UUID {
	recs := g.CrewRecordsForEffect(permanent, true)
	if len(recs) == 0 {
		m := findBattlefieldCard(g, permanent.ID)
		if m == nil || m.ObjectEpoch != permanent.Epoch {
			return nil
		}
		for _, r := range m.SaddledBy {
			recs = append(recs, CrewRecord{Saddle: true, Permanent: permanent, Creature: r})
		}
	}
	return g.creaturesStillHereLocked(recs)
}

// creaturesStillHereLocked reduces records to the distinct creatures that
// are on the battlefield as the same object, in first-payment order.
//
// Caller must hold g.mu.
func (g *Game) creaturesStillHereLocked(recs []CrewRecord) []uuid.UUID {
	var out []uuid.UUID
	for _, r := range recs {
		c := findBattlefieldCard(g, r.Creature.ID)
		if c == nil || c.ObjectEpoch != r.Creature.Epoch || slices.Contains(out, r.Creature.ID) {
			continue
		}
		out = append(out, r.Creature.ID)
	}
	return out
}

// SaddlersOf is "the creatures that saddled it this turn" (CR
// 702.171c) for the Mount on the battlefield under `mountID`: those
// tapped to pay for its saddle abilities, still on the battlefield as the
// same objects. A creature that left, or left and came back, is a new
// object and is dropped. Empty when the Mount is not on the battlefield.
// Order is the order they tapped in. It is CreaturesThatSaddledForEffect
// asked of the Mount's current object; a reader that must survive the
// Mount leaving asks that with the Mount's ObjectRef instead (ADR 0186).
//
// Caller must hold g.mu.
func (g *Game) SaddlersOf(mountID uuid.UUID) []uuid.UUID {
	m := findBattlefieldCard(g, mountID)
	if m == nil {
		return nil
	}
	return g.CreaturesThatSaddledForEffect(ObjectRef{ID: mountID, Epoch: m.ObjectEpoch})
}

// clearSaddledLocked ends every saddled designation (CR 514.2: "until
// end of turn" ends in the cleanup step). A phase-out already clears
// the designation (phaseOutLocked), so the phased-out zone is swept only
// as a backstop for a restore point written before that rule.
//
// Caller must hold g.mu.
func (g *Game) clearSaddledLocked() {
	cleared := false
	for _, z := range []*Zone{g.Battlefield, g.PhasedOut} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if c := &z.Cards[i]; c.Saddled || len(c.SaddledBy) > 0 {
				c.Saddled = false
				c.SaddledBy = nil
				cleared = true
			}
		}
	}
	if cleared {
		// A gated static (a Mount's "while saddled") just switched off.
		g.layerVersion.Add(1)
	}
}
