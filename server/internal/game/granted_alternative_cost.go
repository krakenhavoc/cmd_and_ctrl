package game

import (
	"fmt"
	"sort"

	"github.com/google/uuid"
)

// granted_alternative_cost.go — ADR 0118 §3, #2163: a static ability of
// a permanent that offers its controller one more alternative cost
// (CR 118.9) for each spell they cast.
//
//	"You may pay {W}{U}{B}{R}{G} rather than pay the mana cost for
//	 spells you cast." (Jodah, Archmage Eternal; Fist of Suns;
//	 Leyline of Mutation)
//	"You may cast spells from your hand without paying their mana
//	 costs." (Omniscience)
//
// CR 118.9 names both: an alternative cost is "listed in a spell's
// text, or applied to it from another effect", and "You may cast
// [this object] without paying its mana cost" is the second phrasing.
//
// Its own declaration, not a CastPermission (ADR 0118 call 6). A
// permission is the REASON a cast is legal from a zone and may carry
// one price; these statics add a price wherever the printed mana cost
// may already be paid. Nothing is stored: the offers are derived from
// the battlefield on every query, exactly as standing permissions and
// cast-timing statements are, so the offer lasts as long as the source
// is on the battlefield under its controller and two sources compose.
//
// Two hooks read it, and everything else reads those two:
//
//   - CastOffersForLocked lists the offers, after the card's own and
//     the permissions' (announce precedence), so the view's picker, the
//     strip's prices, the drag verdict, the bot enumerator and the
//     commander-return check all see them.
//   - resolveAlternativeCostLocked accepts a claim of one, so CastSpell
//     and effectiveCostLocked (the price, the auto-tap preview and the
//     auto-tapper) charge it.
//
// validateCastPathLocked holds the one rule (CR 118.9a, 601.2b): a
// granted offer may be claimed only where the printed mana cost could
// be paid. See grantedOfferClaimableLocked.
//
// The keys are on-disk identities — a claim lands on StackItem.AltCost
// and is captured with the stack — so, like a token slug, a key is
// never renamed or reused. They are namespaced "granted-…" so a card's
// own offer is never shadowed by CastOffersForLocked's per-key dedupe.
// A restored stack item whose key this binary no longer grants is
// inert: every resolution reader looks the key up with
// AlternativeCostByKey, which answers nil for a key the card does not
// print.

