package game

import (
	"strings"

	"github.com/google/uuid"
)

// builtin_replacements.go holds the engine-owned replacement
// effects — the ones that live in the rules themselves, not on
// any particular card. Registered on every game at NewGame.
//
// commanderZoneReplacement (CR 903.9), refactored from S13.1's inline
// applyCommanderZoneReplacementLocked, regenerationShieldReplacement
// (CR 701.19), protectionPreventsDamageReplacement (CR 702.16e),
// lifeTotalCantChangeReplacement (CR 119.7), the two shield-counter
// effects (CR 122.1c, shield_counters.go) and the finality counter's
// (CR 122.1h, finality_counters.go). Future built-ins
// (e.g. the "if a card would be exiled by an effect that replaces it
// with something else" meta-replacement) would live here too.
//
// What makes a rule a BUILT-IN rather than a card's declared
// effect: it is printed in the Comprehensive Rules rather than on any
// object, and it has no source card for the pipeline to hang it on.
// CR 903.9 belongs to the format; a regeneration shield belongs to the
// permanent that was given one and outlives the ability that made it
// — the Asceticism that regenerated your creature may be gone by the
// time the shield is spent, and the shield does not care.
//
// A built-in is registered ONCE per game, so two shields of one kind on
// one permanent are still ONE applicable replacement in the CR 616
// gather: there is no ordering prompt to ask about, and the second shield
// waits for the next destruction. (A shield with a counter rider is a
// second built-in since #5631, so a plain shield beside one is asked
// about: regenerationCounterShieldReplacement.) See replacementIdentity — a built-in
// deliberately has none, because two registrations of one built-in
// would not be two printings of one effect.
//
// Added in S17 sub-PR 2.

// commanderZoneReplacement implements CR 903.9b: "If a commander
// would be put into its owner's hand or library from anywhere, its
// owner may put it into the command zone instead. This replacement
// effect may apply more than once to the same event."
//
// HAND AND LIBRARY ONLY since ADR 0115 PR 3. A commander headed for a
// graveyard or exile is not replaced: it is put there like any other
// card, so it dies, is milled, discarded or exiled and every trigger
// of that move sees it, and the CR 903.9a state-based action offers
// its owner the command zone afterwards (commander_return.go). Before
// ADR 0115 this built-in also applied to the graveyard and exile,
// which is why a commander never died.
//
// "may" replacement — Optional=true triggers the apply-
// loop's yes/no prompt path (PendingChoiceOptionalReplacement) so
// the owner decides each time. Sub-PR 6 widened AppliesTo (dropped
// the asCommanderMove gate) so this fires for every move that puts a
// commander into a hand or a library, whatever sent it.
//
// A destination-only AppliesTo is necessary but not sufficient: a
// replacement effect only ever runs for a mover that pushes a
// RepEventMove through applyReplacementsLocked. Until #529 only two
// callers did, both battlefield → graveyard, so this widening was
// unreachable from counter, fizzle, exile, bounce, tuck and mill —
// which is most of how a commander leaves in a real game. The
// window now lives in the shared exit primitive
// (routeCardToZoneLocked, zone_route.go) rather than in the movers,
// so "from anywhere" holds for every route that goes through it.
//
// Controlled by the commander's owner (drives both the "may"
// yes/no prompt and the CR 616 multi-replacement order prompt if
// other commander-zone-touching replacements ever join).
var commanderZoneReplacement = ReplacementEffect{
	// EventDiscardCard since #650 split the discard off a zone move.
	// A discard ends in a graveyard, which CR 903.9a handles after the
	// fact, so the kind stays watched only for a replacement that
	// rewrites a discard's destination to a hand or a library.
	Watches:        []EventKind{EventZoneMove, EventDiscardCard},
	Optional:       true,
	PromptQuestion: "Send commander to command zone instead?",
	AppliesTo: func(ev *ReplacementEvent, g *Game, _ *Card) bool {
		if !isExitMove(ev.Kind) {
			return false
		}
		card, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return false
		}
		switch ev.NewZone {
		case ZoneHand, ZoneLibrary:
			// CR 903.9b. A graveyard or exile is CR 903.9a's, after
			// the move (ADR 0115).
		case ZoneGraveyard, ZoneExile:
			// Oathbreaker rule 906.10 (ADR 0249 rule 6): at an
			// Oathbreaker table the Oathbreaker is replaced on its way
			// to a graveyard or exile too, so it never gets there.
			if !g.oathbreakerReturnReplacesLocked(card) {
				return false
			}
		default:
			return false
		}
		// S8-15: not into a command zone that already holds its
		// owner's maximum (Spice Rack, commander_followups.go).
		return card.IsCommander && !g.commandZoneFullLocked(card.CommanderPlayer())
	},
	Replace: func(ev *ReplacementEvent, g *Game, _ *Card) error {
		card, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return nil
		}
		ev.NewZone = ZoneCommand
		// S10-03: the command zone of the player whose commander it
		// is, its owner's but for a card Barce made another's.
		ev.NewZoneOwner = card.CommanderPlayer()
		return nil
	},
	Controller: func(ev *ReplacementEvent, g *Game, _ *Card) uuid.UUID {
		card, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return uuid.Nil
		}
		return card.CommanderPlayer()
	},
	Label: "Commander zone replacement",
	// #1397: lets the gather honour an answer given before the move.
	commanderZone: true,
}

