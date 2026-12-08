package game

import "github.com/google/uuid"

// restrictions.go is the S24 restriction vocabulary: the engine's
// answer to "enchanted creature can't attack or block" (Pacifism),
// "equipped creature can't be blocked" (Whispersilk Cloak), "this
// creature can't block" (Carrion Feeder) and "its activated
// abilities can't be activated" (Arrest, Faith's Fetters).
//
// # Why a field of its own and not a keyword
//
// Every continuous effect the catalog could express before this
// file either changed a characteristic (P/T, types, colours, name)
// or granted a keyword. A restriction is neither. "Can't attack" is
// not an ability the creature has — it is an effect the AURA has,
// which is why CR 613 gives restrictions no layer at all, and why
// "enchanted creature loses all abilities" does not switch Pacifism
// off. Modelling it as a string in Characteristic.Abilities would
// have got that backwards, rendered a badge for a non-keyword, and
// put the restriction one layer-6 ability-strip away from vanishing.
//
// So restrictions ride in their own field on Characteristic, written
// by ordinary StaticAbility.Apply funcs (the layer pass is the only
// vehicle that knows which permanents an effect applies to) and
// OR-accumulated. Because the field is only ever OR'd into and no
// layer clears it, the layer a restriction is applied in does not
// matter and timestamp order does not matter — which is exactly
// CR 613's position on effects that are not applied in a layer.
//
// # The taxonomy, and why these bits
//
// The shapes printed on real cards are not interchangeable and the
// difference is WHO is restricted, not what the text says:
//
//	"can't attack"            CantAttack       the creature
//	"can't block"             CantBlock        the creature
//	"can't be blocked"        CantBeBlocked    the DEFENDER's options
//	"activated abilities
//	 can't be activated"      CantActivate     non-mana activations
//	 (…unless they're
//	  mana abilities)         CantActivateMana mana activations
//	"can't become suspected"  CantBecomeSuspected  the suspect action
//	                          (CR 701.60, #2733)
//	"can't crew Vehicles"     CantCrew         paying a crew cost
//	                          (CR 702.122d, #5673; an ExtraRestriction)
//
// CantBeBlocked lives on the attacker because that is the permanent
// the effect is attached to, but it is consumed on the defender's
// side of the table — Game.BlockPairRefusalLocked is the one
// predicate that sees both
// cards, so that is where it is read.
//
// The activation pair is two bits rather than one because Faith's
// Fetters prints the difference: Arrest stops mana abilities too,
// Fetters explicitly does not. Two bits also map one-to-one onto the
// engine's two activation entry points, so neither gate has to know
// about the other's card text.
//
// # What this deliberately does not express, and how it would
//
//   - "can't attack unless its controller pays {2}" (Propaganda,
//     Ghostly Prison, Norn's Annex) is a COST to attack, not a
//     prohibition, and it is SHIPPED — in attack_tax.go, not here
//     (ADR 0080, #1063). A bit cannot carry a cost, and the shape it
//     wanted was the one this note predicted: an attack-cost pipeline
//     keyed on the DEFENDING player rather than on the attacker,
//     consulted by the declaration verbs at CR 508.1h. Nothing about
//     the five bits changed to make room for it.
//   - "no more than two creatures can attack you each combat"
//     (Crawlspace) and "no more than one creature can attack each
//     combat and no more than one creature can block each combat"
//     (Silent Arbiter) are COUNT restrictions over the whole
//     declaration, not over one permanent, and they are SHIPPED
//     without disturbing anything in this file (#1507): the block
//     half is BlockRule.Limit, one more set check in
//     checkBlockDeclarationLocked, and the attack half is
//     game.AttackLimit (attack_limits.go), judged by both attack
//     declaration verbs and the enumerator. ADR 0045 Decisions 43-45.
//   - Goad is not a restriction at all: CR 701.15b makes it two
//     REQUIREMENTS ("attacks each combat if able and attacks a player
//     other than the goading player if able"), judged over the whole
//     declaration since #1571 (attack_requirements.go). Landwalk's "can't be blocked as long as
//     defending player controls an Island" is the same shape on the
//     block side, and since #705 it lives where ADR 0045's addendum
//     put it: a keyword read by Game.BlockPairRefusalLocked, which
//     sees the defending player's lands (landwalk.go).
//
// # When restrictions are checked
//
// At DECLARATION, and only there (CR 508.1c, 509.1b/c). A creature
// that becomes pacified after attackers are declared stays an
// attacking creature — CR 506.4 removes a permanent from combat when
// it leaves the battlefield, changes control or stops being a
// creature, and "acquired a restriction" is not on that list. So
// nothing in this file runs during the damage step, and nothing
// retroactively un-declares an attack.