// GrantedAlternativeCost is one "you may pay X rather than pay the mana
// cost for spells you cast" static, as a catalog declaration
// (Spec.GrantedAlternativeCosts).
type GrantedAlternativeCost struct {
	// Offer is the price. Key, Label, ManaCost, Energy (Nissa,
	// Worldsoul Speaker's eight {E}, ADR 0129 §5) and AsThoughFlash
	// (Primal Prayers) are read; Life is derived (LifeEqualToManaValue)
	// rather than declared, and the card components other than emerge's
	// stay unused (Register refuses them). An
	// empty ManaCost is free — "without paying its mana cost" — as for
	// any AlternativeCost.
	Offer AlternativeCost

	// Zones are the zones the offer reaches: Omniscience's "from your
	// hand". ZoneHand is the caster's own hand only. Nil means every zone
	// a spell is cast from, another player's hand included.
	Zones []ZoneKind

	// Spells narrows which spells the offer reaches (ADR 0129 §5):
	// Nissa, Worldsoul Speaker's "permanent spells you cast"
	// (NonLandPermanentOnly), Primal Prayers' "creature spells"
	// (CreatureOnly). Judged against the face being cast. The zero
	// filter is every spell, which is Jodah's and Omniscience's.
	Spells PermissionFilter

	// SpellsAnyOf narrows Spells to a union: when set, the spell must also
	// match AT LEAST ONE of these filters. Vision, Spectral Synthezoid's
	// "a noncreature or Robot spell" is two filters (NoncreatureOnly, and
	// CreatureType "Robot") under one offer and one once-each-turn claim,
	// which two statics could not share (an offer key is declared once per
	// card). Judged against the face being cast, like Spells. Needs
	// SpellsText (Register panics without it).
	SpellsAnyOf []PermissionFilter

	// SpellsText words the spells a SpellsAnyOf union reaches for the
	// ability row: "noncreature or Robot spells".
	SpellsText string

	// MaxManaValue caps the mana value of the spell the offer reaches:
	// Primal Prayers' "with mana value 3 or less". Nil means no cap.
	// The mana value is the card's as it is cast for this offer, which
	// replaces the mana cost, so an {X} in it counts as 0 (CR 107.3b,
	// CR 202.3).
	MaxManaValue *int

	// MinManaValue is the floor of the same test: Henzie "Toolbox"
	// Torre's "with mana value 4 or greater" (#5667). Nil means no floor.
	// The mana value is the card's as the offer is derived, before a
	// value is announced for an {X} in its mana cost (CR 601.2b announces
	// the alternative cost, then X), so that {X} counts as 0.
	MinManaValue *int

	// MaxManaValueFunc is a cap that follows the board: Omnipresence's
	// "mana value less than or equal to the number of creatures you
	// control" (#3503). It is asked with the game and the CASTER every
	// time the offer is derived, so the cap is whatever the count is at
	// that moment, never a number frozen when the permanent arrived. It
	// takes the Game, so it must be a pure read of it: the caller holds
	// g.mu. Nil means this static has no computed cap; with MaxManaValue
	// also set, both apply. Needs MaxManaValueText (Register panics
	// without it), the words the ability row shows for it.
	MaxManaValueFunc func(g *Game, caster uuid.UUID) int

	// MaxManaValueText words MaxManaValueFunc (and MaxManaValueOfSource) for
	// the ability row: "the number of creatures you control".
	MaxManaValueText string

	// MaxManaValueOfSource is a cap read off the permanent that grants the
	// offer: As Foretold's "with mana value X or less, where X is the
	// number of time counters on this enchantment" (#5929). Asked with the
	// granting source every time the offer is derived, so two As Foretolds
	// each cap by their own counters, and never a number frozen when the
	// permanent arrived. A pure read of the Game (the caller holds g.mu).
	// Nil means no such cap; it applies beside MaxManaValue and
	// MaxManaValueFunc. Needs MaxManaValueText (Register panics without it).
	MaxManaValueOfSource func(g *Game, source *Card) int

	// CommandersYouOwn narrows the offer to commanders the caster owns
	// (Disguise Agent's "Commanders you own have disguise", S10-03). The
	// designation is an attribute of the card (CR 903.3), so a commander
	// is reached in every zone it may be cast from: the command zone,
	// with the commander tax (CR 903.8), and a hand.
	CommandersYouOwn bool

	// PricedAtManaCost is Herigast, Erupting Nullkite's "The emerge
	// cost is equal to its mana cost" (ADR 0135 §4 and PR 6, CR
	// 702.119a): the offer's ManaCost is the mana cost of the spell
	// being cast, read off the face being cast as each offer is
	// derived, so a creature with {X} in its mana cost keeps that {X}
	// in its emerge cost and the caster chooses X as for its mana cost
	// (CR 107.3). Offer.ManaCost must be empty; the derived offer's
	// label gets the price appended. A spell with no mana cost (CR
	// 118.6), or one whose cost does not parse, gets no offer: there is
	// no mana cost for the price to equal.
	PricedAtManaCost bool

	// PricedAtManaValue is Kentaro, the Smiling Cat's "You may pay {X}
	// rather than pay the mana cost for Samurai spells you cast, where X
	// is that spell's mana value": the derived offer's ManaCost is that
	// many generic mana, read off the face being cast as each offer is
	// derived (so the caster chooses nothing and a coloured symbol of the
	// printed cost is not owed). {X} in the printed cost counts as 0
	// (CR 107.3b), and a spell with no mana cost has mana value 0
	// (CR 202.3a). Offer.ManaCost must be empty, and it may not be
	// combined with PricedAtManaCost or LifeEqualToManaValue.
	PricedAtManaValue bool

	// ManaCostReducedBy is Aminatou, Veil Piercer's "its miracle cost is
	// equal to its mana cost reduced by {4}" (CR 118.7): with
	// PricedAtManaCost, the generic mana taken off the spell's mana cost
	// to make the offer's price, never below {0} and never touching a
	// coloured symbol. Zero is no reduction.
	ManaCostReducedBy int

	// ActiveWhen gates the static on a designation of its source: a
	// Room door (CR 709.5, #3174). A locked half has no rules text, so
	// Access Maze and Warped Space offer nothing until their door is
	// unlocked. Zero is always on. effects.Room stamps it.
	ActiveWhen Designation

	// OnceEachTurn is "once each turn, you may pay ..." (Warped Space)
	// and "once during each of your turns" (Access Maze), #3174. The
	// limit belongs to the SOURCE OBJECT: a claim is recorded in
	// TurnTally.GrantedAltCostsClaimed under ObjectTallyKey(source,
	// epoch, offer key) as the spell becomes cast, so two such Rooms
	// give two claims, a Room that left and came back is a new object
	// with a fresh one (CR 400.7), and a cast that fails records
	// nothing. Flushed with the rest of the tally as a turn begins.
	OnceEachTurn bool

	// YourTurnOnly is "during each of your turns" (Access Maze): the
	// offer is made only while its controller is the active player.
	YourTurnOnly bool

	// LifeEqualToManaValue is Access Maze's "by paying life equal to its
	// mana value rather than paying its mana cost" (#3174), Bolas's
	// Citadel's price on a granted offer: the derived offer charges
	// AlternativeCost.Life equal to the mana value of the face being
	// cast, and no mana. {X} counts as 0 (CR 107.3b: the spell is cast
	// without paying its mana cost), and a spell with no mana cost (CR
	// 118.6) has mana value 0, so it costs no life. Offer.ManaCost, Life
	// and Energy must be empty.
	LifeEqualToManaValue bool

	// EveryPlayer is a static that makes the offer to EVERY player's
	// casts, not only to its controller's (Weftwalking: "the first spell
	// each player casts during each of their turns may be cast without
	// paying its mana cost"). The source's controller is not "you" in the
	// text; the caster is whoever is casting.
	EveryPlayer bool

	// FirstSpellOnOwnTurn is "the first spell [the caster] casts during
	// each of their turns": the offer is made only while the caster is the
	// active player and has cast no spell yet this turn
	// (Game.SpellsCastThisTurn), read live each time the offer is derived.
	// A spell that is countered still was cast, so it spends the chance;
	// a copy is not cast and does not.
	FirstSpellOnOwnTurn bool
}

