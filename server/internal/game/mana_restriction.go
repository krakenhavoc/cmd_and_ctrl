package game

import (
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// mana_restriction.go is the spend half of restricted mana — "spend
// this mana only to cast a creature spell" (Ancient Ziggurat), "only
// to cast colorless spells" (Shrine of the Forsaken Gods), "only to
// cast colorless Eldrazi spells or activate abilities of colorless
// Eldrazi" (Eldrazi Temple), "only to cast a legendary spell"
// (Delighted Halfling).
//
// `ManaToken.Restrictions` has carried the production half since S15
// — "a list of opaque tags the cost validator can honour" — and until
// this file nothing wrote one and nothing read one. That asymmetry is
// exactly the #259 trap: a restriction enforced on production but not
// on spend turns "add {C}, spend only on Eldrazi" into plain {C}, and
// every card in the group ships strictly better than printed. So the
// two halves land together or not at all (#352 sub-gap 2).
//
// Restrictions are TAGS, not closures, for three reasons:
//
//   - they are game state. A restricted token sits in the pool across
//     an undo boundary, and clone.go already deep-copies the slice.
//     A func field would clone as a pointer and could never be
//     compared, logged, or sent to a client.
//   - they are inspectable. `["purpose:cast", "subtype:Eldrazi"]`
//     reads in an event log and in a test failure; a closure does not.
//   - the matching rule is small and shared. One `allows` method is
//     the only thing that decides whether a token may pay, so there is
//     exactly one place a permissive bug could live.
//
// The tag vocabulary is deliberately closed. An unknown tag is a
// DENY, not an allow (see `matchesRestriction`): a card that declares
// a restriction the matcher doesn't understand must make its mana
// unspendable rather than unrestricted. Weaker than printed is
// acceptable; stronger is not.

// ManaSpendPurpose names what a mana payment is FOR. Restrictions
// that key off the kind of payment ("only to cast", "only to
// activate") match against it.
//
// The zero value is deliberately "unknown", and a spend context with
// an unknown purpose satisfies NO restriction: a caller that has not
// said what it is paying for cannot spend restricted mana. Every
// payment path in the engine names its purpose (see
// ManaSpendForCast / ManaSpendForAbility); the zero value exists for
// the handful of internal call sites that have no object at all, and
// for tests.
type ManaSpendPurpose string

const (
	// SpendPurposeUnknown is the zero value — matches nothing.
	SpendPurposeUnknown ManaSpendPurpose = ""
	// SpendPurposeCast is paying a spell's cost (CR 601.2h).
	SpendPurposeCast ManaSpendPurpose = "cast"
	// SpendPurposeActivate is paying an activated ability's cost
	// (CR 602.2b). Includes mana abilities with a mana component —
	// a Signet's {1} is an activation payment.
	SpendPurposeActivate ManaSpendPurpose = "activate"

	// SpendPurposeUnlock is paying an unlock cost (CR 709.5e, ADR
	// 0103): the special action that unlocks a Room's door. Neither a
	// cast nor an activation, so mana restricted to either does not
	// pay it; ManaRestrictUnlock is the restriction that does.
	SpendPurposeUnlock ManaSpendPurpose = "unlock"

	// SpendPurposeTurnFaceUp is paying the cost to turn a permanent face
	// up (CR 116.2g, CR 708.6: morph, megamorph, disguise, and a
	// manifested or cloaked creature's mana cost). Neither a cast nor an
	// activation, so mana restricted to either does not pay it;
	// ManaRestrictTurnFaceUp is the restriction that does (#3172,
	// Creeping Peeper).
	SpendPurposeTurnFaceUp ManaSpendPurpose = "turn_face_up"

	// SpendPurposeForetell is paying the foretell special action's {2}
	// (CR 702.143a, CR 116.2h). Neither a cast nor an activation, so mana
	// restricted to either does not pay it; ManaRestrictForetell is the
	// restriction that does (Karfell Harbinger, S82 OLD batch 071; Niko
	// Defies Destiny, batch 060).
	SpendPurposeForetell ManaSpendPurpose = "foretell"

	// SpendPurposeCumulativeUpkeep is paying a cumulative upkeep's cost
	// (CR 702.24a, #6189): Snowfall's and Adarkar Unicorn's "Spend this
	// mana only to pay cumulative upkeep costs". It is the one
	// pay-unless payment with a purpose of its own; every other one is
	// SpendPurposeUnknown, which no restricted mana may pay (#352).
	SpendPurposeCumulativeUpkeep ManaSpendPurpose = "cumulative_upkeep"

	// SpendPurposeEffectCost is paying a cost an effect or a rule asks a
	// player to pay that is not a cast, an activation or one of the
	// purposes above (#8371): a pay-unless or may-pay prompt (ward,
	// "counter it unless its controller pays", Rhystic Study, Smothering
	// Tithe), an attack or block tax (Ghostly Prison), a pay-to-prevent,
	// a pay-to-cancel, a ransom, the planar die and Ignore's cost. It is
	// known to cast nothing, so the negative clauses that forbid only a
	// cast (Powerstone's "can't be spent to cast a nonartifact spell",
	// Thran Turbine's "can't be spent to cast spells") admit it. No
	// positive restriction names it, so mana made only for something
	// else (#352) still cannot pay it, and it has no object being paid
	// for (hasPaidForObject). Never stored: PendingChoice.PaySpendPurpose
	// stays empty on these prompts and EffectCostSpend maps it here.
	SpendPurposeEffectCost ManaSpendPurpose = "effect_cost"
)

// EffectCostSpend is the spend context a cost an effect or a rule demands
// is paid and priced under (#8371): `purpose` when the payment has one of
// its own (a cumulative upkeep's), else SpendPurposeEffectCost. The payers
// and the legal-move enumerator ask it alike, so an offered payment is one
// the engine accepts.
func EffectCostSpend(purpose ManaSpendPurpose) ManaSpendContext {
	if purpose == SpendPurposeUnknown {
		purpose = SpendPurposeEffectCost
	}
	return ManaSpendContext{Purpose: purpose}
}

// Restriction tag constants and constructors. Card files build tags
// with these rather than typing string literals, so a typo is a
// compile error instead of a silently-unspendable token.
const (
	// ManaRestrictCast permits the token only on a spell's cost.
	ManaRestrictCast = "purpose:cast"
	// ManaRestrictActivate permits the token only on an activated
	// ability's cost.
	ManaRestrictActivate = "purpose:activate"
	// ManaRestrictPowerUp permits the token only on the cost of a
	// power-up ability (#4571, CR 702.193, CR 106.6): Quinjet Technician's
	// "Spend this mana only to activate power-up abilities". A purpose
	// tag, narrower than ManaRestrictActivate: it needs an activation AND
	// that the ability is a power-up one (ManaSpendContext.PowerUp).
	ManaRestrictPowerUp = "purpose:power_up"
	// ManaRestrictEquip permits the token only on the cost of an equip
	// ability (#4600, CR 702.6, CR 106.6): the "activate equip abilities"
	// half of Ronin, Shadow Stalker's "Spend this mana only to cast
	// Equipment spells or activate equip abilities". A purpose tag like
	// ManaRestrictPowerUp, narrower than ManaRestrictActivate: it needs an
	// activation AND that the ability is an equip one
	// (ManaSpendContext.Equip), which the source's characteristics cannot
	// say (an Equipment has other abilities that are not equip). Combine
	// it with the cast clause through ManaRestrictAnyOf.
	ManaRestrictEquip = "purpose:equip"
	// ManaRestrictClassLevel permits the token only on the cost of a Class's
	// level-up ability (CR 716.2a): the "gain a Class level" half of Sorcerer
	// Class's "Spend this mana only to cast an instant or sorcery spell or to
	// gain a Class level". A purpose tag like ManaRestrictEquip: it needs an
	// activation AND that the ability is a level-up one
	// (ManaSpendContext.ClassLevel). Combine it with the cast clause through
	// ManaRestrictAnyOf.
	ManaRestrictClassLevel = "purpose:class_level"
	// ManaRestrictUnlock permits the token only on an unlock cost
	// (CR 709.5e, ADR 0103) — the "unlock doors" half of Smoky
	// Lounge's and Creeping Peeper's restrictions. Combine it with a
	// cast clause through ManaRestrictAnyOf.
	ManaRestrictUnlock = "purpose:unlock"
	// ManaRestrictTurnFaceUp permits the token only on the cost of
	// turning a permanent face up (CR 116.2g) — the "turn a permanent
	// face up" half of Creeping Peeper's restriction. Combine it with a
	// cast clause through ManaRestrictAnyOf.
	ManaRestrictTurnFaceUp = "purpose:turn_face_up"
	// ManaRestrictForetell permits the token only on the cost of the foretell
	// special action (CR 702.143a): the "foretell a card from your hand" half
	// of Karfell Harbinger's "Spend this mana only to foretell a card from your
	// hand or cast an instant or sorcery spell". Combine it with the cast
	// clause through ManaRestrictAnyOf.
	// It is also the "foretell cards" half of Niko Defies Destiny's "Spend
	// this mana only to foretell cards or cast spells that have foretell"
	// (S82 OLD batch 060), combined with ManaRestrictSpellForetell.
	ManaRestrictForetell = "purpose:foretell"
	// ManaRestrictCumulativeUpkeep permits the token only on a
	// cumulative upkeep's payment (CR 702.24a, CR 106.6, #6189):
	// Snowfall's "Spend this mana only to pay cumulative upkeep costs".
	ManaRestrictCumulativeUpkeep = "purpose:cumulative_upkeep"
	// ManaRestrictColorless permits the token only when the object
	// being paid for is colorless (CR 105.2c) — Shrine of the
	// Forsaken Gods, Eldrazi Temple.
	ManaRestrictColorless = "colorless"
	// ManaRestrictNotNonartifactSpell is a NEGATIVE clause — "this mana
	// can't be spent to cast a nonartifact spell" (Powerstone, #1727).
	// It admits an activation payment, the other known payments that cast
	// no spell (unlocking a Room, turning a permanent face up, foretelling,
	// a cumulative upkeep; #8090) and a cast of an artifact spell, and
	// refuses a cast of anything else and a payment of unknown purpose. Tags AND and every other tag
	// is positive, so the clause cannot be spelled as two of them.
	ManaRestrictNotNonartifactSpell = "not:nonartifact-spell"
	// ManaRestrictNotFromHand is a NEGATIVE clause — "this mana can't be
	// spent to cast spells from your hand" (Heartwood Crafter, #2811).
	// It admits any payment that is not a cast, and a cast whose spend
	// context names a zone other than the payer's hand (a graveyard, exile,
	// the command zone, a library top, another player's hand). A cast whose
	// zone is not known is refused: weaker than printed, never stronger.
	ManaRestrictNotFromHand = "not:cast-from-hand"
	// ManaRestrictNotCast is a NEGATIVE clause — "this mana can't be spent
	// to cast spells" (Thran Turbine). It admits an activated ability's
	// cost and the other known non-cast payments (unlocking a Room, turning
	// a permanent face up, foretelling, a cumulative upkeep) and refuses
	// any cast. A payment whose purpose is not known is refused, as for
	// every restricted mana: weaker than printed, never stronger.
	ManaRestrictNotCast = "not:cast"
	// ManaRestrictCastFromExile is a POSITIVE clause — "spend this mana
	// only to cast spells from exile" (Interdimensional Web Watch,
	// #4460). It admits a spell cast from the exile zone and nothing
	// else: not an activation, not a cast from the hand, a graveyard,
	// the command zone or a library, and not a cast whose zone is not
	// known (weaker than printed, never stronger). The mirror image of
	// ManaRestrictNotFromHand, read from the same CastFrom.
	ManaRestrictCastFromExile = "cast:from-exile"
	// ManaRestrictCastFromGraveyard is the same POSITIVE clause for the
	// graveyard — "spend this mana only to cast a spell from your
	// graveyard" (Lord of the Forsaken, #5368). It admits a spell cast
	// from a graveyard and nothing else: not an activation, not a cast
	// from the hand, exile, the command zone or a library, and not a cast
	// whose zone is not known (weaker than printed, never stronger).
	ManaRestrictCastFromGraveyard = "cast:from-graveyard"
	// ManaRestrictMonocolored permits the token only when the object
	// being paid for is exactly one colour (CR 105.2a) — Throne of
	// Eldraine's "spend this mana only to cast monocolored spells of
	// that color" (#1600), which pairs it with ManaRestrictColor. A
	// hybrid spell is every colour of its hybrid symbols (CR 202.2d),
	// so a {W/U} spell is multicolored and refused; a colourless one
	// is no colour and refused too.
	ManaRestrictMonocolored = "monocolored"
	// ManaRestrictMulticolored permits the token only when the object
	// being paid for is two or more colours (CR 105.2b) — Pillar of
	// the Paruns' and Obsidian Obelisk's "spend this mana only to cast
	// a multicolored spell" (#1600).
	ManaRestrictMulticolored = "multicolored"

	// ManaRestrictDevoid permits the token only to cast a spell that has
	// devoid (CR 702.114a, #5948): Corrupted Crossroads' "Spend this mana
	// only to cast a spell with devoid". Cast only: an ability is not a
	// spell. It reads the spell's printed devoid keyword (ManaSpendContext.
	// HasDevoid), the same fact that makes the spell colourless.
	ManaRestrictDevoid = "devoid"
	// ManaRestrictNoGeneric is a SYMBOL-level negative clause — "this
	// mana can't be spent to pay generic mana costs" (Jegantha, the
	// Wellspring, #2170). Every other tag asks what the mana pays FOR;
	// this one asks which SYMBOL of the cost it pays, so it is not
	// decided by ManaSpendContext.allows (which has no symbol) but by
	// the solvers, which refuse the token to the generic part of a cost
	// ({N}, {X}, a cost increase, commander tax: CR 107.4b) and offer
	// it to the coloured, hybrid and Phyrexian symbols (CR 107.4e-f).
	// It composes by AND with every other tag, and it must be a
	// top-level tag, never inside ManaRestrictAnyOf (which panics).
	// Weaker than printed on purpose where "as though it were mana of
	// any colour" widens a coloured symbol: the widened symbol is still
	// a coloured one, so this mana may pay it (CR 609.4b).
	ManaRestrictNoGeneric = "not:generic"
	// ManaRestrictXCost permits the token only on a cost that contains
	// {X} (#4834, CR 107.3, CR 106.6): Elementalist's Palette's "Spend
	// this mana only on costs that contain {X}". The whole cost, not
	// only its X part: a spell whose mana cost has {X}, or an activated
	// ability whose cost does (ManaSpendContext.CostHasX). A payment
	// that does not say whether its cost has {X} refuses it — weaker
	// than printed, never stronger.
	ManaRestrictXCost = "cost:has-x"
	// ManaRestrictColorlessCost permits the token only on a cost that
	// contains {C} (#6259, CR 106.6): Cultivator Drone's "…or pay a cost
	// that contains {C}". The whole cost, as ManaRestrictXCost reads it:
	// a spell whose cost being paid prints {C}, or an activated ability
	// whose mana does (ManaSpendContext.CostHasC). The mana may then pay
	// any part of that cost, generic included. A payment that does not
	// say whether its cost has {C} refuses it — weaker than printed,
	// never stronger. Usually inside ManaRestrictAnyOf beside "cast a
	// colorless spell" and "activate an ability of a colorless
	// permanent".
	ManaRestrictColorlessCost = "cost:has-c"
	// ManaRestrictSpellXCost permits the token only on a SPELL that has
	// {X} in its printed mana cost (CR 107.3, CR 106.6): Troyan, Gutsy
	// Explorer's "spells with {X} in their mana costs". Unlike
	// ManaRestrictXCost it asks about the card being cast, not the cost
	// being paid, so a spell with {X} in its mana cost cast for an
	// alternative cost without one still qualifies, and an activated
	// ability never does (ManaSpendContext.ManaCostHasX). A payment
	// that does not say what it casts refuses it.
	ManaRestrictSpellXCost = "spell:has-x"
	// ManaRestrictSpellNoXCost permits the token only on a SPELL that has
	// no {X} in its printed mana cost (S82, CR 106.6, CR 107.3): Titans'
	// Nest's "Spend this mana only to cast a spell that's one or more
	// colors without {X} in its mana cost". It asks about the card being
	// cast, as ManaRestrictSpellXCost does, so an activation never
	// satisfies it. A payment that does not say what it casts carries no
	// colours, which the colour tags it is paired with refuse (weaker than
	// printed, never stronger).
	ManaRestrictSpellNoXCost = "spell:no-x"
	// ManaRestrictFaceDownSpell permits the token only on a spell cast
	// face down (CR 708.4): Tin Street Gossip's "cast face-down spells".
	// It asks about the spell being cast, so an activation, a unlock or
	// a turn-face-up never satisfies it; combine it with
	// ManaRestrictTurnFaceUp through ManaRestrictAnyOf.
	ManaRestrictFaceDownSpell = "spell:face-down"
	// ManaRestrictTurnFaceUpMorphOrManifest permits the token only on the
	// cost of turning a permanent face up by its morph cost (CR 702.37b, a
	// megamorph cost included, or CR 701.40c for a manifested card with
	// morph) or by the mana cost of a MANIFESTED creature (CR 701.40b):
	// Qarsi Deceiver's "pay a mana cost to turn a manifested creature face up,
	// or pay a morph cost". A disguise cost, and the mana cost of a cloaked
	// creature (CR 701.58b), are other routes and do not pass. Combine it with
	// the face-down cast clause through ManaRestrictAnyOf.
	ManaRestrictTurnFaceUpMorphOrManifest = "purpose:turn_face_up:morph-or-manifest"
	// ManaRestrictKickedSpell permits the token only on a spell cast
	// with its kicker (or multikicker) paid (CR 702.33a): Volshe
	// Tideturner's "cast an instant or sorcery spell or a kicked spell".
	// The kicker is chosen at announcement (CR 601.2b), before any cost
	// is paid, so the whole payment, the kicker's share and the mana
	// cost's, is for a kicked spell. It asks about the spell being
	// cast, so an activation never satisfies it, and a payment that
	// does not say which optional costs it pays (ManaSpendForCast on
	// its own) refuses it; ManaSpendForCastParams stamps the choice.
	ManaRestrictKickedSpell = "spell:kicked"

	// ManaRestrictSecondSpellThisTurn permits the token only on the cost
	// of the payer's second spell cast this turn (ManaSpendContext.
	// SpellNumber): "Spend this mana only to cast your second spell in a
	// turn" (Second City, S82 seam S9-01).
	ManaRestrictSecondSpellThisTurn = "spell:second-this-turn"
	// ManaRestrictSpellNotOwned permits the token only on a spell its
	// payer does not own (#5457, CR 106.6, CR 108.3): Thieving Varmint's
	// "Spend this mana only to cast spells you don't own". It compares
	// the spell's owner (ManaSpendContext.SpellOwner) with the player
	// paying (Payer), so an activation never satisfies it, and neither
	// does a cast whose payer or owner the payment did not name (weaker
	// than printed, never stronger).
	ManaRestrictSpellNotOwned = "spell:not-owned"
	// ManaRestrictSpellNotFromStartingDeck permits the token only on a spell
	// that isn't from its caster's starting deck (S82, S7-06, CR 103.2a):
	// The Mystical Archive's "Spend this mana only to cast spells that
	// aren't from your starting deck". A conjured card, a card from the
	// sideboard or the companion, a token or a copy of a card is not from
	// it (ManaSpendContext.NotFromStartingDeckSpell), and neither is a
	// spell its caster does not own. An activation never satisfies it.
	ManaRestrictSpellNotFromStartingDeck = "spell:not-from-starting-deck"
	// ManaRestrictSpellNoAbilities permits the token only on a spell with
	// no abilities (S82, CR 106.6, CR 113.1): Jasmine Boreal of the
	// Seven's "Spend this mana only to cast creature spells with no
	// abilities". It asks about the spell being cast, as the card prints
	// it (PrintsNoAbilities) or face down (CR 708.2a: a face-down spell
	// has no abilities), so an activation never satisfies it, and a card
	// whose text the importer never read is not known to have none
	// (weaker than printed, never stronger). Combine it with
	// ManaRestrictType("Creature") for the printed clause.
	ManaRestrictSpellNoAbilities = "spell:no-abilities"
	// ManaRestrictSpellWatermark permits the token only on a spell whose
	// card's printing has a watermark (S82 gap7 f157, #6479, Unstable's
	// Watermarket: "Spend this mana only to cast spells with watermarks").
	// It asks about the printing the deck named (PrintedFacts.Watermark),
	// so an activation never satisfies it, a face-down spell has none, and
	// a card the importer gave no printing is not known to have one
	// (weaker than printed, never stronger).
	ManaRestrictSpellWatermark = "spell:watermark"
	// ManaRestrictSpellFreerunning permits the token only on a spell that
	// has freerunning (S82, CR 106.6, CR 702.173): Brotherhood
	// Headquarters' "a spell that has freerunning". It asks about the
	// card being cast, whatever cost is paid for it: a spell that offers
	// a freerunning cost qualifies when it is cast for its mana cost too.
	// An activation never satisfies it.
	ManaRestrictSpellFreerunning = "spell:freerunning"
	// ManaRestrictSpellForetell permits the token only on a spell that has
	// foretell (CR 702.143): the "cast spells that have foretell" half of
	// Niko Defies Destiny. It asks about the card being cast, whatever cost
	// is paid for it: a card cast for its mana cost qualifies as well as one
	// cast from exile for its foretell cost. An activation never satisfies
	// it, and a face-down spell has no abilities.
	ManaRestrictSpellForetell = "spell:foretell"
	// ManaRestrictSpellFlashback permits the token only on a spell that has
	// flashback (CR 702.34): the "spells with flashback" half of Altar of
	// the Lost's "spend this mana only to cast spells with flashback from a
	// graveyard", combined with ManaRestrictCastFromGraveyard through
	// ManaRestrictAnyOf. It asks about the card being cast: one that offers
	// a flashback alternative cost, or whose cast claims the flashback cost
	// (a card another effect gave flashback). An activation never satisfies
	// it, and a face-down spell has no abilities.
	ManaRestrictSpellFlashback = "spell:flashback"
)

// ManaRestrictAltCost builds "spend this mana only to pay a [keyword]
// cost" for a keyword that is an alternative cost of a spell (#5680,
// CR 106.6, CR 118.9): Unblinking Observer's "to pay a disturb cost" is
// ManaRestrictAltCost("disturb"). The key is the AlternativeCost.Key the
// keyword's constructor writes (effects.Disturb's "disturb"), so the tag
// admits a cast that claims that printed offer and nothing else: not the
// same card cast for its mana cost, not a cast for another alternative
// cost (flashback and escape are graveyard casts too, which is why
// ManaRestrictCastFromGraveyard is too wide), not an activation, and not
// a cast whose payment did not name the cost it pays (weaker than
// printed, never stronger). The whole cost of such a cast is the
// alternative cost with its increases and reductions (CR 601.2f), so
// the mana pays all of it. ManaSpendContext.AltCost is what it reads.
// Combine it with a cast clause through ManaRestrictAnyOf.
func ManaRestrictAltCost(key string) string { return altCostKey + ":" + key }

// altCostKey is the tag key of ManaRestrictAltCost.
const altCostKey = "alt"

// ManaRestrictManaValueAtLeast builds "spend this mana only to cast
// spells with mana value N or greater" (#4694, CR 106.6, CR 202.3):
// Ashling, Rimebound's ManaRestrictManaValueAtLeast(4). It is a clause
// about a SPELL, judged on the spell being cast with the mana value it
// has on the stack: the face being cast (CR 709.3b, CR 712.8c, a
// transformed spell's front-face cost), both halves of a fused split
// spell (CR 202.3d), and {X} at the value announced for it (CR 202.3e).
// It refuses an activation, an unlock, a face-up turn, a payment with no
// stated purpose, and a cast whose cost the engine cannot read (weaker
// than printed, never stronger). ManaSpendContext.ManaValue is what it
// reads.
func ManaRestrictManaValueAtLeast(n int) string {
	return manaValueKey + ":" + manaValueAtLeast + strconv.Itoa(n)
}

// ManaRestrictManaValueAtMost is the other comparison, "spells with mana
// value N or less", under the same rules as
// ManaRestrictManaValueAtLeast.
func ManaRestrictManaValueAtMost(n int) string {
	return manaValueKey + ":" + manaValueAtMost + strconv.Itoa(n)
}

const (
	manaValueKey     = "mv"
	manaValueAtLeast = ">="
	manaValueAtMost  = "<="
)

// noGeneric reports whether a token may not pay generic mana — it
// carries ManaRestrictNoGeneric. The one reader every solver shares.
func (t ManaToken) noGeneric() bool {
	for _, r := range t.Restrictions {
		if r == ManaRestrictNoGeneric {
			return true
		}
	}
	return false
}

// ManaRestrictType builds a "the object has this card type" tag —
// ManaRestrictType("Creature") for Ancient Ziggurat.
func ManaRestrictType(t string) string { return "type:" + t }

// ManaRestrictNotType builds a NEGATED card-type clause — "spend this
// mana only to cast noncreature spells" (Nardole, Resourceful Cyborg,
// #2136) is ManaRestrictNotType("Creature"). It is a clause about a
// SPELL: it admits a cast whose object has none of the named types and
// refuses an activation, an unlock, and a payment with no stated
// purpose (which has no object to be "non" anything). Several types
// mean none of them ("noncreature, nonland"). Tags AND and every
// keyed tag is positive, so the clause cannot be spelled as two of
// them.
func ManaRestrictNotType(types ...string) string {
	return "nottype:" + strings.Join(types, "|")
}

// ManaRestrictNotSubtype builds a NEGATED subtype clause about a spell
// being cast — "a non-Human creature spell" (Animal Attendant) is
// ManaRestrictCast, ManaRestrictType("Creature") and
// ManaRestrictNotSubtype("Human"). Like ManaRestrictNotType it admits
// only a cast, and several subtypes mean none of them. A changeling
// spell has every creature type (CR 702.73a), so it is never "non-" one.
func ManaRestrictNotSubtype(subtypes ...string) string {
	return "notsubtype:" + strings.Join(subtypes, "|")
}

// ManaRestrictSubtype builds a "the object has this subtype" tag —
// ManaRestrictSubtype("Eldrazi") for Eldrazi Temple.
func ManaRestrictSubtype(t string) string { return "subtype:" + t }

// ManaRestrictSupertype builds a "the object has this supertype" tag
// — ManaRestrictSupertype("Legendary") for Delighted Halfling.
func ManaRestrictSupertype(t string) string { return "supertype:" + t }

// ManaRestrictColor builds a "the object is this colour" tag —
// ManaRestrictColor("R") for Pyromancer's Goggles' "a red instant or
// sorcery spell" (#1547). Uppercase WUBRG, the ManaSpendContext.Colors
// alphabet.
func ManaRestrictColor(c string) string { return "color:" + c }

// ManaRestrictAnyType builds a "the object has ANY of these card types"
// tag — ManaRestrictAnyType("Instant", "Sorcery") for "an instant or
// sorcery spell" (Pyromancer's Goggles, Boseiju, #1547).
//
// One tag with a `|`-joined value rather than two tags, because tags AND
// and this clause is an OR. The alternation works for every keyed tag
// (type, subtype, supertype, color); nothing a Scryfall type line prints
// contains a `|`.
func ManaRestrictAnyType(types ...string) string {
	return "type:" + strings.Join(types, "|")
}

// ManaRestrictAnyOf builds ONE tag that admits a payment satisfying
// ANY of the alternatives, each alternative being a list of tags that
// must ALL hold — "spend this mana only to cast Room spells and unlock
// doors" (Smoky Lounge) is
//
//	ManaRestrictAnyOf(
//	    []string{ManaRestrictCast, ManaRestrictSubtype("Room")},
//	    []string{ManaRestrictUnlock},
//	)
//
// Tags on a token AND, and a restriction like that is an OR of ANDs,
// so it is one tag rather than several. ADR 0103.
func ManaRestrictAnyOf(alternatives ...[]string) string {
	parts := make([]string, 0, len(alternatives))
	for _, alt := range alternatives {
		for _, t := range alt {
			if t == ManaRestrictNoGeneric {
				panic("game: ManaRestrictNoGeneric is a symbol-level tag and cannot sit inside ManaRestrictAnyOf")
			}
		}
		parts = append(parts, strings.Join(alt, anyOfAnd))
	}
	return anyOfPrefix + strings.Join(parts, anyOfOr)
}

const (
	anyOfPrefix = "anyof:"
	anyOfOr     = "||"
	anyOfAnd    = "&&"
)

// ManaSpendContext describes the object a mana payment is being made
// for, so restricted tokens can be admitted or refused. Built once
// per payment at the top of the spend path and threaded down into
// ManaPool.attemptSpend.
//
// The characteristics are the object's EFFECTIVE ones: a permanent's
// layered characteristic, and for a card being cast the types and
// colours a battlefield static gives it off the battlefield (#3862,
// zone_layers.go) — a creature card in hand under a Maskwood Nexus is
// every creature type, so Cavern of Souls mana named for Elf pays for
// it. With no such static it is the printed card.
type ManaSpendContext struct {
	// Purpose is what is being paid for. SpendPurposeUnknown
	// matches no restriction at all.
	Purpose ManaSpendPurpose

	// Types, Subtypes and Supertypes are the object's card types
	// ("Creature", "Artifact"), subtypes ("Eldrazi", "Human") and
	// supertypes ("Legendary", "Basic").
	Types      []string
	Subtypes   []string
	Supertypes []string

	// Colors is the object's colour list — uppercase WUBRG.
	// Empty means colorless, which is what ManaRestrictColorless
	// tests for.
	Colors []string

	// HasDevoid is set for a cast of a spell that has devoid (CR 702.114a):
	// what ManaRestrictDevoid reads. False for every other payment.
	HasDevoid bool

	// AllCreatureTypes marks an object that is every creature type
	// (CR 702.73a) — a changeling spell, or a permanent under a
	// Maskwood Nexus. A "subtype:" restriction is satisfied by ANY
	// creature type when it is set.
	//
	// It rides the context rather than being folded into Subtypes for
	// the reason HasAllCreatureTypes gives: the alternative is ~345
	// strings copied per payment, to answer a question one bool
	// answers. It matters because a changeling really is a creature
	// spell of the chosen type — casting Universal Automaton with
	// Cavern of Souls mana named for Elf is legal, and refusing it
	// would be a rules error a tribal player hits immediately.
	AllCreatureTypes bool

	// SourceOnly is the spell's own "Spend only mana produced by basic
	// lands to cast this spell" (Imperiosaur) or "…by creatures"
	// (Myr Superion), #2556: when set, only a mana whose recorded
	// source (ManaToken.SourceKinds) has one of these kinds may pay.
	//
	// A property of the SPELL, not of any mana, so it rides this
	// context — which every cast payment, the pool solver, the
	// auto-tapper's pool top-up, internal/legal's probe and the preview
	// already thread through — rather than a tag on the token, where
	// the restriction of the cost would have to be written onto every
	// other mana source in the game. Set by ManaSpendForCast from the
	// card's catalog declaration (SpendOnlySourcesFor); zero for every
	// other payment, which means no source restriction.
	SourceOnly ManaSourceKinds

	// costSourceOnly is the cost's own source restriction
	// (ParsedCost.SourceOnly, S11-08), copied here by narrowedBy at the
	// pool solver and the auto-tapper so allowsToken holds a token to both
	// it and SourceOnly. Unexported: never stored, always re-read from the
	// cost being paid.
	costSourceOnly ManaSourceKinds

	// NoMana is the spell's own "You can't spend mana to cast this
	// spell" (Hogaak, Arisen Necropolis, #6227): when set, NO mana may
	// pay for it, whatever its colour, source or restrictions, so the
	// mana half of the total cost has to be covered by the convoke taps
	// and the delve exiles the announcement makes (CR 702.51a, 702.66a)
	// and the cast is refused for insufficient mana when they leave
	// anything owed (CR 601.2h).
	//
	// SourceOnly's sibling, and here for the same reason: it is a
	// property of the SPELL rather than of any mana, and this context is
	// what every cast payment, the pool solver, the auto-tapper's pool
	// top-up, internal/legal's probe and the auto-tap preview already
	// thread through, so one field makes all of them agree. Set by
	// ManaSpendForCast from the card's catalog declaration
	// (CantSpendManaFor); false for every other payment, which means no
	// such restriction. Additive: a stored context from before it
	// (AssistPrompt.Spend) reads as false.
	NoMana bool

	// CastFrom is the zone a spell is being cast FROM (CR 601.2a moves
	// it to the stack first, so the zone has to be carried): what
	// ManaRestrictNotFromHand reads (#2811). Empty when the caller does
	// not know it, which that restriction treats as the hand. Set by
	// ManaSpendForCastFrom and ManaSpendForCastParams; meaningless for
	// any other purpose.
	CastFrom ZoneKind

	// AbilityOrigin is the row being paid for, for an activated or mana
	// ability's own payment (ADR 0155 Decision 7): set by the activation
	// and mana-ability payment sites, the zero origin everywhere else. A
	// spend rider's Covers reads it to reach only the rows one borrow lent
	// ("spend mana as though it were mana of any color to activate those
	// abilities").
	AbilityOrigin AbilityOrigin

	// sourceLeaves marks an activation whose cost or effect takes its own
	// source card out of the zone it is activated from (cycling, channel,
	// ninjutsu): set by WithSourceLeaving, read by the held-card judge
	// (#8166). Unexported, so a stored context reads it as false.
	sourceLeaves bool

	// poolKeeps is the forecast of what the payer's pool keeps as this
	// step ends (Leyline Tyrant's red, a Karn {C} marked until end of
	// turn), stamped by withPoolKeepsLocked: the generic pass spends the
	// mana that empties first (#9877, #9931). An ORDER only. Unexported,
	// so a stored context reads it as nil, none.
	poolKeeps *stepEndKeep

	// PowerUp is set when the ability being paid for is a power-up
	// ability (CR 702.193): what ManaRestrictPowerUp reads. Set by the
	// activation sites from ActivatedAbilityShape.PowerUp; false for a
	// cast, a mana ability and every unnamed payment, which therefore
	// can't spend power-up-only mana.
	PowerUp bool

	// Equip is set when the ability being paid for is an equip ability
	// (CR 702.6): what ManaRestrictEquip reads. Set by the same sites as
	// PowerUp, from ActivatedAbilityShape.Equip; false for a cast, a mana
	// ability and every unnamed payment, which therefore can't spend
	// equip-only mana. The {0} twin of an equip ability (#4475) is a
	// mirrored row and carries the bit.
	Equip bool

	// ClassLevel is set when the ability being paid for is a Class's level-up
	// ability (CR 716.2a): what ManaRestrictClassLevel reads. Set by the same
	// sites as Equip, from ActivatedAbility.ClassLevel; false for a cast, a
	// mana ability and every unnamed payment, which therefore can't spend
	// level-up-only mana.
	ClassLevel bool

	// CostHasX is set when the cost being paid contains {X}: what
	// ManaRestrictXCost reads (#4834). ManaSpendForCast sets it from the
	// spell's mana cost (ManaSpendForCastParams from the alternative
	// cost the cast claims, when it claims one), and the activation sites
	// from the {X} symbols of the row's mana (AbilityCost.XSlots), beside PowerUp. False for
	// every other payment.
	CostHasX bool

	// CostHasC is CostHasX for a {C} symbol (CostStringHasColorless):
	// what ManaRestrictColorlessCost reads (#6259). Set at the same sites
	// from the same cost. False for every other payment.
	CostHasC bool

	// ManaCostHasX is set when the spell being cast has {X} in its
	// printed mana cost, whatever cost is being paid for it: what
	// ManaRestrictSpellXCost reads (Troyan, Gutsy Explorer). Set by
	// ManaSpendForCast beside CostHasX and, unlike it, not rewritten by an
	// alternative cost. False for every payment that is not a cast.
	ManaCostHasX bool

	// AltCost is the key of the printed alternative cost the cast claims
	// (AlternativeCost.Key, CR 118.9): what ManaRestrictAltCost reads
	// (#5680). Set by ManaSpendForCastParams when the card prints the
	// offer the cast names; empty for a cast at the mana cost, for a
	// granted offer, and for every payment that is not a cast.
	AltCost string

	// TurnFaceUpRoute and TurnFaceUpKind say which rule a turn-face-up
	// payment is made under (ADR 0189 decision 4) and WHY the permanent is
	// face down: what ManaRestrictTurnFaceUpMorphOrManifest reads. Set by
	// specialActionSpendContextFor for a turn face up; empty for every other
	// payment.
	TurnFaceUpRoute TurnFaceUpRoute
	TurnFaceUpKind  FaceDownKind

	// FaceDownSpell is set when the spell being cast is cast face down
	// (CR 708.4): what ManaRestrictFaceDownSpell reads. False for every
	// payment that is not a cast.
	FaceDownSpell bool

	// KickedSpell is set when the spell being cast has its kicker paid
	// (CR 702.33a): what ManaRestrictKickedSpell reads. Set by
	// ManaSpendForCastParams from the cast's chosen optional costs;
	// false for every payment that is not a cast.
	KickedSpell bool

	// SpellNumber is which spell this is among the spells the payer has
	// cast this turn, counting this one (it becomes cast once its costs
	// are paid, CR 601.2i): what ManaRestrictSecondSpellThisTurn reads
	// ("Spend this mana only to cast your second spell in a turn", Second
	// City, S82 seam S9-01, #6479). Stamped from the game's tally by
	// Game.WithSpellNumberForEffect at the cast payment sites; zero
	// wherever nobody stamped it, which that restriction refuses (weaker,
	// never stronger). Additive: a stored context from before it reads 0.
	SpellNumber int

	// YourCommander is set when the spell being cast is a commander its
	// caster owns (CR 903.3d): what ManaRestrictYourCommander reads.
	// Set by ManaSpendForCast; false for every payment that is not a
	// cast.
	YourCommander bool

	// NoAbilitiesSpell is set when the spell being cast has no abilities
	// (a vanilla card, or one cast face down): what
	// ManaRestrictSpellNoAbilities reads. False for every payment that
	// is not a cast.
	NoAbilitiesSpell bool

	// WatermarkSpell is set when the spell being cast is a card whose
	// printing has a watermark: what ManaRestrictSpellWatermark reads. False
	// for every payment that is not a cast.
	WatermarkSpell bool

	// ReminderTextSpell is a cast of a spell that has reminder text (its
	// printing's rules text does, Card.PrintedHasReminderText), and
	// ReminderTextAbility an activation of an ability whose own printed
	// line does (AbilityRowHasReminderText): what ManaRestrictReminderText
	// reads (The Gaming Explainer, S82 seam S11-08). Additive.
	ReminderTextSpell   bool `json:",omitempty"`
	ReminderTextAbility bool `json:",omitempty"`

	// FreerunningSpell is set when the spell being cast has freerunning
	// (it offers a freerunning alternative cost): what
	// ManaRestrictSpellFreerunning reads. False for every payment that
	// is not a cast.
	FreerunningSpell bool

	// ForetellSpell is set when the spell being cast has foretell (CR
	// 702.143): what ManaRestrictSpellForetell reads. False for every
	// payment that is not a cast.
	ForetellSpell bool

	// FlashbackSpell is set when the spell being cast offers a flashback
	// alternative cost: what ManaRestrictSpellFlashback reads (together with
	// AltCost, for a flashback another effect granted). False for every
	// payment that is not a cast.
	FlashbackSpell bool

	// SpellOwner is the owner of the spell being cast (CR 108.3): what
	// ManaRestrictSpellNotOwned compares with Payer (#5457). Set by
	// ManaSpendForCast; zero for every payment that is not a cast.
	SpellOwner uuid.UUID

	// NotFromStartingDeckSpell is set when the spell being cast is not from
	// its owner's starting deck by its own marks (S7-06): what
	// ManaRestrictSpellNotFromStartingDeck reads, together with the payer
	// and SpellOwner. False for every payment that is not a cast.
	NotFromStartingDeckSpell bool

	// ManaValue is the mana value of the spell being cast as it is on
	// the stack, and ManaValueKnown whether the engine could read its
	// cost: what ManaRestrictManaValueAtLeast reads (#4694, CR 202.3).
	// ManaSpendForCast sets both from the face being cast with {X} at 0
	// (manaCostForValue: a transformed spell's front face, a face-down
	// spell's 0), and ManaSpendForCastParams counts {X} at the announced
	// value (CR 202.3e). WithX recounts it for a caller that tries
	// several X values. Zero and false for every other payment.
	ManaValue      int
	ManaValueKnown bool

	// manaValueBase and manaValueXSlots are ManaValue's parts, the value
	// with {X} at 0 and the number of {X} in the mana cost, kept so WithX
	// can recount it. Unexported, so a stored context (AssistPrompt.Spend)
	// keeps only ManaValue, which is settled by then.
	manaValueBase   int
	manaValueXSlots int

	// Controller is the controller of the object whose ability is being
	// paid for (ManaSpendForAbility), and Payer the player paying, which
	// the any-colour reader fills in before it asks a Covers. Together
	// they answer Agatha's Soul Cauldron's "to activate abilities of
	// creatures YOU control" (#3201): an ability any player may activate
	// on someone else's creature is not covered. Controller is zero for
	// a cast. A cast's payment names its Payer with PaidBy (#5457), for
	// ManaRestrictSpellNotOwned.
	Controller uuid.UUID
	Payer      uuid.UUID

	// Object is the object whose ability is being paid for
	// (ManaSpendForAbility), uuid.Nil for a cast. Quicksilver Elemental's
	// "to pay the activation costs of THIS creature's abilities"
	// (AnyColorSpendStatic.OwnAbilities) compares it with the rider's
	// source.
	Object uuid.UUID

	// ObjectOwner is the owner of the object whose ability is being paid for
	// (ManaSpendForAbility), uuid.Nil for a cast: Nathan Drake's "to
	// activate abilities of permanents you control but don't own" compares
	// it with Controller. Additive: a stored context without it reads as no
	// owner, which no restriction covers.
	ObjectOwner uuid.UUID

	// wish is what the spell being cast reads back from its payment
	// (#3853, ADR 0068 amendment 2026-10-15), snapshotted when the
	// context is built. Nil for every payment that is not a cast.
	//
	// It is an ORDERING input and nothing else: the auto-tapper reads it
	// to pick between sources, and the pool solver to pick between
	// tokens it was already free to take. No payability test reads it
	// (see spendWish). Plain data, so it can sit in a stored context
	// (AssistPrompt.Spend) without carrying a Game or a closure with it.
	wish *spendWish

	// spellName is the name of the spell being cast, empty for a face-down
	// spell and for every other payment (CR 708.2a). It is what a grant
	// narrowed to "spells with the chosen name" asks of a cast
	// (Unexpected Potential, #5557) through SpellHasName. Unexported on
	// purpose: it is read while the cast is being paid for and never stored
	// (a stored AssistPrompt.Spend reads without it, the weaker direction).
	spellName string

	// spellCard is the instance of the card being cast, for
	// ManaRestrictSpellCard (Ice Cauldron, #5636). Unexported like spellName:
	// read while the cast is being paid for, never stored, so a stored
	// AssistPrompt.Spend reads without it, the weaker direction.
	spellCard uuid.UUID

	// targets is the cards the spell or ability being paid for targets, as
	// announced (CR 601.2c, before the mana is paid in 601.2g and 601.2h).
	// An ORDERING input like wish: the auto-tapper does not put a targeted
	// Eldrazi Spawn in a Treasure's place (#7562). Unexported like
	// spellName: read while the payment is planned and never stored.
	targets []uuid.UUID

	// spentCards is the cards the cast's own costs move out of the zone
	// they are in (tap98, #9867): the cards an alternative cost discards
	// or exiles (jump-start, retrace, escape), an additional cost's
	// discards and exiles, and delve's exiled cards. They are gone once
	// the cast is paid (CR 601.2h), so the held-card judge and the
	// generic recruit keep no colour for them. ORDERING ONLY, like
	// targets; unexported, read while the payment is planned and never
	// stored. Nil for an activation and for a cast that spends no card.
	spentCards []uuid.UUID

	// spellWatermark is the watermark of the printing of the card being cast,
	// for ManaRestrictSpellWatermarkIs (Secret Base, S82 gap7 f169). Unexported
	// like spellName: read while the cast is being paid for and never stored, so
	// a stored AssistPrompt.Spend reads without it, the weaker direction. Empty
	// for a face-down spell and for a card with no printing or no watermark.
	spellWatermark string

	// lifeOwed is the life this payment's own cost takes besides its mana
	// (#7937): an activation's "Pay N life" and the Phyrexian life it
	// announced, which ActivateCatalogAbility pays after the mana. The
	// auto-tapper's pain budget (autoTapSpendBudget) leaves it out, so a
	// painful source never takes the payer to 0 with the life the same
	// click pays. A BUDGET input, read while the payment is planned and
	// never stored, like targets.
	lifeOwed int

	// energyOwed is the energy this payment's own cost takes besides its
	// mana (#9906): an activation's "Pay {E}{E}" and the announced X of
	// "Pay X {E}", which ActivateCatalogAbility pays after the mana. The
	// auto-tapper's energy budget (autoTapSpendBudget) leaves it out, so
	// an energy-paying mana source (Conversion Apparatus) never spends the
	// energy the same click pays. A BUDGET input, like lifeOwed.
	energyOwed int

	// locked is the cast's LockedSources (#9973, tap105): the sources the
	// caller asked the auto-tapper to leave alone, which stay untapped
	// after the payment. An ORDERING input like targets: the held-card
	// judge breaks a tie by what a held card could pay with them too
	// (heldJudge.lockedPayable). Unexported, read while the payment is
	// planned and never stored.
	locked []uuid.UUID

	// floatFor is the cast's FloatFor (own-pool, #10161): the card the
	// caller casts next. An ORDERING input like locked: the held-card
	// judge weighs that card alone, so a plan may float a source's spare
	// mana for it (autotap_float_for.go). Unexported, read while the
	// payment is planned and never stored.
	floatFor uuid.UUID
}

// WithEnergyOwed is the context with n more energy owed by the payment's
// own cost (#9906).
func (ctx ManaSpendContext) WithEnergyOwed(n int) ManaSpendContext {
	if n > 0 {
		ctx.energyOwed += n
	}
	return ctx
}

// WithLifeOwed is the context with n more life owed by the payment's own
// cost (#7937).
func (ctx ManaSpendContext) WithLifeOwed(n int) ManaSpendContext {
	if n > 0 {
		ctx.lifeOwed += n
	}
	return ctx
}

// ManaRestrictSpellWatermarkIs permits the token only on a spell whose card's
// printing has the watermark w (Scryfall's spelling, case-insensitive): Secret
// Base's "Spend this mana only to cast a spell that shares a watermark with
// this land", whose restriction is computed from the land's own watermark as
// the mana is made. An empty w matches nothing, so a source with no watermark
// makes unspendable mana, never free mana.
func ManaRestrictSpellWatermarkIs(w string) string { return spellWatermarkKey + ":" + w }

const spellWatermarkKey = "watermark"

// ManaRestrictSpellCard permits the token only on the cast of one card: "Spend
// this mana only to cast the last card exiled with this artifact". The card
// is named by instance, so a second card of the same name is not it.
func ManaRestrictSpellCard(id uuid.UUID) string { return spellCardKey + ":" + id.String() }

const spellCardKey = "castcard"

// spellWatermarkForSpend is the watermark a cast's payment context carries: the
// printing's, and none for a face-down spell.
func spellWatermarkForSpend(c Card) string {
	if c.FaceDown {
		return ""
	}
	return c.PrintedWatermark()
}

// spellNameForSpend is the name a cast's payment context carries.
func spellNameForSpend(c Card) string {
	if c.FaceDown {
		return ""
	}
	return c.Name
}

// SpellHasName reports whether the spell this payment is for has the given
// name on the face being cast (CR 201.2: any one name of a split or
// double-faced card). False for a payment that is not a cast.
func (ctx ManaSpendContext) SpellHasName(named string) bool {
	return ctx.Purpose == SpendPurposeCast && ctx.spellName != "" &&
		SpellOrLandHasName(Card{Name: ctx.spellName}, named)
}

// ManaSpendForAbilityRow is ManaSpendForAbility for one row of the
// source's ability list: the same context, with the row's origin.
func ManaSpendForAbilityRow(c Card, o AbilityOrigin) ManaSpendContext {
	ctx := ManaSpendForAbility(c)
	ctx.AbilityOrigin = o
	// S11-08: the row, for "activate abilities that have reminder text".
	ctx.ReminderTextAbility = AbilityRowHasReminderText(c, o, false)
	return ctx
}

// ManaSpendForManaAbilityRow is ManaSpendForAbilityRow for a row of c's
// MANA abilities (a filter land's {W/U}), whose reminder text is read off
// the printed mana abilities (S11-08).
func ManaSpendForManaAbilityRow(c Card, o AbilityOrigin) ManaSpendContext {
	ctx := ManaSpendForAbilityRow(c, o)
	ctx.ReminderTextAbility = AbilityRowHasReminderText(c, o, true)
	return ctx
}

// PaidBy is the context with the player paying named (#5457). Every
// cast payment names its payer, the caster, or the helper of an assist
// (CR 702.132a), so a restriction that asks whose spell it is
// (ManaRestrictSpellNotOwned) can answer.
func (ctx ManaSpendContext) PaidBy(payer uuid.UUID) ManaSpendContext {
	ctx.Payer = payer
	return ctx
}

// WithSpellNumberForEffect stamps a cast's spend context with which spell
// it is among the spells its payer has cast this turn, counting it
// (ManaSpendContext.SpellNumber): the tally so far plus one, since the
// spell becomes cast only once its costs are paid (CR 601.2i). Any other
// context is returned as it is. Caller must hold g.mu.
func (g *Game) WithSpellNumberForEffect(ctx ManaSpendContext) ManaSpendContext {
	if ctx.Purpose == SpendPurposeCast && ctx.Payer != uuid.Nil {
		ctx.SpellNumber = g.SpellsCastThisTurn[ctx.Payer].Total + 1
	}
	return ctx
}

// ManaSpendForCastFrom is ManaSpendForCast for a cast from a known
// zone.
func ManaSpendForCastFrom(c Card, from ZoneKind) ManaSpendContext {
	ctx := ManaSpendForCast(c)
	ctx.CastFrom = from
	return ctx
}

// ManaSpendForCastParams is ManaSpendForCastFrom with the zone read off
// the cast's own parameters, as CastSpell reads it (an empty FromZone
// is the hand).
//
// #2575: and with the source restriction of the alternative cost the
// cast claims, when it prints one — Security Rhox's "You may pay {R}{G}
// rather than pay this spell's mana cost. Spend only mana produced by
// Treasures to cast it this way" restricts that payment and no other.
// Only a printed offer can carry one (AlternativeCost.SpendOnlySources),
// so the card's own offers are the ones looked in; a granted offer, or
// the printed mana cost, keeps the card's own restriction.
func ManaSpendForCastParams(c Card, params CastSpellParams) ManaSpendContext {
	from, _ := castZoneFromWire(params.FromZone)
	ctx := ManaSpendForCastFrom(c, from)
	alt := AlternativeCostByKey(castOfferKey(c), params.AlternativeCost)
	if alt == nil {
		// CR 712.11d, ADR 0107 §4: a disturb cast has already turned the
		// card to its back face, whose own entry prints no offer; the
		// claim is the front face's (#5680).
		alt = frontFaceCastOffer(c, params.AlternativeCost)
	}
	if alt != nil {
		if alt.SpendOnlySources != 0 {
			ctx.SourceOnly = alt.SpendOnlySources
		}
		// #4834: the cost paid is the alternative one.
		ctx.CostHasX = strings.Contains(alt.ManaCost, "{X}")
		ctx.CostHasC = CostStringHasColorless(alt.ManaCost)
		// #5680: and it is this one.
		ctx.AltCost = alt.Key
	}
	// #4694: the spell's mana value on the stack counts the X announced
	// for it (CR 202.3e). Only an {X} in its MANA cost counts, so an
	// alternative cost's X changes nothing here.
	ctx.KickedSpell = KickedTimesPaid(c, params.OptionalCosts) > 0
	ctx.spentCards = castSpentCards(params)
	return ctx.withTargets(params.Targets).WithX(params.XValue)
}

// withTargets is the context with the cards among `refs` as its targets.
func (ctx ManaSpendContext) withTargets(refs []TargetRef) ManaSpendContext {
	ctx.targets = nil
	for _, r := range refs {
		if r.Kind == TargetCard {
			ctx.targets = append(ctx.targets, r.ID)
		}
	}
	return ctx
}

// WithX is the context with the spell's mana value recounted for {X}
// announced as x (CR 202.3e), for a caller that weighs several values of
// X against one context (the legal-move enumerator's affordable-X
// search). A no-op for any payment that is not a cast, and for a cast
// whose cost could not be read.
func (ctx ManaSpendContext) WithX(x int) ManaSpendContext {
	if ctx.Purpose != SpendPurposeCast || !ctx.ManaValueKnown || x < 0 {
		return ctx
	}
	ctx.ManaValue = ctx.manaValueBase + ctx.manaValueXSlots*x
	return ctx
}

// NextManaValueX is the least X at or above `from` at which this cast's
// mana value first reaches the "N or greater" threshold of a
// ManaRestrictManaValueAtLeast tag on some mana in `pool` (#4694), and
// false when there is none: the cast is not an X spell, its mana value
// is not known, or no floating mana carries such a tag.
//
// For an X search that stops at the first X it cannot pay because cost
// grows with X: mana for a spell with mana value 4 or greater makes that
// untrue, since {X}{R} at X = 0 can't spend it and at X = 3 can. The
// search jumps to the X this names and goes on from there. A hint, not a
// verdict: the X it names is still asked of the payer.
func (ctx ManaSpendContext) NextManaValueX(pool ManaPool, from int) (int, bool) {
	if ctx.Purpose != SpendPurposeCast || !ctx.ManaValueKnown || ctx.manaValueXSlots <= 0 {
		return 0, false
	}
	best, ok := 0, false
	for _, tok := range pool {
		for _, r := range tok.Restrictions {
			if !strings.Contains(r, manaValueKey+":") {
				continue
			}
			for _, piece := range strings.FieldsFunc(r, func(c rune) bool { return c == '|' || c == '&' }) {
				piece = strings.TrimPrefix(strings.TrimPrefix(piece, anyOfPrefix), manaValueKey+":")
				n, found := strings.CutPrefix(piece, manaValueAtLeast)
				if !found {
					continue
				}
				v, err := strconv.Atoi(n)
				if err != nil {
					continue
				}
				// The least X with base + slots*X >= v.
				need := v - ctx.manaValueBase
				x := 0
				if need > 0 {
					x = (need + ctx.manaValueXSlots - 1) / ctx.manaValueXSlots
				}
				if x >= from && (!ok || x < best) {
					best, ok = x, true
				}
			}
		}
	}
	return best, ok
}

// withCastManaValue stamps the mana value of `c` as a spell with {X} at
// 0 (CR 202.3e), read through manaCostForValue as every mana-value read
// is.
func (ctx ManaSpendContext) withCastManaValue(c Card) ManaSpendContext {
	return ctx.withManaValueOf(manaCostForValue(c))
}

// withManaValueOf stamps the mana value of a spell whose mana cost is
// manaCost, {X} at 0; an unreadable cost leaves it unknown.
func (ctx ManaSpendContext) withManaValueOf(manaCost string) ManaSpendContext {
	cost, err := ParseCost(manaCost)
	if err != nil {
		return ctx
	}
	ctx.ManaValueKnown = true
	ctx.manaValueBase = cost.ManaValue()
	ctx.manaValueXSlots = cost.XSlots
	ctx.ManaValue = ctx.manaValueBase
	return ctx
}

// ManaSpendForCast builds the spend context for casting `c`. It does
// not know the zone the spell is cast from; a caller that does uses
// ManaSpendForCastFrom.
func ManaSpendForCast(c Card) ManaSpendContext {
	ch := c.Effective()
	return ManaSpendContext{
		Purpose:                  SpendPurposeCast,
		Types:                    ch.Types,
		Subtypes:                 ch.Subtypes,
		Supertypes:               ch.Supertypes,
		Colors:                   c.EffectiveColors(),
		AllCreatureTypes:         HasAllCreatureTypes(&c),
		HasDevoid:                c.printsDevoid(),
		SourceOnly:               SpendOnlySourcesFor(CatalogKey(c)),
		NoMana:                   CantSpendManaFor(c),
		CostHasX:                 strings.Contains(manaCostForValue(c), "{X}"),
		CostHasC:                 CostStringHasColorless(manaCostForValue(c)),
		ManaCostHasX:             strings.Contains(manaCostForValue(c), "{X}"),
		FaceDownSpell:            c.FaceDown,
		NoAbilitiesSpell:         c.FaceDown || PrintsNoAbilities(c),
		WatermarkSpell:           !c.FaceDown && c.PrintedWatermark() != "",
		ReminderTextSpell:        !c.FaceDown && c.PrintedHasReminderText(),
		FreerunningSpell:         !c.FaceDown && AlternativeCostByKey(CatalogKey(c), "freerunning") != nil,
		ForetellSpell:            (!c.FaceDown || CardIsForetold(c)) && CardHasForetell(c),
		FlashbackSpell:           !c.FaceDown && AlternativeCostByKey(CatalogKey(c), "flashback") != nil,
		YourCommander:            c.CommanderForEffect() && c.CommanderPlayer() != uuid.Nil && c.CommanderPlayer() == c.Controller,
		SpellOwner:               c.Owner,
		NotFromStartingDeckSpell: c.NotFromStartingDeck || c.CardCopy || c.PrepareCopy || c.IsToken() || c.Conjured || c.IsSideboard || c.IsCompanion,
		spellName:                spellNameForSpend(c),
		spellCard:                c.InstanceID,
		spellWatermark:           spellWatermarkForSpend(c),
		wish:                     newSpendWish(c),
	}.withCastManaValue(c)
}

// allowsToken reports whether `tok` may be spent in this context: the
// token's own restrictions (allows) AND the payment's source
// restriction. A token with no recorded source kinds (mana from a
// spell, a token minted before kinds were recorded) can never satisfy
// a source restriction — the weaker direction.
//
// #6227: "You can't spend mana to cast this spell" is the strongest
// form of the same question and is asked first, because it is about no
// property of the mana at all — every token is refused, so a cost with
// anything left in it after the convoke taps and the delve exiles is
// unpayable (CR 601.2h).
func (ctx ManaSpendContext) allowsToken(tok ManaToken) bool {
	if ctx.NoMana {
		return false
	}
	if ctx.SourceOnly != 0 && !tok.Kinds().HasAny(ctx.SourceOnly) {
		return false
	}
	if ctx.costSourceOnly != 0 && !tok.Kinds().HasAny(ctx.costSourceOnly) {
		return false
	}
	return ctx.allows(tok.Restrictions)
}

// ManaSpendForAbility builds the spend context for activating an
// ability whose source permanent is `c`. CR 106.6: "activate
// abilities of colorless Eldrazi" restricts on the SOURCE's
// characteristics, not on what the ability does.
func ManaSpendForAbility(c Card) ManaSpendContext {
	ch := c.Effective()
	return ManaSpendContext{
		Purpose:          SpendPurposeActivate,
		Types:            ch.Types,
		Subtypes:         ch.Subtypes,
		Supertypes:       ch.Supertypes,
		Colors:           c.EffectiveColors(),
		AllCreatureTypes: HasAllCreatureTypes(&c),
		Controller:       c.Controller,
		Object:           c.InstanceID,
		ObjectOwner:      c.Owner,
	}
}

// allows reports whether a token carrying `restrictions` may be spent
// in this context. Every restriction must be satisfied (AND) — a
// token from Eldrazi Temple carries both "colorless" and
// "subtype:Eldrazi" and needs both.
//
// An empty / nil restriction list always passes: that is ordinary
// mana, which is the overwhelming majority of every pool.
func (ctx ManaSpendContext) allows(restrictions []string) bool {
	for _, r := range restrictions {
		if !ctx.matchesRestriction(r) {
			return false
		}
	}
	return true
}

// matchesRestriction decides one tag. An unrecognised tag returns
// false — see the file comment: unknown means unspendable, never
// unrestricted.
func (ctx ManaSpendContext) matchesRestriction(r string) bool {
	if rest, ok := strings.CutPrefix(r, anyOfPrefix); ok {
		for _, alt := range strings.Split(rest, anyOfOr) {
			if alt != "" && ctx.allows(strings.Split(alt, anyOfAnd)) {
				return true
			}
		}
		return false
	}
	switch r {
	case "":
		// Defensive: an empty tag is a card-file bug, not a
		// licence.
		return false
	case ManaRestrictCast:
		return ctx.Purpose == SpendPurposeCast
	case ManaRestrictActivate:
		return ctx.Purpose == SpendPurposeActivate
	case ManaRestrictPowerUp:
		return ctx.Purpose == SpendPurposeActivate && ctx.PowerUp
	case ManaRestrictEquip:
		return ctx.Purpose == SpendPurposeActivate && ctx.Equip
	case ManaRestrictClassLevel:
		return ctx.Purpose == SpendPurposeActivate && ctx.ClassLevel
	case ManaRestrictXCost:
		return (ctx.Purpose == SpendPurposeCast || ctx.Purpose == SpendPurposeActivate) && ctx.CostHasX
	case ManaRestrictColorlessCost:
		return (ctx.Purpose == SpendPurposeCast || ctx.Purpose == SpendPurposeActivate) && ctx.CostHasC
	case ManaRestrictYourCommander:
		return ctx.Purpose == SpendPurposeCast && ctx.YourCommander
	case ManaRestrictSpellXCost:
		return ctx.Purpose == SpendPurposeCast && ctx.ManaCostHasX
	case ManaRestrictSpellNoXCost:
		return ctx.Purpose == SpendPurposeCast && !ctx.ManaCostHasX
	case ManaRestrictFaceDownSpell:
		return ctx.Purpose == SpendPurposeCast && ctx.FaceDownSpell
	case ManaRestrictSpellNoAbilities:
		return ctx.Purpose == SpendPurposeCast && ctx.NoAbilitiesSpell
	case ManaRestrictSpellWatermark:
		return ctx.Purpose == SpendPurposeCast && ctx.WatermarkSpell
	case ManaRestrictReminderText:
		return (ctx.Purpose == SpendPurposeCast && ctx.ReminderTextSpell) ||
			(ctx.Purpose == SpendPurposeActivate && ctx.ReminderTextAbility)
	case ManaRestrictSpellFreerunning:
		return ctx.Purpose == SpendPurposeCast && ctx.FreerunningSpell
	case ManaRestrictKickedSpell:
		return ctx.Purpose == SpendPurposeCast && ctx.KickedSpell
	case ManaRestrictSecondSpellThisTurn:
		return ctx.Purpose == SpendPurposeCast && ctx.SpellNumber == 2
	case ManaRestrictSpellNotOwned:
		return ctx.Purpose == SpendPurposeCast && ctx.Payer != uuid.Nil && ctx.SpellOwner != uuid.Nil && ctx.Payer != ctx.SpellOwner
	case ManaRestrictSpellNotFromStartingDeck:
		return ctx.Purpose == SpendPurposeCast &&
			(ctx.NotFromStartingDeckSpell || (ctx.Payer != uuid.Nil && ctx.SpellOwner != uuid.Nil && ctx.Payer != ctx.SpellOwner))
	case ManaRestrictUnlock:
		return ctx.Purpose == SpendPurposeUnlock
	case ManaRestrictTurnFaceUp:
		return ctx.Purpose == SpendPurposeTurnFaceUp
	case ManaRestrictTurnFaceUpMorphOrManifest:
		return ctx.Purpose == SpendPurposeTurnFaceUp &&
			(ctx.TurnFaceUpRoute == TurnFaceUpByMorph ||
				(ctx.TurnFaceUpRoute == TurnFaceUpByManaCost && ctx.TurnFaceUpKind == FaceDownManifested))
	case ManaRestrictForetell:
		return ctx.Purpose == SpendPurposeForetell
	case ManaRestrictCumulativeUpkeep:
		return ctx.Purpose == SpendPurposeCumulativeUpkeep
	case ManaRestrictSpellForetell:
		return ctx.Purpose == SpendPurposeCast && ctx.ForetellSpell
	case ManaRestrictSpellFlashback:
		return ctx.Purpose == SpendPurposeCast && (ctx.FlashbackSpell || ctx.AltCost == "flashback")
	case ManaRestrictNoGeneric:
		// Decided per symbol by the solvers (noGeneric), not by the
		// object being paid for: nothing here to refuse.
		return true
	case ManaRestrictNotCast:
		switch ctx.Purpose {
		case SpendPurposeActivate, SpendPurposeUnlock, SpendPurposeTurnFaceUp, SpendPurposeForetell, SpendPurposeCumulativeUpkeep, SpendPurposeEffectCost:
			return true
		}
		return false
	case ManaRestrictNotFromHand:
		switch ctx.Purpose {
		case SpendPurposeActivate, SpendPurposeUnlock, SpendPurposeTurnFaceUp, SpendPurposeForetell, SpendPurposeCumulativeUpkeep, SpendPurposeEffectCost:
			return true
		case SpendPurposeCast:
			return ctx.CastFrom != "" && !FromOwnHand(ctx.Payer, ctx.SpellOwner, ctx.CastFrom)
		}
		return false
	case ManaRestrictCastFromExile:
		return ctx.Purpose == SpendPurposeCast && ctx.CastFrom == ZoneExile
	case ManaRestrictCastFromGraveyard:
		return ctx.Purpose == SpendPurposeCast && ctx.CastFrom == ZoneGraveyard
	case ManaRestrictNotNonartifactSpell:
		switch ctx.Purpose {
		// #8090: every known payment that casts no spell, as for
		// ManaRestrictNotCast; only a nonartifact cast is forbidden.
		case SpendPurposeActivate, SpendPurposeUnlock, SpendPurposeTurnFaceUp, SpendPurposeForetell, SpendPurposeCumulativeUpkeep, SpendPurposeEffectCost:
			return true
		case SpendPurposeCast:
			return containsFold(ctx.Types, "Artifact")
		}
		return false
	case ManaRestrictColorless:
		// An unknown purpose has no object, so it has no colour
		// either — refuse rather than read "no colours" as
		// "colorless".
		return ctx.hasPaidForObject() && len(ctx.Colors) == 0
	case ManaRestrictDevoid:
		return ctx.Purpose == SpendPurposeCast && ctx.HasDevoid
	case ManaRestrictMonocolored:
		// #1600, CR 105.2a. The same unknown-purpose refusal as
		// colorless: no object, no colour count.
		return ctx.hasPaidForObject() && distinctColorCount(ctx.Colors) == 1
	case ManaRestrictMulticolored:
		// #1600, CR 105.2b.
		return ctx.hasPaidForObject() && distinctColorCount(ctx.Colors) >= 2
	}
	key, value, ok := strings.Cut(r, ":")
	// #8371: a keyed tag reads the object being paid for, and an effect's
	// cost has none.
	if !ok || value == "" || ctx.Purpose == SpendPurposeUnknown || ctx.Purpose == SpendPurposeEffectCost {
		return false
	}
	if key == "nottype" {
		// #2136: a negated type is about a spell being cast. Its `|`
		// is "none of these", not the OR the positive tags read, so it
		// is decided here rather than in the alternation loop below.
		if ctx.Purpose != SpendPurposeCast {
			return false
		}
		for _, alt := range strings.Split(value, "|") {
			if alt == "" || containsFold(ctx.Types, alt) {
				return false
			}
		}
		return true
	}
	if key == "notsubtype" {
		// A negated subtype is about a spell being cast, as nottype is.
		if ctx.Purpose != SpendPurposeCast {
			return false
		}
		for _, alt := range strings.Split(value, "|") {
			if alt == "" || ctx.matchesKeyed("subtype", alt) {
				return false
			}
		}
		return true
	}
	// #1547: a `|` in the value is an alternation — "an instant OR
	// sorcery spell". Any alternative satisfying the key satisfies the
	// tag; an empty alternative is a card-file bug and matches nothing.
	for _, alt := range strings.Split(value, "|") {
		if alt != "" && ctx.matchesKeyed(key, alt) {
			return true
		}
	}
	return false
}

// matchesKeyed decides one `key:value` tag with a single value.
func (ctx ManaSpendContext) matchesKeyed(key, value string) bool {
	switch key {
	case "type":
		return containsFold(ctx.Types, value)
	case "subtype":
		if containsFold(ctx.Subtypes, value) {
			return true
		}
		// CR 702.73a: a changeling object has the named subtype too,
		// as long as the name is a CREATURE type. It is not every
		// Equipment and every Aura.
		return ctx.AllCreatureTypes && IsCreatureType(value)
	case "supertype":
		return containsFold(ctx.Supertypes, value)
	case "color":
		// #1547: "a red instant or sorcery spell". The object's
		// colours, uppercase WUBRG; a colourless object has none.
		return containsFold(ctx.Colors, value)
	case manaValueKey:
		return ctx.matchesManaValue(value)
	case colorCountKey:
		return ctx.matchesColorCount(value)
	case spellCardKey:
		// #5636: a clause about which card is being cast.
		return ctx.Purpose == SpendPurposeCast && ctx.spellCard != uuid.Nil && ctx.spellCard.String() == value
	case spellWatermarkKey:
		// S82 gap7 f169: a clause about the watermark of the card being cast.
		return ctx.Purpose == SpendPurposeCast && value != "" && strings.EqualFold(ctx.spellWatermark, value)
	case altCostKey:
		// #5680: a clause about the cost a spell is cast for.
		return ctx.Purpose == SpendPurposeCast && ctx.AltCost == value
	}
	return false
}

// matchesManaValue decides one ManaRestrictManaValueAtLeast /
// ManaRestrictManaValueAtMost comparison (#4694). A clause about a spell:
// only a cast whose mana value is known can satisfy it, and a value that
// does not parse matches nothing.
func (ctx ManaSpendContext) matchesManaValue(value string) bool {
	if ctx.Purpose != SpendPurposeCast || !ctx.ManaValueKnown {
		return false
	}
	if n, ok := strings.CutPrefix(value, manaValueAtLeast); ok {
		v, err := strconv.Atoi(n)
		return err == nil && ctx.ManaValue >= v
	}
	if n, ok := strings.CutPrefix(value, manaValueAtMost); ok {
		v, err := strconv.Atoi(n)
		return err == nil && ctx.ManaValue <= v
	}
	return false
}

// restrictionsFor resolves a mana ability's spend restrictions for
// one activation: the computed list when the ability has a
// RestrictionsFunc (Cavern of Souls' chosen type), the declared one
// otherwise.
//
// Both paths go through copyRestrictions, so the token that ends up
// in the pool never aliases either the catalog's process-lifetime
// slice or a slice the card file built and might reuse.
//
// A declared list is the ability's printed words, so a subtype or colour
// it names is read through the source's text (CR 612.2, #3984): Eldrazi
// Temple's "Eldrazi spell" under an Artificial Evolution names the new
// type. A computed list names a CHOSEN word (Cavern of Souls), which no
// text change reaches, and is used as it is.
//
// Caller must hold g.mu (every call site is inside a mana-ability
// activation, which does).
func restrictionsFor(g *Game, ab *ManaAbilityShape, controller, source uuid.UUID) []string {
	// #6204: mana from a land the activator doesn't control, under
	// Piracy, may be spent only to cast spells. Every tag must hold
	// (ManaSpendContext.allows), so the land's own restriction stays.
	foreign := g.foreignLandRestrictionLocked(ab, controller, source)
	if ab.RestrictionsFunc != nil {
		return append(copyRestrictions(ab.RestrictionsFunc(g, controller, source)), foreign...)
	}
	return append(g.costTextLocked(source).manaTags(copyRestrictions(ab.Restrictions)), foreign...)
}

// spendRidersFor is a mana ability's declared spend riders for one
// production, copied, with each rider's filter read through the source's
// text as restrictionsFor reads the restrictions (CR 612.2, #3984):
// Pyromancer's Goggles' "a red instant or sorcery spell" under a Sleight
// of Mind names the new colour.
//
// Caller must hold g.mu.
func spendRidersFor(g *Game, ab *ManaAbilityShape, source uuid.UUID) []ManaSpendRider {
	out := copyManaRiders(ab.SpendRiders)
	if text := g.costTextLocked(source); text != nil {
		for i := range out {
			out[i].When = text.manaTags(out[i].When)
		}
	}
	return out
}

// copyRestrictions returns a fresh backing array for a restriction
// list, or nil for an empty one. Every path that mints a ManaToken or
// a PendingChoice from a catalog-declared ability goes through this:
// the catalog's slice is process-lifetime and shared by every
// instance of the card, while the token is game state that clone.go
// deep-copies for undo. Aliasing the two would let a restored game
// mutate the catalog.
func copyRestrictions(rs []string) []string {
	if len(rs) == 0 {
		return nil
	}
	return append([]string(nil), rs...)
}

// distinctColorCount is how many of the five colours `colors` names,
// each counted once and in any case — the "monocolored" / "multicolored"
// question (CR 105.2a–b). Anything that is not W, U, B, R or G is not
// a colour and is not counted.
func distinctColorCount(colors []string) int {
	seen := 0
	var have [5]bool
	for _, c := range colors {
		i := strings.Index("WUBRG", strings.ToUpper(c))
		if len(c) != 1 || i < 0 || have[i] {
			continue
		}
		have[i] = true
		seen++
	}
	return seen
}

// containsFold is a case-insensitive membership test. Type lines come
// from Scryfall in title case and card files write them the same way,
// but a card file that wrote "creature" should not silently produce
// an unspendable token.
func containsFold(xs []string, want string) bool {
	for _, x := range xs {
		if strings.EqualFold(x, want) {
			return true
		}
	}
	return false
}

// hasPaidForObject reports whether the payment is for an object whose
// characteristics a restriction can read: a spell, an ability or a door.
// An unknown purpose has no object, and neither does turning a permanent
// face up (#3172): its face-down self has no colour a restriction should
// read as "colorless".
func (ctx ManaSpendContext) hasPaidForObject() bool {
	return ctx.Purpose != SpendPurposeUnknown && ctx.Purpose != SpendPurposeTurnFaceUp && ctx.Purpose != SpendPurposeForetell && ctx.Purpose != SpendPurposeEffectCost
}

// ManaAbilityRestrictionsLocked is the spend restrictions one activation
// of `a` on `source` would stamp on its mana now (restrictionsFor): the
// computed list for a RestrictionsFunc row (Cavern of Souls' chosen
// type), the declared list otherwise. The view stamps it on a battlefield
// row whose list is computed, so a reader without a game handle sees the
// restriction the mint will apply (#3976).
//
// Caller must hold g.mu (read or write).
func (g *Game) ManaAbilityRestrictionsLocked(controller, source uuid.UUID, a ManaAbilityShape) []string {
	return restrictionsFor(g, &a, controller, source)
}

// CastAdmitsRestrictedMana reports whether mana carrying `restrictions`
// may pay for casting a spell with this type line and these colours,
// from the zone `fromZone` names on the wire ("" is the hand), under the
// matcher the pool solver spends by (ManaSpendContext.allows). It also
// refuses a symbol-level tag (ManaRestrictNoGeneric), which `allows`
// cannot answer, exactly as autoTapAdmitsRestricted does.
//
// For a reader that holds no Card: the bot's turn planner asks it
// through protocol, since a policy may not import this package (ADR 0033
// §3, #3976). allCreatureTypes is the object's changeling answer
// (HasAllCreatureTypes). An estimate, not a legality answer: the cast
// itself is decided by the enumerator, under the cast's own context.
//
// manaCost is the cost the spell's mana value is computed from (the face
// cast, a transformed spell's front face) and x the X announced for it
// (CR 202.3e), for ManaRestrictManaValueAtLeast (#4694); a cost that
// does not parse leaves the mana value unknown, which that restriction
// refuses.
func CastAdmitsRestrictedMana(restrictions []string, typeLine string, colors []string, allCreatureTypes bool, fromZone, manaCost string, x int) bool {
	if len(restrictions) == 0 {
		return true
	}
	for _, r := range restrictions {
		if r == ManaRestrictNoGeneric {
			return false
		}
	}
	from, ok := castZoneFromWire(fromZone)
	if !ok {
		return false
	}
	supers, types, subs := parseTypeLine(typeLine)
	ctx := ManaSpendContext{
		Purpose:          SpendPurposeCast,
		Types:            types,
		Subtypes:         subs,
		Supertypes:       supers,
		Colors:           colors,
		AllCreatureTypes: allCreatureTypes,
		CastFrom:         from,
	}
	return ctx.withManaValueOf(manaCost).WithX(x).allows(restrictions)
}

// CostStringHasColorless reports whether a printed cost string contains
// a colourless mana symbol, {C} or a colourless hybrid ({C/W}), which
// ManaRestrictColorlessCost asks of the cost being paid (#6259). A snow
// {S} is not one (CR 107.4h).
func CostStringHasColorless(cost string) bool {
	return strings.Contains(cost, "{C}") || strings.Contains(cost, "{C/")
}
