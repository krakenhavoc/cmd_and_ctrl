package game

import (
	"math/rand/v2"

	"github.com/google/uuid"
)

// ZoneKind enumerates the MTG game zones tracked at S02.
type ZoneKind string

const (
	ZoneLibrary     ZoneKind = "library"
	ZoneHand        ZoneKind = "hand"
	ZoneBattlefield ZoneKind = "battlefield"
	ZoneGraveyard   ZoneKind = "graveyard"
	ZoneExile       ZoneKind = "exile"
	ZoneCommand     ZoneKind = "command"
	ZoneStack       ZoneKind = "stack"

	// ZoneOutside is NOT a zone (CR 400.11: "Outside the game is not
	// a zone"). It is the kind of Player.Companion, the container a
	// revealed companion waits in until the companion special action
	// puts it into its owner's hand (ADR 0172 §4), and of
	// Player.Sideboard, the cards a deck owns outside the game (ADR
	// 0191). zoneFromRefLocked has no case for it and the card index
	// does not cover it, so nothing that moves or finds a card by
	// reference can reach a card there (CR 400.11c).
	ZoneOutside ZoneKind = "outside"

	// ZoneAnte is the ante zone, named so a target clause can say
	// "target card in the ante" (Darkpact, #5458). CR 400.1: "Some older
	// cards also use the ante zone." C2 never plays for ante (owner
	// decision #5724, CR 407.1), so no game here holds an ante zone and
	// zonesOfKindLocked returns none for this kind: a clause over it has
	// no legal target, and a spell that requires one cannot be cast (CR
	// 601.2c, 601.2e). Nothing moves a card here and no snapshot carries
	// it.
	ZoneAnte ZoneKind = "ante"
)

// Zone is an ordered collection of cards at a named location in the
// game. Libraries, hands, graveyards, and command zones belong to a
// specific player (Owner != uuid.Nil); battlefield, exile, and the
// stack are shared (Owner == uuid.Nil).
//
// Order matters for all zones — libraries are the obvious case, but
// the stack is explicitly last-in-first-out and the hand order matters
// for UI presentation and rules like "top card of your library". At
// the Zone level, "top" is the last element of Cards (index len-1) and
// "bottom" is the first element (index 0). This matches the intuitive
// "push to top" stack model for libraries and the "last cast is on
// top" model for the stack.
type Zone struct {
	Kind  ZoneKind
	Owner uuid.UUID
	Cards []Card
}

// newZone constructs an empty Zone. Owner may be uuid.Nil for shared
// zones.
func newZone(kind ZoneKind, owner uuid.UUID) *Zone {
	return &Zone{
		Kind:  kind,
		Owner: owner,
		Cards: nil,
	}
}

// Size returns the number of cards currently in the zone.
func (z *Zone) Size() int { return len(z.Cards) }

// IsShared reports whether the zone has no owner (battlefield, exile,
// stack). Shared zones are readable and mutable by any player subject
// to rules enforcement, which S02 does not yet do.
func (z *Zone) IsShared() bool { return z.Owner == uuid.Nil }

// Top returns a copy of the top card (last element). ErrZoneEmpty if
// the zone has no cards.
func (z *Zone) Top() (Card, error) {
	if len(z.Cards) == 0 {
		return Card{}, ErrZoneEmpty
	}
	return z.Cards[len(z.Cards)-1], nil
}

// Bottom returns a copy of the bottom card (first element).
func (z *Zone) Bottom() (Card, error) {
	if len(z.Cards) == 0 {
		return Card{}, ErrZoneEmpty
	}
	return z.Cards[0], nil
}

// PushTop adds a card to the top of the zone.
//
// Every insertion also stamps the card's printed-characteristic cache
// (#1498): a zone insertion runs under the game's write lock, and it
// is the moment a card's printed values settle — a move resets its
// face, an import has just set them — so it is where a card that is
// about to be read by every view gets its baseline built once rather
// than on every read. The stamp keeps an entry that still matches, so
// a card moved without changing costs one comparison. See
// printed_cache.go.
func (z *Zone) PushTop(c Card) {
	z.Cards = append(z.Cards, c)
	z.Cards[len(z.Cards)-1].stampPrinted()
}

// PushBottom adds a card to the bottom of the zone.
func (z *Zone) PushBottom(c Card) {
	z.Cards = append([]Card{c}, z.Cards...)
	z.Cards[0].stampPrinted()
}