// Restriction is a set of declaration-time and activation-time
// prohibitions on one permanent, as a bitmask. The zero value is
// "no restrictions", which is what every permanent the catalog says
// nothing about carries.
//
// THE SET IS FULL. All eight bits are taken (PlayersCantPayLifeTo…
// is 1<<7), and the type is on disk: Characteristic.Restrictions
// rides every last-known-information record and Mod.Restrictions
// every scoped effect, both as uint8, and a snapshot schema version
// only grows additively (docs/snapshots.md), so widening it is a
// retype and a bump. A new bit goes in ExtraRestriction below, a
// second set beside this one, never here.
type Restriction uint8

const (
	// CantAttack is "~ can't attack" (CR 508.1c). Checked when an
	// attacker is declared; a creature that acquires it while
	// already attacking keeps attacking.
	CantAttack Restriction = 1 << iota

	// CantBlock is "~ can't block" (CR 509.1b). Checked when a
	// blocker is declared.
	CantBlock

	// CantBeBlocked is "~ can't be blocked" (CR 509.1b) — a
	// restriction on the DEFENDING player's legal blocks, carried on
	// the attacker because that is the permanent the effect is
	// attached to.
	CantBeBlocked

	// CantActivate is "its activated abilities can't be activated"
	// for everything that is not a mana ability (CR 602.5),
	// including loyalty abilities, which are activated abilities
	// (CR 606.1).
	CantActivate

	// CantActivateMana is the same prohibition extended to mana
	// abilities. Split from CantActivate because Faith's Fetters
	// prints the difference — "unless they're mana abilities" — and
	// because the engine activates the two through different entry
	// points.
	CantActivateMana

	// CantBecomeSuspected is "~ can't become suspected" (Airtight
	// Alibi, #2733): SuspectForEffect refuses the permanent, the way
	// it refuses one that is already suspected (CR 701.60d). Like
	// every bit here it belongs to the SOURCE (the Aura), so a layer-6
	// "loses all abilities" leaves it. It stops the suspect action
	// only: a creature that is already suspected stays suspected.
	CantBecomeSuspected

	// PermanentsCantPhaseIn is "Permanents can't phase in." (The City
	// on the Edge of Forever's Human token, Star Trek #4973). Unlike the
	// bits above it restricts no one permanent: it is a world rule the
	// SOURCE carries on itself (RestrictSelf), and phaseInLocked refuses
	// every phase-in while any permanent on the battlefield has it
	// (CR 702.26a's untap-step phase-in and a "phases out until ~
	// leaves" return alike; CR 101.2, "can't" beats the rule that says
	// they phase in). The phased-out permanents stay out and phase in at
	// a later untap step of the player they phased out under, once no
	// such source remains. Deliberately absent from Names: it is no
	// badge on the permanent that carries it, so it is not on the wire.
	PermanentsCantPhaseIn

	// PlayersCantPayLifeToCastOrActivate is "Players can't pay life to
	// cast spells or to activate abilities that aren't mana abilities."
	// (Karn's Sylex, #5660). A world rule the SOURCE carries on itself
	// (RestrictSelf), like PermanentsCantPhaseIn: while any permanent on
	// the battlefield has it, CanPayLifeToCastOrActivateLocked refuses
	// every life component of a spell's cost and of a non-mana
	// activation's (life_cost_bar.go). Absent from Names for the same
	// reason: it is no badge on the permanent that carries it.
	PlayersCantPayLifeToCastOrActivate
)

// ExtraRestriction is the second restriction set, for the bits that
// did not fit in Restriction once its eight were taken (#5673). It is
// the same kind of thing, a prohibition the SOURCE has rather than an
// ability the restricted permanent has, written and read the same way:
// OR'd into Characteristic.ExtraRestrictions by a static's Apply (or a
// scoped effect's Mod.ExtraRestrictions), never cleared by a layer,
// read only post-layers. Both fields are omitempty, so a snapshot
// written before this set existed loads with it empty, which is what
// every permanent then had.
type ExtraRestriction uint8