// gatedOn reports whether this static is switched on for `src` right
// now and still has its once-each-turn claim for `caster`: the door
// gate, the "your turn" clause and the per-object limit. Caller must
// hold g.mu.
func (gr GrantedAlternativeCost) gatedOn(g *Game, caster uuid.UUID, src *Card) bool {
	if gr.ActiveWhen.IsGate() && !gr.ActiveWhen.Active(*src) {
		return false
	}
	if gr.YourTurnOnly && !g.IsActiveTeamPlayerLocked(caster) {
		return false
	}
	if gr.FirstSpellOnOwnTurn && (!g.IsActiveTeamPlayerLocked(caster) || g.SpellsCastThisTurn[caster].Total > 0) {
		return false
	}
	return !gr.OnceEachTurn || g.TurnTally.GrantedAltCostsClaimed[gr.claimKey(src)] == 0
}

// claimKey is the TurnTally.GrantedAltCostsClaimed key of this
// static's claim on `src`, the object it is printed on.
func (gr GrantedAlternativeCost) claimKey(src *Card) string {
	return ObjectTallyKey(src.InstanceID, src.ObjectEpoch, gr.Offer.Key)
}

// noteGrantedOfferClaimedLocked records a once-each-turn granted offer
// as used, as the spell paid with it becomes cast (#3174). A no-op for
// an offer with no such limit. Caller must hold g.mu in write mode.
func (g *Game) noteGrantedOfferClaimedLocked(alt *AlternativeCost) {
	if alt == nil || alt.onceEachTurnKey == "" {
		return
	}
	if g.TurnTally.GrantedAltCostsClaimed == nil {
		g.TurnTally.GrantedAltCostsClaimed = map[string]int{}
	}
	g.TurnTally.GrantedAltCostsClaimed[alt.onceEachTurnKey]++
}

// lifeEqualToManaValue is the life a LifeEqualToManaValue offer charges
// for `card`, and whether it can be priced at all. A spell with {X} in
// its cost is cast for this offer without paying its mana cost, so X is
// 0 (CR 107.3b) and the mana value is the rest of the cost. A spell with
// no mana cost (CR 118.6, Ancestral Vision) may be cast through an
// alternative cost, and its mana value is 0 (CR 202.3), so it costs no
// life. A cost the engine cannot read gets no offer.
func lifeEqualToManaValue(card Card) (int, bool) {
	if HasNoManaCost(card) {
		return 0, true
	}
	if card.ManaCost == "" {
		return 0, false
	}
	pc, err := ParseCost(card.ManaCost)
	if err != nil {
		return 0, false
	}
	return pc.ManaValueWithX(0), true
}