// InsertFromTop puts a card `depth` cards down from the top: depth 1
// is the top itself, depth 3 is "third from the top" (Teferi, Hero of
// Dominaria), and anything deeper than the zone is currently tall
// lands on the bottom, which is as close to the printed position as
// the zone can get.
//
// depth <= 1 is PushTop, so a caller that has not decided is not a
// special case.
func (z *Zone) InsertFromTop(c Card, depth int) {
	if depth <= 1 {
		z.PushTop(c)
		return
	}
	idx := len(z.Cards) - (depth - 1)
	if idx <= 0 {
		z.PushBottom(c)
		return
	}
	z.Cards = append(z.Cards, Card{})
	copy(z.Cards[idx+1:], z.Cards[idx:])
	z.Cards[idx] = c
	z.Cards[idx].stampPrinted()
}

// PopTop removes and returns the top card.
func (z *Zone) PopTop() (Card, error) {
	if len(z.Cards) == 0 {
		return Card{}, ErrZoneEmpty
	}
	last := len(z.Cards) - 1
	c := z.Cards[last]
	z.Cards = z.Cards[:last]
	return c, nil
}

// Remove pulls a card by InstanceID out of the zone, preserving the
// relative order of the remaining cards.
func (z *Zone) Remove(id uuid.UUID) (Card, error) {
	for i, c := range z.Cards {
		if c.InstanceID == id {
			z.Cards = append(z.Cards[:i], z.Cards[i+1:]...)
			return c, nil
		}
	}
	return Card{}, ErrCardNotFound
}

// Contains reports whether the zone holds a card with the given
// instance ID.
func (z *Zone) Contains(id uuid.UUID) bool {
	for _, c := range z.Cards {
		if c.InstanceID == id {
			return true
		}
	}
	return false
}

// Shuffle reorders the zone's cards in place using the supplied source
// of randomness. Used for shuffling libraries at game start and after
// tutor effects.
//
// Every game path passes a generator from Game.randForLocked (rng.go),
// so the shuffle is rewindable and persistable (ADR 0054). The nil
// fallback to math/rand/v2's global source is kept only for zone-level
// unit tests; TestNoDirectRandomSource fails if a game path passes nil.
func (z *Zone) Shuffle(r *rand.Rand) {
	if r == nil {
		// math/rand/v2's zero-arg Shuffle uses a concurrency-safe
		// global source seeded from the OS.
		rand.Shuffle(len(z.Cards), func(i, j int) {
			z.Cards[i], z.Cards[j] = z.Cards[j], z.Cards[i]
		})
		return
	}
	r.Shuffle(len(z.Cards), func(i, j int) {
		z.Cards[i], z.Cards[j] = z.Cards[j], z.Cards[i]
	})
}