const (
	// CantCrew is "~ can't crew Vehicles" (Intercessor's Arrest,
	// #5673). CR 702.122d: "If an effect states that a creature
	// 'can't crew Vehicles,' that creature can't be tapped to pay the
	// crew cost of a Vehicle." A restriction on what the creature may
	// PAY, so it is read where a crew cost picks its creatures
	// (CanCrewVehicles: the validator, the view's crew_options and the
	// move enumerator) and nowhere else: a saddle cost (CR 702.171a), a
	// teamwork cost and any other "tap an untapped creature you
	// control" are different costs and still take the creature. Like
	// every bit here it belongs to the SOURCE (the Aura), so a layer-6
	// "loses all abilities" leaves it.
	CantCrew ExtraRestriction = 1 << iota

	// PlayersCantPayLifeOrSacrificeNonlandToCastOrActivate is "Players
	// can't pay life or sacrifice nonland permanents to cast spells or
	// activate abilities." (Yasharn, Implacable Earth, #6167). A world
	// rule the SOURCE carries on itself (RestrictSelfExtra), like
	// PlayersCantPayLifeToCastOrActivate, but wider in two ways: it names
	// every activated ability, mana abilities included (CR 605), and it
	// bars sacrificing a nonland permanent as a cost (CR 118.3, CR
	// 601.2h, CR 602.2b). Read by cantPayLifeToCastOrActivateLocked and
	// CanPayLifeForManaAbilityLocked for the life half, and by
	// sacrificeCostBarredLocked, the predicate every sacrifice COST walk
	// shares, for the other (sacrifice_cost_bar.go). An effect's
	// "sacrifice a creature" is no cost and is untouched. Absent from
	// Names: it is no badge on the permanent that carries it.
	PlayersCantPayLifeOrSacrificeNonlandToCastOrActivate

	// CantBeEnchanted is "~ can't be enchanted" (Tetravus's Tetravite
	// tokens, #6203; CR 303.4). No Aura may become attached to the
	// permanent, an Aura spell can't target it, and an Aura already
	// attached is illegal and goes to the graveyard (CR 303.4c, 704.5m).
	// Read by auraBarredFromHostLocked (cant_be_enchanted.go). Absent from
	// Names: it is no wire token yet.
	CantBeEnchanted

	// CantBecomeEnchanted is CantBeEnchanted for NEW attachments only:
	// Guardian Beast's "noncreature artifacts you control can't be
	// enchanted … This effect doesn't remove Auras already attached to
	// those artifacts." An Aura can't target or become attached to the
	// permanent, and one already attached stays (#6203).
	CantBecomeEnchanted

	// EnchantedCantBeEnchantedByOthers is carried by an AURA on itself
	// (RestrictSelfExtra): "Enchanted <permanent> … can't be enchanted by
	// other Auras" (Anti-Magic Aura, Consecrate Land, #6203). The
	// permanent it is attached to can't be enchanted by any Aura but
	// this one: another Aura can't target it or become attached, and
	// one already attached goes to the graveyard (CR 303.4c). An Aura
	// that loses its abilities stops carrying it (CR 613.6).
	EnchantedCantBeEnchantedByOthers

	// OthersCantGainControl is "other players can't gain control of ~"
	// (Guardian Beast, #6203): an effect that would give control of the
	// permanent to a player other than its controller does nothing
	// (GainControlForEffect, ExchangeControlForEffect). Absent from
	// Names.
	OthersCantGainControl
	// PlayersCantGetCounters is "Players can't get counters." (Solemnity,
	// #6241; CR 122.1). A world rule the SOURCE carries on itself
	// (RestrictSelfExtra), like PermanentsCantPhaseIn: while any permanent
	// on the battlefield has it, counterPlacementRefusedLocked refuses
	// every counter placement onto a player, of every kind, and
	// proliferate offers no player (cant_get_counters.go). Absent from
	// Names: it is no badge on the permanent that carries it.
	PlayersCantGetCounters
	// ObjectCantHaveCounters is "<object> can't have counters put on it"
	// carried by a scoped record for a duration (Suncleanser's "It can't
	// have counters put on it for as long as this creature remains on the
	// battlefield", S82 older sets; CR 101.2). Written through a
	// ModAddRestrictions record naming the object, and read with
	// Characteristic.CantHaveCounters by cantHaveCountersLocked. Absent
	// from Names.
	ObjectCantHaveCounters
)

// ThirdRestriction is the third restriction set, for the bits that did
// not fit in ExtraRestriction once its eight were taken (S82 #5458). The
// same kind of thing as the other two, written and read the same way:
// OR'd into Characteristic.ThirdRestrictions by a static's Apply, never
// cleared by a layer, read only post-layers. The field is omitempty, so a
// snapshot written before this set existed loads with it empty, which is
// what every permanent then had. No scoped effect writes it yet; one that
// needs to adds a Mod field beside Mod.ExtraRestrictions.
type ThirdRestriction uint8