// covers reports whether this static's offer reaches a cast of `card`
// by `caster`. The one reader of both caps, so the cast gate, the
// bot's move list and the view's picker, which all derive their offers
// through grantedAlternativeCostsLocked, cannot disagree about a
// computed one.
//
// Caller must hold g.mu.
func (gr GrantedAlternativeCost) covers(g *Game, caster uuid.UUID, card Card) bool {
	if !gr.Spells.Matches(card) {
		return false
	}
	if gr.CommandersYouOwn && (!card.CommanderForEffect() || card.Owner != caster) {
		return false
	}
	// "a spell you cast that you don't own" (Grenzo, Crooked Jailer, S7-05):
	// the pure-data Matches cannot see the caster, so the holder clause is
	// read here, the caster standing in for the permission's holder.
	if gr.Spells.NotOwnedByHolder && card.Owner == caster {
		return false
	}
	if len(gr.SpellsAnyOf) > 0 {
		reached := false
		for _, f := range gr.SpellsAnyOf {
			if f.Matches(card) {
				reached = true
				break
			}
		}
		if !reached {
			return false
		}
	}
	if gr.MaxManaValue != nil && card.ManaValue() > *gr.MaxManaValue {
		return false
	}
	if gr.MinManaValue != nil && card.ManaValue() < *gr.MinManaValue {
		return false
	}
	return gr.MaxManaValueFunc == nil || card.ManaValue() <= gr.MaxManaValueFunc(g, caster)
}

// reaches reports whether this static covers a cast out of `zone`.
func (gr GrantedAlternativeCost) reaches(zone ZoneKind) bool {
	if len(gr.Zones) == 0 {
		return true
	}
	for _, z := range gr.Zones {
		if z == zone {
			return true
		}
	}
	return false
}

// CatalogGrantedAlternativeCosts returns the granted-alternative-cost
// statics a battlefield permanent with the given catalog ABILITY key
// has. Installed at init to read CardDef.GrantedAlternativeCosts; a
// game-package test may stub it. Nil, or a nil return, means none.
var CatalogGrantedAlternativeCosts func(abilityKey string) []GrantedAlternativeCost