// MoveCard pulls a card by ID out of src and pushes it to the top of
// dst. It is the canonical way to change a card's zone; in practice
// almost every mutation in a game comes down to this operation. Both
// zones are mutated in place.
func MoveCard(src, dst *Zone, id uuid.UUID) (Card, error) {
	c, err := src.Remove(id)
	if err != nil {
		return Card{}, err
	}
	// CR 400.7, before anything else this function forgets: the card
	// that arrives in `dst` is a NEW OBJECT. Everything below strips
	// one more piece of the object that is ending; this is the piece
	// that says an object ended at all, for the per-object state the
	// ENGINE keeps in maps keyed by instance ID — which survives a
	// zone change and cannot tell the two objects apart on its own.
	// Unconditional, for every source and every destination, for the
	// same reason ClearFaceDown below is: a caller added later is
	// covered by the rule rather than by a code review. See
	// Card.ObjectEpoch and ObjectTallyKey (#936).
	c.ObjectEpoch++
	// S7-11 (token_card.go): a token card is a token on the battlefield
	// and a card everywhere else, so its status follows the destination.
	if dst != nil {
		c.syncTokenCardStatus(dst.Kind == ZoneBattlefield)
	}
	// ADR 0107 §3 / CR 400.7: a keyword the stack step gave a spell
	// belongs to the spell. The card that leaves the stack is a new
	// object, and it does not keep the grant. A permanent spell's
	// pinned grants are handed to the permanent separately (CR
	// 400.7a, inheritSpellControlLocked).
	c.stackGranted = nil
	c.stackColors, c.stackColored = nil, false
	c.stackSubtypes, c.stackSubtyped = nil, false
	// ADR 0160's 2026-10-15 amendment / CR 400.7: a changed word belongs
	// to the object. A permanent spell's record is handed to the
	// permanent it becomes (CR 400.7a) and rebuilt from there by the
	// next recompute.
	c.TextWords = nil
	// ADR 0093 amendment 2026-10-13 / CR 400.7: an ability a static
	// gave this card in its old hand, graveyard or exile is that
	// object's, and the new one is not given it until the next layer
	// pass (the layer-version bump on a card entering such a zone).
	c.zoneGranted = nil
	// #3862 / CR 400.7: and the types and colours a static gave the
	// object off the battlefield. The new object is stamped by the next
	// pass (the layer-version bump on a move between such zones).
	c.zoneLayered = nil
	// #4964: a lent power-and-toughness reading is never on a card in a
	// zone; this is the belt to that braces.
	c.ptAnywhere = nil
	// ADR 0141 / CR 400.7, CR 702.103: bestowed belongs to the spell
	// and the permanent it becomes, never to the card. Every zone
	// change ends it, a resolving one included: the battlefield entry
	// of a bestowed spell seeds it afresh (bestow.go), and a countered
	// or bounced one is an ordinary creature card in its new zone.
	c.Bestowed = false
	// S8-25 / CR 400.7: a card cast as though it were another card is
	// that card only as the cast, the spell and the permanent it becomes
	// (cast_as.go); every other move ends it. The memory of a cast-as
	// permission belongs to its source object.
	if dst != nil {
		c.castAsAfterMove(src.Kind, dst.Kind, true)
	} else {
		c.castAsAfterMove(src.Kind, "", false)
	}
	c.CastAsChosen = nil
	c.CastAsTurn = 0
	// S9-14 (#6479): "if it was unearthed" (Malfegor Avatar). Unearth marks
	// the card in its graveyard just before it returns (MarkUnearthedForEffect),
	// so the mark rides the move to the battlefield, where the enters trigger
	// reads it, and the move from there to exile (the unearth replacement),
	// where "whenever a creature you control is exiled, if it was unearthed"
	// reads it. Every other move forgets it (CR 400.7).
	if !unearthedMoveKeepsMark(src, dst) {
		c.Unearthed = false
	}
	// #4455 / CR 400.7: suspend an effect gave an exiled card belonged to
	// that object. The card in its new zone has only what it prints.
	c.SuspendGranted = false
	// #5458 / CR 400.7: so did a countdown an effect gave it.
	c.ExileCountdown = ExileCountdown{}
	// ADR 0219 / CR 400.7: an ability a resolved effect gave the exiled
	// card belonged to that object.
	c.ExileGrants = nil
	// ADR 0154 / CR 400.7, CR 611.2c: Animate Dead's gained enchant
	// clause belongs to the Aura object that resolved the trigger. The
	// card in its new zone never had it.
	c.EnchantSwapped = false
	c.EnchantReturned = ObjectRef{}
	// ADR 0154 / CR 400.7: the Aura form of a card that returns as an
	// Aura (returned_aura.go) belongs to the object that returned. The
	// card in its new zone is the card it prints.
	c.ReturnedAura = false
	c.AuraFormEndBy = uuid.Nil
	c.AuraFormEndCost = ""
	// ADR 0097 / CR 400.7: the "hasn't been chosen" memory belongs to
	// the object that is ending, for every source and destination —
	// the same unconditional forgetting as the epoch above.
	c.ModesChosen = nil
	// ADR 0101 / CR 122.2: a keyword counter's timestamp is per object,
	// like the counters themselves — unconditional, so an exit that
	// keeps no counters also keeps no stamps.
	c.CounterStampedAt = nil
	// Counters remain on a card that says so (Skullbriar, the Walking
	// Grave) as it moves to any zone other than a hand or a library, and
	// are lost when it goes to one (CR 400.7 for the rest).
	keepCounters := countersRemainOn(c.OracleID) && dst != nil &&
		dst.Kind != ZoneHand && dst.Kind != ZoneLibrary
	savedCounters := c.Counters
	// #6245, CR 400.7: a creature type named as a spell was cast is the
	// spell's, and the card that leaves the stack is a new object.
	// #5458, CR 400.7d: except that a permanent spell becoming a permanent
	// keeps it, since "an ability of a permanent can reference information
	// about the spell that became that permanent as it resolved": Caller of
	// the Hunt's "the chosen type" is the type chosen as it was cast.
	if src.Kind == ZoneStack && (dst == nil || dst.Kind != ZoneBattlefield || !ChoosesCreatureTypeAsCast(c)) {
		c.NamedTribe = ""
	}
	// Cards leaving the battlefield lose their tapped state and
	// battlefield-only position by convention; rules-level effects can
	// re-tap if needed, and positions are re-stamped on re-entry.
	if src.Kind == ZoneBattlefield {
		c.Tapped = false
		c.NextUntapSkips = nil
		c.Counters = nil
		c.LostLastCounter = false
		c.BattleX = 0
		c.BattleY = 0
		c.AttackingTarget = uuid.Nil
		c.ExertOnAttack = false
		c.EnlistOnAttack = uuid.Nil
		c.clearBlocking()
		c.Goads = nil
		// #816 / CR 400.7: marked damage and the CR 702.2c deathtouch
		// flag belong to the permanent that took them, and the card in
		// the new zone is a new object. This is the ONE battlefield
		// exit — every destroy, sacrifice, exile, bounce, tuck, mill
		// and sandbox move comes through here — so clearing it here is
		// what makes "a creature that leaves loses its damage" true of
		// all of them. #813 cleared it on the destroy path only, so an
		// exiled or bounced creature sat in its new zone showing the
		// number and brought it back with it when it was replayed —
		// dying to the first ping. See clearBattlefieldDamage.
		clearBattlefieldDamage(&c)
		// #667 / CR 400.7, and the same argument marked damage makes
		// one line up: a regeneration shield was given to the
		// permanent, and what lands in the new zone is a new object
		// that was never given one. A creature that dies with a shield
		// unused and comes back does not come back protected.
		c.RegenerationShields = 0
		c.RegenerationCounterShields = 0
		c.RegenerationDrawers = nil
		// S24 / ADR 0036 decision 12: an Equipment or Aura that
		// leaves the battlefield stops being attached. This is the
		// FORWARD direction only — permanents attached to a host
		// that just left are left dangling on purpose and swept by
		// the CR 704.5m/n state-based action, which is the one
		// place that can see the whole battlefield.
		c.AttachedTo = TargetRef{}
		c.AttachedAt = 0
		c.AttachedEpoch = 0
		c.AttachedPinned = false
		// The layer-2 control baseline is battlefield-only, and
		// clearing it here is what makes the lazy capture correct:
		// the next entry re-captures whoever the card enters under.
		c.BaseController = uuid.Nil
		// S26: the creature type chosen as the permanent entered
		// (CR 614.12) belongs to that entry and not to the card. A
		// bounced Cavern of Souls names a tribe again when it is
		// replayed, and a Cavern in a graveyard names none.
		c.NamedTribe = ""
		// ADR 0160 / CR 400.7: an exchanged text box belonged to the
		// permanent; the card in the new zone has its own text again.
		c.TextBox = nil
		// #2322 / CR 400.7: a colour exception's dropped devoid belongs to
		// the copy object, not the card; a new object has its own text.
		c.ColorCDADropped = false
		c.PTCDADropped = false
		// #5675 / CR 400.7: and so does a keyword a copy exception took.
		c.LostKeywords = nil
		c.CopyLostAbilities = nil
		// #742: the chosen colour belongs to the entry too, for the
		// same reason — a bounced Coldsteel Heart chooses again.
		c.ChosenColor = ""
		// #980 / CR 702.16k: and so does the chosen PLAYER. A
		// True-Name Nemesis that is bounced and recast names a player
		// again, and one sitting in a graveyard is protected from
		// nobody — which is also what stops the protection reader
		// having to ask what zone it is in.
		c.ChosenPlayer = uuid.Nil
		c.ChosenSecondPlayer = uuid.Nil
		// #1210 / CR 614.12: and so does the chosen card NAME. A
		// Pithing Needle that is bounced and recast names a card
		// again, and one in a graveyard restricts nobody — which is
		// also what stops the restriction reader having to ask what
		// zone the Needle is in.
		c.ChosenName = ""
		c.ChosenSecondName = ""
		c.PlanarChoices = nil
		// #1572 / CR 614.12: and so does the chosen OPTION. A Siege
		// that is bounced and recast chooses its anchor word again,
		// and one in a graveyard has neither ability.
		c.ChosenOption = ""
		c.SecretChoice, c.SecretChoiceBy = "", uuid.Nil
		// #1941 / CR 614.12a: and so does the number chosen as it
		// entered. A Phyrexian Processor that is bounced and recast
		// pays life again.
		c.ChosenNumber = 0
		c.TimesAttacked = 0
		c.ChosenPermanent = ObjectRef{}
		c.LinkedPermanent = ObjectRef{}
		c.ChosenCard = ObjectRef{}
		c.Notes = nil
		c.PlayerNotes = nil
		c.StoredDice = nil
		c.Devoured = 0
		c.DevouredTally = 0
		c.TributePaid = false
		// #653 / #664, CR 400.7: how the SPELL was cast is a fact
		// about the permanent that spell became, and CR 400.7d's
		// licence to read it back ends with that permanent. A Phlage
		// that escaped, died and was reanimated is a new object that
		// did not escape — and is sacrificed, which is what the card
		// says; a kicked Gatekeeper of Malakir that comes back was
		// not kicked, because the spell that returned it was a
		// different spell and was not even a spell.
		c.Provenance = CastProvenance{}
		// ADR 0137 / CR 702.167c: and so is what crafted it. A crafted
		// permanent that leaves and comes back is a new object no craft
		// ability put there.
		c.CraftedWith = nil
		// ADR 0071 / CR 400.7: the level and solved designations are
		// battlefield state on a permanent, not characteristics of a
		// card. A Wizard Class that is bounced and replayed is level 1
		// again, and a Case that dies is a card in a graveyard with no
		// solved marker — which is also what makes them non-copiable
		// without anything in the copy path having to know.
		c.ClassLevel = 0
		c.Solved = false
		// ADR 0071 amendment (#1321) / CR 400.7: and so is the
		// CR 701.64 harnessed designation — a permanent that leaves
		// and comes back is a new object and is not harnessed.
		c.Harnessed = false
		// ADR 0071 amendment (#1700) / CR 400.7 + CR 701.37b: and so
		// is monstrous — a flickered Polukranos is a new object that
		// can become monstrous again.
		c.Monstrous = false
		// ADR 0071 amendment 2026-10-09 (#2049) / CR 400.7 + CR
		// 702.112b: and so is renowned — a flickered renown creature is
		// a new object whose renown can trigger again.
		c.Renowned = false
		c.DealtCombatDamage = false
		c.DealtDamage = false
		c.Saddled = false
		c.SaddledBy = nil
		// S82 seam S11-04 / CR 400.7: a new object shows its printing as
		// printed; the until-end-of-turn credit or symbol was the old one's.
		c.PrintingOverride = nil
		// ADR 0071 amendment (#2698) / CR 400.7 + CR 701.60: and so is
		// the suspected designation — a suspected creature that is
		// flickered or bounced comes back a new, unsuspected object.
		c.Suspected = false
		c.SuspectedAt = 0
		// CR 702.95e (#5675): and a paired creature that leaves the
		// battlefield is unpaired. Its partner's half of the link goes
		// at the next layer recompute (sweepBrokenPairsLocked).
		c.PairedWith = uuid.Nil
		// ADR 0114 §3 / CR 400.7 + CR 701.54a: and so is the
		// Ring-bearer designation — a Ring-bearer that leaves and comes
		// back is a new object and is nobody's Ring-bearer.
		c.RingBearer = false
		// ADR 0103 / CR 400.7: and so are a Room's unlocked
		// designations (CR 709.5c) — a Room that leaves and comes back is
		// a new object with both doors locked, unless it was cast (CR
		// 709.5d), which the entry seeds afresh.
		c.Unlocked = 0
		// ADR 0090 / CR 400.7: and so is the CR 722.3a prepared
		// designation. The copy it kept in exile names this OBJECT's
		// epoch, which the increment above has just retired, so the
		// copy stops being castable here and the CR 704.5e sweep takes
		// it out of exile at the next state check.
		c.Prepared = false
		// S27 / CR 400.7: a battle that leaves and returns is a new
		// object and chooses a new protector. Keeping the old one
		// would make the returning battle defended by whoever
		// happened to be picked last time — including, after a seat
		// is eliminated, nobody.
		c.ProtectorPlayerID = uuid.Nil
		// #630 / CR 400.7: "entered the battlefield at" and the
		// summoning-sickness marker it comes with belong to the
		// permanent, not to the card. Every battlefield entry stamps
		// both, unconditionally (stampBattlefieldEntryLocked), so the
		// permanent that comes back gets its own pair; what clearing
		// them here fixes is the card in between, which was still
		// telling the wire it was summoning sick in the graveyard it
		// had died to. Cleared together for the same reason they are
		// stamped together, and the same pair the exile return zeroes
		// when it mints a new instance ID (resetAsNewObjectLocked).
		c.EnteredBattlefieldAt = 0
		c.EntryOrdinal = 0
		c.SummonedThisTurn = false
		// ADR 0108 §5: so is when it came under its controller's
		// control; the next entry stamps it afresh.
		c.ControlledSinceUpkeep = 0
		// S82 / CR 400.7: and so is "started the turn untapped".
		c.UntappedAsTurnBeganSeq = 0
		// #1271 / CR 613.7f: the face-change timestamp is the
		// permanent's too, and goes with the entry stamp it competes
		// with in layerTimestamp.
		c.FaceTurnedAt = 0
		// #1199 / CR 110.5d: only permanents have status, and phased
		// in / phased out is one of the four. A card that has really
		// left the battlefield is not a permanent and has none.
		//
		// It is here for completeness rather than because a phased-out
		// permanent travels this way: PHASING ITSELF NEVER CALLS
		// MoveCard — that is ADR 0084's whole point, and every field
		// this block clears is one CR 702.26d says a phase-out must
		// keep. What does reach here is a permanent that phased out
		// and then left the battlefield for real while it was away
		// (its controller conceded, CR 702.26k), and the card it
		// leaves behind must not remember a status it no longer has.
		c.PhasedOutBy = uuid.Nil
		c.PhaseInLockedBy = uuid.Nil
		c.PhaseInBarredBy, c.PhaseInBarredEpoch, c.PhaseInBarredFor = uuid.Nil, 0, uuid.Nil
		c.PhaseInBarredWhileTapped, c.PhaseInBarredWhileFaceUp = false, false
		c.PhaseInOnPlaneswalk = false
		c.PhaseInBarredThroughPlayer, c.PhaseInBarredThroughTurn = uuid.Nil, 0
		c.PhasedOutIndirect = false
		c.TapOnPhaseIn = false
	}
	// CR 400.7: a card that changes zones becomes a NEW OBJECT with no
	// Counters go with the exile exit specifically. Nothing in the
	// engine puts counters on an exiled card yet, but a player can by
	// hand, and suspend's time counters will. A suspended creature
	// must not enter the battlefield still carrying them.
	if src.Kind == ZoneExile {
		c.Counters = nil
	}
	if keepCounters {
		c.Counters = savedCounters
	} else if countersRemainOn(c.OracleID) {
		c.Counters = nil
	}
	// CR 400.7 / CR 708: "face down" is a property of an OBJECT in a
	// zone, and a card that changes zones is a new object with no
	// memory of the old one. This is the ONE reset — #697. Before it,
	// the flag was cleared per caller: the shared exit route did it
	// itself after calling MoveCard, and so did the exile→battlefield
	// return, while the sandbox move_card action (live) and the
	// cast-from-exile push (latent, foretell's own path) did not. A
	// card Necropotence exiled face down and a player then moved by
	// hand landed in their hand still marked face down, and carried
	// that into snapshots, onto the wire and into what the bots read.
	//
	// Unconditional, for every source and every destination, so a
	// caller added later is covered by the rule rather than by a code
	// review. A destination that is ITSELF a face-down state sets it
	// back after the move — the exile route's face-down branch and
	// the battlefield entry's, both through
	// applyFaceDownLandingLocked (ADR 0069 decision 5). That
	// ordering is also what keeps "a foretold card stays face down
	// while it sits in exile" true with no special case: a move
	// within a zone is not a move, and never reaches here.
	c.ClearFaceDown()
	// CR 123.5 (ADR 0208): stickers come off a card that moves to a
	// hidden zone, and out of the game; every other move keeps them, an
	// exception to CR 400.7. Keyed on the destination, as the rule is.
	switch dst.Kind {
	case ZoneLibrary, ZoneHand, ZoneOutside:
		c.Stickers = nil
	}
	// ADR 0066 amendment 2026-10-15 (#3769): the graveyard-arrival
	// record. Every move rewrites it, so a card that leaves a graveyard
	// names nothing and one that arrives names where it came from.
	stampGraveyardArrival(&c, src.Kind, dst.Kind)
	// ADR 0090: a CR 722.3c prepare copy is castable only from the
	// exile it was created in, for as long as its permanent stays
	// prepared. Any move at all ends that — the cast itself (exile to
	// stack), a counter, or an effect that shuffles exile around — so
	// the link is dropped on every move, unconditionally, and a copy
	// that came back to exile by some route names nothing.
	c.PreparedBy = PermissionCardRef{}
	// S9-12: a ransom is on the card as it sits in exile; any move ends
	// that object, and a card that comes back to exile was not ransomed.
	c.Ransom = ""
	// ADR 0091, CR 400.7: the hideaway link names the card as it sat in
	// exile. Any move ends that object, and a card that comes back to
	// exile by some other route was not exiled by the hideaway.
	c.HiddenBy = PermissionCardRef{}
	// CR 607.2a / 400.7 (#2530): the "exiled with" link names the card
	// as it sat in exile, and any move ends that object.
	c.ExiledWith = PermissionCardRef{}
	c.ExiledWithAbility = AbilityRef{}
	c.ExiledWithTurn = 0
	// #5876: "exiled by an ability you controlled" names the move that
	// put the card in exile, and any move ends that.
	c.ExiledByAbilityOf = uuid.Nil
	// CR 702.99c / 400.7 (#3867): the card is encoded only while it
	// stays in exile.
	c.EncodedOn = PermissionCardRef{}
	c.EncodedAt = 0
	// ADR 0145, CR 712.21c: the link to the other card of a melded
	// permanent belongs to the place the split left them; any later
	// move of the carrier ends it.
	c.MeldSplitFrom = ObjectRef{}
	c.SplitSiblings = nil
	// CR 712.8a: a double-faced card is FRONT face up in every zone
	// except the battlefield and the stack. Keyed on the DESTINATION
	// rather than the source, because that is how the rule is written
	// — it is a property of where the card is, not of where it came
	// from — and because the same reset is owed by a spell that was
	// countered off the stack as by a permanent that died.
	//
	// Live from S32, when a `transform` card could first be on the
	// battlefield showing its back: a defeated Siege's back face is
	// cast out of exile and resolves as the back face
	// (CastPermission.Faces, faceOnResolve). Without this, a
	// Refraction Elemental that died would sit in the graveyard as a
	// CREATURE card rather than as the battle card Invasion of
	// Karsus, and "return target creature card from your graveyard"
	// would fetch a 4/4 off a card that is not a creature card at
	// all. That is stronger than printed, which is the one direction
	// the sandbox must never err in (#259).
	//
	// It also closes the same hole the MDFC land backs have carried
	// since ADR 0034 shipped: Sea Gate, Reborn dying left a LAND card
	// in the graveyard.
	//
	// SetFace is a no-op for the ~33,000 single-faced oracle IDs and
	// for every token, so the guard costs one integer comparison on
	// every move in the game.
	//
	// Not for a CR 722.3c prepare copy (ADR 0090): "those
	// characteristics become the copy's NORMAL characteristics", so a
	// countered All Aboard is still All Aboard in the graveyard for the
	// moment before CR 704.5e removes it — never a Skycoach Conductor.
	//
	// A sleeved-transformed card (Plant a Sapling) rests on its back face
	// instead (restingFace, sleeved_transformed.go).
	//
	// S82 GAP12, owner answer Q36: a permanent that took another card as
	// its back face (Werewhat) leaves the battlefield alone, as the
	// single-faced card it is; the borrowed card stays in exile
	// (borrowed_face.go).
	if dst.Kind != ZoneBattlefield {
		c.dropBorrowedFace()
	}
	if rest := c.restingFace(); c.ActiveFace != rest && !c.PrepareCopy && dst.Kind != ZoneBattlefield && dst.Kind != ZoneStack {
		c.SetFace(rest)
	}
	// CR 710.4 / 110.5d (ADR 0151 decision 1): a flipped permanent that
	// leaves the battlefield "retains no memory of its status". Only a
	// permanent has one, and a battlefield-to-battlefield move does not
	// exist, so every card arrives on the battlefield unflipped (CR
	// 110.5b) unless an entry set the status in its source zone on
	// purpose (ReturnFromGraveyardFlippedForEffect). The face reset
	// above has already put a flip card back on its top half.
	if dst.Kind != ZoneBattlefield {
		c.Flipped = false
	}
	// ADR 0103, CR 709.4 / 709.5: a SPLIT card is its two halves
	// combined in every zone but the stack and the battlefield, a Room
	// on the battlefield is the halves its doors have unlocked (none,
	// on arrival — the entry seeds the cast door afterwards), and a
	// fused spell's mark ends with the stack. The stack's own face is
	// the cast path's to set (SetFace / materialiseFused), after this
	// move.
	if dst.Kind != ZoneStack {
		c.Fused = false
	}
	if IsSplitCard(c) {
		switch dst.Kind {
		case ZoneStack:
		case ZoneBattlefield:
			if HasSharedTypeLine(c) {
				c.materialiseDoors()
			} else {
				c.materialiseSplitWhole()
			}
		default:
			c.materialiseSplitWhole()
		}
	}
	// ADR 0115 decision 1, CR 903.9a: a commander put into a graveyard
	// or exile is owed the state-based action's question, and any other
	// move ends that debt. Here because every route ends here and this
	// is where the destination's kind is known, so no mover has to
	// remember it (commander_return.go).
	c.CommanderReturnDue = commanderReturnDueOn(c, dst.Kind)
	// CR 712.21, ADR 0145: a melded permanent is one object and two
	// cards. Anywhere but the battlefield and the stack it is the two
	// cards, each pushed as its own card (meld.go). The returned value
	// is still the melded object, so a caller can name the card that
	// is not its carrier (meldPassengers) and owe it a landing.
	//
	// ADR 0223, CR 730.3: a merged (mutated) permanent is split the same
	// way, into every component.
	if isMultiCardPtr(&c) && dst.Kind != ZoneBattlefield && dst.Kind != ZoneStack {
		for _, part := range splitComponentsForMove(c, dst.Kind) {
			stampGraveyardArrival(&part, src.Kind, dst.Kind)
			dst.PushTop(part)
		}
		return c, nil
	}
	dst.PushTop(c)
	return c, nil
}

