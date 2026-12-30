package game

import (
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// targets.go — S20 sub-PR 1: structured targeting. A catalog card
// declares WHAT it can target as a TargetSpec (which zones, which
// players, and a predicate over candidates); the engine turns that
// into the legal-target set the client's picker shows, rejects
// illegal targets at announce (CR 601.2c), and re-checks the same
// predicate at resolution (CR 608.2b) so a Doom Blade whose target
// turned black in response is countered by game rules — not just
// one whose target left.
//
// Before S20 the only structure was Spec.TargetMode, a client hint
// ("creature") with no server-side check: any card ID the client
// sent was accepted. TargetMode survives as the derived hint the
// client uses for banner copy; TargetSpec is the truth.

// TargetSource is WHO AND WHAT is choosing targets: the controller
// making the choice (CR 601.2c) and, for CR 702.16b, the source
// object whose qualities protection is tested against.
//
// Before #662 the targeting choke point received a bare
// `caster uuid.UUID`, which is why ADR 0038 §7 could not write
// protection's targeting check at all. Protection compares the
// quality to the SOURCE — a spell's own colour, an ability's source
// permanent's colour or type — and a red player's colourless artifact
// ability is not red.
//
// Controller is what the spec's CardOK / PlayerOK predicates receive,
// so the ~300 catalog Targets: clauses are untouched by the change.
//
// Exactly one of three constructors is used at each call site:
//
//	SourceObject(controller, card)    a live spell or ability source
//	SourceSnapshot(controller, chars) a value copy the caller kept,
//	                                  because the object may be gone
//	                                  by the time the answer arrives
//	                                  (spell_copy.go's re-target
//	                                  prompt — the original can be
//	                                  countered in between)
//	SourceChooser(controller)         NO source: the cost-payment
//	                                  enumerations that reuse
//	                                  TargetSpec as a predicate and
//	                                  do not target (ADR 0038 §4)
//
// A source-less value is not a hole. specMatchLocked's non-targeting
// half never reaches the protection check, so SourceChooser is a
// DECLARATION that this is not targeting, in the same way
// SpecCandidatesForEffect is. See docs/decisions/0072-protection.md §2.
type TargetSource struct {
	// costHost is the permanent the cost's source is attached to, set by
	// costSourceLocked for IsTheSourcesHost / NotTheSourcesHost (S82 OLD b816).
	costHost uuid.UUID

	// Controller is the player choosing. Always set.
	Controller uuid.UUID

	// Object is the live source, when the caller holds one.
	Object *Card

	// X is the announced X of a spell source (CR 202.3e), so its mana
	// value counts {X} for "protection from mana value N or less".
	// Zero for everything that is not a spell with an X (#2181).
	X int

	// Snapshot is a value copy of the source's characteristics, for
	// a caller whose source may have left by the time the check runs.
	Snapshot *Characteristic

	// Power and Toughness are the source's power and toughness WITH
	// its counters, read from the last-known record of a source that
	// has left the battlefield (CR 608.2h). PTKnown says they are set;
	// the Snapshot's own Power / Toughness leave the counters out.
	// Read through PowerToughness (#2146).
	Power, Toughness int
	PTKnown          bool

	// Departed is the same last-known record, whole, for a clause that
	// reads more than power and toughness off a source that has left
	// the battlefield: who it was blocking (TargetSpec.CombatWithSource)
	// and what it was attached to. DepartedID is the object's id, which
	// the record does not carry (#1863). Nil for a live source.
	Departed   *PermanentInfo
	DepartedID uuid.UUID

	// Trigger is the event that fired the triggered ability this walk
	// belongs to, for a clause described RELATIVE TO THAT EVENT: "target
	// artifact that opponent controls", where "that opponent" is the
	// player the Dragons just dealt combat damage to (Parapet Thrasher,
	// #3860; TargetSpec.ControlledByThatPlayer). Nil for every walk that
	// is not a trigger's — a spell, an activation, a cost payment — and
	// a clause that reads it then admits nothing.
	//
	// Set by WithTrigger at every point a trigger's target walk builds
	// its source (the harvest's fillable check, the mode prompt, each
	// pick step and its answer) and by stackItemSourceLocked from the
	// item's carried context (the resolution re-check, CR 608.2b), so the
	// legal set, the announce gate, the re-check and the bot's moves are
	// one answer.
	Trigger *TriggerContext

	// text is the text change of the object whose clause this is, for a
	// walk with no live Object to lend it (CR 612.2, #3872): a departed
	// source's last-known words (CR 608.2h), or a cost's source on a walk
	// that is not targeting (CostSourceLocked). Read only by lend, so it
	// changes which words a clause names and nothing else: a cost walk
	// that carries it still excludes nothing and compares nothing.
	text *TextWords

	// tribe is the creature type chosen for the ability's source, lent to a
	// COST clause (costSourceLocked) that names it: Etchings of the Chosen's
	// "Sacrifice a creature of the chosen type". A cost walk holds no source
	// object, so OfSourcesChosenType would otherwise read an empty type.
	tribe string

	// casting says Object is a card being CAST (SourceCast), not a spell
	// already on the stack or a permanent: CR 601.2a moves the card to
	// the stack before CR 601.2c's targets are announced, so the card is
	// never a legal target of its own clauses in the zone it is leaving
	// (#4869; Memory's Journey's flashback ruling). Read only by
	// excludesSource, which every announce check and legal-target list
	// shares.
	casting bool

	// announcing says the walk is the ANNOUNCEMENT of an activated
	// ability (CR 602.2b / 601.2c): the activation gate, the legal set the
	// picker and the bot see. SourceActivating sets it; the CR 608.2b
	// re-check never does. Read only by moreCreaturesAsActivatedAdmits and
	// moreLifeAdmits.
	announcing bool

	// spell says the walk's source is a SPELL — a card being cast, a
	// spell on the stack or a copy of one — and not an ability. Set by
	// SourceCast, by stackItemSourceLocked for a spell item and by
	// copyTargetSourceLocked for a spell copy; every other source is an
	// ability's (or no source at all). Read through IsSpell by a clause
	// that refuses abilities and not spells: "can't be the target of
	// abilities from artifact sources your opponents control" (Species
	// 8472, #4973), where CR 702.16b's protection reads both.
	spell bool

	// triggered says the walk's source is a TRIGGERED ability (CR
	// 113.3c), and not a spell or an activated ability (#5718). Set by
	// WithTrigger, which every trigger's target walk builds its source
	// through (the harvest's fillable check, the mode prompt, each pick
	// step and its answer), by stackItemSourceLocked for a triggered item
	// (the resolution re-check, CR 608.2b) and by copyTargetSourceLocked
	// for a copy of one (CR 707.10). Read through IsTriggered by a bar on
	// "spells or activated abilities" (Peace Talks), which a triggered
	// ability passes. A source with neither flag is a spell's walk, an
	// activation's, or no source at all.
	triggered bool

	// castValues is the walked item's StackItem.CastValues, for a clause
	// whose answer was fixed as the spell was cast
	// (TargetSpec.AsCastOpponentSlot, #5860). Nil while the spell is
	// still being cast, when the clause reads the game live.
	castValues map[string]int

	// onlySubtype is the walked clause's TargetSpec.OnlySubtype, set by
	// forClause as specMatchesLocked and specMatchLocked start a TARGETING
	// walk (the legal set, the CR 601.2c announce check and the CR 608.2b
	// re-check all pass through them), so the targeting gate can ask
	// whether this spell or ability can target only one subtype (Wall of
	// Shadows, #5639). Empty on every other walk.
	onlySubtype string

	// modeChooser is the opponent who chose the walked spell's mode
	// (ModeSpec.ChosenByOpponent, #5771): the "that player" a
	// ControlledByModeChooser clause reads. Set by the cast once the mode
	// is chosen, by the parked mode_pick's own source (ModePickSpecLocked)
	// and by stackItemSourceLocked from StackItem.ModeChooser. uuid.Nil
	// on every other walk.
	modeChooser uuid.UUID

	// announced says the walk chooses targets AS a spell is cast, an
	// ability is activated or a triggered ability is put on the stack:
	// the three moments CR 700.13 calls committing a crime. Set by
	// SourceCast, SourceActivating and WithTrigger (and AsAnnouncement for
	// the view's activation rows); cleared by stackItemSourceLocked, so the
	// CR 608.2b re-check never reads it. A copy's or a retarget's new
	// targets are not announced (they are no crime). Read only by
	// crimeBarredLocked (crime_ban.go, S82 S11-06).
	announced bool
}

// AsAnnouncement is this source as the announcement walk of a spell or an
// ability (TargetSource.announced): for a caller that builds a plain
// SourceObject for what it offers as a cast or an activation's targets
// (the view's activated-ability rows), so a "can't commit crimes" bar
// leaves the same targets out there as at the announcement itself.
func (s TargetSource) AsAnnouncement() TargetSource {
	s.announced = true
	return s
}

// forClause is this source judging the target clause `spec`: it carries
// the clause's declared OnlySubtype to the targeting gate (#5639).
func (s TargetSource) forClause(spec *TargetSpec) TargetSource {
	if spec != nil {
		s.onlySubtype = spec.OnlySubtype
	}
	return s
}

// CanTargetOnlySubtype reports whether the clause this source is judging
// declares that it can target only `subtype` (TargetSpec.OnlySubtype),
// compared without regard to case. False on a walk with no clause.
func (s TargetSource) CanTargetOnlySubtype(subtype string) bool {
	return s.onlySubtype != "" && strings.EqualFold(s.onlySubtype, subtype)
}

// IsSpell reports whether the source is a spell (a card being cast, a
// spell on the stack or a copy of one) rather than an ability.
func (s TargetSource) IsSpell() bool { return s.spell }

// IsTriggered reports whether the source is a triggered ability (or a
// copy of one) rather than a spell or an activated ability (#5718).
func (s TargetSource) IsTriggered() bool { return s.triggered }

// WithTrigger is this source judging a clause for the triggered ability
// the event `tc` fired. The source is a triggered ability's either way
// (IsTriggered); a zero context (one that did not Fire, a CR 603.12
// reflexive trigger's) attaches no event.
func (s TargetSource) WithTrigger(tc TriggerContext) TargetSource {
	s.triggered = true
	s.announced = true
	if !tc.Fired() {
		return s
	}
	s.Trigger = &tc
	return s
}

// PowerToughness is the source's power and toughness as a
// "with lesser power" clause compares them: unclamped (a negative
// power is a real value to compare), with counters, and
// layer-computed. A live source is read now; a departed one from its
// last-known record (CR 608.2h). ok is false when the walk has no
// source at all (SourceChooser, a cost payment), in which case a
// relative clause admits nothing rather than everything.
func (s TargetSource) PowerToughness() (power, toughness int, ok bool) {
	switch {
	case s.Object != nil:
		return s.Object.PowerForComparison(), s.Object.CurrentToughness(), true
	case s.PTKnown:
		return s.Power, s.Toughness, true
	case s.Snapshot != nil:
		return s.Snapshot.Power, s.Snapshot.Toughness, true
	}
	return 0, 0, false
}

// sharesNameWith reports whether the source has the same name as c (CR
// 201.2a, S11-14: a name set on either side counts): the live object's
// names, or the snapshot's.
func (s TargetSource) sharesNameWith(c Card) bool {
	switch {
	case s.Object != nil:
		return NamesShared(*s.Object, c)
	case s.Snapshot != nil:
		return CharacteristicSharesName(*s.Snapshot, c)
	}
	return false
}

// loyalty is the number of loyalty counters on the source: the live
// object's, or a departed source's last-known count (CR 608.2h). ok is
// false when the walk has no source object.
func (s TargetSource) loyalty() (int, bool) {
	switch {
	case s.Object != nil:
		return s.Object.Counters[CounterLoyalty], true
	case s.Departed != nil:
		return s.Departed.Counters[CounterLoyalty], true
	}
	return 0, false
}

// counterCount is the number of counters of `kind` on the source: the live
// object's, or a departed source's last-known count (CR 608.2h). ok is false
// when the walk has no source object.
func (s TargetSource) counterCount(kind string) (int, bool) {
	switch {
	case s.Object != nil:
		return s.Object.Counters[kind], true
	case s.Departed != nil:
		return s.Departed.Counters[kind], true
	}
	return 0, false
}

// ObjectRef names the object this walk is relative to, as the
// {instance, epoch} a Card.ExiledWith link records: the live source's
// own epoch, or a departed source's last-known record (CR 608.2h,
// DepartedID plus the record's Epoch). ok is false when the walk has no
// source object at all (SourceChooser, a snapshot-only source), in which
// case "exiled with this" admits nothing rather than everything.
func (s TargetSource) ObjectRef() (PermissionCardRef, bool) {
	switch {
	case s.Departed != nil && s.DepartedID != uuid.Nil:
		return PermissionCardRef{ID: s.DepartedID, Epoch: s.Departed.Epoch}, true
	case s.Object != nil:
		return PermissionCardRef{ID: s.Object.InstanceID, Epoch: s.Object.ObjectEpoch}, true
	}
	return PermissionCardRef{}, false
}

// lend gives the candidate `c` the source's text as its word lens, so a
// clause that names a colour or subtype word reads it as the source's
// text now says it (CR 612.2, ADR 0160's 2026-10-15 amendment): Doom
// Blade's "nonblack" under a Sleight of Mind is "nonblue". A walk with
// no live source object lends nothing, and the printed words stand.
func (s TargetSource) lend(c Card) Card {
	if s.Object != nil {
		return ThroughTextOf(s.Object, c)
	}
	if s.text != nil {
		c.wordLens = s.text
	}
	return c
}

// costSourceLocked is the source a cost-payment walk judges its clause
// under: no source object, as SourceChooser declares (paying a cost
// does not target, ADR 0038 §4), but the words of the clause read as
// the text of the permanent whose ability it is (CR 612.2, #3872):
// Heroism's "Sacrifice a white creature" under a Sleight of Mind is
// "a green creature". The validator, the option walks the view and the
// enumerator share, and the payability checks all build it here, so
// the three agree.
//
// Only a source on the battlefield has changed words (a change lives on
// a permanent or a spell, and a spell's costs are paid before anything
// can change its text), so anything else reads the printed words.
//
// Caller must hold g.mu.
func (g *Game) costSourceLocked(playerID, sourceID uuid.UUID) TargetSource {
	src := SourceChooser(playerID)
	src.text = g.costTextLocked(sourceID)
	if sourceID != uuid.Nil {
		if c := findBattlefieldCard(g, sourceID); c != nil {
			src.tribe = c.NamedTribe
			// The permanent the cost's source is attached to, for the one
			// source-relative gate a cost clause carries ("tap enchanted
			// creature": IsTheSourcesHost). A cost walk still names no source
			// object: it targets nothing and excludes nothing.
			if c.AttachedTo.Kind == TargetCard {
				src.costHost = c.AttachedTo.ID
			}
		}
	}
	return src
}

// costTextLocked is the text change a cost clause of the ability on
// `sourceID` reads its words through (costSourceLocked's rule): the
// permanent's, or nil — the printed words — for anything not on the
// battlefield, uuid.Nil included. The cost walks that match a card with
// no TargetSpec (a set rule's kinds, a reveal, discard or exile clause;
// #3984) lend it with lendCostText.
//
// Caller must hold g.mu.
func (g *Game) costTextLocked(sourceID uuid.UUID) *TextWords {
	if sourceID == uuid.Nil {
		return nil
	}
	if c := findBattlefieldCard(g, sourceID); c != nil {
		return c.TextWords
	}
	return nil
}

// lendCostText gives the cost candidate `c` the text a cost clause reads
// its words through (costTextLocked), as TargetSource.lend does for a
// walk with a TargetSpec. Nil text lends nothing.
func lendCostText(text *TextWords, c Card) Card {
	if text != nil {
		c.wordLens = text
	}
	return c
}

// costCandidatesLocked is specCandidatesLocked for a cost of the ability
// on `sourceID`: the same non-targeting walk, reading the clause's
// words through the source's text (costSourceLocked).
//
// Caller must hold g.mu.
func (g *Game) costCandidatesLocked(playerID, sourceID uuid.UUID, spec *TargetSpec) LegalTargets {
	return g.specMatchesLocked(g.costSourceLocked(playerID, sourceID), spec, false)
}

// SourceObject is the ordinary case: a live spell or ability source.
func SourceObject(controller uuid.UUID, obj *Card) TargetSource {
	return TargetSource{Controller: controller, Object: obj}
}

// SourceCast is SourceObject for a card about to be cast from a zone
// (hand, graveyard, exile, library, ...): the card is the spell's own
// source (CR 702.16b), and it is not a candidate for its own targets,
// because CR 601.2a has moved it to the stack by the time CR 601.2c
// announces them (#4869). The cast gate, the view's cast stamps and the
// bot's enumerator all build their source here, so they agree.
func SourceCast(controller uuid.UUID, obj *Card) TargetSource {
	return TargetSource{Controller: controller, Object: obj, casting: true, spell: true, announced: true}
}

// SourceActivating is SourceObject for the announcement of an activated
// ability (activated.go, legal/abilities.go): the one walk a restriction
// "as you activate this ability" reads (as_activated_more_creatures.go,
// more_life.go).
func SourceActivating(controller uuid.UUID, obj *Card) TargetSource {
	return TargetSource{Controller: controller, Object: obj, announcing: true, announced: true}
}

// SourceSnapshot is the value-copy case (spell_copy.go, an LKI read).
func SourceSnapshot(controller uuid.UUID, chars *Characteristic) TargetSource {
	return TargetSource{Controller: controller, Snapshot: chars}
}

// SourceChooser declares that this walk is NOT targeting: a cost
// payment, a "choose" that is not "target". Only the chooser matters.
func SourceChooser(controller uuid.UUID) TargetSource {
	return TargetSource{Controller: controller}
}

// Characteristics is the source's post-layer characteristics, or nil
// when there is no source object. The live object wins over the
// snapshot: a caller that has both kept the snapshot as a fallback.
func (s TargetSource) Characteristics() *Characteristic {
	if s.Object != nil {
		var ch *Characteristic
		if s.X > 0 {
			ch = SourceCharacteristicsX(s.Object, s.X)
		} else {
			ch = SourceCharacteristics(s.Object)
		}
		if ch != nil && s.spell {
			ch.SourceIsSpell = true
		}
		return ch
	}
	if s.Snapshot != nil && s.spell && !s.Snapshot.SourceIsSpell {
		cp := copyCharacteristic(s.Snapshot)
		cp.SourceIsSpell = true
		return cp
	}
	return s.Snapshot
}

// stackItemSourceLocked names the source of an item that is already
// on the stack — the CR 608.2b re-check's TargetSource, and the one a
// retarget is judged under (retargetSourceLocked).
//
// For a SPELL the item's card is the spell itself and it is on the
// stack, so the lookup always succeeds and reads the spell as it is
// now. A spell never consults the departed-permanent record below: it
// is not a permanent, and a card that was one earlier in the turn is a
// different object now (CR 400.7).
//
// For an ABILITY the source is the permanent that produced it, and
// that permanent can have left between announce and resolution; the
// ability still resolves (CR 603.3d / CR 608.2). Its targets are then
// re-checked against the source AS IT LAST EXISTED ON THE BATTLEFIELD
// (CR 608.2h), which is the Game.lastKnownPermanents record, returned
// as a snapshot. Before #1429 this fell through to the lookup and
// read the card in the zone it went to — its graveyard card, a new
// object with printed characteristics — so protection, hexproof-from
// and "can't be the target of <quality> sources" were judged against
// the wrong object: a source painted red that died could target past
// protection from red, and a red source bleached colourless that died
// made its target illegal. See departedAbilitySourceLocked for which
// object an item names (StackItem.SourceObject, #1418).
//
// An ability whose source object has no record (it was never on the
// battlefield — a graveyard trigger, a channel ability — or it left by
// a route that writes none, CR 800.4a) keeps the lookup, as before.
//
// The spell guard is load-bearing: a spell carries no SourceObject, so
// without it a spell would reach departedAbilitySourceLocked's
// unstamped fallback.
//
// Caller must hold g.mu.
func (g *Game) stackItemSourceLocked(item *StackItem) TargetSource {
	if item == nil {
		return TargetSource{}
	}
	src := g.stackItemSourceBaseLocked(item)
	// #5860: a clause fixed as the spell was cast reads its stamp.
	src.castValues = item.CastValues
	// #5771: "that player controls" reads the opponent who chose the mode.
	src.modeChooser = item.ModeChooser
	// #5718: a triggered item is judged as a triggered ability's walk,
	// whatever its source object is now.
	src.triggered = item.Kind == StackItemTriggered
	if item.Trigger != nil {
		// #3860: a triggered item re-checks a clause that is relative to
		// its event ("that opponent controls") against the event it
		// carries.
		src = src.WithTrigger(*item.Trigger)
	}
	// S11-06: the item is on the stack; its targets were announced
	// already, and a re-check is not a new choice (CR 700.13).
	src.announced = false
	return src
}

// stackItemSourceBaseLocked is stackItemSourceLocked before the trigger
// context is attached.
func (g *Game) stackItemSourceBaseLocked(item *StackItem) TargetSource {
	if item.SourceCardID != uuid.Nil {
		if item.Kind != StackItemSpell {
			if rec, ok := g.departedAbilitySourceLocked(item); ok {
				src := SourceSnapshot(item.Controller, lastKnownSourceCharacteristics(rec))
				src.Power, src.Toughness, src.PTKnown = rec.Power, rec.Toughness, true
				src.Departed, src.DepartedID = &rec, item.SourceCardID
				// #3872: its words as they last were (CR 608.2h).
				src.text = textWordsFromEntries(rec.TextWords)
				return src
			}
		}
		if c, ok := g.LookupCardForEffect(item.SourceCardID); ok {
			if item.Kind == StackItemSpell && item.XValue > 0 {
				// CR 202.3e: a spell's {X} counts as the value it was cast
				// with, which "protection from mana value N or less" reads.
				return TargetSource{Controller: item.Controller, Object: &c, X: item.XValue, spell: true}
			}
			src := SourceObject(item.Controller, &c)
			src.spell = item.Kind == StackItemSpell
			return src
		}
	}
	return SourceChooser(item.Controller)
}

// departedAbilitySourceLocked is the last-known record of the
// permanent an ABILITY item came from, once that permanent has left
// the battlefield (#1429, CR 608.2h), or false while it is still there
// or when there is no record to read.
//
// The object is StackItem.SourceObject (#1418), read through
// SourceObjectForEffect: the exact object the ability came from,
// stamped when the item was made — before costs for an activation, so
// a source sacrificed to its own ability is still "this permanent".
//
//   - That object still on the battlefield: false, and the caller
//     reads it live. Checked first because a record CAN exist for a
//     live epoch — an exit a replacement stopped part-way leaves one
//     (rememberDepartingPermanentLocked).
//   - That object gone: its record, even when the card is back on the
//     battlefield as a new object, which is never the source (CR 400.7).
//   - An object that was never a permanent (a trigger from a card in a
//     graveyard, an ability activated from a hand) has no record, so
//     the caller reads the card where it is — which IS that object.
//
// An item with no stamp was restored from a snapshot written before
// #1418. It keeps the instance-ID rule departedDamageSourceLocked
// applies to a damage source (#1419): the card's last battlefield
// object, only while the card has not moved since it left (current
// epoch = recorded + 1). That rule names the LAST permanent the card
// was, which is not always the ability's source, and is the reason
// the stamp exists.
//
// Caller must hold g.mu.
func (g *Game) departedAbilitySourceLocked(item *StackItem) (PermanentInfo, bool) {
	if item.SourceObject.ID != item.SourceCardID {
		return g.departedDamageSourceLocked(item.SourceCardID, nil)
	}
	ref, ok := g.SourceObjectForEffect(item)
	if !ok {
		return PermanentInfo{}, false
	}
	if c := findBattlefieldCard(g, ref.ID); c != nil && c.ObjectEpoch == ref.Epoch {
		return PermanentInfo{}, false
	}
	return g.lastKnownPermanentLocked(ref)
}

// lastKnownSourceCharacteristics is a departed permanent's record as a
// source's characteristics: a copy of what it last had on the
// battlefield, with the controller filled from the record when the
// characteristic has none — SourceCharacteristics' rule, since
// CR 702.16k and "your opponents control" read it off the snapshot.
func lastKnownSourceCharacteristics(rec PermanentInfo) *Characteristic {
	ch := copyCharacteristic(&rec.Characteristic)
	if ch.Controller == uuid.Nil {
		ch.Controller = rec.Controller
	}
	// The protection-source facts a departed permanent last had
	// (#2181, #2145): its mana value and its Ring-bearer designation,
	// neither of which survives the zone change on the card itself.
	ch.SourceManaValue, ch.SourceManaValueKnown = rec.ManaValue, true
	ch.SourceRingBearer = rec.RingBearer
	ch.SourceIsPermanent = true
	ch.SourceCastThisTurn = rec.CastThisTurn
	ch.SourceModified = rec.Modified
	ch.SourceCounters = copyCounterMap(rec.Counters)
	ch.SourcePrinted = rec.Printed
	stampLastKnownOracleFacts(ch, rec.Copiable)
	if rec.Printed != nil {
		ch.SourceArtTags, ch.SourceArtTagged = rec.Printed.ArtTags, rec.Printed.ArtTagged
	}
	return ch
}

// TargetClause is ONE clause of a target statement: one predicate,
// chosen Min..Max times. It is an ALIAS for TargetSpec, not a second
// type — a TargetSpec *is* its first clause, and a statement with
// more than one clause hangs the rest off it in Rest (#764, ADR
// 0065 §1). That shape is what lets a cost-payment predicate
// (AbilityCost.SacrificeOther and friends), a mode option's clause
// and a two-slot spell all be the same struct walked by the same
// code, with one predicate struct in the tree.
//
// Read a clause list with ClauseCount / Clause (allocation-free) or
// Clauses (convenient). Never read Rest off a clause you got from
// one of those: the list is flat by construction and Register
// refuses a nested Rest at boot.
type TargetClause = TargetSpec

// TargetSpec declares a spell's or ability's target clause: one
// predicate, chosen Min..Max times. "Target creature" is 1 / 1;
// "two target creatures" 2 / 2; "up to three target cards" 0 / 3;
// "any number of targets" 1 / 0 (Max 0 = unbounded). Targets are
// distinct unless AllowSame (CR 115.3: one object can't be chosen
// more than once for a single instance of the word "target").
// Announce-time order is preserved on StackItem.Targets, so a
// positional clause ("2 damage to any target and 1 damage to any
// other target") reads Targets[0] / Targets[1].
type TargetSpec struct {
	// Relation requires a candidate to be related to the single target
	// of an earlier clause in the same mode occurrence (#1943).
	Relation *TargetRelation

	// Mode is the client-facing hint derived from the spec: "any",
	// "player", "creature", "permanent", "stack_spell",
	// "stack_ability", "stack_item", "card_in_graveyard",
	// "card_in_exile". Drives
	// banner copy and which surfaces enter targeting mode; legality
	// itself comes from LegalTargets, not from Mode.
	//
	// The three stack hints differ only in the sentence the banner
	// writes — "a spell on the stack", "an ability on the stack", "a
	// spell or ability on the stack" (#1211). All three light up the
	// same surface (the stack overlay) and all three obey the same
	// legal set; a picker that read Mode for legality would be
	// reading a hint as a rule.
	Mode string

	// Label is the human-readable targeting clause, shown in the
	// picker banner: "target non-black creature".
	Label string

	// OnlySubtype is the one subtype this clause can ever target, declared
	// by a catalog clause whose spell or ability can target nothing else
	// ("Destroy target Wall."). CardOK is a closure and can't say so
	// itself, and Wall of Shadows' "can't be the target of spells that can
	// target only Walls or of abilities that can target only Walls" asks
	// exactly that (SourceTargetingBar.OnlySubtypeClause, #5639). Data,
	// not a predicate: the targeting gate reads it off the clause being
	// walked. A clause declares it only when every target clause of its
	// spell or ability (of the chosen mode, CR 700.2a) names the subtype,
	// so "target creature that target Wall blocked" (Glyph of Delusion)
	// and its Wall clause leave it empty. Empty is the default and means
	// "not only one subtype", which no bar refuses.
	OnlySubtype string

	// KeywordBlind declares that CardOK reads no keyword ability of the
	// candidate or of anything else: a plain "target creature"
	// (effects.TargetCreature with no predicate). CardOK is a closure and
	// can't say so itself, and "target creature without flying" is judged
	// again as the ability resolves (CR 608.2b), so the trigger-order check
	// asks for a batch that also grants keywords unless the clause
	// declares it (trigger_keyword_grant.go, #8089). False is the
	// conservative value. TestKeywordBlindClausesReadNoKeyword
	// (cards/effects) holds every declaration to it.
	KeywordBlind bool

	// Players allows seated, non-eliminated players as targets,
	// filtered by PlayerOK when set.
	Players bool

	// Zones lists the card zones a card target may live in
	// (ZoneBattlefield, ZoneStack, ZoneGraveyard, ZoneExile, and since
	// S9-04 ZoneCommand and ZoneHand). Empty means no card targets.
	Zones []ZoneKind

	// FollowsCommander marks an Aura's enchant clause as a Commander
	// enchantment's (S9-04, attach_commander.go): "This aura enchants a
	// commander creature, and remains attached to the creature as it
	// moves between any face-up zones." The Aura stays attached to the
	// commander card across its zone changes (no CR 400.7 epoch pin) while
	// that card is on the battlefield, in a command zone, a graveyard,
	// face-up exile or on the stack, and is judged by this clause only on
	// the battlefield.
	FollowsCommander bool

	// CardOK is the candidate predicate for card targets. Receives
	// the live game, the caster, the candidate, and the zone it was
	// found in. Nil means every card in Zones qualifies.
	//
	// Runs under g.mu (read or write). MUST NOT call public locking
	// mutators; read-only *ForEffect accessors are fine.
	CardOK func(g *Game, caster uuid.UUID, c Card, zone ZoneKind) bool

	// RelativeToSource is the clause described RELATIVE TO ITS SOURCE:
	// "target creature with lesser power", "with power less than or
	// equal to this creature's power" (#2146). CardOK cannot say it: it
	// is handed the caster, not the object whose ability this is. Every
	// comparison must hold. They are applied wherever CardOK is, so the
	// legal set, the announce check (CR 601.2c), the resolution re-check
	// (CR 608.2b) and the client's and the bot's candidate lists are one
	// answer. Reading the source's power in a TargetsFrom instead fixes
	// the bound when the trigger is built, and a source pumped in
	// response leaves a stale clause.
	//
	// It is DATA, not a closure, on purpose: a spec rides a paused
	// prompt and a stack item, and a func there is a restore-point
	// blocker (closure_fields.txt). The source is src.PowerToughness():
	// the live object while it stands, its last-known information once
	// it has left (CR 608.2h). With no source at all every candidate is
	// refused, so a walk that cannot say what it is relative to never
	// admits more than printed. Build one with effects.RelativeToSource.
	RelativeToSource []SourceComparison

	// CombatWithSource is the clause described by what the source (or
	// the creature it is attached to) is DOING in combat: "target
	// creature it's blocking" (Wall of Vipers, Goblin Snowman),
	// "target creature with flying blocked by this creature" (Whip
	// Vine), "target creature that's blocking equipped creature"
	// (Plasma Caster) (#1863). Like RelativeToSource it is data judged
	// beside CardOK in the one shared walk, so the legal set, the
	// announce check (CR 601.2c), the resolution re-check (CR 608.2b),
	// the client's picker and the bot's moves agree, and a creature
	// that has left combat in response is an illegal target (CR
	// 506.4). The zero value says nothing. A source that has left the
	// battlefield is read from its last-known record (CR 608.2h); with
	// no source at all, or a host that is gone, the clause admits
	// nothing, never everything. Build one with effects.BlockedBySource
	// / BlockingSource / BlockingEquipped.
	CombatWithSource SourceCombat

	// ExiledWithSource is "exiled with this": the candidate must carry
	// Card.ExiledWith naming the clause's own source, as the very
	// object it is (CR 607.2a, CR 400.7) -- The Darkness Crystal's
	// "target creature card exiled with The Darkness Crystal" (#3259,
	// ADR 0019's 2026-10-13 amendment). Pair it with Zones
	// {ZoneExile}; it reads a link only a card in exile carries.
	//
	// DATA, not a closure, for the reason RelativeToSource is: CardOK
	// is handed the caster and the candidate, never the object whose
	// ability this is, and a spec rides a paused prompt and a stack
	// item. It is judged in the one shared walk beside CardOK, so the
	// legal set, the announce check (CR 601.2c), the resolution
	// re-check (CR 608.2b), the client's picker and the bot's moves are
	// one answer. The source is TargetSource.ObjectRef: the live object
	// while it stands, its last-known record once it has left (CR
	// 608.2h). With no source at all the clause admits NOTHING. Build
	// one with effects.ExiledWithThis.
	ExiledWithSource bool

	// NotPhasedOutWithSource is "that hasn't been phased out with this
	// <source>" (Ferris Wheel, S9-03, dice_visit_phase.go): the candidate,
	// as the object it is now, has never been phased out by the source
	// object's effect (PhasedOutWithForEffect reads the game's log). DATA,
	// not a closure, for the reason ExiledWithSource is. With no source
	// object it admits every candidate: nothing was phased out with it.
	NotPhasedOutWithSource bool

	// OwnedBySourceOwner is "with the same owner as this spell": the
	// candidate's owner must be the clause's source's owner — mutate's
	// target (CR 702.140a, ADR 0223), which is not always the caster's
	// own creature (a spell cast from another player's cards targets
	// that player's). DATA judged in the shared walk beside CardOK, for
	// the reason ExiledWithSource is. With no source object the clause
	// admits nothing.
	OwnedBySourceOwner bool

	// NotSourceOwner is "target player other than this artifact's owner"
	// (Crown of Doom): a player target must not be the clause's source's
	// OWNER, whoever controls it now. DATA judged in the shared player
	// walk, for the reason OwnedBySourceOwner is. With no source object
	// the owner is unknown and the clause admits every player.
	NotSourceOwner bool

	// NotSourceController is "target player who doesn't control this
	// creature" (Hangman, whose ability any player may activate): a player
	// target must not be the clause's source's CONTROLLER now, whoever
	// activated it. DATA judged in the shared player walk beside
	// NotSourceOwner. With no source object the controller is unknown and
	// the clause admits every player.
	NotSourceController bool

	// OfSourcesChosenType is "target card of the chosen type": the
	// candidate must have the creature type chosen for the clause's own
	// source as it entered (Card.NamedTribe, CR 614.12) — Dawn-Blessed
	// Pennant's "{2}, {T}, Sacrifice this artifact: Return target card
	// of the chosen type from your graveyard to your hand". DATA, for the
	// reason ExiledWithSource is: CardOK never sees the source. The
	// source is the live object while it stands and its last-known
	// record once it has left (PermanentInfo.NamedTribe, CR 608.2h), so
	// a sacrifice paid as the cost does not forget the type. With no
	// source, or none chosen, the clause admits nothing. Build one with
	// effects.OfTheChosenType.
	OfSourcesChosenType bool

	// NotOfSourcesChosenType is OfSourcesChosenType negated: "target
	// creature that isn't of the chosen type" (Callous Oppressor's "{T}:
	// Gain control of target creature that isn't of the chosen type for as
	// long as this creature remains tapped"). The candidate must NOT have
	// the creature type chosen for the clause's own source (changeling
	// included, CR 702.73a), read live or off its last-known record (CR
	// 608.2h) as OfSourcesChosenType reads it. With no source, or none
	// chosen, no candidate has the chosen type, so every candidate is
	// admitted. Build one with effects.NotOfTheChosenType.
	NotOfSourcesChosenType bool

	// OfSourcesChosenColor is "target permanent of the chosen color": the
	// candidate must be the color chosen for the clause's own source as it
	// entered (Card.ChosenColor, CR 614.12) — Pentarch Paladin's "{W}{W},
	// {T}: Destroy target permanent of the chosen color". DATA, for the
	// reason OfSourcesChosenType is: CardOK never sees the source. The
	// source is the live object while it stands and its last-known record
	// once it has left (PermanentInfo.ChosenColor, CR 608.2h). With no
	// source, or no color chosen, the clause admits nothing. A source that
	// chose several colors (Card.ChosenColor holds letters) admits a
	// candidate of any of them. Build one with effects.OfTheChosenColor.
	OfSourcesChosenColor bool

	// OfSourcesChosenName is "target spell with the chosen name": the
	// candidate must have the card name chosen for the clause's own source
	// as it entered (Card.ChosenName, CR 614.12) — Declaration of Naught's
	// "{U}: Counter target spell with the chosen name". DATA, for the
	// reason OfSourcesChosenType is: CardOK never sees the source. The
	// source is the live object while it stands and its last-known record
	// once it has left (PermanentInfo.ChosenName, CR 608.2h). The name is
	// matched as SpellOrLandHasName matches it: only the face being cast,
	// both halves of a fused split spell. With no source, or no name
	// chosen, the clause admits nothing. Build one with
	// effects.WithTheChosenName.
	OfSourcesChosenName bool

	// SameNameAsExiledWithSource is "target spell with the same name as a
	// card exiled with this creature" (Mindreaver, CR 607.2a): the
	// candidate must share its name with a card in exile whose
	// Card.ExiledWith names the clause's source object. DATA, for the
	// reason ExiledWithSource is: CardOK never sees the source. A walk
	// with no source object, or a source with nothing exiled with it,
	// admits nothing. Build one with effects.SameNameAsCardExiledWithThis.
	SameNameAsExiledWithSource bool

	// ControlledByThatPlayer is "that opponent controls" / "that player
	// controls" on a TRIGGERED ability's clause: the candidate must be
	// controlled by the player the triggering event's Target names -- the
	// player the Dragons dealt combat damage to (Parapet Thrasher's
	// "Destroy target artifact that opponent controls", #3860). A
	// candidate controlled by anyone else is not offered, announced or
	// kept at resolution.
	//
	// DATA, not a closure, for the reason RelativeToSource is: CardOK is
	// handed the caster and the candidate, never the event, so a closure
	// cannot say "that player", and a mode's clause is fixed on the card
	// before the trigger exists. It is judged beside CardOK in the one
	// shared walk (sourceAdmits), so the mode prompt (a bullet with no
	// such artifact is not on offer, CR 603.3c), the legal set, the
	// announce check (CR 601.2c), the resolution re-check (CR 608.2b), the
	// client's picker and the bot's moves are one answer. The event is
	// TargetSource.Trigger; a walk with none -- a spell, an activation --
	// admits NOTHING, never everything. Build one with
	// effects.ControlledByThatPlayer.
	ControlledByThatPlayer bool

	// AttackingThatPlayer is "creature that's attacking that player" on a
	// TRIGGERED ability's clause (Echoing Assault, #5368): the candidate
	// must be attacking the player the triggering event's Target names. A
	// creature attacking a planeswalker or battle that player controls is
	// not attacking that player (CR 508.3e). DATA, judged in sourceAdmits
	// for ControlledByThatPlayer's reasons; a walk with no fired trigger
	// admits NOTHING. Build it with effects.AttackingThatPlayer.
	AttackingThatPlayer bool

	// ControlledByEventActor is "…that player controls" where that player is
	// the triggering event's ACTOR, the controller of whatever caused it
	// (Black Bolt, Inhuman King: "Whenever Black Bolt becomes the target of
	// a spell or ability an opponent controls, destroy target nonland
	// permanent that player controls", #4707). ControlledByThatPlayer's twin
	// for an event whose Target is the thing acted on and whose Actor is the
	// player to answer: on EventBecomesTarget the Target is Black Bolt and
	// the Actor controls the targeting spell or ability. A candidate
	// controlled by anyone else is not offered, announced or kept at
	// resolution.
	//
	// DATA, judged in sourceAdmits for ControlledByThatPlayer's reasons, and
	// like it admits NOTHING on a walk with no fired trigger or an event
	// naming no Actor. Build it with effects.ControlledByThatEventActor.
	ControlledByEventActor bool

	// ControlledByEventLeaveController is "…that opponent controls" where that
	// opponent is the controller of the spell or ability whose resolution
	// moved the permanent in the triggering event (Event.LeaveController): Karmic Justice's
	// "Whenever a spell or ability an opponent controls destroys a
	// noncreature permanent you control, you may destroy target permanent
	// that opponent controls" (#5929). ControlledByEventActor's twin for a
	// zone move, whose Actor is not the player behind it. DATA, judged in
	// sourceAdmits for ControlledByThatPlayer's reasons, and like it admits
	// NOTHING on a walk with no fired trigger or an event with no recorded
	// leave controller. Build it with effects.ControlledByThatEventLeaveController.
	ControlledByEventLeaveController bool

	// ManaValueAtMostEventAmount is "with mana value X or less, where X is
	// the amount of damage" the triggering event dealt (Venerable Warsinger:
	// "return target creature card with mana value X or less from your
	// graveyard to the battlefield, where X is the amount of damage this
	// creature dealt to that player"). The bound is the triggering event's
	// Amount, fixed when the trigger fires, so it is known when the target
	// is chosen (CR 603.3d) and when it is re-checked on resolution (CR
	// 608.2b).
	//
	// DATA, not a closure, for ControlledByThatPlayer's reasons: CardOK is
	// handed the caster and the candidate, never the event. Judged in
	// sourceAdmits; a walk with no fired trigger (a spell, an activation)
	// admits NOTHING, never everything. Build it with
	// effects.ManaValueAtMostTheEventAmount.
	ManaValueAtMostEventAmount bool

	// ManaValueEqualsEventAmount is "with mana value X", where X is the
	// triggering event's Amount (Webstrike Elite: "When you cycle this
	// card, destroy up to one target artifact or enchantment with mana
	// value X", X being the cycling cost's X, #4464). ManaValueAtMostEventAmount's
	// twin for an exact value: fixed when the trigger fires, so it is known
	// when the target is chosen (CR 603.3d) and re-checked on resolution
	// (CR 608.2b). DATA, judged in the same gate; a walk with no fired
	// trigger admits NOTHING. Build it with
	// effects.ManaValueEqualsTheEventAmount.
	ManaValueEqualsEventAmount bool

	// OpponentSlot is "for each opponent, … target … that player
	// controls" with a REQUIRED pick per opponent (Blatant Thievery,
	// #4128): the clause belongs to the n-th seat (1-based) after the
	// chooser's in turn order. A candidate must be controlled by the live
	// player in that slot, and the clause is required (its Min) only
	// while that seat holds a live opponent -- at a two-player table the
	// second and third clauses are not required, and neither is one whose
	// opponent has been eliminated (CR 800.4a). Zero is no slot.
	//
	// DATA, not a closure, for the reason RelativeToSource is, and
	// judged in the one shared walk (opponentSlotAdmits) so the legal
	// set, the announce check (CR 601.2c), the resolution re-check (CR
	// 608.2b), the client's picker and the bot's moves are one answer;
	// the required-ness is Game.ClauseMinForEffect. Build it with
	// effects.ForNthOpponent.
	OpponentSlot int

	// SlotEachPlayer makes OpponentSlot count every other player, a
	// teammate included: "for each PLAYER, … target … that player
	// controls" (Vaevictis Asmadi, the Dire; #8732). Without it a
	// teammate is not counted (CR 102.3). Build it with
	// effects.ForNthPlayer.
	SlotEachPlayer bool

	// SlotSkipsEmpty makes an OpponentSlot clause of a TRIGGERED ability
	// ask nothing of a player who controls no legal target, instead of
	// CR 603.3d removing the whole ability; a player who does control one
	// must still be targeted. Sylvan Primordial's ruling (#9738). Vaevictis
	// Asmadi, the Dire's ruling is the opposite, so it is a card's own
	// answer and not a slot's. A spell can't use it: its announce check
	// has only clauseMinLocked, and would let the caster skip anyone.
	SlotSkipsEmpty bool

	// AsCastOpponentSlot and AsCastMinPoison are "for each opponent who
	// has N or more poison counters as you cast this spell, … target …
	// from that player's graveyard" (Geth's Summons, #5860): the clause
	// belongs to the n-th seat (1-based) after the chooser's, the
	// candidate must be owned by that opponent, and that opponent must
	// have had AsCastMinPoison or more poison counters as the spell was
	// cast. The poison is judged live while the spell is announced (CR
	// 601.2c) and fixed on the item as the cast completes (CR 601.2i), so
	// the CR 608.2b re-check never re-judges it. DATA, judged in
	// sourceAdmits (as_cast_opponent.go). Zero slot is no gate. Build it
	// with effects.ForNthOpponentPoisonedAsCast.
	AsCastOpponentSlot int
	AsCastMinPoison    int

	// TappedOnlyAsCast is "You can't choose an untapped creature as this
	// spell's target as you cast it" (Enthralling Hold, #6168): a
	// candidate card must be tapped, but only on the walk of the card
	// being CAST (TargetSource.casting, CR 601.2c) — the legal set the
	// picker and the bot see and the announce check. The CR 608.2b
	// re-check, a copy's new targets and an Aura's CR 704.5m enchant
	// check never read it, so the Aura still resolves and stays attached
	// after the creature untaps. DATA, judged in sourceAdmits
	// (tapped_as_cast.go).
	TappedOnlyAsCast bool

	// ChosenByOpponent is "target … of an opponent's choice" (#2055,
	// ADR 0019's 2026-10-16 amendment): as the spell or ability is put
	// on the stack, its controller chooses one of their opponents, and
	// THAT opponent chooses this clause's targets (CR 601.2c, CR
	// 602.2b, CR 603.3d; the Nova Pentacle, Evangelize and Volcanic
	// Offering rulings). The controller still controls the spell or
	// ability and is still the player targeting: legality is judged
	// for the controller exactly as for any other clause, so an
	// opponent cannot name their own hexproof creature (the Cuombajj
	// Witches ruling).
	//
	// DATA, not a prompt shape: the announce paths (opponent_target.go)
	// leave such a clause out of the controller's own picks, ask the
	// controller which opponent, and ask that opponent for the picks;
	// the client's walk and the bot's enumerator skip it the same way.
	// Build it with effects.OfAnOpponentsChoice.
	ChosenByOpponent bool

	// ChosenByFirstTargetsController narrows a ChosenByOpponent clause's
	// chooser to one player: the controller of the permanent picked for
	// the first clause (slot 0) of the same mode. Mogg Assassin's "You
	// choose target creature an opponent controls, and that opponent
	// chooses target creature" (#6171): in a multiplayer game "that
	// opponent" is not the controller's to name, so the engine names them
	// (opponentChoosersForStepLocked) and asks no "which opponent"
	// question. Everything else about the clause is ChosenByOpponent's:
	// legality is judged for the ability's controller (CR 601.2c, CR
	// 115.1). Meaningless without ChosenByOpponent; effects.Register
	// refuses it alone and on the first clause. Build it with
	// effects.OfTheFirstTargetsController.
	ChosenByFirstTargetsController bool

	// ChosenByTriggerActor is "target … that player controls of their
	// choice" on a triggered ability (#1997, ADR 0019 amendment
	// 2026-10-23): the player the triggering event names as its Actor
	// chooses this clause's targets, not the ability's controller. The
	// Abyss's "At the beginning of each player's upkeep, destroy target
	// nonartifact creature that player controls of their choice" is
	// chosen by the player whose upkeep it is, who may be the controller
	// (the 2004 ruling: "The controller of The Abyss controls the
	// ability, but the current player chooses what gets destroyed").
	//
	// As with ChosenByOpponent the controller still controls the ability
	// and is still the player targeting, so legality is judged for the
	// controller (hexproof keeps an upkeep player's own creature out of
	// an opponent's Abyss). Unlike it there is no question of WHICH
	// player: the event names them, so nothing is recorded on the item
	// and the CR 608.2b re-check reads the same event. With
	// ControlledByChooser it is "that player controls". Triggers only;
	// effects.Register refuses it on a spell, an activation, a mode or a
	// divided clause. Build it with effects.OfThatPlayersChoice.
	ChosenByTriggerActor bool

	// ChosenByDefendingPlayer is "target … of defending player's choice"
	// on an attack trigger (Erithizon, S82 OLD b698): the defending player,
	// the player the attacking creature attacks (or the controller of the
	// planeswalker, or the protector of the battle, it attacks; CR 506.2),
	// chooses this clause's targets, not the ability's controller. Like
	// ChosenByTriggerActor the controller still controls the ability and is
	// still the player targeting, so legality is judged for the controller;
	// unlike it, the chooser is read off the attack the event announced, not
	// off the event's Actor (the attacking player). Triggers whose event is
	// an attack only; effects.Register refuses it elsewhere. Build it with
	// effects.OfDefendingPlayersChoice.
	ChosenByDefendingPlayer bool

	// Harmful says the clause's effect hurts the permanent it picks:
	// The Abyss's "destroy target nonartifact creature that player
	// controls of their choice" (#4249). Nothing else on a pick_target
	// prompt says which way the pick cuts, and a bot that picks for
	// itself (the Abyss on its controller's own upkeep, where the chooser
	// is the controller and no `chosen_for` is set) would otherwise score
	// every permanent it controls the same and give up the first listed.
	// Read by the wire only (LegalTargetsView.Harmful on a pick_target
	// prompt), never by a rule. Build it with effects.Harmful; Register
	// refuses it on a clause that cannot pick a permanent.
	Harmful bool

	// Beneficial says the clause's effect helps the permanent or the
	// player it picks: Bristly Bill's "put a +1/+1 counter on target
	// creature" (#6572), Fertilid's "target player searches" (#6715).
	// The mirror of Harmful: nothing else on a pick_target prompt says
	// which way the pick cuts, and a bot would otherwise price an
	// opponent's creature as a removal target and grow it. Read by the
	// wire (LegalTargetsView.Beneficial) and by one advisory reading:
	// smart auto-pass's answers_now verdict, where the seat's own
	// trigger aimed at its own permanent under a Beneficial clause is no
	// threat to it (#7822, StackItem.TargetClauseBeneficial). It is not
	// read by any game rule. A clause that picks without changing what
	// it picks (a token copy of it, a copy onto the source) is declared
	// Beneficial too: it takes nothing from it. Build it
	// with effects.Beneficial; Register refuses it on a clause that
	// can pick neither a permanent nor a player, and together with
	// Harmful.
	Beneficial bool

	// ControlledByChooser is "… they control" on a ChosenByOpponent
	// clause: the candidate must be controlled by the opponent who
	// chooses it (Evangelize, Preacher, Arena). The opponent is bound
	// onto the per-announcement clause copy (chooser below) once the
	// controller has named them, and onto the item for the CR 608.2b
	// re-check and a CR 115.7 retarget ("the new target must be a
	// creature controlled by the chosen opponent"). A copy with no
	// opponent bound yet -- the legal set a snapshot ships before
	// anyone is chosen -- admits a creature any opponent of the
	// controller controls: the superset, as ManaValueAtMostX's unbound
	// set is. Meaningless without ChosenByOpponent; effects.Register
	// refuses it alone. Build it with effects.TheyControl.
	ControlledByChooser bool

	// ControlledByAnotherThanChooser is "… another player controls" on a
	// ChosenByTriggerActor clause, where "another" is relative to the
	// player who chooses, not to the ability's controller: Confusion in
	// the Ranks' "its controller chooses target permanent another player
	// controls" (#5739). The candidate must be controlled by someone
	// other than the chooser, so the controller's own permanents ARE on
	// offer when someone else chooses. ControlledByChooser's opposite,
	// read through the same event at announce and at the CR 608.2b
	// re-check; a walk with no chooser admits nothing. Meaningless
	// without ChosenByTriggerActor; effects.Register refuses it alone and
	// beside ControlledByChooser. Build it with effects.AnotherPlayerControls.
	ControlledByAnotherThanChooser bool

	// ControlledByModeChooser is "… that player controls" on a bullet of
	// a spell whose mode an opponent chooses (ModeSpec.ChosenByOpponent,
	// #5771): Fatal Lore's "destroy up to two target creatures that
	// player controls", where "that player" is the opponent who chose
	// the mode. Read off the walk's source (TargetSource.modeChooser),
	// which the cast sets once the mode is chosen and the item carries
	// for the CR 608.2b re-check (StackItem.ModeChooser). A walk with no
	// chooser yet -- a view of the card before it is cast -- admits a
	// permanent any opponent of the controller controls, the superset,
	// as ControlledByChooser's unbound set is. Meaningless outside such
	// a bullet; effects.Register refuses it there. Build it with
	// effects.ThatPlayerControls.
	ControlledByModeChooser bool

	// IsModeChooser is "target opponent" on a bullet of a spell whose mode
	// that opponent chooses: Truth or Dare's "Target opponent chooses one
	// —" (seam S8-08). The mode is chosen first (CR 601.2b, CR 700.2e) by
	// the opponent the caster names, and the target is chosen after (CR
	// 601.2c): the only player this clause admits is that opponent, judged
	// for the caster like any target (hexproof and shroud keep an opponent
	// from being named at all, since then no bullet is choosable with them,
	// CR 700.2a), and re-checked as the spell resolves (CR 608.2b). Read
	// off the walk's source (TargetSource.modeChooser) as
	// ControlledByModeChooser is; a walk with no chooser yet admits any
	// opponent of the controller, the superset. Meaningless outside such
	// a bullet; effects.Register refuses it there. Build it with
	// effects.TheOpponentWhoChoseTheMode.
	IsModeChooser bool

	// afterOpponentMode marks a per-announcement clause copy that belongs
	// to a bullet an opponent chose (#5771): the caster's payload could
	// not name its targets, because the mode was not known when it was
	// sent, so the cast parks on it and asks the caster (opponent_mode.go).
	// Set only on the copies AnnouncedClauses hands out, never on a
	// catalog clause.
	afterOpponentMode bool

	// SharesCardTypeWithEventObject is "that shares a card type with
	// it" on a TRIGGERED ability's clause, where "it" is the object the
	// triggering event is about: the permanent that entered, for
	// Confusion in the Ranks (#5739). The candidate must have at least
	// one card type (CR 205.2a) in common with that object, read as it
	// is now while the same object (CR 400.7) is on the battlefield, so
	// the 2004 ruling's "both when the target is chosen and when the
	// ability resolves" holds, and from its last-known record once it
	// has left (CR 608.2h). DATA, judged in sourceAdmits for
	// ControlledByThatPlayer's reasons; a walk with no fired trigger or
	// no event object admits NOTHING. Build it with
	// effects.SharesACardTypeWithIt.
	SharesCardTypeWithEventObject bool

	// ManaValueEqualsEventObject is "with the same mana value" on a
	// TRIGGERED ability's clause, where the comparison is with the object
	// the triggering event is about: the permanent that entered, for Boxing
	// Ring's "it fights up to one target creature you don't control with
	// the same mana value". The bound is the mana value the trigger's
	// CR 603.10 snapshot recorded (ObjectSnapshot.ManaValue), so it is
	// known when the target is chosen (CR 603.3d) and re-checked on
	// resolution (CR 608.2b) even once the object has gone. DATA, judged
	// in the same shared walk; a walk with no fired trigger or no event
	// object admits NOTHING. Build it with effects.WithTheSameManaValueAsIt.
	ManaValueEqualsEventObject bool

	// MoreCreaturesThanChooser is "target player who controls more
	// creatures than they do and is their opponent" on a
	// ChosenByTriggerActor clause, where they are the player who chooses
	// (Oath of Druids' upkeep player, #6100): a player candidate must be
	// someone other than the chooser who controls more creatures than the
	// chooser does. DATA, judged beside PlayerOK in the player walk
	// (playerChooserAdmits, more_creatures_than_chooser.go), so the legal
	// set, the announce check (CR 601.2c) and the resolution re-check (CR
	// 608.2b) are one answer; a walk with no chooser admits nobody.
	// Meaningless without ChosenByTriggerActor; effects.Register refuses it
	// alone. Build it with effects.WithMoreCreaturesThanTheChooser.
	MoreCreaturesThanChooser bool

	// MoreLifeThanChooser is "target player who has more life than they do
	// and is their opponent" on a ChosenByTriggerActor clause (Oath of
	// Mages, #5626): a player candidate must be someone other than the
	// chooser whose life total is higher than the chooser's. DATA, judged
	// beside PlayerOK in the player walk (moreLifeAdmits, more_life.go), so
	// the legal set, the announce check (CR 601.2c) and the resolution
	// re-check (CR 608.2b) are one answer; a walk with no chooser admits
	// nobody. Meaningless without ChosenByTriggerActor; effects.Register
	// refuses it alone. Build it with effects.WithMoreLifeThanTheChooser.
	MoreLifeThanChooser bool

	// MoreLifeAsActivated is "target opponent who has more life than you
	// do as you activate this ability" (Keeper of the Flame, #5626): a
	// player candidate must be another player whose life total is higher
	// than the activating controller's, judged only on the announcement's
	// walk (TargetSource.announcing, CR 602.2b). The CR 608.2b re-check
	// never reads it, so the ability still resolves if the totals change in
	// response. DATA, judged in the one player walk (more_life.go). Build
	// it with effects.WithMoreLifeAsActivated.
	MoreLifeAsActivated bool

	// FewerCreatureCardsInGraveyardThanChooser is "target player whose
	// graveyard has fewer creature cards in it than their graveyard does and
	// is their opponent" on a ChosenByTriggerActor clause, they being the
	// player who chooses (Oath of Ghouls): a player candidate must be someone
	// other than the chooser whose graveyard holds fewer creature cards than
	// the chooser's. DATA, judged beside PlayerOK in the player walk
	// (playerChooserAdmits), so the legal set, the announce check (CR 601.2c)
	// and the resolution re-check (CR 608.2b) are one answer. Meaningless
	// without ChosenByTriggerActor; effects.Register refuses it alone. Build
	// it with effects.WithFewerCreatureCardsInGraveyardThanTheChooser.
	FewerCreatureCardsInGraveyardThanChooser bool

	// MoreCardsInHandThanChooser is "target player who has more cards in
	// hand than they do and is their opponent" on a ChosenByTriggerActor
	// clause (Oath of Scholars, S82 OLD batch 742): a player candidate must
	// be someone other than the chooser who has more cards in hand than the
	// chooser does. DATA, judged beside MoreCreaturesThanChooser in
	// playerChooserAdmits (more_cards_in_hand_than_chooser.go). Meaningless
	// without ChosenByTriggerActor; effects.Register refuses it alone. Build
	// it with effects.WithMoreCardsInHandThanTheChooser.
	MoreCardsInHandThanChooser bool

	// MoreLandsThanChooser is "target player who controls more lands than
	// they do and is their opponent" on a ChosenByTriggerActor clause (Oath of
	// Lieges, S82 OLD batch 743): a player candidate must be someone other
	// than the chooser who controls more lands than the chooser does. DATA,
	// judged beside MoreCreaturesThanChooser in playerChooserAdmits
	// (more_lands_than_chooser.go). Meaningless without ChosenByTriggerActor;
	// effects.Register refuses it alone. Build it with
	// effects.WithMoreLandsThanTheChooser.
	MoreLandsThanChooser bool

	// ItemTargetsOnlySource is "target spell or ability that targets only
	// this creature" on a stack clause (Silver Wyvern): the stack item the
	// clause picks has at least one target and every one of them is the
	// clause's own source object. DATA, judged in the shared walks (the
	// spell zone walk through sourceAdmits, the ability walk and the
	// announce / resolution re-check), so the legal set and CR 608.2b's
	// re-check are one answer; a walk with no source admits nothing. Build
	// it with effects.TargetsOnlyThisCreature.
	ItemTargetsOnlySource bool

	// ItemTargetsSource is "target spell that targets this creature" on a
	// stack clause (Mistfolk): the stack item the clause picks has the
	// clause's own source object among its targets. The looser sibling of
	// ItemTargetsOnlySource, judged by the same gate (a walk with no source
	// admits nothing). Build it with effects.TargetsThisCreature.
	ItemTargetsSource bool

	// DealtCombatDamageBySource is "target player who was dealt combat
	// damage by this creature this turn" (Hope of Ghirapur): a player
	// candidate must have been dealt combat damage this turn by the
	// clause's own source object (damaged_by_source.go). DATA, judged
	// beside PlayerOK in the player walk, so the legal set, the announce
	// check (CR 601.2c) and the resolution re-check (CR 608.2b) are one
	// answer; a walk with no source object admits nobody. Build it with
	// effects.DealtCombatDamageBySource.
	DealtCombatDamageBySource bool

	// DealtDamageBySource is the any-damage sibling of
	// DealtCombatDamageBySource: "target player dealt damage by this
	// creature this turn" (Wicked Akuba), combat or not. Judged in the same
	// place (damaged_by_source.go) for the same reasons; a walk with no
	// source object admits nobody. Build it with effects.DealtDamageBySource.
	DealtDamageBySource bool

	// chooser is the opponent who chooses this clause, once bound
	// (bindStepChoosers). Unexported and never set on a catalog spec,
	// only on the value copies AnnouncedClauses hands out, like xBound.
	chooser uuid.UUID

	// PaidForSource is "that crewed it" / "that saddled it": the
	// candidate must be a creature tapped to pay a crew (PaidCrewed) or
	// saddle (PaidSaddled) cost of the clause's own source this turn, and
	// still on the battlefield as the same object (CR 702.122c, CR
	// 702.171c, CR 400.7) -- Giant Beaver's "target creature that saddled
	// it this turn" (ADR 0186 section 3, #3546).
	//
	// DATA, not a closure, for the reason ExiledWithSource is: a spec
	// rides a paused prompt and a stack item, and CardOK is never handed
	// the object whose ability this is. It is judged in the one shared
	// walk, so the legal set, the announce check (CR 601.2c), the
	// resolution re-check (CR 608.2b), the client's picker and the bot's
	// moves are one answer. The source is TargetSource.ObjectRef, read
	// against the turn's crew records by object, so a source that has
	// left the battlefield still answers (CR 608.2h) and one that came
	// back as a new object answers nothing (CR 400.7). With no source
	// object the clause admits NOTHING. Build one with effects.CrewedThis
	// / SaddledThis.
	PaidForSource PaidForSourceKind

	// AmongPayload is "among the cards the parent ability named": the
	// candidate must be one of the cards the reflexive trigger's parent
	// resolution handed it as payload -- Espers to Magicite's "choose up
	// to one target creature card exiled this way" (CR 603.12, CR 115.1;
	// #3846). "Exiled this way" is a set the parent built while it
	// resolved, so no property of the candidate card can name it, and a
	// spell has no CR 607.2a object to link an exile to (a spell is not
	// a permanent, SourceObjectForEffect refuses it).
	//
	// DATA, not a closure, for the reason ExiledWithSource is: a spec
	// rides a paused prompt and a stack item. The flag is declared on
	// the body's registration (effects.AmongTheCardsNamed); the set is
	// AmongCards, which the engine stamps from the trigger's payload when
	// the reflexive trigger is created and again when a restored item
	// re-derives its clause (stampReflexivePayload). Judged in the one
	// shared walk, so the legal set, announce (CR 601.2c), the resolution
	// re-check (CR 608.2b), the client's picker and the bot's moves are
	// one answer. Set with no payload, the clause admits NOTHING.
	AmongPayload bool
	// AmongCards is AmongPayload's derived set; never set by a card.
	AmongCards []uuid.UUID

	// AtRandom is "target … chosen at random" on a TRIGGERED ability's
	// clause: Witch Hunt's "target opponent chosen at random", Scab-Clan
	// Giant's "target creature an opponent controls chosen at random"
	// (#1815). Nobody is asked: as the trigger is put on the stack (CR
	// 603.3d) the engine draws the target uniformly from the clause's
	// legal set through the keyed random stream (ADR 0054), so an undo
	// replays the draw ("all possible legal targets must have an equal
	// chance of being chosen", the Witch Hunt ruling). With no legal
	// target the ability is removed, as any required clause's is.
	//
	// Honoured by the trigger target walk (queuePickTargetStepLocked)
	// and, since #4051, by an activation's announcement
	// (announceRandomTargetsLocked, CR 602.2b / 601.2c): Goblin Test
	// Pilot's "any target chosen at random" is drawn as part of
	// activating, the payload names nothing for it, and with no legal
	// target the activation is refused. effects.Register refuses it on
	// a spell or a mode, on an activated ability with more than this
	// one clause, and on a clause that picks anything but exactly one
	// target. Built with effects.ChosenAtRandom.
	AtRandom bool

	// MoreCreaturesAsActivated is "target opponent who controls more
	// creatures than you do as you activate this ability" (Keeper of the
	// Beasts, #5626): a player candidate must be another player who
	// controls more creatures than the activating controller, judged only
	// on the announcement's walk (TargetSource.announcing, CR 602.2b). The
	// CR 608.2b re-check never reads it, so the ability still resolves if
	// the counts change in response. DATA, judged in the one player walk
	// (as_activated_more_creatures.go). Build it with
	// effects.WithMoreCreaturesAsActivated.
	MoreCreaturesAsActivated bool

	// PlayerOK is the candidate predicate for player targets. Nil
	// means every seated, non-eliminated player qualifies. Same
	// locking rule as CardOK.
	PlayerOK func(g *Game, caster uuid.UUID, p *Player) bool

	// Abilities admits ACTIVATED and TRIGGERED ability items on the
	// stack as targets — CR 115.6's "target activated or triggered
	// ability" (Strionic Resonator, Lithoform Engine, Stifle).
	//
	// It is a flag of its own rather than ZoneStack, and the reason
	// is that the stack ZONE holds cards while an ability holds none:
	// its source permanent is standing on the battlefield and the
	// item is an entry in StackMeta. A clause that said `Zones:
	// {ZoneStack}` would enumerate the spell cards there and never
	// see an ability at all, which is the shape ADR 0065 recorded as
	// the open half of stack targeting.
	//
	// A chosen ability rides in an ordinary TargetRef{Kind:
	// TargetCard} whose ID is the STACK ITEM's — not a fifth
	// TargetRefKind. The wire, the client picker, the bot enumerator
	// and the CR 608.2b re-check all key on "a uuid that has to still
	// be there", which is exactly as true of an item as of a card,
	// and a new kind would have had to be taught to every one of
	// them to say the same thing. `Zones` and `CardOK` still mean
	// what they mean; a spec may set both, and no printed card does.
	//
	// The CR 702 keyword gate is not applied and must not be: an
	// ability on the stack is neither a permanent nor a player, so
	// nothing about it can have hexproof, shroud or protection.
	// Added in #1223.
	Abilities bool

	// AbilityOK is the candidate predicate for an ability item
	// target — "target TRIGGERED ability you control" narrowing the
	// set Abilities opens. Nil means every activated or triggered
	// item on the stack qualifies.
	//
	// It receives the live *StackItem rather than a snapshot: the
	// item is on the stack, where it stays until it resolves or is
	// countered, and a predicate that reads Kind, Controller or
	// SourceCardID off it is reading the announcement. Same locking
	// rule as CardOK — MUST NOT call public locking mutators.
	AbilityOK func(g *Game, chooser uuid.UUID, item *StackItem) bool

	// ResolvesIfIllegal is "this ability still resolves if its target
	// becomes illegal" (Gilded Drake, #2182, ADR 0019's 2026-10-08
	// amendment). It exempts the item from the CR 608.2b removal
	// spellAllTargetsIllegalLocked performs when every target is gone:
	// the ability goes on resolving, and its Effect must treat an
	// illegal target as unaffected (Context.IsTargetLegal, which still
	// answers the per-slot re-check). A clause-level flag, so it rides
	// the spec every stamped, cloned and restored item already
	// re-derives; set by TargetSpec.StillResolves. Any clause of a
	// statement carrying it exempts the whole item.
	ResolvesIfIllegal bool

	// Min / Max bound the number of targets. Max 0 means unbounded.
	//
	// On a SACRIFICE clause (AbilityCost.SacrificeOther,
	// ManaAbilityShape.SacrificeOther, AdditionalCost.Sacrifice) they
	// count the permanents sacrificed instead, and Min == Max == N:
	// "Sacrifice two artifacts" is 2 / 2 (#747). A sacrifice clause
	// is still a predicate, not targeting (CR 601.2h). The variable
	// shapes are "one or more" (Min ≥ 1, Max 0, #1213), CountFromX
	// (#1213; ADR 0100 §3 on a cast) and "any number" (0 / 0, a cast's
	// additional cost only, ADR 0100 §3); effects.Register refuses each
	// where it cannot be announced, and AllowSame and Players
	// everywhere. See SacrificeCostBounds.
	Min, Max int

	// MaxFrom is "up to X targets, where X is <a number read as the ability
	// is activated>" (Endurance Bobblehead: X is the number of Bobbleheads
	// you control as you activate this ability). A registered amount rule
	// (RegisterDivideAmount), read once at announce by
	// bindDivideAmountsLocked (CR 601.2b, 602.2b), which writes the answer
	// into the announced clause's Max with a Min of 0; the catalog's clause
	// is never touched. Data, not a func, for the reason AmountKey is. The
	// zero value is no rule.
	MaxFrom DivideAmount

	// CountFromX makes the clause's target count the announced X
	// rather than a printed constant — "Exile X target creatures you
	// control" (Waterbender's Restoration), where X is defined by the
	// waterbend cost paid at announce. The cast path replaces Min and
	// Max with the announced XValue before validating, and stores the
	// resolved copy on the stack item, so the resolution re-check and
	// every downstream reader see a concrete count.
	//
	// Without this the clause would have to ship as "any number of
	// target creatures", which is what it read as while the waterbend
	// cost was uncharged — and which was strictly stronger than the
	// printed card (issue #259).
	CountFromX bool

	// CountFromKicks makes the clause's target count one plus the number
	// of times the spell was kicked (#6150, CR 601.2c, 702.33c-d): "choose
	// any target, then choose another target for each time this spell was
	// kicked" (Comet Storm, Strength of the Tajuru). Min and Max are the
	// unkicked count, 1. TargetSpecUnderOptionalCosts binds it to the
	// announced kicks wherever the announcement is judged (announce, the
	// CR 608.2b re-check, the move enumerator); the wire ships it as
	// count_from_kicks so the picker asks for 1 + kicks. A spell's single
	// card-level clause only (effects.Register).
	CountFromKicks bool

	// XFactor multiplies a CountFromX clause's count: "Exile up to twice X
	// target cards from graveyards" (Erebos's Intervention, #5514, S82
	// seam variable-target-counts) is CountFromX, UpToX and XFactor 2, so
	// the announced X (CR 601.2b) fixes a count of 2X before targets are
	// chosen (CR 601.2c). 0 and 1 both mean X itself. Meaningless without
	// CountFromX; effects.Register allows it only on a spell's clause. The
	// wire ships it as x_factor so the picker asks for X times it.
	XFactor int

	// CountFromCountersRemoved makes the clause's target count the number
	// of counters the activation's cost removes (#5602, Waxmane Baku's
	// "{1}, Remove X ki counters from this creature: Tap X target
	// creatures"): X is defined by the cost, announced with it (CR 602.2b,
	// 601.2b), so the count is fixed before targets are chosen (CR 601.2c).
	// The activation path replaces Min and Max with the counters removed
	// and checks the exact count, as CountFromX does with the announced X.
	// effects.Register allows it only on an activated ability whose cost
	// removes a variable number of counters. The wire ships it as
	// count_from_counters_removed.
	CountFromCountersRemoved bool

	// MaxFromPick is "up to X targets, where X is <a number read off
	// another target of the same spell>": Reap's "Return up to X target
	// cards from your graveyard to your hand, where X is the number of
	// black permanents target opponent controls as you cast this spell"
	// (#5628). The count is defined by a choice made later in the
	// announcement, so that choice is made first (CR 601.2b: "If the value
	// of that variable is defined in the text of the spell by a choice
	// that player would make later in the announcement or resolution of
	// the spell, that player makes that choice at this time instead"):
	// the clause at MaxFromPickSlot of the same statement, a player
	// clause, is the anchor, and the registered rule (RegisterPickCount)
	// reads the player picked there as the spell is cast. The cast path
	// binds the answer into Max with a Min of 0 once the picks are filed
	// (bindPickCountsLocked); the catalog's clause is never touched. Data,
	// not a func, for the reason MaxFrom is. The zero value is no rule.
	MaxFromPick     PickCount
	MaxFromPickSlot int

	// CountFromOptionalPayments makes the clause's target count one plus
	// the number of payments of the spell's optional additional costs,
	// whatever their keys (S82 seam multiple-multikickers, #5634):
	// Primitive Justice's "you may pay {1}{R} and/or {1}{G} any number of
	// times. Destroy target artifact. For each additional {1}{R} you paid,
	// destroy another target artifact. For each additional {1}{G} you paid,
	// destroy another target artifact". CountFromKicks's sibling for costs
	// that are not kicker (CR 601.2b announces them, CR 601.2c fixes the
	// count), bound in the same place (bindCountFromKicks). Min and Max
	// are the unpaid count, 1. The wire ships it as
	// count_from_optional_payments. A spell's single card-level clause
	// only (effects.Register).
	CountFromOptionalPayments bool

	// UpToX turns CountFromX into "up to X": the announced X is the
	// CEILING and zero targets is a legal pick ("up to X target cards
	// from graveyards", Kozilek's Command; "up to X targets", Crackle
	// with Power). Meaningless without CountFromX. The announce paths
	// check such a step for at most X targets where a plain CountFromX
	// step demands exactly X, and the wire carries it as up_to_x so the
	// picker lets the player stop early.
	UpToX bool

	// XBeyondTargets, with UpToX, says the announced X does more than
	// count this clause's targets, so a cast with fewer targets than X,
	// none included, still gets something for the X it pays: Pest
	// Infestation makes twice X Pests whatever it destroys. The
	// enumerator then offers the largest X it can pay with no targets
	// (#9974); without it, an "up to X" cast announces exactly the X
	// its targets need, because Crackle with Power at X with no targets
	// does nothing. It changes nothing the announce path accepts.
	XBeyondTargets bool

	// ExcludeSource is the printed word "another" / "other": the object
	// this clause belongs to is not an eligible pick (CR 109.1 — "another"
	// means a different OBJECT, not a different name, so a second card
	// with the same name, or a token copy, stays eligible).
	//
	// On a TARGET clause it is read wherever the walk holds a live source
	// object (a permanent's ability, a trigger, a mode). On a SACRIFICE
	// clause (AbilityCost.SacrificeOther, ManaAbilityShape.SacrificeOther)
	// the payment validator, the legal enumerator and the protocol view
	// each drop the source, the same shape as TapOthersCost.ExcludeSource
	// and ReturnCost.ExcludeSource. Build it with effects.Another.
	ExcludeSource bool

	// AttachedToTheSource is the clause "target Equipment attached to it"
	// (Shackles of Treachery's granted trigger, S82 OLD batch 072): a
	// candidate must be attached to the permanent whose ability this is. It is
	// DATA, like RelativeToSource, judged in the one shared walk so the legal
	// set, the announce check (CR 601.2c) and the resolution re-check
	// (CR 608.2b) agree. With no live source, or a source that has left (an
	// attachment falls off a host that leaves, CR 301.5c), nothing is
	// admitted. Build one with effects.AttachedToTheSource.
	AttachedToTheSource bool

	// NotTheSourcesHost is "other than enchanted creature" / "other than
	// equipped creature": the candidate is not the permanent the clause's
	// source is attached to (Kjeldoran Pride's "target creature other than
	// enchanted creature", S82 OLD b816). Like the other source gates it is
	// judged in the one shared walk, so announce, resolution, the picker and
	// the bot agree. A source that is attached to nothing has no host to
	// leave out and admits every candidate; no source object at all admits
	// none. Build one with effects.OtherThanEnchantedCreature.
	NotTheSourcesHost bool

	// IsTheSourcesHost is "enchanted creature" / "equipped creature" as a
	// COST's object: the candidate is the permanent the clause's source is
	// attached to ("Tap enchanted creature:", Veteran's Voice, Nature's
	// Chosen, Krovikan Plague, S82 OLD b816). A source attached to nothing
	// admits no candidate. Build one with effects.TapEnchantedCreature.
	IsTheSourcesHost bool

	// AttachedToSource limits a SACRIFICE clause to permanents attached
	// to the object paying the cost: "Sacrifice an Aura attached to this
	// creature" (Faunsbane Troll, #1945). Read by the payment validator,
	// the legal enumerator and the protocol view through
	// Game.AttachedToSourceOKForEffect, so none of the three can offer
	// or accept a pick the others refuse. Build it with
	// effects.AttachedToThis.
	AttachedToSource bool

	// SourceAttachedTo limits a SACRIFICE clause to the permanent the
	// object paying the cost is attached to: "Sacrifice enchanted creature"
	// (Bloodfire Infusion, S82 OLD batch 631): the inverse of
	// AttachedToSource, answered by the same Game.AttachedToSourceOKForEffect
	// so the payment validator, the legal enumerator and the protocol view
	// agree. Build it with effects.SacrificeEnchantedCreature. Additive
	// within the snapshot schema version.
	SourceAttachedTo bool

	// AllowSame permits the same player / card in more than one
	// slot. Off for every ordinary clause; reserved for effects
	// whose wording uses separate "target" words that may coincide.
	AllowSame bool

	// Distinct makes this clause's picks differ from every EARLIER
	// clause's picks in the same statement — "a SECOND target
	// permanent you control" (Resourceful Defense), "target creature
	// or planeswalker you don't control" after "target creature you
	// control". CR 601.2c lets one object fill two different
	// instances of the word "target" unless the card says otherwise,
	// so this is opt-in per clause rather than the default.
	//
	// AllowSame is the WITHIN-clause twin: it governs whether two
	// picks of the SAME clause may coincide. The two are
	// independent. Added by #764.
	Distinct bool

	// Different is a rule over the chosen SET of this clause's picks
	// (#1559, CR 601.2c): no two of them may share the value its Key
	// reads — "any number of target creature cards that each have a
	// different MANA VALUE" (Agadeem's Awakening), "two target
	// creatures controlled by different PLAYERS" (Run Away Together),
	// "up to six target creature cards with different NAMES".
	//
	// CardOK judges each candidate alone and cannot say this, because
	// whether a pick is legal depends on the OTHER picks. Nil — every
	// clause declared before #1559 — means no set rule.
	//
	// It is a declarative key rather than a predicate over the whole
	// set because three readers have to answer the same question and
	// only one of them is Go: the announce gate and the CR 608.2b
	// re-check here, the enumerator in internal/legal, and the
	// client's picker, which greys a candidate whose key is already
	// picked. A pairwise-distinct key is something all three can
	// evaluate from one shipped map; an arbitrary predicate is not.
	// See docs/decisions/0019-structured-targeting.md, the 2026-09-24
	// amendment. Build it with the effects package's Different*
	// constructors.
	Different *TargetDifference

	// Same is the OPPOSITE set rule (#1807, ADR 0106 §5): every pick
	// of the clause must share one key — "up to four target cards
	// from a single graveyard", keyed on the card's owner (CR 400.3:
	// a card in a graveyard is in its owner's). The readers that
	// answer Different answer it too, each with a "share" branch. Nil
	// — every clause but those — means no such rule. Build it with
	// effects.FromASingleGraveyard.
	Same *TargetSameness

	// Total is the third set rule (#4616): the picks' total of one
	// statistic may not exceed a ceiling — "up to two target creatures
	// with total mana value 6 or less" (The Super Hero Civil War). The
	// same readers answer it, each with a "total" branch: the announce
	// gate sums the set, the CR 608.2b re-check sums the survivors
	// (totalRuleBrokenLocked), the enumerator stops a set at the
	// ceiling and the view ships each candidate's value. Nil — every
	// clause but those — means no such rule. Build it with
	// effects.TotalManaValueAtMost.
	Total *TargetTotal

	// ManaValueAtMostX is "with mana value X or less", X being the X
	// the announcement chose at CR 601.2b — which is BEFORE targets
	// are chosen at CR 601.2c, so the bound is known by the time any
	// pick is judged (#1559, Agadeem's Awakening).
	//
	// A CardOK predicate cannot say it: it is handed the game, the
	// caster and the candidate, and the announcement being judged is
	// not any of those. So the bound is a flag the engine resolves,
	// exactly as CountFromX is — bindStepsX writes the announced X
	// onto the per-announcement clause copy at announce, and again
	// from StackItem.XValue for the CR 608.2b re-check. A clause copy
	// with no X bound yet (the legal set shipped in a hand snapshot,
	// computed before X is chosen) does not apply it, and the client
	// narrows that superset by the X it collected, from the mana
	// values the view ships beside it.
	//
	// Only on a clause whose announcement HAS an X: a spell's, or
	// since #1723 an activated ability whose own cost demands one
	// (CR 602.2b) — effects.Register checks the ability's cost rather
	// than refusing the flag outright. A trigger announces no X ever,
	// so it is still refused there.
	ManaValueAtMostX bool

	// ManaValueEqualsX is "with mana value X" (#1723, Lazav, the
	// Multifarious's "target creature card in your graveyard with
	// mana value X") — the same announced-X mechanism as
	// ManaValueAtMostX, with an exact comparison instead of "or
	// less". Unlike ManaValueAtMostX the legal set is NOT monotonic
	// in X: raising X can both add and remove candidates, so a
	// caller that only tries the largest affordable X (the way the
	// cast path picks one X for ManaValueAtMostX) can miss a legal
	// announcement a smaller X would have had. See
	// internal/legal/abilities.go's X ladder for the activation
	// enumerator's answer.
	//
	// Register refuses a clause that sets both flags — "or less" and
	// "exactly" are different clauses, never one card's.
	ManaValueEqualsX bool

	// ManaValueEqualsXPlus is the "plus N" of "with mana value X plus N"
	// (Sidisi, Regent of the Mire's "target creature card with mana value
	// X plus 1"): with ManaValueEqualsX set, a candidate admits only at
	// mana value X + N. Zero is plain "mana value X". Meaningless without
	// ManaValueEqualsX; the view does not ship the clause as a plain
	// "mana value X" one, so a client narrowing by X never hides a
	// candidate the engine accepts.
	ManaValueEqualsXPlus int

	// ManaValueAtMostXPlus is the offset of "with mana value less than X"
	// (March of Burgeoning Life): with ManaValueAtMostX set, a candidate
	// admits at mana value X + N or less, so -1 is "less than X". Zero is
	// plain "X or less". Additive within the snapshot version: it is only
	// ever set by a catalog clause. The view still ships the clause as
	// "X or less", a superset a client narrowing by X never over-hides;
	// the announce check and the CR 608.2b re-check are the engine's.
	ManaValueAtMostXPlus int

	// PowerAtMostX and ToughnessAtMostX are "with power X or less" and
	// "with toughness X or less" (ADR 0109 §9, #1842): the same
	// announced-X bound as ManaValueAtMostX, on another statistic.
	// Killing Glare and Minamo Sightbender bound power by a mana {X},
	// Aryel by the Knights her cost taps, Ruthless Technomancer by the
	// artifacts his cost sacrifices, and Finale of Eternity toughness
	// by its {X}. Power and toughness are read as CR 208.1 has them —
	// layers and counters, the same numbers combat uses — at announce
	// and again at the CR 608.2b re-check, so a creature pumped past
	// the bound in response is an illegal target when the ability
	// resolves.
	//
	// At most one of the four statistic flags is set on a clause;
	// effects.Register refuses two, because no printed clause bounds
	// two statistics by one X.
	PowerAtMostX     bool
	ToughnessAtMostX bool

	// PowerEqualsX is "with power X" (#6122, Ent-Draught Basin's "{X},
	// {T}: Put a +1/+1 counter on target creature with power X"): the
	// power bound of PowerAtMostX with ManaValueEqualsX's exact
	// comparison. X is announced before targets are chosen (CR 601.2b-c
	// via CR 602.2b), and the power is read as CR 208.1 has it, at
	// announce and again at the CR 608.2b re-check. Counts as the power
	// statistic, so effects.Register refuses it beside another one.
	PowerEqualsX bool `json:",omitempty"`

	// PlusOneCountersLessThanX is "with fewer than X +1/+1 counters on
	// it" (S82 #6479, Figure of Destiny Avatar's "{X}: Put a +1/+1
	// counter on target creature with fewer than X +1/+1 counters on
	// it"): the announced-X bound on a fourth statistic, the number of
	// +1/+1 counters on the candidate, compared strictly. Read at
	// announce and again at the CR 608.2b re-check. The wire carries no
	// flag for it, so a client shows the unbounded superset and the
	// engine refuses an illegal pick. Additive.
	PlusOneCountersLessThanX bool `json:",omitempty"`

	// BoundByCountersRemoved switches the bound's INPUT from the
	// announced X to the number of counters the activation's cost
	// removed (PaidCost.CountersRemoved): Simic Manipulator's "power
	// less than or equal to the number of +1/+1 counters removed this
	// way" and Quillmane Baku's "mana value X or less", X being the ki
	// counters removed. CR 602.2b orders the payment's announcement
	// (CR 601.2b) before the targets (CR 601.2c), so the count is
	// known when the first pick is judged, and the stack item carries
	// it for the re-check (CR 400.7j: the effect finds what the cost
	// moved). Meaningless without one of the statistic flags above, and
	// legal only on an activated ability whose cost removes a VARIABLE
	// number of counters — effects.Register refuses it anywhere else.
	BoundByCountersRemoved bool

	// xBound is the bound's value once an announcement has bound the
	// clause — the announced X, or the counters removed when
	// BoundByCountersRemoved says so; xBoundSet says whether it has.
	// Unexported and never set on a catalog spec — only on the value
	// copies AnnouncedClauses hands out — so the shared declaration is
	// never mutated.
	xBound    int
	xBoundSet bool

	// Divide marks a clause whose effect is "divided as you choose
	// among" its targets (#1563, CR 601.2d / 700.2i) — Fury's "4
	// damage divided as you choose among any number of target
	// creatures and/or planeswalkers". The caster announces the
	// division with the targets; the announce gate refuses a division
	// that gives a target 0 or does not add up to the amount, and the
	// division rides StackItem.Distribution to resolution. Nil — every
	// clause that divides nothing — means no division. Build it with
	// Dividing and the effects package's Divide / DivideX constructors.
	Divide *DivideSpec

	// Rest holds clauses 2..n of a multi-clause statement, in
	// printed order. Empty — which is every clause the catalog
	// declared before #764, every cost-payment predicate and every
	// mode option that targets once — means "this statement is one
	// clause", and everything about the spec reads exactly as it did.
	//
	// The list is FLAT: an entry's own Rest is ignored, and
	// effects.Register refuses one at boot. Build it with
	// effects.Clauses(first, then…). Added by #764 (ADR 0065 §1).
	Rest []TargetClause

	// EachOf is a rule over the chosen SET of a SACRIFICE clause's
	// picks, for a cost that names different kinds of permanent
	// (#2526): Jarad, Golgari Lich Lord's "Sacrifice a Swamp and a
	// Forest". The picks (Min == Max == len(EachOf), so one per entry)
	// must be matchable ONE-TO-ONE against these kinds: every entry is
	// filled by a distinct pick that is of that kind. Empty — every
	// clause but a handful — means no set rule, and the clause reads
	// exactly as it did.
	//
	// ADR 0135 §2 widened it to a DISCARD clause: an alternative cost's
	// DiscardFromHand, Foil's "an Island card and another card", whose
	// picks are cards in hand (SacrificeKind.Any is "another card").
	//
	// The head spec's own predicate is the UNION of the entries
	// (effects.SacrificeEach builds it from them), so the per-permanent
	// walks that list candidates — the validator, the legal enumerator
	// and the protocol view — keep judging one permanent at a time and
	// need no new idea of "candidate". What they could not say before is
	// that two Swamps are not "a Swamp and a Forest"; this is that rule.
	// A dual land that is both a Swamp and a Forest can fill either entry
	// but not both, which is why the check is a matching and not a
	// per-entry "does any pick fit" (one permanent pays one sacrifice).
	//
	// DATA, not a predicate, and a SacrificeKind rather than a
	// TargetClause on purpose. Three readers answer this rule (the
	// validator, the enumerator that has to SEARCH for a payment, and the
	// client's picker) and only two are Go; and a clause here would be a
	// second route from Game to a func (ADR 0041's closure ratchet), for
	// a rule that only ever asks "is it a Swamp". See
	// SacrificeSetSatisfiedForEffect.
	EachOf []SacrificeKind
}

// ClauseCount is the number of clauses in this statement: 1 for the
// ordinary single-clause spec. Nil-safe (0).
func (s *TargetSpec) ClauseCount() int {
	if s == nil {
		return 0
	}
	return 1 + len(s.Rest)
}

// Clause returns clause i of the statement, or nil when i is out of
// range. Clause(0) is the spec itself — which is the whole point of
// the head-and-tail shape — so the returned pointer's Rest is the
// statement's tail and MUST NOT be read as though it were the
// clause's own. Read predicate fields only.
func (s *TargetSpec) Clause(i int) *TargetClause {
	if s == nil || i < 0 || i > len(s.Rest) {
		return nil
	}
	if i == 0 {
		return s
	}
	return &s.Rest[i-1]
}

// Clauses is the allocating form of the same walk, for callers that
// want a range loop (the protocol projection, the bot enumerator).
// Each entry is a VALUE copy with Rest cleared, so nothing downstream
// can mistake the statement's tail for a clause's own.
func (s *TargetSpec) Clauses() []TargetClause {
	n := s.ClauseCount()
	if n == 0 {
		return nil
	}
	out := make([]TargetClause, 0, n)
	for i := 0; i < n; i++ {
		c := *s.Clause(i)
		c.Rest = nil
		out = append(out, c)
	}
	return out
}

// Then appends clauses to this statement and returns it, so a
// catalog constructor chain reads in printed order. Mutates and
// returns the receiver, as WithCount does.
func (s *TargetSpec) Then(more ...*TargetSpec) *TargetSpec {
	for _, m := range more {
		if m == nil {
			continue
		}
		c := *m
		c.Rest = nil
		s.Rest = append(s.Rest, c)
		// A nested statement flattens rather than nesting — the list
		// is flat by construction everywhere it is read.
		s.Rest = append(s.Rest, m.Rest...)
	}
	return s
}

// EachDifferent attaches a set rule to the clause (#1559) and returns
// it — "that each have a different mana value". Mutates and returns
// the receiver, as WithCount does.
func (s *TargetSpec) EachDifferent(d *TargetDifference) *TargetSpec {
	s.Different = d
	return s
}

// AllShare attaches the sameness set rule to the clause (#1807) and
// returns it — "from a single graveyard". Mutates and returns the
// receiver, as EachDifferent does.
func (s *TargetSpec) AllShare(r *TargetSameness) *TargetSpec {
	s.Same = r
	return s
}

// WithTotal attaches the total set rule to the clause (#4616) and
// returns it — "with total mana value 6 or less". Mutates and returns
// the receiver, as EachDifferent does.
func (s *TargetSpec) WithTotal(r *TargetTotal) *TargetSpec {
	s.Total = r
	return s
}

// WithManaValueAtMostX marks the clause "with mana value X or less"
// (#1559). Mutates and returns the receiver, as WithCount does.
func (s *TargetSpec) WithManaValueAtMostX() *TargetSpec {
	s.ManaValueAtMostX = true
	return s
}

// WithManaValueLessThanX marks the clause "with mana value less than X":
// "X or less" shifted down by one (ManaValueAtMostXPlus). Mutates and
// returns the receiver, as WithManaValueAtMostX does.
func (s *TargetSpec) WithManaValueLessThanX() *TargetSpec {
	s.ManaValueAtMostX = true
	s.ManaValueAtMostXPlus = -1
	return s
}

// WithManaValueEqualsX marks the clause "with mana value X" (#1723,
// Lazav, the Multifarious). Mutates and returns the receiver, as
// WithCount does.
func (s *TargetSpec) WithManaValueEqualsX() *TargetSpec {
	s.ManaValueEqualsX = true
	return s
}

// WithManaValueEqualsXPlus marks the clause "with mana value X plus N"
// (Sidisi, Regent of the Mire). Mutates and returns the receiver, as
// WithManaValueEqualsX does.
func (s *TargetSpec) WithManaValueEqualsXPlus(n int) *TargetSpec {
	s.ManaValueEqualsX = true
	s.ManaValueEqualsXPlus = n
	return s
}

// WithPowerAtMostX marks the clause "with power X or less" (ADR 0109
// §9). Mutates and returns the receiver, as WithCount does.
func (s *TargetSpec) WithPowerAtMostX() *TargetSpec {
	s.PowerAtMostX = true
	return s
}

// WithPowerEqualsX marks the clause "with power X" (#6122, Ent-Draught
// Basin). Mutates and returns the receiver, as WithPowerAtMostX does.
func (s *TargetSpec) WithPowerEqualsX() *TargetSpec {
	s.PowerEqualsX = true
	return s
}

// WithPlusOneCountersLessThanX marks the clause "with fewer than X +1/+1
// counters on it" (Figure of Destiny Avatar). Mutates and returns the
// receiver.
func (s *TargetSpec) WithPlusOneCountersLessThanX() *TargetSpec {
	s.PlusOneCountersLessThanX = true
	return s
}

// WithToughnessAtMostX marks the clause "with toughness X or less"
// (ADR 0109 §9, Finale of Eternity). Mutates and returns the receiver.
func (s *TargetSpec) WithToughnessAtMostX() *TargetSpec {
	s.ToughnessAtMostX = true
	return s
}

// BoundByTheCountersRemoved reads the clause's X bound off the
// counters the activation's cost removed rather than an announced X
// (ADR 0109 §9, Simic Manipulator). Chain it after the statistic's
// own With…X call. Mutates and returns the receiver.
func (s *TargetSpec) BoundByTheCountersRemoved() *TargetSpec {
	s.BoundByCountersRemoved = true
	return s
}

// StillResolves marks the clause "this ability still resolves if its
// target becomes illegal" (#2182): when every target is illegal at
// resolution the item is not removed under CR 608.2b, and the effect
// runs with the illegal target treated as unaffected. Mutates and
// returns the receiver for chaining.
func (s *TargetSpec) StillResolves() *TargetSpec {
	s.ResolvesIfIllegal = true
	return s
}

// WithCount returns the spec with its Min / Max replaced — the
// catalog's way to turn a single-target constructor into "two
// target creatures" (2, 2) or "up to three" (0, 3). Mutates and
// returns the receiver for chaining.
func (s *TargetSpec) WithCount(min, max int) *TargetSpec {
	s.Min, s.Max = min, max
	return s
}

// CatalogTargetSpec is the catalog hook the effects package wires
// at init. Nil (no catalog) or a nil return (card has no structured
// targeting) means "fall back to the S13.1 free-form picker".
var CatalogTargetSpec func(oracleID string) *TargetSpec

// TargetSpecFor returns the structured targeting for a card, or nil.
func TargetSpecFor(oracleID string) *TargetSpec {
	if CatalogTargetSpec == nil || oracleID == "" {
		return nil
	}
	return CatalogTargetSpec(oracleID)
}

// countRealTargets counts the target slots a caster actually filled,
// ignoring the TargetSelf / TargetNone placeholders validateTargetsLocked
// also skips.
func countRealTargets(targets []TargetRef) int {
	n := 0
	for _, t := range targets {
		if t.Kind == TargetSelf || t.Kind == TargetNone {
			continue
		}
		n++
	}
	return n
}

// LegalTargets is the set of targets a spec accepts right now, for
// the given caster. Players and cards are returned separately so
// the wire can carry them as two ID lists.
type LegalTargets struct {
	Players []uuid.UUID
	Cards   []uuid.UUID
}

// legalTargetsLocked computes the legal-target set for spec from
// the caster's point of view. Walks players, then the requested
// zones in a stable order (battlefield, stack, then each seat's
// graveyard in seat order) so the wire list is deterministic.
//
// This is the TARGETING enumeration: the protection-style keyword
// gate (CanBeTargetedBy) is applied, so a hexproof creature an
// opponent controls never reaches the picker, and neither does a
// pro-red one when the source is red. Cost payments and other
// "choose" effects that are not targeting want specCandidatesLocked
// instead. Caller must hold g.mu.
func (g *Game) legalTargetsLocked(src TargetSource, spec *TargetSpec) LegalTargets {
	return g.specMatchesLocked(src, spec, true)
}

// specCandidatesLocked is legalTargetsLocked without the
// protection-style keyword gate: the set of cards that merely MATCH
// the spec's predicate and zones. Cost payments use it, because
// paying a cost is not targeting (CR 601.2f/h) — convoking a
// shrouded creature, or sacrificing one to an additional cost, is
// legal and always has been. sacrifice.go's
// sacrificeCandidatesLocked makes the same distinction for the
// effect-driven sacrifice prompt.
//
// Caller must hold g.mu.
func (g *Game) specCandidatesLocked(chooser uuid.UUID, spec *TargetSpec) LegalTargets {
	return g.specMatchesLocked(SourceChooser(chooser), spec, false)
}

// specMatchesLocked is the shared walk behind both enumerations.
// `targeting` switches the CR 702 keyword gate on.
//
// The spec's own predicates receive src.Controller, not the source
// object: a catalog clause asks "whose is it?" and nothing more, and
// keeping that argument a bare ID is what let #662 thread a source
// through this file without touching ~300 catalog Targets: clauses.
func (g *Game) specMatchesLocked(src TargetSource, spec *TargetSpec, targeting bool) LegalTargets {
	var out LegalTargets
	if spec == nil {
		return out
	}
	if targeting {
		src = src.forClause(spec)
	}
	if spec.Players {
		for _, p := range g.Seats {
			if p == nil || p.Eliminated {
				continue
			}
			// CR 702.11d / CR 702.16i, #1197: the player half of the
			// same keyword gate CanBeTargetedBy applies to a card, on
			// the same `targeting` switch — a cost payment that names
			// a player is not targeting and must not be refused by a
			// hexproof the payer has.
			if targeting && !g.canPlayerBeTargetedByLocked(p, src) {
				continue
			}
			if spec.PlayerOK != nil && !spec.PlayerOK(g, src.Controller, p) {
				continue
			}
			if !spec.playerChooserAdmits(g, src, p) || !spec.moreCreaturesAsActivatedAdmits(g, src, p) || !spec.moreLifeAdmits(g, src, p) || !spec.playerDamagedBySourceAdmits(g, src, p) || !spec.notSourceOwnerAdmits(src, p) || !spec.notSourceControllerAdmits(src, p) || !spec.isModeChooserAdmits(g, src, p) {
				continue
			}
			out.Players = append(out.Players, p.ID)
		}
	}
	// ADR 0109 §6: the restrictions about a zone, gathered once for the
	// whole walk rather than once per candidate.
	var restrictions targetingRestrictions
	if targeting && len(spec.Zones) > 0 {
		restrictions = g.activeTargetingRestrictionsLocked()
	}
	for _, zk := range spec.Zones {
		for _, z := range g.zonesOfKindLocked(zk) {
			for i := range z.Cards {
				// #7065 (perf4): the live card, not a copy of it. A
				// copy whose address the targeting gate takes is moved
				// to the heap, one Card per candidate per walk, and
				// that was two thirds of a view's allocations on a big
				// board. Nothing here writes to the candidate (the
				// walk runs under the read lock), and the predicates
				// that take a Card by value still get their own copy.
				c := &z.Cards[i]
				if hiddenExileCard(zk, c, src.Controller) {
					continue
				}
				if targeting && !g.canBeTargetedWithLocked(restrictions, c, zk, src) {
					continue
				}
				if spec.excludesSource(src, c.InstanceID) {
					continue
				}
				if spec.CardOK != nil && !spec.CardOK(g, src.Controller, src.lend(*c), zk) {
					continue
				}
				if !spec.sourceAdmits(g, src, *c) {
					continue
				}
				if !spec.xBoundAdmitsIn(g, *c) {
					continue
				}
				out.Cards = append(out.Cards, c.InstanceID)
			}
		}
	}
	// #1223, CR 115.6: ability items on the stack. Appended AFTER the
	// zone walk so a spec that admitted both would list cards first,
	// and ordered by Seq so the list is deterministic — StackMeta is
	// a map, and the wire projection, the bot's enumeration and the
	// golden tests all read this slice in order.
	if spec.Abilities {
		for _, item := range g.abilityItemsBySeqLocked() {
			// CR 801.4 (ADR 0250 §3, #10169): the same range gate the
			// legality check below applies, so the picker never offers
			// an ability the announce then refuses.
			if targeting && !g.WithinInfluenceLocked(src.Controller, item.Controller) {
				continue
			}
			if spec.AbilityOK != nil && !spec.AbilityOK(g, src.Controller, item) {
				continue
			}
			if !spec.itemTargetsOnlySourceAdmits(g, src, item.ID) {
				continue
			}
			// "another": an ability of the clause's own source is not offered
			// (The Peregrine Dynamo's "from another legendary source").
			if spec.excludesSource(src, item.SourceCardID) {
				continue
			}
			out.Cards = append(out.Cards, item.ID)
		}
	}
	// S10-16: a cast whose permission fixes its targets (Ring Out).
	if targeting {
		if pinned, ok := g.pinnedCastTargetsLocked(src); ok {
			out = keepPinnedTargets(out, pinned)
		}
		// S11-06, CR 700.13: "Players can't commit crimes" leaves out
		// every choice that would be one, on an announcement walk.
		out = g.dropCrimeTargetsLocked(src, out)
	}
	return out
}

// hiddenExileCard reports whether c is a face-down card in exile that
// `chooser` has not seen (CR 406.3a: foretold, hidden, plotted-style
// exile). A clause over exiled cards must not offer one: the legal set
// crosses the wire and the bot's move list, and a predicate that said
// "creature card" of a card the chooser cannot look at would tell them
// its type. Face-up exile is public, and a face-down card its chooser
// has seen is theirs to name; a spec that does not look in exile never
// reaches this.
func hiddenExileCard(zone ZoneKind, c *Card, chooser uuid.UUID) bool {
	return zone == ZoneExile && c.FaceDown && !c.IsKnownTo(chooser)
}

// excludesSource reports whether a candidate is the live source object
// of a clause that says "another" (TargetSpec.ExcludeSource). A walk
// with no live source object — a cost payment, or a source that has
// left (whose returned card is a new object, CR 400.7) — excludes
// nothing here; a sacrifice cost drops the source at its own sites.
//
// A card being cast (SourceCast) is excluded from every clause, "another"
// or not: CR 601.2a puts it on the stack before CR 601.2c announces its
// targets, so a flashback spell's "target card in a graveyard" cannot
// name the card itself (#4869).
func (s *TargetSpec) excludesSource(src TargetSource, id uuid.UUID) bool {
	return s != nil && (s.ExcludeSource || src.casting) && src.Object != nil && src.Object.InstanceID == id
}

// abilityItemsBySeqLocked is every ACTIVATED or TRIGGERED item on the
// stack, oldest announcement first.
//
// Sorted by Seq rather than returned in map order because a
// legal-target list is public output: it crosses the wire to the
// picker, it is enumerated by the bot, and two runs of the same game
// that offered the same abilities in a different order would be two
// different games as far as a replay is concerned. Seq is the same
// key resolveTopAbilityLocked orders by, so the picker's order is the
// stack's order.
//
// Caller must hold g.mu.
func (g *Game) abilityItemsBySeqLocked() []*StackItem {
	out := make([]*StackItem, 0, len(g.StackMeta))
	for _, item := range g.StackMeta {
		if item == nil || item.Kind == StackItemSpell {
			continue
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

// TargetStillLegalForEffect is the per-slot CR 608.2b check for an
// item mid-resolution: the ref still exists in an allowed zone and
// still passes the item's spec (the one it was announced under).
// Items without a spec fall back to the existence check. Effects
// with several targets call this per slot and skip the illegal ones
// — "if only some targets are illegal, the spell does as much as it
// can" — while the all-illegal fizzle runs before OnResolve fires.
func (g *Game) TargetStillLegalForEffect(item *StackItem, ref TargetRef) bool {
	switch ref.Kind {
	case TargetSelf, TargetNone:
		return true
	case TargetPlayer, TargetCard:
		if g.targetIsNewObjectLocked(item, ref) || item.targetWasIllegal(ref) {
			return false
		}
		// #764: the clause the ref was announced under, not the
		// item's first clause — a two-slot spell's second pick is
		// re-checked against its OWN predicate here.
		if clause := g.clauseForRefLocked(item, ref); clause != nil {
			if !g.targetLegalLocked(g.stackItemSourceLocked(item), clause, ref) {
				return false
			}
			if !g.TargetRelationMatchesForEffect(clause, ref, item.Targets) {
				return false
			}
			// #1559: a clause with a set rule is re-judged over the
			// picks that survived their own re-check — see
			// setRuleConflictLocked for which reading and why.
			// #1807: so is one whose picks must all share a key.
			if (clause.Different != nil || clause.Same != nil) && g.setRuleConflictLocked(item, clause, ref) {
				return false
			}
			// #4616: and one whose surviving picks must stay within a
			// total — when they no longer do, none of them is legal.
			return clause.Total == nil || !g.totalRuleBrokenLocked(item, clause, ref)
		}
		return targetStillExistsLocked(g, ref)
	}
	return false
}

// LegalTargetsForEffect is the *ForEffect-surface wrapper around
// legalTargetsLocked for callers already under g.mu (catalog
// HasLegalTarget predicates, trigger target pickers).
func (g *Game) LegalTargetsForEffect(src TargetSource, spec *TargetSpec) LegalTargets {
	return g.legalTargetsLocked(src, spec)
}

// SpecCandidatesForEffect is the NON-targeting sibling of
// LegalTargetsForEffect: which permanents match this spec for the
// purpose of PAYING A COST. Convoke's tap list, an additional
// sacrifice cost's option list, and an activated ability's
// "sacrifice another creature" clause all reuse TargetSpec as a
// predicate, and none of them targets — so a shrouded creature is
// still convokable and a hexproof one is still sacrificeable.
// Callers already under g.mu (the protocol projection, the bot's
// move enumerator).
//
// Choosing between the two is the one judgement call this file
// asks of a caller: if the printed text says "target", use
// LegalTargetsForEffect; if it says "sacrifice", "tap", "choose"
// or "exile", use this.
func (g *Game) SpecCandidatesForEffect(chooser uuid.UUID, spec *TargetSpec) LegalTargets {
	return g.specCandidatesLocked(chooser, spec)
}

// LegalTargetsFor is the locking entry point used by the protocol
// projection: which targets could `caster` pick for the card with
// this oracle ID right now. Nil / empty when the card has no
// structured targeting.
func (g *Game) LegalTargetsFor(src TargetSource, oracleID string) *LegalTargets {
	spec := TargetSpecFor(oracleID)
	if spec == nil {
		return nil
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	lt := g.legalTargetsLocked(src, spec)
	return &lt
}

// zonesOfKindLocked returns every zone of the given kind: the one
// shared battlefield / stack, or every seat's graveyard. Caller must
// hold g.mu.
func (g *Game) zonesOfKindLocked(kind ZoneKind) []*Zone {
	switch kind {
	case ZoneBattlefield:
		if g.Battlefield != nil {
			return []*Zone{g.Battlefield}
		}
	case ZoneStack:
		if g.Stack != nil {
			return []*Zone{g.Stack}
		}
	case ZoneExile:
		if g.Exile != nil {
			return []*Zone{g.Exile}
		}
	case ZoneGraveyard:
		out := make([]*Zone, 0, len(g.Seats))
		for _, p := range g.Seats {
			if p != nil && p.Graveyard != nil {
				out = append(out, p.Graveyard)
			}
		}
		return out
	case ZoneHand:
		// S28: "exile a blue card from your hand" (Force of Will,
		// Solitude). Every seat's hand, narrowed by the spec's own
		// predicate — which for every clause that reaches here says
		// "YOUR hand", so the constructor in the effects package
		// (CardInYourHand) bakes the ownership check in rather than
		// leaving it to a card file to remember.
		//
		// Hidden-zone caution: nothing in the catalog TARGETS a card
		// in hand, and nothing should — a hand is hidden information
		// and a legal-target list over it would leak an opponent's
		// hand size and contents to the picker. The one consumer is
		// the NON-targeting candidate scan (SpecCandidatesForEffect),
		// computed per viewer for their own hand.
		out := make([]*Zone, 0, len(g.Seats))
		for _, p := range g.Seats {
			if p != nil && p.Hand != nil {
				out = append(out, p.Hand)
			}
		}
		return out
	case ZoneCommand:
		// S9-04: "You can cast it on a Commander in your command zone"
		// (the Commander enchantments). Every seat's command zone, a
		// public zone, narrowed by the spec's own predicate.
		out := make([]*Zone, 0, len(g.Seats))
		for _, p := range g.Seats {
			if p != nil && p.Command != nil {
				out = append(out, p.Command)
			}
		}
		return out
	case ZoneAnte:
		// "Target card in the ante" (Darkpact): no game here plays for
		// ante (owner decision #5724, CR 407.1), so there is no ante zone
		// and the clause has no candidate. A spell that requires one is
		// never cast (CR 601.2c, 601.2e).
		return nil
	}
	return nil
}

// targetLegalLocked reports whether one announce-time target ref is
// currently legal under spec for caster: the referenced player /
// card exists in an allowed zone, is not shielded from this caster
// by a protection-style keyword, AND passes the predicate. Used at
// announce (CR 601.2c) and again at resolution (CR 608.2b) — the
// same function, which is why a creature that GAINS hexproof in
// response to a spell already on the stack makes that spell fizzle
// without anything else being taught the rule. Self / none refs are
// always legal. Caller must hold g.mu.
func (g *Game) targetLegalLocked(src TargetSource, spec *TargetSpec, ref TargetRef) bool {
	return g.specMatchLocked(src, spec, ref, true)
}

// specMatchLocked is targetLegalLocked's body with the CR 702
// keyword gate switchable. Cost-payment call sites (convoke's tap
// list, an activated ability's "sacrifice another" clause) pass
// targeting=false: they reuse TargetSpec purely as a predicate over
// permanents, and paying a cost never targets.
func (g *Game) specMatchLocked(src TargetSource, spec *TargetSpec, ref TargetRef, targeting bool) bool {
	if targeting && spec != nil {
		src = src.forClause(spec)
	}
	if targeting && g.crimeBarredLocked(src, ref) {
		return false
	}
	switch ref.Kind {
	case TargetSelf, TargetNone:
		return true
	case TargetPlayer:
		if !spec.Players {
			return false
		}
		p := g.playerByIDLocked(ref.ID)
		if p == nil || p.Eliminated {
			return false
		}
		// CR 702.11d / CR 702.16i, #1197. The same function the
		// enumeration above runs, at announce (CR 601.2c) and again
		// at resolution (CR 608.2b) — which is why a player who
		// gains hexproof in response to a spell already on the stack
		// makes it fizzle without anything else being taught the
		// rule, exactly as a creature that gains it does.
		if targeting && !g.canPlayerBeTargetedByLocked(p, src) {
			return false
		}
		if !spec.playerChooserAdmits(g, src, p) || !spec.moreCreaturesAsActivatedAdmits(g, src, p) || !spec.moreLifeAdmits(g, src, p) || !spec.playerDamagedBySourceAdmits(g, src, p) || !spec.notSourceOwnerAdmits(src, p) || !spec.notSourceControllerAdmits(src, p) || !spec.isModeChooserAdmits(g, src, p) {
			return false
		}
		return spec.PlayerOK == nil || spec.PlayerOK(g, src.Controller, p)
	case TargetCard:
		// #1223, CR 115.6: an ability item on the stack, which is a
		// TargetCard ref whose ID belongs to StackMeta rather than to
		// any zone (see TargetSpec.Abilities). Checked FIRST because
		// the two id spaces do overlap by design — a SPELL item's id
		// is its card's instance id — and the ability branch excludes
		// spells, so a clause that admits both still resolves each
		// ref to exactly one thing.
		if spec.Abilities {
			if item := g.StackMeta[ref.ID]; item != nil && item.Kind != StackItemSpell {
				// CR 801.4 (ADR 0250 §3): an ability controlled by a
				// player out of range is out of range too.
				if targeting && !g.WithinInfluenceLocked(src.Controller, item.Controller) {
					return false
				}
				return (spec.AbilityOK == nil || spec.AbilityOK(g, src.Controller, item)) &&
					spec.itemTargetsOnlySourceAdmits(g, src, item.ID) &&
					!spec.excludesSource(src, item.SourceCardID)
			}
		}
		z := g.findCardZoneLocked(ref.ID)
		if z == nil {
			return false
		}
		allowed := false
		for _, zk := range spec.Zones {
			if zk == z.Kind {
				allowed = true
				break
			}
		}
		if !allowed {
			return false
		}
		for i := range z.Cards {
			// #7065 (perf4): find the card before copying it. The copy
			// escapes, so copying every card on the way to the one the
			// ref names put each of them on the heap.
			if z.Cards[i].InstanceID != ref.ID {
				continue
			}
			c := z.Cards[i]
			if hiddenExileCard(z.Kind, &c, src.Controller) {
				return false
			}
			if targeting && !g.canBeTargetedByLocked(&c, z.Kind, src) {
				return false
			}
			if !spec.xBoundAdmitsIn(g, c) {
				return false
			}
			if spec.excludesSource(src, c.InstanceID) {
				return false
			}
			return (spec.CardOK == nil || spec.CardOK(g, src.Controller, src.lend(c), z.Kind)) &&
				spec.sourceAdmits(g, src, c)
		}
	}
	return false
}

// SourceStat is the characteristic a SourceComparison reads.
type SourceStat string

const (
	SourcePower     SourceStat = "power"
	SourceToughness SourceStat = "toughness"
	// SourceManaValueVsPower compares the CANDIDATE's mana value with the
	// SOURCE's power: "target creature card with mana value less than or
	// equal to this creature's power" (Winter Soldier, Reborn Avenger).
	// The source's power is its live value while it stands and its
	// last-known value once it has left (CR 608.2h), as for SourcePower.
	SourceManaValueVsPower SourceStat = "mana_value_vs_power"
	// SourceToughnessVsPower compares the CANDIDATE's toughness with the
	// SOURCE's power: "target creature you control with toughness less
	// than this creature's power" (Stone Giant). The source's power is
	// live while it stands and last-known once it has left (CR 608.2h).
	SourceToughnessVsPower SourceStat = "toughness_vs_power"
	// SourceManaValueVsLoyalty compares the CANDIDATE's mana value with
	// the number of loyalty counters on the SOURCE: "target creature or
	// Equipment card with mana value less than Nahiri's loyalty" (Nahiri,
	// the Unforgiving). The loyalty is the live object's while it stands
	// and its last-known record's once it has left (CR 608.2h).
	SourceManaValueVsLoyalty SourceStat = "mana_value_vs_loyalty"
	// SourcePowerVsCounters compares the CANDIDATE's power with the number
	// of counters of the kind SourceComparison.Counter on the SOURCE:
	// "target creature with power less than or equal to the number of
	// treasure counters on this enchantment" (Legacy's Allure). The count
	// is the live object's while it stands and its last-known record's once
	// it has left (CR 608.2h), as it must be for an ability whose cost
	// sacrificed the source.
	SourcePowerVsCounters SourceStat = "power_vs_counters"
	// SourceSameName is "with the same name as this creature" (Callidus
	// Assassin): the candidate's name equals the source's. It has no Cmp.
	// Read from the live object's name, or the last-known snapshot's.
	SourceSameName SourceStat = "same_name"
)

// SourceCmp is how the candidate's stat compares with the source's.
type SourceCmp string

const (
	CmpLess      SourceCmp = "less"       // "lesser", "less than this creature's"
	CmpLessEq    SourceCmp = "less_eq"    // "less than or equal to"
	CmpGreater   SourceCmp = "greater"    // "greater"
	CmpGreaterEq SourceCmp = "greater_eq" // "greater than or equal to"
)

// SourceComparison is one "candidate's <Stat> is <Cmp> the source's".
// Power is compared unclamped, with counters and layers (a negative
// power is a real value), as is toughness.
type SourceComparison struct {
	Stat SourceStat `json:"stat"`
	Cmp  SourceCmp  `json:"cmp"`
	// Counter is the counter kind a SourcePowerVsCounters comparison counts
	// on the source. Empty for every other stat.
	Counter string `json:"counter,omitempty"`
}

// holds reports whether candidate c satisfies the comparison against
// the source's power and toughness.
func (sc SourceComparison) holds(c Card, srcPower, srcToughness int) bool {
	cand, src := c.PowerForComparison(), srcPower
	switch sc.Stat {
	case SourceToughness:
		cand, src = c.CurrentToughness(), srcToughness
	case SourceManaValueVsPower:
		cand = c.ManaValue()
	case SourceToughnessVsPower:
		cand = c.CurrentToughness()
	case SourceManaValueVsLoyalty:
		cand = c.ManaValue()
	}
	switch sc.Cmp {
	case CmpLess:
		return cand < src
	case CmpLessEq:
		return cand <= src
	case CmpGreater:
		return cand > src
	case CmpGreaterEq:
		return cand >= src
	}
	return false
}

// SourceCombatOf says whose combat a SourceCombat reads.
type SourceCombatOf string

const (
	// CombatOfSource is the ability's own source: "this creature".
	CombatOfSource SourceCombatOf = "source"
	// CombatOfHost is the permanent the source is attached to: "equipped
	// creature" on an Equipment's ability (Plasma Caster).
	CombatOfHost SourceCombatOf = "host"
)

// CombatRole is how the candidate relates to the reference creature.
type CombatRole string

const (
	// CombatBlockedBy: the candidate is an attacking creature the
	// reference creature is blocking ("creature it's blocking",
	// "creature blocked by this creature").
	CombatBlockedBy CombatRole = "blocked_by"
	// CombatBlocking: the candidate is a creature blocking the
	// reference creature, which is itself attacking ("creature
	// blocking equipped creature").
	CombatBlocking CombatRole = "blocking"
	// CombatBlockingOrBlockedBy: the candidate is either of the two
	// above ("creature blocking or blocked by this creature", Steadfast
	// Armasaur).
	CombatBlockingOrBlockedBy CombatRole = "blocking_or_blocked_by"
	// CombatControlledByDefender: the candidate is controlled by the
	// player the reference creature is attacking, which is itself
	// attacking ("target creature defending player controls" on an
	// activated ability of an attacker, Ancient Hellkite; CR 506.3d).
	// A reference attacking a planeswalker or battle names that
	// permanent's controller or protector (defendingPlayerForAttackLocked).
	CombatControlledByDefender CombatRole = "controlled_by_defender"
)

// SourceCombat is one combat relation between a candidate and the
// reference creature named by Of. The zero value (Role "") is no
// relation at all.
type SourceCombat struct {
	Of   SourceCombatOf `json:"of,omitempty"`
	Role CombatRole     `json:"role,omitempty"`
}

// combatReference is the creature a SourceCombat is about, as the
// walk can know it: its id, the attackers it blocked, and whether it
// was attacking. ok is false when there is nothing to be relative to.
type combatReference struct {
	id        uuid.UUID
	blocks    []uuid.UUID
	attacking bool
	// attackTarget is who or what the reference attacks, for
	// CombatControlledByDefender; zero for a source that has left.
	attackTarget uuid.UUID
}

// combatReferenceLocked resolves SourceCombat.Of against the walk's
// source. A live source reads the battlefield now; one that has left
// reads its record (CR 608.2h). A host is always read live: if it has
// left, the relation cannot be judged and nothing is admitted.
//
// Caller must hold g.mu.
func (g *Game) combatReferenceLocked(src TargetSource, of SourceCombatOf) (combatReference, bool) {
	var id uuid.UUID
	switch of {
	case CombatOfSource:
		switch {
		case src.Departed != nil:
			return combatReference{id: src.DepartedID, blocks: src.Departed.Blocking, attacking: src.Departed.Attacking}, true
		case src.Object != nil:
			id = src.Object.InstanceID
		}
	case CombatOfHost:
		switch {
		case src.Departed != nil:
			if src.Departed.AttachedTo.Kind == TargetCard {
				id = src.Departed.AttachedTo.ID
			}
		case src.Object != nil && src.Object.AttachedTo.Kind == TargetCard:
			id = src.Object.AttachedTo.ID
		}
	}
	if id == uuid.Nil {
		return combatReference{}, false
	}
	r := findBattlefieldCard(g, id)
	if r == nil {
		return combatReference{}, false
	}
	return combatReference{id: id, blocks: r.BlockedAttackers(), attacking: r.AttackingTarget != uuid.Nil, attackTarget: r.AttackingTarget}, true
}

// combatAdmits is CombatWithSource's gate: true with no relation,
// false when there is one and the walk has nothing to be relative to.
func (s *TargetSpec) combatAdmits(g *Game, src TargetSource, c Card) bool {
	if s.CombatWithSource.Role == "" {
		return true
	}
	ref, ok := g.combatReferenceLocked(src, s.CombatWithSource.Of)
	if !ok {
		return false
	}
	switch s.CombatWithSource.Role {
	case CombatBlockedBy:
		// A creature removed from combat is no longer blocked by anything
		// (CR 506.4), so the candidate must still be an attacker.
		if c.AttackingTarget == uuid.Nil {
			return false
		}
		for _, a := range ref.blocks {
			if a == c.InstanceID {
				return true
			}
		}
	case CombatBlocking:
		return ref.attacking && c.IsBlockingAttacker(ref.id)
	case CombatControlledByDefender:
		if !ref.attacking {
			return false
		}
		defender := g.defendingPlayerForAttackLocked(ref.attackTarget)
		return defender != uuid.Nil && c.Controller == defender
	case CombatBlockingOrBlockedBy:
		if ref.attacking && c.IsBlockingAttacker(ref.id) {
			return true
		}
		if c.AttackingTarget == uuid.Nil {
			return false
		}
		for _, a := range ref.blocks {
			if a == c.InstanceID {
				return true
			}
		}
	}
	return false
}

// amongPayloadAdmits is AmongPayload's gate: true without the flag, and
// with it only a card the parent resolution named (AmongCards). An empty
// set admits nothing.
func (s *TargetSpec) amongPayloadAdmits(c Card) bool {
	if !s.AmongPayload {
		return true
	}
	return slices.Contains(s.AmongCards, c.InstanceID)
}

// stampReflexivePayload fills a reflexive trigger's AmongCards from its
// payload when the clause asks for it (AmongPayload). The spec comes
// fresh from reflexiveTargetSpecFor on every call, so stamping mutates
// nothing shared.
func stampReflexivePayload(spec *TargetSpec, payload []TargetRef) *TargetSpec {
	if spec == nil || !spec.AmongPayload {
		return spec
	}
	spec.AmongCards = nil
	for _, t := range payload {
		if t.Kind == TargetCard && t.ID != uuid.Nil {
			spec.AmongCards = append(spec.AmongCards, t.ID)
		}
	}
	return spec
}

// exiledWithAdmits is ExiledWithSource's gate: true without the flag,
// and with it only a card whose Card.ExiledWith names the source object
// (CR 607.2a). A walk with no source object admits nothing, and so does
// the zero link: "exiled with nothing" is not a qualification.
func (s *TargetSpec) exiledWithAdmits(src TargetSource, c Card) bool {
	if !s.ExiledWithSource {
		return true
	}
	ref, ok := src.ObjectRef()
	return ok && ref.ID != uuid.Nil && c.ExiledWith == ref
}

// sameNameAsExiledWithAdmits is SameNameAsExiledWithSource's gate: true
// without the flag, and with it only a candidate whose name is the name
// of a card in exile linked to the source object (CR 607.2a). The link
// outlives the source (a creature sacrificed as the cost still has its
// exiled cards), so the object reference alone is read.
//
// Caller must hold g.mu.
func (s *TargetSpec) sameNameAsExiledWithAdmits(g *Game, src TargetSource, c Card) bool {
	if !s.SameNameAsExiledWithSource {
		return true
	}
	ref, ok := src.ObjectRef()
	if !ok || ref.ID == uuid.Nil || g == nil || g.Exile == nil {
		return false
	}
	for i := range g.Exile.Cards {
		e := &g.Exile.Cards[i]
		// S11-14: CR 201.2a, a name set on either side counts.
		if e.ExiledWith == ref && NamesShared(*e, c) {
			return true
		}
	}
	return false
}

// chosenTypeAdmits is OfSourcesChosenType's gate: true without the
// flag, and with it only a candidate that has the creature type chosen
// for the source (changeling included, CR 702.73a). A walk with no
// source, or a source with no type chosen, admits nothing.
func (s *TargetSpec) chosenTypeAdmits(src TargetSource, c Card) bool {
	if !s.OfSourcesChosenType {
		return true
	}
	tribe := src.namedTribe()
	return tribe != "" && c.HasSubtype(tribe)
}

// notChosenTypeAdmits is NotOfSourcesChosenType's gate: true without the
// flag, and with it only a candidate that does not have the creature type
// chosen for the source.
func (s *TargetSpec) notChosenTypeAdmits(src TargetSource, c Card) bool {
	if !s.NotOfSourcesChosenType {
		return true
	}
	tribe := src.namedTribe()
	return tribe == "" || !c.HasSubtype(tribe)
}

// chosenColorAdmits is OfSourcesChosenColor's gate: true without the flag,
// and with it only a candidate that is a color chosen for the source. A walk
// with no source, or a source with no color chosen, admits nothing.
func (s *TargetSpec) chosenColorAdmits(src TargetSource, c Card) bool {
	if !s.OfSourcesChosenColor {
		return true
	}
	var chosen string
	switch {
	case src.Departed != nil:
		chosen = src.Departed.ChosenColor
	case src.Object != nil:
		chosen = src.Object.ChosenColor
	}
	for _, r := range chosen {
		if c.HasColorWord(string(r)) {
			return true
		}
	}
	return false
}

// chosenNameAdmits is OfSourcesChosenName's gate: true without the flag, and
// with it only a candidate that has the card name chosen for the source. A
// walk with no source, or a source with no name chosen, admits nothing.
func (s *TargetSpec) chosenNameAdmits(src TargetSource, c Card) bool {
	if !s.OfSourcesChosenName {
		return true
	}
	var name string
	switch {
	case src.Departed != nil:
		name = src.Departed.ChosenName
	case src.Object != nil:
		name = src.Object.ChosenName
	}
	return name != "" && SpellOrLandHasName(c, name)
}

// namedTribe is the creature type chosen for the walk's source: the
// live object's, or its last-known record's once it has left.
func (s TargetSource) namedTribe() string {
	switch {
	case s.Departed != nil:
		return s.Departed.NamedTribe
	case s.Object != nil:
		return s.Object.NamedTribe
	}
	return s.tribe
}

// PaidForSourceKind names which payment PaidForSource asks about. The
// zero value is no clause at all.
type PaidForSourceKind string

const (
	// PaidCrewed is "creature that crewed it this turn" (CR 702.122c).
	PaidCrewed PaidForSourceKind = "crewed"
	// PaidSaddled is "creature that saddled it this turn" (CR 702.171c).
	PaidSaddled PaidForSourceKind = "saddled"
)

// paidForAdmits is PaidForSource's gate: true without the clause, and
// with it only a creature among the creatures that crewed / saddled the
// source object this turn that are still here as the same objects
// (CreaturesThatCrewedForEffect / CreaturesThatSaddledForEffect). A walk
// with no source object admits nothing, never everything.
//
// Caller must hold g.mu.
func (s *TargetSpec) paidForAdmits(g *Game, src TargetSource, c Card) bool {
	if s.PaidForSource == "" {
		return true
	}
	ref, ok := src.ObjectRef()
	if !ok || ref.ID == uuid.Nil {
		return false
	}
	obj := ObjectRef(ref)
	var paid []uuid.UUID
	switch s.PaidForSource {
	case PaidCrewed:
		paid = g.CreaturesThatCrewedForEffect(obj)
	case PaidSaddled:
		paid = g.CreaturesThatSaddledForEffect(obj)
	default:
		return false
	}
	return slices.Contains(paid, c.InstanceID)
}

// thatPlayerAdmits is ControlledByThatPlayer's gate: true without the
// flag, and with it only a candidate controlled by the player the
// triggering event names as its Target. No trigger, or an event that
// names no player, admits nothing.
func (s *TargetSpec) thatPlayerAdmits(src TargetSource, c Card) bool {
	if !s.ControlledByThatPlayer {
		return true
	}
	if src.Trigger == nil || !src.Trigger.Fired() {
		return false
	}
	that := src.Trigger.Event.Target
	if that == uuid.Nil {
		return false
	}
	// A card in a graveyard has no controller to speak of: "in that player's
	// graveyard" is read from its owner (Neyam Shai Murad).
	if len(s.Zones) == 1 && s.Zones[0] == ZoneGraveyard {
		return c.Owner == that
	}
	return c.Controller == that
}

// attackingThatPlayerAdmits is AttackingThatPlayer's gate: true without the
// flag, and with it only a creature attacking the player the triggering
// event names as its Target. No fired trigger admits nothing.
func (s *TargetSpec) attackingThatPlayerAdmits(src TargetSource, c Card) bool {
	if !s.AttackingThatPlayer {
		return true
	}
	if src.Trigger == nil || !src.Trigger.Fired() {
		return false
	}
	that := src.Trigger.Event.Target
	return that != uuid.Nil && c.AttackingTarget == that
}

// eventActorAdmits is ControlledByEventActor's gate: true without the flag,
// and with it only a candidate controlled by the player the triggering event
// names as its Actor. No trigger, or an event with no Actor, admits nothing.
func (s *TargetSpec) eventActorAdmits(src TargetSource, c Card) bool {
	if !s.ControlledByEventActor {
		return true
	}
	who := triggerActorOf(src)
	return who != uuid.Nil && c.Controller == who
}

// eventLeaveAdmits is ControlledByEventLeaveController's gate: true without
// the flag, and with it only a candidate controlled by the controller of the
// spell or ability behind the triggering event. No trigger, or an event with
// no recorded cause controller, admits nothing.
func (s *TargetSpec) eventLeaveAdmits(src TargetSource, c Card) bool {
	if !s.ControlledByEventLeaveController {
		return true
	}
	if src.Trigger == nil || !src.Trigger.Fired() {
		return false
	}
	who := src.Trigger.Event.LeaveController
	return who != uuid.Nil && c.Controller == who
}

// eventAmountAdmits is ManaValueAtMostEventAmount's and
// ManaValueEqualsEventAmount's gate: true without either flag, and with one
// only a candidate whose mana value is at most (or exactly) the
// triggering event's Amount. No fired trigger admits nothing.
func (s *TargetSpec) eventAmountAdmits(g *Game, src TargetSource, c Card) bool {
	if !s.ManaValueAtMostEventAmount && !s.ManaValueEqualsEventAmount {
		return true
	}
	if src.Trigger == nil || !src.Trigger.Fired() {
		return false
	}
	mv, ok := g.ManaValueForEffect(c)
	if !ok {
		return false
	}
	if s.ManaValueEqualsEventAmount {
		return mv == src.Trigger.Event.Amount
	}
	return mv <= src.Trigger.Event.Amount
}

// chooserAdmits is ControlledByChooser's gate (#2055): true without the
// flag; with it, a candidate controlled by the opponent bound as the
// clause's chooser, or -- before one is bound -- by any opponent of the
// walk's controller (CR 102.3).
func (s *TargetSpec) chooserAdmits(g *Game, src TargetSource, c Card) bool {
	if !s.ControlledByChooser {
		return true
	}
	if s.ChosenByTriggerActor {
		// #1997: the chooser is the triggering event's player, read off
		// the walk's own event at announce and at the re-check alike.
		who := triggerChooserOf(src)
		return who != uuid.Nil && c.Controller == who
	}
	if s.chooser != uuid.Nil {
		return c.Controller == s.chooser
	}
	return c.Controller != uuid.Nil && g.IsOpponent(src.Controller, c.Controller)
}

// modeChooserAdmits is ControlledByModeChooser's gate (#5771): true
// without the flag; with it, a candidate controlled by the opponent who
// chose the spell's mode, or -- before one has -- by any opponent of the
// walk's controller.
func (s *TargetSpec) modeChooserAdmits(g *Game, src TargetSource, c Card) bool {
	if !s.ControlledByModeChooser {
		return true
	}
	if src.modeChooser != uuid.Nil {
		return c.Controller == src.modeChooser
	}
	return c.Controller != uuid.Nil && g.IsOpponent(src.Controller, c.Controller)
}

// isModeChooserAdmits is IsModeChooser's gate on one player candidate
// (seam S8-08): true without the flag; with it, the opponent who chose
// the spell's mode, or -- before one has -- any opponent of the walk's
// controller.
func (s *TargetSpec) isModeChooserAdmits(g *Game, src TargetSource, p *Player) bool {
	if !s.IsModeChooser {
		return true
	}
	if p == nil {
		return false
	}
	if src.modeChooser != uuid.Nil {
		return p.ID == src.modeChooser
	}
	return g.IsOpponent(src.Controller, p.ID)
}

// otherThanChooserAdmits is ControlledByAnotherThanChooser's gate
// (#5739): true without the flag; with it, a candidate controlled by a
// player other than the clause's chooser, read off the walk's own event
// (triggerChooserOf). No chooser admits nothing.
func (s *TargetSpec) otherThanChooserAdmits(src TargetSource, c Card) bool {
	if !s.ControlledByAnotherThanChooser {
		return true
	}
	who := triggerChooserOf(src)
	return who != uuid.Nil && c.Controller != uuid.Nil && c.Controller != who
}

// eventObjectTypeAdmits is SharesCardTypeWithEventObject's gate (#5739):
// true without the flag; with it, a candidate that shares a card type
// with the triggering event's object. That object is read live while it
// is on the battlefield as the same object (CR 400.7), from its
// last-known record once it has left (CR 608.2h), and from the event's
// own snapshot when neither is there. No fired trigger or no event
// object admits nothing.
//
// Caller must hold g.mu.
func (s *TargetSpec) eventObjectTypeAdmits(g *Game, src TargetSource, c Card) bool {
	if !s.SharesCardTypeWithEventObject {
		return true
	}
	if src.Trigger == nil || !src.Trigger.Fired() || src.Trigger.Object == nil {
		return false
	}
	obj := src.Trigger.Object
	if live := findBattlefieldCard(g, obj.ID); live != nil && live.ObjectEpoch == obj.Epoch {
		return len(SharedCardTypes([]Card{*live, c})) > 0
	}
	ch := Characteristic{Types: obj.Types}
	if info, ok := g.lastKnownPermanentLocked(obj.Ref()); ok {
		ch = info.Characteristic
	}
	return len(SharedCardTypes([]Card{{effective: &ch}, c})) > 0
}

// eventObjectManaValueAdmits is ManaValueEqualsEventObject's gate: true
// without the flag; with it, a candidate whose mana value is exactly the
// triggering event's object's, as its snapshot recorded it. No fired
// trigger or no event object admits nothing.
//
// Caller must hold g.mu.
func (s *TargetSpec) eventObjectManaValueAdmits(g *Game, src TargetSource, c Card) bool {
	if !s.ManaValueEqualsEventObject {
		return true
	}
	if src.Trigger == nil || !src.Trigger.Fired() || src.Trigger.Object == nil {
		return false
	}
	mv, ok := g.ManaValueForEffect(c)
	return ok && mv == src.Trigger.Object.ManaValue
}

// triggerChooserOf is the player who answers a ChosenByTriggerActor
// clause: the triggering event's Actor (the upkeep player of The Abyss),
// except for damage, whose Actor is the damage source's controller and
// whose "that player" is the one it was dealt to (Bladegriff Prototype's
// "of that player's choice" after combat damage to a player), and for a
// permanent entering, whose Actor is whoever put it there (Arboria's
// distinction, ADR 0109) and whose "its controller" is the player it
// entered under, as the trigger's own CR 603.10 snapshot recorded it
// (Confusion in the Ranks, #5739), and for a permanent that left the
// battlefield, whose "its controller" is the one it last had (Necrotic
// Plague). That snapshot rides the trigger, so
// the announce, a restore and the CR 608.2b re-check read one answer.
func triggerChooserOf(src TargetSource) uuid.UUID {
	if src.Trigger != nil && src.Trigger.Fired() {
		switch src.Trigger.Event.Kind {
		case EventDealDamage:
			return src.Trigger.Event.Target
		case EventETB:
			if src.Trigger.Object == nil {
				return uuid.Nil
			}
			return src.Trigger.Object.Controller
		case EventLTB:
			// "Its controller chooses" on a permanent that left: the
			// controller it had as it last existed (CR 603.10a), which the
			// event carries (Necrotic Plague, S82 OLD b476). An event built
			// without one falls back to the Actor.
			if c := src.Trigger.Event.LastKnownController; c != uuid.Nil {
				return c
			}
		}
	}
	return triggerActorOf(src)
}

// triggerActorOf is the player the walk's triggering event names as its
// Actor (the player whose upkeep it is), or uuid.Nil for a walk with no
// fired trigger: a ChosenByTriggerActor clause's chooser.
func triggerActorOf(src TargetSource) uuid.UUID {
	if src.Trigger == nil || !src.Trigger.Fired() {
		return uuid.Nil
	}
	return src.Trigger.Event.Actor
}

// sourceAdmits is the source-relative gate: RelativeToSource's stat
// comparisons, CombatWithSource's combat relation, ExiledWithSource's
// exile link, OfSourcesChosenType's chosen type, OfSourcesChosenColor's chosen color, OfSourcesChosenName's chosen name and PaidForSource's crew
// / saddle payment. True with none
// of them, false when there is one and the walk has no source to be
// relative to.
func (s *TargetSpec) sourceAdmits(g *Game, src TargetSource, c Card) bool {
	if !s.chooserAdmits(g, src, c) || !s.modeChooserAdmits(g, src, c) || !s.otherThanChooserAdmits(src, c) || !s.eventObjectTypeAdmits(g, src, c) || !s.eventObjectManaValueAdmits(g, src, c) || !s.thatPlayerAdmits(src, c) || !s.attackingThatPlayerAdmits(src, c) || !s.eventActorAdmits(src, c) || !s.eventLeaveAdmits(src, c) || !s.eventAmountAdmits(g, src, c) || !s.combatAdmits(g, src, c) || !s.exiledWithAdmits(src, c) || !s.chosenTypeAdmits(src, c) || !s.notChosenTypeAdmits(src, c) || !s.chosenColorAdmits(src, c) || !s.chosenNameAdmits(src, c) || !s.sameNameAsExiledWithAdmits(g, src, c) || !s.paidForAdmits(g, src, c) || !s.amongPayloadAdmits(c) || !s.sourceOwnerAdmits(src, c) || !s.opponentSlotAdmits(g, src, c) || !s.asCastOpponentAdmits(g, src, c) || !s.tappedAsCastAdmits(src, c) || !s.attachedToTheSourceAdmits(src, c) || !s.notTheSourcesHostAdmits(src, c) || !s.isTheSourcesHostAdmits(src, c) || !s.itemTargetsOnlySourceAdmits(g, src, c.InstanceID) || !s.notPhasedOutWithSourceAdmits(g, src, c) {
		return false
	}
	if len(s.RelativeToSource) == 0 {
		return true
	}
	p, t, ok := src.PowerToughness()
	loyalty, loyaltyOK := src.loyalty()
	for _, sc := range s.RelativeToSource {
		if sc.Stat == SourceSameName {
			if !src.sharesNameWith(c) {
				return false
			}
			continue
		}
		if sc.Stat == SourcePowerVsCounters {
			n, nOK := src.counterCount(sc.Counter)
			if !nOK || !sc.holds(c, n, 0) {
				return false
			}
			continue
		}
		if sc.Stat == SourceManaValueVsLoyalty {
			if !loyaltyOK || !sc.holds(c, loyalty, 0) {
				return false
			}
			continue
		}
		if !ok || !sc.holds(c, p, t) {
			return false
		}
	}
	return true
}

// notTheSourcesHostAdmits is NotTheSourcesHost's gate: true without the
// flag; with it, any candidate but the permanent the source object is attached
// to.
func (s *TargetSpec) notTheSourcesHostAdmits(src TargetSource, c Card) bool {
	if !s.NotTheSourcesHost {
		return true
	}
	host, ok := src.hostOf()
	if !ok {
		// A source attached to nothing has no host to leave out; no source at
		// all admits nothing.
		return src.Object != nil
	}
	return host != c.InstanceID
}

// isTheSourcesHostAdmits is IsTheSourcesHost's gate: true without the flag;
// with it, only the permanent the source object is attached to.
func (s *TargetSpec) isTheSourcesHostAdmits(src TargetSource, c Card) bool {
	if !s.IsTheSourcesHost {
		return true
	}
	host, ok := src.hostOf()
	return ok && host == c.InstanceID
}

// hostOf is the permanent the source is attached to: the source object's own
// attachment, or, for a cost walk (which names no source object), the one
// costSourceLocked recorded.
func (src TargetSource) hostOf() (uuid.UUID, bool) {
	if src.Object != nil {
		if src.Object.AttachedTo.Kind == TargetCard {
			return src.Object.AttachedTo.ID, true
		}
		return uuid.Nil, false
	}
	if src.costHost != uuid.Nil {
		return src.costHost, true
	}
	return uuid.Nil, false
}

// attachedToTheSourceAdmits is AttachedToTheSource's gate: true without the
// flag; with it, a candidate attached to the live source object.
func (s *TargetSpec) attachedToTheSourceAdmits(src TargetSource, c Card) bool {
	if !s.AttachedToTheSource {
		return true
	}
	return src.Object != nil && c.AttachedTo.Kind == TargetCard && c.AttachedTo.ID == src.Object.InstanceID
}

// sourceOwnerAdmits is OwnedBySourceOwner's gate: true without the
// flag; with it, a candidate owned by the source object's owner. No
// source object admits nothing (ADR 0223).
func (s *TargetSpec) sourceOwnerAdmits(src TargetSource, c Card) bool {
	if !s.OwnedBySourceOwner {
		return true
	}
	return src.Object != nil && src.Object.Owner != uuid.Nil && c.Owner == src.Object.Owner
}

// notSourceOwnerAdmits is NotSourceOwner's gate: true without the flag;
// with it, every player but the source object's owner.
func (s *TargetSpec) notSourceOwnerAdmits(src TargetSource, p *Player) bool {
	if !s.NotSourceOwner || src.Object == nil || src.Object.Owner == uuid.Nil {
		return true
	}
	return p.ID != src.Object.Owner
}

// notSourceControllerAdmits is NotSourceController's gate: true without
// the flag; with it, every player but the source object's controller.
func (s *TargetSpec) notSourceControllerAdmits(src TargetSource, p *Player) bool {
	if !s.NotSourceController || src.Object == nil || src.Object.Controller == uuid.Nil {
		return true
	}
	return p.ID != src.Object.Controller
}

// validateTargetsLocked is the announce-time gate (CR 601.2c) for a
// NON-MODAL clause list: each pick must fall in its own clause's
// Min..Max, be legal under that clause's predicate, and (unless
// AllowSame) not repeat within it. Returns ErrInvalidParam for a
// count / duplicate / bad-slot violation and ErrIllegalTarget for an
// illegal pick.
//
// It is a thin wrapper over validateAnnouncedTargetsLocked (#764),
// which is the general form the modal paths use; a single-clause spec
// is that walk with one step. Caller must hold g.mu.
func (g *Game) validateTargetsLocked(src TargetSource, spec *TargetSpec, targets []TargetRef) error {
	return g.validateAnnouncedTargetsLocked(src, AnnouncedClauses(spec, nil, nil), targets)
}