// grantedAlternativeCostsLocked derives the offers the permanents
// `playerID` controls grant to a cast of `card` out of `zone`: one per
// key, each a fresh copy with Granted set and its label suffixed with
// the source's name. Two sources granting the same key give one offer,
// labelled after the first in battlefield order.
//
// CatalogAbilityKey rather than CatalogKey, for the reason
// standingCastPermissionsLocked gives: these are static abilities, and
// a Jodah that has lost its abilities (Humility) grants nothing.
//
// A land gets none: a land is not a spell, and has no mana cost to
// replace (CR 305.1). Not filtered by claimability or payability:
// CastOffersForLocked and the announce path apply those gates.
//
// Caller must hold g.mu.
func (g *Game) grantedAlternativeCostsLocked(playerID uuid.UUID, card Card, zone ZoneKind) []*AlternativeCost {
	if playerID == uuid.Nil || card.IsLand() {
		return nil
	}
	// #2709: a standing "the next <kind> spell you cast this turn can be
	// cast without paying its mana cost" promise (Apex Observatory) is
	// the same offer, held on the player rather than on a permanent.
	out := g.nextSpellFreeOffersLocked(playerID, card, zone)
	if CatalogGrantedAlternativeCosts == nil || g.Battlefield == nil {
		return out
	}
	var seen map[string]bool
	// The battlefield's sources, then the emblems' (CR 114.3: an emblem's
	// static functions in the command zone, and its owner is "you", CR
	// 114.2; Tamiyo, Field Researcher's emblem).
	type offerSource struct {
		src *Card
		key string
		// self marks the card being cast, for an offer one of its own
		// perpetual grants makes (S8-02, perpetual_self_costs.go).
		self bool
		// statics is what key grants, read once.
		statics []GrantedAlternativeCost
	}
	// #10299: only a source that grants something is kept. The view asks
	// this once per card it stamps, and listing every permanent each time
	// was most of the call; a source with no statics offered nothing.
	var sources []offerSource
	keep := func(src *Card, key string) {
		if key == "" {
			return
		}
		if statics := CatalogGrantedAlternativeCosts(key); len(statics) > 0 {
			sources = append(sources, offerSource{src: src, key: key, statics: statics})
		}
	}
	otherHand := zone == ZoneHand && !FromOwnHand(playerID, card.Owner, zone)
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		keep(src, catalogAbilityKeyOf(src))
	}
	g.forEachEmblemLocked(func(src *Card) bool {
		keep(src, catalogKeyOf(src))
		return true
	})
	// Then the face-up planar cards' (CR 901.7: a face-up plane's static
	// functions from the command zone, and its controller is the planar
	// controller, CR 901.6; The Caldaia's "Creature spells you cast from
	// your hand have blitz {3}", S82 gap7 f004).
	if g.PlanarFaceUp != nil {
		for i := range g.PlanarFaceUp.Cards {
			src := &g.PlanarFaceUp.Cards[i]
			keep(src, catalogKeyOf(src))
		}
	}
	// S8-02: last, the offers the card's own perpetual grants make to
	// itself ("It perpetually gains 'You may pay {0} rather than pay this
	// spell's mana cost'"), whoever casts it and from wherever.
	// The copy is made only for a card that has such a grant (#3615):
	// declared unconditionally, it moved to the heap on every call.
	if keys := perpetualSelfGrantKeys(&card); len(keys) > 0 {
		self := card
		for _, key := range keys {
			sources = append(sources, offerSource{src: &self, key: key, self: true})
		}
	}
	for _, os := range sources {
		src, key := os.src, os.key
		statics := os.statics
		if os.self {
			statics = selfAlternativeCostsOf(key)
		}
		for _, gr := range statics {
			// A static offers its controller's casts, unless it says it
			// offers every player's (Weftwalking).
			if !os.self && src.Controller != playerID && !gr.EveryPlayer {
				continue
			}
			// Rooftop Storm's "Zombie creature spells" is a word of the
			// source's text (CR 612.2, #4005).
			gr.Spells = gr.Spells.ThroughTextOf(src)
			// And each filter of a union (Bobby, Another Dwarf's "Dwarf
			// creature cards", S82 seam S9-16), on a copy of the slice.
			if len(gr.SpellsAnyOf) > 0 {
				anyOf := make([]PermissionFilter, len(gr.SpellsAnyOf))
				for i, f := range gr.SpellsAnyOf {
					anyOf[i] = f.ThroughTextOf(src)
				}
				gr.SpellsAnyOf = anyOf
			}
			if gr.Offer.Key == "" || !gr.reaches(zone) || (otherHand && len(gr.Zones) > 0) || !gr.covers(g, playerID, card) || seen[gr.Offer.Key] {
				continue
			}
			if gr.MaxManaValueOfSource != nil && card.ManaValue() > gr.MaxManaValueOfSource(g, src) {
				continue
			}
			// #3174: a door, a turn and a once-each-turn claim. Asked
			// before the key is marked seen, so a second source whose
			// claim is unspent still makes the offer when the first's is
			// spent.
			if !gr.gatedOn(g, playerID, src) {
				continue
			}
			if gr.PricedAtManaCost && !pricedAtManaCostOK(card) {
				continue
			}
			mvPrice, mvOK := "", true
			if gr.PricedAtManaValue {
				mvPrice, mvOK = WaterbendManaValueCost(card), true
				if _, ok := lifeEqualToManaValue(card); !ok {
					mvOK = false
				}
			}
			if !mvOK {
				continue
			}
			life, lifeOK := 0, true
			if gr.LifeEqualToManaValue {
				life, lifeOK = lifeEqualToManaValue(card)
			}
			if !lifeOK {
				continue
			}
			if seen == nil {
				seen = make(map[string]bool, 2)
			}
			seen[gr.Offer.Key] = true
			offer := gr.Offer
			offer.Granted = true
			if offer.Label == "" {
				offer.Label = offer.Key
			}
			if gr.PricedAtManaCost {
				// ADR 0135 PR 6: the price is the spell's own mana cost,
				// shown in the label ("Emerge {4}{G}{G}").
				offer.ManaCost = card.ManaCost
				if gr.ManaCostReducedBy > 0 {
					if pc, err := ParseCost(card.ManaCost); err == nil {
						offer.ManaCost = reduceGeneric(pc, gr.ManaCostReducedBy).String()
					}
				}
				offer.Label += " " + offer.ManaCost
			}
			if gr.PricedAtManaValue {
				offer.ManaCost = mvPrice
				offer.Label += " " + mvPrice
			}
			if gr.LifeEqualToManaValue {
				// #3174: Bolas's Citadel's price (CastPermission.
				// AlternativeCostFor), read off the face being cast.
				offer.ManaCost = ""
				offer.Life = life
				offer.Label += fmt.Sprintf(" (%d life)", offer.Life)
			}
			if gr.OnceEachTurn {
				offer.onceEachTurnKey = gr.claimKey(src)
			}
			if src.Name != "" && !os.self {
				offer.Label += " (" + src.Name + ")"
			}
			out = append(out, &offer)
		}
	}
	return out
}