// regenerationShieldReplacement implements CR 701.19a: "The next time
// that permanent would be destroyed this turn, instead its controller
// taps it, removes all damage marked on it, and removes it from
// combat."
//
// The rule, the shield representation and everything the shield DOES
// live in regeneration.go; this is the pipeline registration, written
// the way commanderZoneReplacement above is so the two engine-owned
// replacements read as siblings.
//
// NOT PureCancel, although its Replace does call ev.Cancel(). That
// flag is a declaration that Replace "rewrites no other field on the
// event and changes nothing else in the game", and this one changes
// four things about the permanent. Leaving it false costs a CR 616
// ordering prompt in any window where a second replacement also
// applies, and that prompt is the rules-correct outcome: CR 616.1
// gives the affected permanent's controller the choice. (Before
// ADR 0115 the common case was a shielded COMMANDER, where CR 903.9 was
// also offering; a destroyed commander is no longer replaced, so that
// prompt is gone.) Two plain SHIELDS never prompt, because they are one
// registration of one built-in — see the file header; a plain shield
// beside a counter-rider shield does (#5631).
//
// Controlled by the permanent's controller: a regeneration shield
// is created for a permanent and CR 701.19a hands the actions to "its
// controller", so that is who CR 616 asks about ordering.
var regenerationShieldReplacement = ReplacementEffect{
	Watches: []EventKind{EventZoneMove},
	AppliesTo: func(ev *ReplacementEvent, g *Game, _ *Card) bool {
		return g.regenerationShieldAppliesLocked(ev)
	},
	Replace: func(ev *ReplacementEvent, g *Game, _ *Card) error {
		g.applyRegenerationShieldLocked(ev)
		return nil
	},
	Controller: func(ev *ReplacementEvent, g *Game, _ *Card) uuid.UUID {
		return g.controllerOfBattlefieldCardLocked(ev.CardID)
	},
	Label: "Regeneration shield",
}

// regenerationCounterShieldReplacement is CR 701.19a for a shield an
// ability made with "when it regenerates this way, put a counter on it"
// (Skeleton Scavengers' +1/+1, Matopi Golem's -1/-1; #5631). It is the
// shield built-in above split in two by what the shield carries: a
// permanent with only one kind of shield has one applicable effect and no
// prompt, as before, but with a plain shield (from a spell, another
// ability) and a rider shield up at once, the two are different
// replacement effects and CR 616.1 gives the permanent's controller the
// choice of which applies. Only the rider shield announces the
// regeneration with EventRegenerated Amount 1, so "regenerates this way"
// fires for that ability's own shield and no other.
//
// Controlled, like the plain one, by the permanent's controller.
var regenerationCounterShieldReplacement = ReplacementEffect{
	Watches: []EventKind{EventZoneMove},
	AppliesTo: func(ev *ReplacementEvent, g *Game, _ *Card) bool {
		return g.regenerationCounterShieldAppliesLocked(ev)
	},
	Replace: func(ev *ReplacementEvent, g *Game, _ *Card) error {
		g.applyRegenerationCounterShieldLocked(ev)
		return nil
	},
	Controller: func(ev *ReplacementEvent, g *Game, _ *Card) uuid.UUID {
		return g.controllerOfBattlefieldCardLocked(ev.CardID)
	},
	Label: "Regeneration shield (when it regenerates this way, a counter)",
}