// stampGraveyardArrival records where a card came from when it lands in a
// graveyard (Card.PutInGraveyardFrom / PutInGraveyardThisTurn), and
// forgets the record for any other destination. ADR 0066's 2026-10-15
// amendment (#3769).
func stampGraveyardArrival(c *Card, from, to ZoneKind) {
	c.Surveilled = false
	c.Milled = false
	if to == ZoneGraveyard {
		c.PutInGraveyardFrom = from
		c.PutInGraveyardThisTurn = true
		return
	}
	c.PutInGraveyardFrom = ""
	c.PutInGraveyardThisTurn = false
}

// PutInGraveyardFromLibraryThisTurn reports whether the card sits in a
// graveyard now, arrived during the current turn, and came from a library
// (Kagha, Shadow Archdruid's "put there from your library this turn").
func (c Card) PutInGraveyardFromLibraryThisTurn() bool {
	return c.PutInGraveyardThisTurn && c.PutInGraveyardFrom == ZoneLibrary
}

// PutInGraveyardNotFromBattlefieldThisTurn is the clause "put into a
// graveyard from anywhere other than the battlefield this turn": the
// card sits in a graveyard now, arrived during the current turn, and did
// not come from the battlefield. It is Card data rather than an event-log
// walk so the cast path, the enumerator and the view agree by
// construction.
func (c Card) PutInGraveyardNotFromBattlefieldThisTurn() bool {
	return c.PutInGraveyardThisTurn && c.PutInGraveyardFrom != "" && c.PutInGraveyardFrom != ZoneBattlefield
}

// countersRemainCards are the oracle IDs of cards that read "Counters
// remain on this creature as it moves to any zone other than a player's
// hand or library" (Skullbriar, the Walking Grave). Filled at init time by
// RegisterCountersRemain; read by MoveCard.
var countersRemainCards = map[string]struct{}{}

// RegisterCountersRemain declares a card whose counters stay on it through
// every zone change except to a hand or a library. Call it from init only.
func RegisterCountersRemain(oracleID string) {
	if oracleID != "" {
		countersRemainCards[oracleID] = struct{}{}
	}
}

func countersRemainOn(oracleID string) bool {
	if oracleID == "" {
		return false
	}
	_, ok := countersRemainCards[oracleID]
	return ok
}

// unearthedMoveKeepsMark reports whether a move keeps Card.Unearthed: the
// unearth return itself (graveyard to battlefield) and the unearthed
// permanent's exile (battlefield to exile). S9-14.
func unearthedMoveKeepsMark(src, dst *Zone) bool {
	if src == nil || dst == nil {
		return false
	}
	return (src.Kind == ZoneGraveyard && dst.Kind == ZoneBattlefield) ||
		(src.Kind == ZoneBattlefield && dst.Kind == ZoneExile)
}