// GrantedAltCostWarp is the key of "cards in your hand have warp {cost}"
// (Tannuk, Steadfast Second; CR 702.185a): a granted offer that, unlike
// every other granted key, carries the warp exile clause, which the entry
// hook (queueAltCostEntryTriggerLocked) reads off the key because the
// card prints no row of its own. An on-disk identity: never renamed,
// never reused.
const GrantedAltCostWarp = "granted-warp"

// GrantedAltCostEvoke is the key of "<spells> you cast gain evoke {cost}
// as you cast them" (Ashling, the Limitless; CR 702.74a, #5428): a
// granted offer that carries evoke's "When this permanent enters, if its
// evoke cost was paid, its controller sacrifices it". Like granted warp,
// the entry hook (queueAltCostEntryTriggerLocked) reads the clause off
// the key, because the card prints no row for it and the permanent that
// granted it may be gone by the time the spell resolves (CR 610.5). An
// on-disk identity: never renamed, never reused.
const GrantedAltCostEvoke = "granted-evoke"

// GrantedAltCostBlitz is the key of "Each creature spell you cast with
// mana value 4 or greater has blitz. The blitz cost is equal to its mana
// cost." (Henzie "Toolbox" Torre; CR 702.152a, #5667): a granted offer
// that carries blitz's haste, "When this creature dies, draw a card." and
// sacrifice at the beginning of the next end step. Like granted warp and
// granted evoke, the entry hook (queueAltCostEntryTriggerLocked) reads
// the clause off the key, because the card prints no row for it and the
// permanent that granted it may be gone by the time the spell resolves:
// CR 702.152a asks only whether "this spell's blitz cost was paid". An
// on-disk identity: never renamed, never reused.
const GrantedAltCostBlitz = "granted-blitz"

// GrantedAltCostBlitzFixed is the key of a granted blitz with a printed
// cost of its own: "Creature spells you cast from your hand have blitz
// {3}" (The Caldaia, S82 gap7 f004, #6479). It carries what
// GrantedAltCostBlitz carries (haste, "When this creature dies, draw a
// card." and the end-step sacrifice, CR 702.152a), read off the key the
// same way. Its own key, so a spell that both it and a mana-cost blitz
// (Henzie) reach is offered both prices (CR 702.152b), and its ability
// row reads as printed. An on-disk identity: never renamed, never
// reused.
const GrantedAltCostBlitzFixed = "granted-blitz-fixed"

// GrantedAltCostSpectacle is the key of a granted spectacle: "cards in
// your hand have spectacle. Their spectacle cost is equal to their mana
// cost minus {2}" (Falko, Showoff Pilot, S82 seam S8-09, #6479; CR
// 702.137a). Spectacle adds nothing on resolution, so the key carries no
// clause; the offer's Condition holds "if an opponent lost life this turn".
// Its own key so its ability row reads as printed and a "cast for its
// spectacle cost" trigger can tell it from the printed "spectacle". An
// on-disk identity: never renamed, never reused.
const GrantedAltCostSpectacle = "granted-spectacle"

// GrantedAltCostDisguiseAtManaCost is the key of "Commanders you own have
// disguise. Their disguise cost is equal to their mana cost." (Disguise
// Agent, S82 GAP10 seam S10-03; CR 702.168a): a granted offer that casts
// the card face down for {3} as a FaceDownDisguisedGranted 2/2 with ward
// {2}, which turns face up for the card's mana cost (TurnFaceUpOffers).
// The one granted offer that casts face down. An on-disk identity: never
// renamed, never reused.
const GrantedAltCostDisguiseAtManaCost = "granted-disguise-at-mana-cost"

// GrantedAltCostNextFree is the key of the free offer a live
// NextSpellPromise.WithoutPayingManaCost makes (#2709). An on-disk
// identity, like every granted key: never renamed, never reused.
const GrantedAltCostNextFree = "granted-next-spell-free"

// GrantedAltCostNextLife is the key of the life offer a live
// NextSpellPromise.PayLifeEqualToManaValue makes (Marshland Bloodcaster). An
// on-disk identity, like every granted key: never renamed, never reused.
const GrantedAltCostNextLife = "granted-next-spell-life"