// protectionPreventsDamageReplacement implements CR 702.16e: "any
// damage that would be dealt by sources that have the stated quality
// to a permanent or player with protection from that quality is
// prevented."
//
// The third engine-owned replacement, and a built-in for the same
// reason the other two are: it is printed in the Comprehensive Rules
// rather than on any object. The protection is an ability of the
// permanent being damaged, but the PREVENTION is a rule, and there is
// no card for the pipeline to hang it on.
//
// PREEMPTIVE. It applies before every other applicable replacement
// and asks no CR 616 ordering question. That is what stops a charged
// prevention shield (effects.PreventNextDamage, "prevent the next 4
// damage") from spending a charge absorbing damage that was never
// going to be dealt — #420 — and it is a declared simplification of
// CR 616.1, which would hand the ordering choice to the affected
// permanent's controller. ADR 0072 §4 carries the argument and names
// the cost (Phytohydra, which would rather its own replacement
// applied).
//
// THE SOURCE IS READ FROM LAST-KNOWN INFORMATION, never from a
// battlefield lookup. ev.SourceLKI is the source's characteristics as
// they were when the damage event was created (CR 608.2h), which is
// the only thing that answers for a SPELL — never on the battlefield
// at all — and for an attacker already swept into a graveyard by the
// time a CR 616 pause resumes. A nil LKI is an unknown source and
// prevents nothing, which errs weaker.
//
// PLAYERS ARE COVERED since #1197. ev.DamageTarget is a card ID or a
// player ID, and the branch that used to say "a player has no ability
// slice to read" now asks the player-side reader instead
// (player_statics.go). CR 702.16e names a permanent and a player in
// one sentence, so this is one rule with two stores rather than two
// rules. ADR 0072's 2026-09-22 amendment.
//
// A PREVENTION EFFECT (CR 615.1a), so CR 615.12 applies to it:
// damage that can't be prevented gets through protection (Banefire
// with X of 5 or more, under Leyline of Punishment, from Excruciator).
// The apply-loop settles it without running Replace
// (settleUnpreventableLocked, unpreventable_damage.go).
//
// No Controller: CR 616.1 would ask the affected permanent's
// controller, and a preemptive effect is never ordered against
// anything, so there is nobody to ask.
var protectionPreventsDamageReplacement = ReplacementEffect{
	Watches:    []EventKind{EventDealDamage},
	Preemptive: true,
	Prevention: true,
	AppliesTo: func(ev *ReplacementEvent, g *Game, _ *Card) bool {
		return g.protectionPreventsDamageLocked(ev)
	},
	Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error {
		// CR 615.1: prevented damage is not dealt at all — no
		// EventDealDamage, no lifelink, no deathtouch, no "whenever ~
		// is dealt damage" trigger. Cancel is exactly that.
		ev.Cancel()
		return nil
	},
	Label: "Protection",
}

// protectionPreventsDamageLocked is the built-in's AppliesTo: is the
// damage target a battlefield permanent with protection from the
// source this event's last-known information describes?
//
// Caller must hold g.mu.
func (g *Game) protectionPreventsDamageLocked(ev *ReplacementEvent) bool {
	if ev == nil || ev.Kind != RepEventDamage || ev.DamageAmount <= 0 {
		return false
	}
	// A source-less event (a sandbox mark with no source, an effect
	// that names none) prevents nothing: CR 702.16e is about a source
	// WITH the quality, and an unknown one is not known to have it.
	if ev.SourceLKI == nil {
		return false
	}
	idx := findCardOnBattlefield(g, ev.DamageTarget)
	if idx < 0 {
		// Not a permanent: a PLAYER, or a permanent that has already
		// left. CR 702.16e names both in one sentence — "damage that
		// would be dealt … to a permanent or player with protection
		// from that quality is prevented" — so the player branch is
		// this same rule and not a second one (#1197, ADR 0072's
		// 2026-09-22 amendment).
		//
		// ONE BRANCH COVERS BOTH KINDS OF DAMAGE. Every damage entry
		// point in the engine — combat, trample overflow, a spell, an
		// ability — routes through damageThroughReplacementsLocked,
		// which is where SourceLKI is stamped. A player with
		// protection from everything is therefore shielded from a
		// Lightning Bolt and from an attacking 8/8 by the same four
		// lines.
		//
		// A player who is not a seat (a stale ref, a permanent that
		// left) finds no player and prevents nothing, which errs
		// weaker.
		return g.playerProtectionPreventsDamageLocked(ev)
	}
	c := &g.Battlefield.Cards[idx]
	return HasProtection(c) && ProtectedFrom(g, c, ev.SourceLKI)
}

// playerProtectionPreventsDamageLocked is the player half of
// CR 702.16e: is the damage target a seat with protection from the
// source this event's last-known information describes?
//
// Split out rather than inlined because the two halves read different
// stores — the battlefield for a permanent's abilities, the derived +
// granted reader for a player's — and the branch above is already the
// one place that tells them apart.
//
// Caller must hold g.mu.
func (g *Game) playerProtectionPreventsDamageLocked(ev *ReplacementEvent) bool {
	p := g.playerByIDLocked(ev.DamageTarget)
	if p == nil {
		return false
	}
	if _, prevented := g.PlayerProtectedFromLocked(p, ev.SourceLKI); prevented {
		return true
	}
	return g.playerFlyingPreventsDamageLocked(p, ev.SourceLKI)
}

// playerFlyingPreventsDamageLocked is Sarah's Wings' reminder rule
// (S82 gap7 batch f042, #6479): "Players with flying can't be dealt damage by
// creatures without flying." The source is read from last-known
// information like protection's (CR 608.2h): a creature permanent that does
// not have flying. A spell, an ability of a noncreature source and a creature
// with flying are all unaffected.
//
// Caller must hold g.mu.
func (g *Game) playerFlyingPreventsDamageLocked(p *Player, src *Characteristic) bool {
	if p == nil || src == nil || !src.SourceIsPermanent || !g.PlayerHasKeywordLocked(p, KeywordFlying) {
		return false
	}
	isCreature := false
	for _, t := range src.Types {
		if strings.EqualFold(t, "Creature") {
			isCreature = true
			break
		}
	}
	if !isCreature {
		return false
	}
	for _, a := range src.Abilities {
		if strings.EqualFold(a, "flying") {
			return false
		}
	}
	return true
}