const (
	// PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate is "Players
	// can't pay life or sacrifice creatures to cast spells or activate
	// abilities." (Angel of Jubilation, S82 #5458). Yasharn's world rule
	// (PlayersCantPayLifeOrSacrificeNonlandToCastOrActivate) with the
	// sacrifice half narrowed to creatures: the SOURCE carries it on
	// itself, the life half is the same (every activated ability, mana
	// abilities included, CR 605.1a), and no creature can pay a
	// sacrifice COST (CR 118.3, CR 601.2h, CR 602.2b), while a noncreature
	// artifact or a land still can. Read by cantPayLifeToCastOrActivateLocked,
	// CanPayLifeForManaAbilityLocked and sacrificeCostBarredLocked
	// (sacrifice_cost_bar.go). Absent from any wire list: it is no badge
	// on the permanent that carries it.
	PlayersCantPayLifeOrSacrificeCreaturesToCastOrActivate ThirdRestriction = 1 << iota

	// CantBeEquipped is "This creature can't be equipped." (Goblin Brawler,
	// S82 older sets). The permanent that carries it on itself
	// can't have an Equipment attached: an equip ability that targets it
	// does nothing (CR 701.3b), an Equipment that would be attached to it
	// by any effect is not (AttachForEffect), and one already attached is
	// illegal and becomes unattached (CR 704.5n, attachmentLegalLocked).
	// Absent from any wire list: it is no badge on the permanent.
	CantBeEquipped

	// CantBeGoaded is "<creatures> can't be goaded." (The Kami Knight,
	// S82 seam S10-14, #6479; the owner's Q27 reading: goad effects do
	// nothing to those creatures). Written on each creature the static
	// covers, and read wherever a goad is: the marker (Card.Goads) and a
	// continuous goad (an AttackRequirement with GoadedBy) both do
	// nothing while the creature has it, so it is not goaded, has no
	// goad requirement and names no goader (goad.go,
	// attackRequirementsOfLocked). The marker itself is kept, so a goad
	// that has not ended applies again once the creature loses the bit.
	// Absent from any wire list.
	CantBeGoaded
)

// Has reports whether every bit in `want` is set.
func (r ThirdRestriction) Has(want ThirdRestriction) bool {
	return r&want == want
}

// ThirdRestrictionsOn is RestrictionsOn for the third set.
func ThirdRestrictionsOn(c *Card) ThirdRestriction {
	if c == nil {
		return 0
	}
	return c.Effective().ThirdRestrictions
}

// Has reports whether every bit in `want` is set.
func (r ExtraRestriction) Has(want ExtraRestriction) bool {
	return r&want == want
}

// Names renders the set as stable snake_case tokens for the wire, in
// declaration order, nil for the empty set. Protocol, like
// Restriction.Names: the view appends these after that set's tokens on
// the one CardView.Restrictions list, so the client never sees which
// set a token came from.
func (r ExtraRestriction) Names() []string {
	var out []string
	for _, e := range []struct {
		bit  ExtraRestriction
		name string
	}{
		{CantCrew, "cant_crew"},
	} {
		if r&e.bit != 0 {
			out = append(out, e.name)
		}
	}
	return out
}

// RestrictionNames is both sets' tokens on one list, Restriction's
// first: what CardView.Restrictions carries.
func RestrictionNames(r Restriction, x ExtraRestriction) []string {
	return append(r.Names(), x.Names()...)
}

// ExtraRestrictionsOn is RestrictionsOn for the second set.
func ExtraRestrictionsOn(c *Card) ExtraRestriction {
	if c == nil {
		return 0
	}
	return c.Effective().ExtraRestrictions
}

// CantAttackOrBlock is the pair every "can't attack or block" card
// prints together. Spelled as a named constant because writing the
// two bits out on each card invites writing one of them.
const CantAttackOrBlock = CantAttack | CantBlock

// Has reports whether every bit in `want` is set. A zero `want` is
// vacuously true, which no caller should be asking.
func (r Restriction) Has(want Restriction) bool {
	return r&want == want
}

// Names renders the set as stable snake_case tokens for the wire, in
// declaration order. Returns nil for the empty set so the JSON field
// can be omitempty.
//
// These strings are protocol, not debug output: the client reads
// them to disable an "attack with all" entry and to grey out an
// ability row with an honest reason. Renaming one is a wire change.
func (r Restriction) Names() []string {
	var out []string
	for _, e := range []struct {
		bit  Restriction
		name string
	}{
		{CantAttack, "cant_attack"},
		{CantBlock, "cant_block"},
		{CantBeBlocked, "cant_be_blocked"},
		{CantActivate, "cant_activate"},
		{CantActivateMana, "cant_activate_mana"},
		{CantBecomeSuspected, "cant_become_suspected"},
	} {
		if r&e.bit != 0 {
			out = append(out, e.name)
		}
	}
	return out
}