// nextSpellFreeOffersLocked is the one offer `playerID`'s live
// "without paying its mana cost" promises make to a cast of `card`: at
// most one, however many such promises match, since they are the same
// offer. Its label is the first matching promise's text.
//
// Caller must hold g.mu.
func (g *Game) nextSpellFreeOffersLocked(playerID uuid.UUID, card Card, zone ZoneKind) []*AlternativeCost {
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil
	}
	for _, s := range p.Statics {
		np := s.NextSpell
		if np.PayLifeEqualToManaValue && g.livePromise(s) && np.Matches(card) {
			if life, ok := lifeEqualToManaValue(card); ok {
				label := fmt.Sprintf("Pay life equal to its mana value rather than pay its mana cost (%d life)", life)
				if s.Label != "" {
					label += " (" + s.Label + ")"
				}
				return []*AlternativeCost{{Key: GrantedAltCostNextLife, Label: label, Granted: true, Life: life}}
			}
		}
		if !np.WithoutPayingManaCost || !g.livePromise(s) || !np.Matches(card) {
			continue
		}
		if np.FromHandOnly && !FromOwnHand(playerID, card.Owner, zone) {
			continue
		}
		label := "Cast it without paying its mana cost"
		if s.Label != "" {
			label += " (" + s.Label + ")"
		}
		return []*AlternativeCost{{Key: GrantedAltCostNextFree, Label: label, Granted: true}}
	}
	return nil
}

// pricedAtManaCostOK reports whether `card` has a mana cost a
// PricedAtManaCost offer can equal: one printed (CR 118.6: an object
// with no mana cost has none to pay) and parseable as a single cost.
func pricedAtManaCostOK(card Card) bool {
	if HasNoManaCost(card) || card.ManaCost == "" {
		return false
	}
	_, err := ParseCost(card.ManaCost)
	return err == nil
}

// grantedAlternativeCostByKeyLocked is the claim half: the granted
// offer named `key` for this cast, or nil.
//
// Caller must hold g.mu.
func (g *Game) grantedAlternativeCostByKeyLocked(playerID uuid.UUID, card Card, zone ZoneKind, key string) *AlternativeCost {
	if key == "" {
		return nil
	}
	for _, ac := range g.grantedAlternativeCostsLocked(playerID, card, zone) {
		if ac.Key == key {
			return ac
		}
	}
	return nil
}

// grantedOfferClaimableLocked is validateCastPathLocked's rule for a
// granted offer (CR 118.9a: "Only one alternative cost can be applied
// to any one spell as it's being cast"; CR 601.2b: "A player can't
// apply two alternative methods of casting or two alternative costs to
// a single spell"). A granted offer replaces the MANA COST, so it may
// be claimed exactly where the printed mana cost may be paid:
//
//   - a claim of nothing is allowed out of this zone under this
//     permission, so a flashback card in a graveyard (rule 3), a card
//     Snapcaster gave flashback to and the top of the library under
//     Bolas's Citadel (rule 4) get no granted offer; and
//   - the permission charges no price of its own: no flat Cost
//     (cascade, discover, airbend, a Siege) and no claimable offer.
//     Such a cast is already alternatively costed.
//
// An impulse-exiled card, a Gravecrawler, a Future Sight top card, a
// hand card and a commander pay their printed cost, so they get the
// offer; a commander still pays the tax on top (CR 118.9d, 903.8).
//
// The permission is judged as the cast would use it: narrowed by
// ForClaim, so a live miracle grant over a hand card (which opens one
// claim and nothing else) does not keep the card from paying Jodah's
// price at sorcery speed.
//
// Caller must hold g.mu.
func (g *Game) grantedOfferClaimableLocked(card Card, zone ZoneKind, alt *AlternativeCost, grant *CastPermission) error {
	// A granted miracle ("Nonland cards in your hand have miracle {0}",
	// Molecule Man) is the printed miracle's shape (#1665): the offer is
	// the PRICE, claimable only under a live hand permission naming its
	// key, which is the revealed trigger's resolution. The permission is
	// the reason the claim is legal, so it is not the "already priced"
	// permission the rule below refuses.
	if alt.RequiresGrant {
		if zone != ZoneHand || grant == nil || grant.AltCostKey != alt.Key {
			return ErrAltCostNotGranted
		}
		return nil
	}
	under := grant.ForClaim(alt)
	// #9064: under "you may cast it" the mana cost is paid by claiming the
	// permission's own offer, so that is the claim to ask about.
	var manaCost *AlternativeCost
	if under.atPrintedCost() {
		manaCost = under.AlternativeCostFor(card)
	}
	if err := g.validateCastPathLocked(card, zone, manaCost, under); err != nil {
		return err
	}
	if under != nil && !under.atPrintedCost() {
		return ErrCastCostRequired
	}
	return nil
}

// duplicatesListedPrice reports whether a granted offer only repeats a
// price already in `listed` (ADR 0118 call 3): the same mana cost as
// the printed cost (the nil entry — Sliver Queen under Fist of Suns),
// or as an offer whose only component is mana (a Bringer's own
// {W}{U}{B}{R}{G}). Two identical rows would only ask the caster to
// choose between equals.
//
// A card with no mana cost (CR 118.6, Ancestral Vision) has no printed
// price to repeat, so Omniscience's free offer is never dropped for it.
func duplicatesListedPrice(card Card, listed []*AlternativeCost, granted *AlternativeCost) bool {
	// ADR 0129 §5: an offer that charges more than mana is never a
	// repeat. Primal Prayers' "pay {E}" has no mana at all, and an
	// Ornithopter's printed {0} is not the same price.
	if !granted.onlyMana() {
		return false
	}
	for _, ac := range listed {
		if ac == nil {
			if !HasNoManaCost(card) && sameManaPrice(card.ManaCost, granted.ManaCost) {
				return true
			}
			continue
		}
		if ac.onlyMana() && sameManaPrice(ac.ManaCost, granted.ManaCost) {
			return true
		}
	}
	return false
}

// onlyMana reports whether this offer's whole price is its mana cost:
// no condition, no life, no card to pitch, return, exile or sacrifice,
// no counters to remove (#5390), and no rider that changes the spell (a
// target rewrite, a face, an entry clause, an exile on leaving the
// stack).
func (a *AlternativeCost) onlyMana() bool {
	return a != nil && a.Condition == nil && a.Life == 0 && a.Energy == 0 && !a.AsThoughFlash && a.XCeiling == 0 && !a.PaysCards() && a.RemoveCounters == nil &&
		a.Targets == nil && !a.ClearsTargets && !a.SacrificeOnEntry &&
		!a.ExileOnLeavingStack && !a.WarpExile && !a.Dash && !a.Blitz && !a.Sneak && a.EntersWithCounterName == "" &&
		a.FaceDown == nil && !a.RequiresGrant && a.CastsFace == 0
}

// sameManaPrice reports whether two cost strings ask for the same mana,
// symbol for symbol in any order. An unparseable string matches
// nothing.
func sameManaPrice(a, b string) bool {
	pa, err := ParseCost(a)
	if err != nil {
		return false
	}
	pb, err := ParseCost(b)
	if err != nil {
		return false
	}
	if pa.Generic != pb.Generic || pa.XSlots != pb.XSlots || len(pa.Required) != len(pb.Required) {
		return false
	}
	sa, sb := requirementSymbols(pa), requirementSymbols(pb)
	for i := range sa {
		if sa[i] != sb[i] {
			return false
		}
	}
	return true
}

// requirementSymbols is a parsed cost's coloured symbols, sorted.
func requirementSymbols(c ParsedCost) []string {
	out := make([]string, len(c.Required))
	for i, r := range c.Required {
		out[i] = r.String()
	}
	sort.Strings(out)
	return out
}

// SpellCastForWarpForEffect reports whether the spell `cardID` on the stack
// was cast for its warp cost (CR 702.185): its printed warp, or a warp a
// static gave it (GrantedAltCostWarp, Tannuk, Steadfast Second). "When you
// cast a spell for its warp cost" (Cantor of the Refrain, S8-30, #6479)
// reads it from EventCast.CardID, the stack item's ID for a spell. False for
// an item not on the stack. Caller must hold g.mu.
func (g *Game) SpellCastForWarpForEffect(cardID uuid.UUID) bool {
	item := g.StackMeta[cardID]
	if item == nil || item.AltCost == "" {
		return false
	}
	if item.AltCost == GrantedAltCostWarp {
		return true
	}
	c, ok := g.stackCardLocked(cardID)
	if !ok {
		return false
	}
	alt := AlternativeCostByKey(CatalogKey(*c), item.AltCost)
	return alt != nil && alt.WarpExile
}