// RestrictionsOn returns the restriction set currently applying to a
// permanent, post-layers. nil is the empty set so callers can skip
// defensive nil checks.
//
// Reads the EFFECTIVE characteristic, so the caller must have
// recomputed layers (every declaration path already does —
// BlockPairRefusalLocked
// has the same requirement for keywords).
func RestrictionsOn(c *Card) Restriction {
	if c == nil {
		return 0
	}
	return c.Effective().Restrictions
}

// Restricted reports whether `want` is among the restrictions on this
// permanent. The one read every gate in the engine goes through.
func Restricted(c *Card, want Restriction) bool {
	return RestrictionsOn(c).Has(want)
}

// CanAttack reports whether this permanent may be declared as an
// attacker under the RESTRICTION vocabulary alone (CR 508.1c).
//
// Deliberately narrow: tapped state, summoning sickness (CR 302.6)
// and defender (CR 702.3) are separate gates with their own errors,
// and the single-card DeclareAttacker verb is intentionally lax about
// some of them for sandbox hand-forcing. AttackerEligible is the
// predicate that folds all of them together for callers that want the
// strict answer.
func CanAttack(c *Card) bool {
	return !Restricted(c, CantAttack)
}

// CanActivateAbilities reports whether this permanent's non-mana
// activated abilities may be activated (Arrest, Faith's Fetters).
func CanActivateAbilities(c *Card) bool {
	return !Restricted(c, CantActivate)
}

// CanActivateManaAbilities reports whether this permanent's mana
// abilities may be activated. Separate from CanActivateAbilities
// because Faith's Fetters stops one and not the other.
func CanActivateManaAbilities(c *Card) bool {
	return !Restricted(c, CantActivateMana)
}

// CanCrewVehicles reports whether this permanent may be tapped to pay
// a Vehicle's crew cost under the RESTRICTION vocabulary alone
// (CR 702.122d, "can't crew Vehicles": Intercessor's Arrest, #5673).
//
// The one predicate the three crew walks share: the engine's
// validateCrewCostLocked, the view's crew_options and the move
// enumerator's crewPayment. Being an untapped creature the payer
// controls is each walk's own test; a saddle or teamwork cost never
// asks this. Layers must be fresh.
func CanCrewVehicles(c *Card) bool {
	return !ExtraRestrictionsOn(c).Has(CantCrew)
}

// AttackerEligible reports whether card `a` could be declared as an
// attacker by `seat` right now, ignoring which defender it would be
// pointed at: a creature that seat controls, untapped (CR 508.1a),
// not already attacking, without defender (CR 702.3) unless something
// waives it for some target (#1936), not summoning
// sick (CR 302.6), and under no "can't attack" restriction
// (CR 508.1c).
//
// The mirror of BlockerEligible, and it exists for the same reason
// that one does (#328) — and, more sharply, for the reason #544
// happened: this is the ONE copy of the rule that the engine's bulk
// DeclareAttackers and internal/legal's move enumerator both run. Two
// copies of a declaration rule drift, and when the enumerator's copy
// is the laxer one a bot seat is offered a move the engine refuses,
// which is not a bad move but a hung table.
//
// The target-side half of attack legality (CR 506.2 — not yourself,
// not a planeswalker you control, not a battle you protect) is NOT
// here: it needs the game and a target, and it already has a shared
// predicate of its own in canAttackTargetLocked / AttackTargetsForEffect.
//
// Deliberately NOT a check that `seat` is the active player, and not
// an authorization check: the bulk verb takes the card's own
// controller as `seat` and authorization lives one layer up in
// actions.Dispatch. The enumerator adds the active-seat test itself.
//
// nil is ineligible so callers can skip defensive nil checks. Layers
// must be fresh — HasKeyword and the restriction read both go through
// the effective characteristic.
func AttackerEligible(a *Card, seat uuid.UUID) bool {
	if a == nil {
		return false
	}
	if a.Controller != seat || !a.IsCreature() {
		return false
	}
	if a.Tapped {
		return false
	}
	if a.AttackingTarget != uuid.Nil {
		return false
	}
	// #1936: a creature with defender is let through when something
	// lets it attack some target as though it didn't have defender
	// (CR 609.4). Which targets is the per-target predicate's question
	// (canAttackTargetWithLocked, defender_waivers.go).
	if (HasKeyword(a, "defender") && !hasDefenderWaiver(a)) || (HasSummoningSickness(a) && !hasAttackHasteWaiver(a)) {
		return false
	}
	return CanAttack(a)
}
