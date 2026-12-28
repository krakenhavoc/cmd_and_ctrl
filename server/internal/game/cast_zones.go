package game

import "github.com/google/uuid"

// cast_zones.go — S29: which zone a card may be cast FROM.
//
// Until this file, the answer was a hard-coded whitelist inside
// castSourceZoneLocked: hand, the command zone, and (since S21
// sub-PR 6) exile-with-a-live-impulse-grant. Everything else was
// ErrZoneNotFound, which is why flashback and escape had no path at
// all — the graveyard was not a castable zone for any card, ever.
//
// CR 601.2 casts a spell from wherever the effect that allows it
// says, and the permission is nearly always a property of the CARD:
// "you may cast this card from your graveyard" is printed on
// Gravecrawler, and flashback (CR 702.34a) is the same permission
// with a price attached. So the whitelist becomes a per-card
// declaration — CastableZones — defaulting to hand for the ~99% of
// cards that print nothing.
//
// Two zones stay special and are NOT card properties:
//
//   - The COMMAND zone. CR 903.4 lets a player cast their commander
//     from there regardless of what the card says; the permission
//     belongs to the format, not the card.
//   - EXILE. Impulse exile, airbend, warp and cascade grant
//     permission to one INSTANCE rather than to every copy of the
//     card, so they ride a granted CastPermission (cast_permission.go,
//     ADR 0066). Foretell (CR 702.143) and suspend (CR 702.62a) are
//     the same kind of permission and shipped as one on #658 / #659;
//     madness (CR 702.35a) will be a third.
//
//     A card may not declare ZoneExile for any of THOSE. S29 allowed it
//     "for the shape suspend and foretell will use" and #659 retired
//     it, because it is not that shape and could not be: a card-level
//     declaration opens exile for every copy of the card, at any time,
//     however the copy got there, so a Path to Exile'd Rift Bolt would
//     be castable.
//
//     The one exception (ADR 0066, 2026-11-05) is a card whose OWN
//     printed text says "You may cast this card from exile" (Khan,
//     Vengeful Heart): for it, every face-up copy in exile, however it
//     got there, is exactly what the text says. effects.Register admits
//     the declaration only for a card that sets Spec.CastsItselfFromExile,
//     and the engine reads it as a permission derived for the card's
//     owner while it is face up (cast_from_exile_own_text.go).
//
//   - THE LIBRARY (S42, CR 401.5). Bolas's Citadel and the Future
//     Sight family open the top card of a library, which is a
//     POSITION rather than a card: no oracle ID can declare it,
//     because the card on top changes every draw. Those are standing
//     CastPermissions derived from the battlefield, and a library is
//     deliberately not declarable in CastableZones.
//
// The PRICE of a non-hand cast is not modelled here. It rides
// AlternativeCost.FromZone, which binds an offer to one zone:
// flashback is an alternative cost claimable only from the
// graveyard, and the two halves compose without either knowing
// about the other.

// CatalogCastableZones is the catalog hook the effects package wires
// at init, mirroring CatalogAlternativeCosts and friends. Nil, or a
// nil return, means the card is castable from hand only — which is
// nearly every card.
var CatalogCastableZones func(oracleID string) []ZoneKind

// ConditionalCastZone is a zone a card opens for itself only while a
// condition holds — "Max speed — You may cast this card from your
// graveyard" (Lightwheel Enhancements, ADR 0138 and the 2026-10-13
// amendment to ADR 0066).
//
// The condition is asked of the card's OWNER, because a card's own text
// opens its owner's zone and nobody else's, with the game and the card
// being cast (the face already materialised, as for CastCondition). It
// must be PURE: it reads the game it is handed and captures nothing, so
// it survives Clone and undo, and the answer can change from one
// snapshot to the next without anything being rebuilt. It gates ONLY the
// card's own opening of the zone: a permission that opens the same zone
// (Snapcaster Mage's flashback grant, Underworld Breach) still does, at
// any speed, which is the difference from a CastCondition that refuses
// every cast out of the zone.
type ConditionalCastZone struct {
	Zone ZoneKind
	Cond func(g *Game, owner uuid.UUID, card Card) bool
}

// CatalogCastableZonesIf is the catalog hook for Spec.CastableZonesIf,
// wired beside CatalogCastableZones. Nil, or a nil return, is the
// ordinary case: the card declares no conditional zone.
var CatalogCastableZonesIf func(oracleID string) []ConditionalCastZone

// CatalogCastsOnlyFromGraveyard is the catalog hook for
// Spec.CastsOnlyFromGraveyard (Haakon, Stromgald Scourge). Nil is false.
var CatalogCastsOnlyFromGraveyard func(key string) bool

// CatalogCantSpendManaToCast is the catalog hook for
// Spec.CantSpendManaToCast (Hogaak, Arisen Necropolis). Nil is false.
var CatalogCantSpendManaToCast func(key string) bool

// cantSpendManaToCastLocked is the card's own text, "You can't
// spend mana to cast this spell." The cost that is left once convoke, delve
// and the other non-mana payments have taken their share must be empty, or
// the cast is refused with ErrCantSpendMana. An X in the cost is settled at
// its announced value first.
func cantSpendManaToCastLocked(card Card, cost ParsedCost, x int) error {
	if CatalogCantSpendManaToCast == nil || !CatalogCantSpendManaToCast(CatalogKey(card)) {
		return nil
	}
	if cost.SettleX(x).Empty() {
		return nil
	}
	return ErrCantSpendMana
}

// cardOpensZoneLocked is THE predicate for "does this card's own text
// let its owner cast it from `zone` right now": an unconditional
// CastableZones declaration, or a CastableZonesIf entry whose condition
// holds. Hand is always true. `key` is the catalog key the cast path
// resolved (castPathKey), which differs from CatalogKey(card) only for
// a disturbed card.
//
// Every consumer asks this one function: validateCastPathLocked (the
// engine), CardCastableFromAnyFaceLocked (the legal-move enumerator and
// the view), castUsesGrantLocked and the delve ordering. A condition
// therefore cannot hold for the engine and fail for the bot, or the
// reverse (#1171's lesson).
//
// Caller must hold g.mu.
func (g *Game) cardOpensZoneLocked(card Card, key string, zone ZoneKind) bool {
	// Outside the game is opened by a per-instance permission and by
	// nothing a card prints (#3955): a card-level declaration would open
	// the whole of a sideboard to every copy of the card, which is
	// Wish's permission without Wish.
	if zone == ZoneOutside {
		return false
	}
	// A card exiled face down has no characteristics (CR 406.3a, 708.2),
	// so it has no text to open exile with (ADR 0066, 2026-11-05).
	if zone == ZoneExile && card.FaceDown {
		return false
	}
	if !g.cardTextOpensZoneLocked(card, key, zone) {
		return false
	}
	// S82 seam S9-16: a card whose abilities a static removed where it
	// is (Yixlid Jailer's graveyards) has no text to open that zone with
	// (CR 613.1f). The hand needs no text.
	//
	// The copy is taken only where a removal can apply (#3615): the card
	// is a 2.8 KB value whose address leaks through the check's closure,
	// so `&card` moved every call's copy to the heap, a third of a move's
	// allocation in a bot game, for a check that is false at almost every
	// table. zoneAbilitiesRemovedLocked answers false itself on the
	// battlefield and when no removal is declared.
	//
	// #8398: and only for a card whose text would open the zone. A
	// removal can only close a zone the text opens, so asking it of every
	// other card changed no answer, and it was asked of every graveyard
	// and exiled card on every held-card gather of the auto-tapper: at
	// turn 19 of a four-seat aristocrats game, a seventh of the time.
	if zone != ZoneHand && zone != ZoneBattlefield && anyZoneRemovalDeclared() {
		c := card
		if g.zoneAbilitiesRemovedLocked(&c, zone) {
			return false
		}
	}
	return true
}

// cardTextOpensZoneLocked is cardOpensZoneLocked before a static that
// removes the card's abilities where it is (Yixlid Jailer) is asked:
// what the card's text, and its catalog row's conditions, would open.
//
// Caller must hold g.mu.
func (g *Game) cardTextOpensZoneLocked(card Card, key string, zone ZoneKind) bool {
	// #6216: "While you're searching your library, you may cast this card
	// from your library" (Panglacial Wurm, search_cast.go).
	if zone == ZoneLibrary && g.searchCastOpenLocked(card.Owner, card) {
		return true
	}
	// S9-13: "If you see this card while scrying, you may reveal it and
	// cast it" (scrycast, scry_cast.go).
	if zone == ZoneLibrary && g.scryCastOpenLocked(card.Owner, card) {
		return true
	}
	if CardCastableFromZone(key, zone) {
		return true
	}
	if CatalogCastableZonesIf == nil || key == "" {
		return false
	}
	for _, cz := range CatalogCastableZonesIf(key) {
		if cz.Zone == zone && cz.Cond != nil && cz.Cond(g, card.Owner, card) {
			return true
		}
	}
	return false
}

// defaultCastableZones is what a card that declares nothing gets:
// its owner's hand, and nowhere else (CR 601.2).
var defaultCastableZones = []ZoneKind{ZoneHand}

// CastableZonesFor returns the zones a card declares itself castable
// from. Never empty — a card that declares nothing is castable from
// hand, and a card that declares something does NOT thereby give up
// its hand: flashback adds the graveyard, it does not remove the
// ordinary cast.
func CastableZonesFor(oracleID string) []ZoneKind {
	if CatalogCastableZones == nil || oracleID == "" {
		return defaultCastableZones
	}
	declared := CatalogCastableZones(oracleID)
	if len(declared) == 0 {
		return defaultCastableZones
	}
	out := make([]ZoneKind, 0, len(declared))
	out = append(out, ZoneHand)
	for _, z := range declared {
		if z == ZoneHand {
			continue
		}
		out = append(out, z)
	}
	return out
}

// CardCastableFromZone reports whether the card's own text allows a
// cast out of `zone` UNCONDITIONALLY. Hand is always true. A zone that is
// open only while a condition holds (Spec.CastableZonesIf) is not
// answered here, because the answer needs a game; use
// Game.CardCastableFromAnyFaceLocked, which asks both halves. The command zone and
// exile answer false unless the card says so — their permissions
// come from the format and from per-instance grants respectively,
// and the cast path checks those separately.
func CardCastableFromZone(oracleID string, zone ZoneKind) bool {
	for _, z := range CastableZonesFor(oracleID) {
		if z == zone {
			return true
		}
	}
	return false
}

// CardCastableFromAnyFace is CardCastableFromZone asked of EVERY face
// a cast of this card may choose, rather than of the half the pile
// happens to be showing.
//
// One question per face, because an MDFC's halves are SEPARATE
// catalog entries (ADR 0034's "<oracle_id>#N") and only the back may
// print flashback: a card whose back face opens the graveyard has a
// front face whose entry declares nothing, so face 0's answer is "no"
// about a card whose own text says yes.
//
// THE ONE PREDICATE, read by the legal-move enumerator (legal/cast.go)
// and by the view (protocol.stampLegalTargets) rather than each
// spelling the walk out — #1171, where the enumerator asked every face
// and the view asked face 0. The two disagreeing is silent by
// construction: the enumerator offers a bot a cast, the view stamps
// the card with no `castable_here`, no price list and no target
// clause, and the zone browser draws no button behind a cast
// CastSpell would have accepted.
//
// CastableFaces rather than CastableFacesUnder, because both callers
// ask this only when NO permission covers the card. A grant opens its
// zone itself and names its own faces (validateCastPathLocked rule 4,
// faceForCastLocked), so it is a different question with a different
// answer and neither caller reaches here holding one.
//
// A method on the game since the 2026-10-13 amendment to ADR 0066: a
// zone a card opens only while a condition holds (Lightwheel
// Enhancements at max speed) needs the game to be answered, so the
// enumerator and the view pass theirs rather than each asking the
// unconditional table. Caller must hold g.mu.
func (g *Game) CardCastableFromAnyFaceLocked(c Card, zone ZoneKind) bool {
	// The single-faced fast path, which is ~33,000 of the oracle IDs
	// in the game and every card in a typical graveyard: one catalog
	// key, no face walk and no slice.
	if len(c.Faces) < 2 {
		return g.cardOpensZoneLocked(c, CatalogKey(c), zone)
	}
	for _, face := range c.CastableFaces() {
		// Materialised onto a COPY, exactly as CastSpell and the
		// enumerator do it, so CatalogKey reads the chosen half
		// without this function learning how a face becomes a key.
		probe := c
		probe.SetFace(face)
		if g.cardOpensZoneLocked(probe, CatalogKey(probe), zone) {
			return true
		}
		// ADR 0103, CR 702.127a: an aftermath half opens its owner's
		// graveyard itself, catalogued or not.
		if opens, _ := aftermathZoneRule(probe, zone); opens {
			return true
		}
	}
	return false
}

// castZoneFromWire maps the cast_spell action's `from_zone` string
// onto a ZoneKind. The empty string is hand, which is how every
// pre-S21 client spells "out of my hand" and how the Board's whole
// prompt chain still spells it.
//
// An unrecognised string is a rejection rather than a fall-back to
// hand. The old comment here claimed forward-compatibility as the
// reason for the fall-back, but the fall-back only ever applied to
// values the switch did not list — and casting a card out of the
// wrong zone because the client sent a typo is worse than an error
// toast.
func castZoneFromWire(fromZone string) (ZoneKind, bool) {
	switch fromZone {
	case "", string(ZoneHand):
		return ZoneHand, true
	case string(ZoneCommand):
		return ZoneCommand, true
	case string(ZoneExile):
		return ZoneExile, true
	case string(ZoneGraveyard):
		return ZoneGraveyard, true
	case string(ZoneOutside):
		// ADR 0198's 2026-10-16 amendment (#3955): "cast ... from outside
		// the game". Not a zone (CR 400.11) but the one container a
		// permission can name; castSourceZoneLocked resolves it to the
		// caller's own and only a granted permission opens it.
		return ZoneOutside, true
	case string(ZoneBattlefield):
		// S11-09 (spellmorph, cast_from_battlefield.go): the card under a
		// face-down permanent the caster controls, and only one whose card
		// declares the battlefield a place it is cast from.
		return ZoneBattlefield, true
	case string(ZoneLibrary):
		// S42, CR 401.5. The wire says "library"; the TOP-CARD half of
		// the rule is enforced by the permission (CastPermission.
		// TopOfLibraryOnly), not by the zone name, because "which
		// pile" and "may you" are separate questions everywhere else
		// in this file too.
		return ZoneLibrary, true
	default:
		return "", false
	}
}

// boundElsewhere reports whether the offer is bound to a cast zone that
// `zone` is not (FromZone, OrCommandZone).
func (ac *AlternativeCost) boundElsewhere(zone ZoneKind) bool {
	return ac.FromZone != "" && ac.FromZone != zone && !(ac.OrCommandZone && zone == ZoneCommand)
}

// zoneBoundAlternativeCosts returns the card's alternative costs
// that are claimable only from `zone`. Used by the cast path to
// answer "does casting out of here REQUIRE one of these", and by the
// view layer to decide which offers to show on a card sitting in
// that zone.
func zoneBoundAlternativeCosts(oracleID string, zone ZoneKind) []AlternativeCost {
	var out []AlternativeCost
	for _, ac := range AlternativeCostsFor(oracleID) {
		if ac.FromZone == zone {
			out = append(out, ac)
		}
	}
	return out
}

// AlternativeCostsOfferedFromZone is the view layer's half of the
// same question: everything a caster could claim on a card sitting
// in `zone`.
//
// From hand (and the command zone, which casts a card that is
// otherwise a hand card) that is the unbound offers — overload,
// evoke, cleave. From anywhere else it is exactly the offers bound
// to that zone: a flashback cost is not claimable from hand, and
// overload is not claimable from the graveyard.
func AlternativeCostsOfferedFromZone(oracleID string, zone ZoneKind) []AlternativeCost {
	if zone == ZoneHand || zone == ZoneCommand {
		var out []AlternativeCost
		for _, ac := range AlternativeCostsFor(oracleID) {
			if ac.FromZone == "" || ac.FromZone == ZoneHand {
				out = append(out, ac)
			}
		}
		return out
	}
	return zoneBoundAlternativeCosts(oracleID, zone)
}

// CastOffersForLocked lists every CR 118.9 cost choice `playerID` may
// announce for `card` out of `zone` right now — the ONE answer to
// "which prices is this cast available at", and the list the bot
// enumerator walks (#673).
//
// A nil entry means the printed mana cost. It is present only when
// the cast path allows a cast that claims nothing, which is what
// keeps a Faithless Looting in the graveyard from being offered at
// the {R} in its corner: a zone the card itself prices must be paid
// for (rule 3 of validateCastPathLocked), and so must a zone a
// permission prices (rule 4).
//
// The rest are offers, in announce precedence: the card's own first,
// then the one a granted permission synthesises — the same order
// resolveAlternativeCostLocked judges a claim in. A granted key the card
// also prints is a second instance of that keyword (CR 113.2c, #3938):
// it is listed under GrantedInstanceKey unless it only repeats the
// printed price, so a Deep Analysis flashed back under Past in Flames is
// offered at its printed price under "flashback" and at the grant's
// under "flashback/granted". The offers a battlefield static
// applies to every spell the caster casts (ADR 0118 §3: Jodah,
// Omniscience) come last, and one that only repeats a listed price is
// dropped.
//
// Every entry is filtered through the two gates the announce path
// applies: validateCastPathLocked (is this offer claimable from this
// zone at all) and AlternativeCostPayableLocked (#695 — can its
// condition, CR 119.4's life and CR 601.2b's card component be paid
// right now), which is the same predicate the view's offer stamp
// reads. So a move built on any entry is a move CastSpell accepts,
// which is the enumerator's whole contract — and an EMPTY result is a
// real answer rather than a degenerate one: this card is not castable
// from this zone.
//
// #5081: and through the per-type budget (Muldrotha's one of each
// permanent type) of the permission each entry is paired with
// (CastOfferGrantsForLocked), which CastSpell settles the same way: a
// bestow cast once Muldrotha's enchantment is spent is not an offer,
// on the view's `alternative_costs` any more than in the bot's moves. A
// land is not filtered here; it is played, not cast, and the land
// play's budget is asked where the play is (the enumerator's
// landPlayMove, the view's castable_here).
//
// Each entry points at a freshly copied value, so a caller may hold
// one past the call. Caller must hold g.mu.
//
// Deliberately NOT filtered by timing (CR 307.1). This answers "what
// may this cast claim out of this zone", and "is now the right moment"
// is a separate question CastTimingOpenLocked answers on its own —
// castable_here folds both together, and the exile strip's
// informational cast_prices (#1389) reads this list on purpose while a
// sorcery is between windows, so a caster can still see what a card
// will cost later this turn. #1686 needed the picker to know which
// offer is timing-open RIGHT NOW without losing that; see
// AlternativeCostView.TimingClosed and CastSurfaceView.
// PrintedCostTimingClosed, computed alongside this list rather than
// inside it.
func (g *Game) CastOffersForLocked(playerID uuid.UUID, card Card, zone ZoneKind, grant *CastPermission) []*AlternativeCost {
	grants := g.CastOfferGrantsForLocked(playerID, card, zone, grant)
	if grants == nil {
		return nil
	}
	out := make([]*AlternativeCost, len(grants))
	for i, og := range grants {
		out[i] = og.Offer
	}
	return out
}

// OfferGrant is one entry of CastOfferGrantsForLocked's list: a price a
// cast may claim (Offer, nil for the printed mana cost) and the
// permission that cast is made under (Permission, nil when no
// permission is involved).
type OfferGrant struct {
	Offer      *AlternativeCost
	Permission *CastPermission
}

// CastOfferGrantsForLocked is CastOffersForLocked's list, each offer
// paired with the permission a cast claiming it is made under (#5081):
// the one CastSpell's own lookup (CastPermissionForFaceLocked) hands
// that claim, which is not always `grant`. Green Goblin's granted mayhem
// is cast under Goblin Formula and a graveyard Mulldrifter's evoke under
// Muldrotha beside it, whichever came first, and each is priced, timed
// and held to a per-type budget under its own (the bot enumerator's
// moves and the view's stamps read the pairing for that). The printed
// cost's entry is paired with `grant`, which callers hand in as
// CastPermissionForLocked's (or, per face, CastableFaceGrantsLocked's)
// answer: the permission a cast that claims nothing is made under.
//
// Caller must hold g.mu.
func (g *Game) CastOfferGrantsForLocked(playerID uuid.UUID, card Card, zone ZoneKind, grant *CastPermission) []OfferGrant {
	var out []OfferGrant
	if g.validateCastPathLocked(card, zone, nil, grant) == nil && g.offerTypeLeftLocked(card, zone, nil, grant) {
		out = append(out, OfferGrant{Permission: grant})
	}
	seen := make(map[string]bool, 2)
	add := func(ac *AlternativeCost, under *CastPermission) {
		if ac == nil || ac.Key == "" {
			return
		}
		if seen[ac.Key] {
			// #3938, CR 113.2c: a permission's offer under a key the card
			// prints is a second instance of that keyword, listed under
			// its own claim unless it only repeats the printed price.
			if !ac.FromPermission || !secondInstanceOf(card, ac) {
				return
			}
			ac.Key = GrantedInstanceKey(ac.Key)
			if seen[ac.Key] {
				return
			}
		}
		seen[ac.Key] = true
		if g.validateCastPathLocked(card, zone, ac, under) != nil {
			return
		}
		if !g.AlternativeCostPayableLocked(playerID, card.InstanceID, ac) {
			return
		}
		if !g.offerTypeLeftLocked(card, zone, ac, under) {
			return
		}
		out = append(out, OfferGrant{Offer: ac, Permission: under})
	}
	// #5081: out of a zone a permission opens, an offer is judged under
	// the permission CastSpell's own lookup hands a cast claiming it
	// (CastPermissionForFaceLocked), which may be a second one naming its
	// key or one at the printed cost, rather than `fallback`. A hand's
	// and the command zone's permissions are chosen below as before.
	claimedUnder := func(key string, fallback *CastPermission) *CastPermission {
		if grant == nil || zone == ZoneHand || zone == ZoneCommand {
			return fallback
		}
		if perm := g.CastPermissionForFaceLocked(playerID, card, zone, key, card.ActiveFace); perm != nil {
			return perm
		}
		return fallback
	}
	for _, ac := range AlternativeCostsOfferedFromZone(CatalogKey(card), zone) {
		offer := ac
		add(&offer, claimedUnder(offer.Key, grant))
	}
	// #2167: a permission that opens a zone and charges the PRINTED cost
	// (Muldrotha, an impulse exile) lets the card be cast for any
	// alternative cost it prints instead — Muldrotha's ruling of
	// 2020-11-10, "If it has an alternative cost, you may cast it for that
	// cost instead", which is how a bestow card is cast from the
	// graveyard as an enchantment. The announce path already accepted
	// such a claim (validateCastPathLocked's rule 1 binds only a
	// zone-bound offer); this lists it. A permission with a price of its
	// own ("without paying its mana cost", escape, Bolas's Citadel)
	// lists none: CR 118.9a allows one alternative cost per cast.
	//
	// #4971: when `grant` has a price of its own and a second permission
	// at the printed cost opens the card too (Green Goblin's mayhem beside
	// Muldrotha), the offers are listed under that one, which is the
	// permission CastPermissionForClaimLocked hands a cast claiming them.
	var printed *CastPermission
	if zone != ZoneHand && zone != ZoneCommand {
		printed = grant
		if grant != nil && !grant.atPrintedCost() {
			printed = g.printedCostPermissionForOffersLocked(playerID, card, zone)
		}
		if printed.atPrintedCost() {
			for _, ac := range AlternativeCostsOfferedFromZone(CatalogKey(card), ZoneHand) {
				if ac.FromZone != "" {
					continue
				}
				offer := ac
				add(&offer, printed)
			}
		}
	}
	add(grant.AlternativeCostFor(card), grant)
	// #4680: a granted-sneak permission lets a card that prints sneak be
	// cast out of the zone with its own sneak as well as the granted one
	// ("using their sneak abilities", CR 113.2c), so its own unbound
	// offer is listed under that permission. Looked up by claim, like the
	// miracle below, because the permission handed in may be another.
	if zone != ZoneHand && zone != ZoneCommand {
		if perm := g.CastPermissionForClaimLocked(playerID, card, zone, AltCostKeyGrantedSneak); perm != nil && perm.AltCostKey == AltCostKeyGrantedSneak {
			for _, ac := range AlternativeCostsOfferedFromZone(CatalogKey(card), ZoneHand) {
				if ac.FromZone != "" || !ac.Sneak {
					continue
				}
				offer := ac
				add(&offer, perm)
			}
		}
	}
	// #1729: a second stored permission over the same card, priced
	// under an offer of its own (Court of Locthwain's free cast beside
	// its play permission). Judged under that permission, which is the
	// one CastPermissionForClaimLocked hands a cast claiming it.
	for _, other := range g.otherGrantedOffersLocked(playerID, card, zone, grant) {
		add(other.AlternativeCostFor(card), other)
	}
	// #4685: a live granted-miracle window prices its own cast. Listed
	// here too because the hand permission handed in may be a printed
	// miracle's (Terminus under Molecule Man), and the granting permanent
	// may have left, taking the static's offer below with it.
	if zone == ZoneHand {
		if perm := g.CastPermissionForClaimLocked(playerID, card, zone, AltCostKeyGrantedMiracle); perm != nil && perm.AltCostKey == AltCostKeyGrantedMiracle {
			add(perm.AlternativeCostFor(card), perm)
		}
	}
	// ADR 0118 §3, #2163: the offers the caster's permanents grant to
	// every spell they cast (Jodah's {W}{U}{B}{R}{G}, Omniscience's
	// free cast from hand), last, in announce precedence. One that only
	// repeats a price already listed — the printed cost included — is
	// dropped (ADR 0118 call 3). validateCastPathLocked, inside add,
	// keeps each to where the printed mana cost could be paid (CR
	// 118.9a).
	for _, ac := range g.grantedAlternativeCostsLocked(playerID, card, zone) {
		listed := make([]*AlternativeCost, len(out))
		for i, og := range out {
			listed[i] = og.Offer
		}
		if duplicatesListedPrice(card, listed, ac) {
			continue
		}
		under := grant
		if printed.atPrintedCost() {
			// #4971: claimed under the permission at the printed cost,
			// as CastSpell's lookup hands it, not under a priced one
			// that happens to come first.
			under = printed
		}
		under = claimedUnder(ac.Key, under)
		if ac.RequiresGrant {
			// A granted miracle is claimable only under the hand
			// permission that names ITS key, which is not always the
			// first one the card holds (a printed miracle's, beside it).
			under = g.CastPermissionForClaimLocked(playerID, card, zone, ac.Key)
		}
		add(ac, under)
	}
	return out
}

// secondInstanceOf reports whether `granted`, a permission's offer under
// a key `card` prints, is a second instance of that keyword to offer
// beside the printed one (#3938, CR 113.2c). It is not when the printed
// offer is claimable only under a grant of its key (miracle, CR 702.94a:
// the grant is the right to pay the printed cost, not a second miracle),
// nor when it only repeats the printed price: two flashback abilities at
// one price, or two retrace abilities, are one choice.
func secondInstanceOf(card Card, granted *AlternativeCost) bool {
	printed := AlternativeCostByKey(castOfferKey(card), granted.Key)
	return printed != nil && !printed.RequiresGrant && !sameOfferPrice(printed, granted)
}

// offerTypeLeftLocked reports whether a cast of `card` out of `zone`
// claiming `offer` has a card type left to spend under `under`'s
// per-type budget: PermissionTypeOptionsLocked's verdict without its
// ranking (#5081). Always true for a permission with no budget, a cast
// the card's own text opens, and a land (CastOffersForLocked).
//
// Caller must hold g.mu.
func (g *Game) offerTypeLeftLocked(card Card, zone ZoneKind, offer *AlternativeCost, under *CastPermission) bool {
	if card.IsLand() || under == nil || len(under.PerType) == 0 || !g.castUsesGrantLocked(card, zone, offer) {
		return true
	}
	return len(under.PermissionTypeChoices(spellUnderOffer(card, offer))) > 0
}

// sameOfferPrice reports whether two offers charge the same: the same
// mana, life and energy, and the same card component (none on either,
// or one of the same kind, count and prompt).
func sameOfferPrice(a, b *AlternativeCost) bool {
	if a == nil || b == nil {
		return false
	}
	sa, za, na := a.cardComponent()
	sb, zb, nb := b.cardComponent()
	if (sa == nil) != (sb == nil) || za != zb || na != nb || a.PayLabel != b.PayLabel {
		return false
	}
	if a.CollectsEvidence() != b.CollectsEvidence() ||
		a.CollectsEvidence() && a.CollectEvidence.ManaValueAtLeast != b.CollectEvidence.ManaValueAtLeast {
		return false
	}
	// #6084: an any-number graveyard exile with a card-type floor.
	if (a.ExileAnyFromGraveyard == nil) != (b.ExileAnyFromGraveyard == nil) ||
		a.ExileAnyFromGraveyard != nil && a.ExileAnyFromGraveyard.CardTypesAtLeast != b.ExileAnyFromGraveyard.CardTypesAtLeast {
		return false
	}
	return sameManaPrice(a.ManaCost, b.ManaCost) && a.Life == b.Life && a.Energy == b.Energy &&
		sameCounterRemoval(a.RemoveCounters, b.RemoveCounters)
}

// sameCounterRemoval reports whether two offers' counter components
// (#5390) charge the same: none on either, or the same count, kind and
// clause.
func sameCounterRemoval(a, b *CounterRemovalCost) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.N != b.N || a.Counter != b.Counter || a.Among != b.Among || len(a.Kinds) != len(b.Kinds) || a.Variable != b.Variable || a.All != b.All || a.CountIsX != b.CountIsX || (a.From == nil) != (b.From == nil) {
		return false
	}
	return a.From == nil || a.From.Label == b.From.Label
}

// castUsesGrantLocked reports whether a cast of `card` out of `srcKind`
// under `alt` is made BY the permission it was handed, rather than by
// the card's own text — the question a limited permission (CastsLeft,
// #1729) is spent on. It is validateCastPathLocked's "the permission is
// the REASON this cast is legal": exile is opened by nothing else, and
// a graveyard or a library card that opens the zone itself (a printed
// flashback, Gravecrawler, an aftermath half) does not need one — unless
// the cast claims the permission's own priced offer (alt.FromPermission).
//
// Caller must hold g.mu.
func (g *Game) castUsesGrantLocked(card Card, srcKind ZoneKind, alt *AlternativeCost) bool {
	// #3785: a claim of the price the permission itself synthesised is
	// the permission's cast, whether or not the card also opens its own
	// zone. Emet-Selch's grant over a flashback card is claimed under
	// "granted-cost", a key the card never offers, so its once-each-turn
	// follow-up has to run; the card's own flashback claim is another key
	// and stays the card's own cast.
	if alt != nil && alt.FromPermission {
		return true
	}
	switch srcKind {
	case ZoneHand, ZoneCommand:
		return false
	case ZoneExile:
		// ADR 0066, 2026-11-05: a card whose own text opens exile is
		// not cast BY a permission that also covers it, exactly as a
		// printed flashback is not in a graveyard.
		return !g.cardOpensZoneLocked(card, castPathKey(card, alt), srcKind)
	}
	aftermathOpens, _ := aftermathZoneRule(card, srcKind)
	return !aftermathOpens && !g.cardOpensZoneLocked(card, castPathKey(card, alt), srcKind)
}

// permissionClaimOK is rule 4 of validateCastPathLocked: may a cast that
// `grant` is the only reason for claim `alt` (nil: the printed cost)?
//
// A permission at the printed cost (Yawgmoth's Will, Muldrotha, an
// impulse exile: no AltCostKey, no flat price) opens the zone and names
// no price, so the card may be cast for its mana cost or for any
// alternative cost it prints (Muldrotha's ruling of 2020-11-10).
//
// A permission with a price of its own is that alternative cost, and
// only one alternative cost can be applied to a spell (CR 118.9a). So a
// claimable offer (Green Goblin's mayhem, Underworld Breach's escape,
// Snapcaster's flashback, Bolas's Citadel's life) must be claimed, and
// under its own key; a flat price (airbend's {2}, cascade's {0}, a
// waterbend) charges itself and admits no claim. Without this a card
// that prints another alternative cost (evoke, overload) was castable
// from the zone for that cost instead, which is stronger than printed
// (#4969).
func permissionClaimOK(card Card, alt *AlternativeCost, grant *CastPermission) bool {
	if grant.AltCostKey == "" && !grant.NamesPrice() {
		return true
	}
	// #9064: "you may cast it" under a claim of its own (Mission Briefing):
	// the card's own alternative costs may be paid too. A cast at the mana
	// cost still claims the permission's offer.
	if alt != nil && grant.atPrintedCost() {
		return true
	}
	// #4680: "You may cast creature spells from your graveyard using
	// their sneak abilities" opens the zone to a sneak claim of a
	// creature spell, the card's own sneak or the granted one, and to
	// nothing else.
	if grant.AltCostKey == AltCostKeyGrantedSneak {
		return sneakOnlyClaimOK(card, alt)
	}
	if alt == nil {
		// CR 118.6: a price equal to the mana cost the card doesn't have is
		// one nobody can pay, not a cast at no price.
		return grant.AlternativeCostFor(card) == nil && !(grant.chargesManaCost() && HasNoManaCost(card))
	}
	// A granted instance (#3938) is claimed as "<key>/granted".
	return grant.AltCostKey != "" && AltCostKeyword(alt.Key) == grant.AltCostKey
}

// validateCastPathLocked is the S29 gate, widened by ADR 0066: may
// this player cast this card out of this zone, under the alternative
// cost they claimed?
//
// It runs after the alternative cost is resolved (so `alt` is already
// known to be an offer the card makes or the permission synthesises)
// and after the exile permission check. Four rules, in the order they
// fail most often:
//
//  1. A zone-bound offer may only be claimed from its zone. Claiming
//     flashback on a card in hand is a client bug, and charging the
//     flashback cost for a hand cast would be a real rules error in
//     the player's favour.
//  2. A zone neither the card nor a permission opens is not
//     castable — except hand and the command zone, whose permissions
//     come from CR 601.2 and CR 903.4.
//  3. A zone the CARD declares and prices must be paid for. If
//     Faithless Looting offers a graveyard-bound flashback cost, a
//     graveyard cast that claims nothing would otherwise get the
//     printed {R} — strictly better than the card, which is the one
//     direction a sandbox must never err in. Gravecrawler, whose
//     graveyard permission carries no price, declares no bound cost
//     and so is unaffected.
//  4. A PERMISSION that prices its zone must be paid for too, for
//     exactly the same reason: a card Snapcaster gave flashback to
//     is not castable out of the graveyard for its printed cost, and
//     a card on top of the library under Bolas's Citadel is not
//     castable without the life. A permission whose price is a flat
//     Cost (airbend's {2}, cascade's {0}) names no claimable offer
//     and charges itself. And it is paid for at ITS price only
//     (#4969): see permissionClaimOK.
//
// Rule 3 gives way to a permission at the printed cost (#1987): a
// flashback card under Shaman's Trance or Yawgmoth's Will may be cast
// for its mana cost as well as flashed back.
//
// An offer a battlefield static GRANTS (ADR 0118 §3, Jodah) is judged
// by one rule of its own instead, CR 118.9a's: it may be claimed only
// where the printed mana cost could be paid. See
// grantedOfferClaimableLocked.
//
// Caller must hold g.mu.
func (g *Game) validateCastPathLocked(card Card, srcKind ZoneKind, alt *AlternativeCost, grant *CastPermission) error {
	// #4509: a permission whose filter is about the spell judges the
	// face `card` has materialised (CR 601.3e, 709.3a, 712.11c, 715.3a).
	// One that does not admit it opens nothing for this cast, so every
	// rule below reads the cast as having no permission, and its own
	// price claimed anyway is refused — here, in the gate the view's
	// offer list, the bot enumerator and CastSpell share.
	//
	// #4452: a spell cast face down (morph, megamorph, disguise) is the
	// CR 708.2a 2/2 it is cast as, which is what the filter judges.
	judged := card
	if alt != nil && alt.FaceDown != nil && !card.FaceDown {
		judged.SetFaceDown(alt.FaceDown.Kind)
	}
	// ADR 0141, CR 702.103d: and one cast bestowed is the Aura spell it is
	// cast as, for a caller that lists the offer before stamping the card.
	if alt != nil && alt.Bestow {
		judged.Bestowed = true
	}
	if grant != nil && g.permissionForSpellLocked(grant, judged) == nil {
		if alt != nil && alt.FromPermission {
			return ErrCastZoneNotAllowed
		}
		grant = nil
	}
	if alt != nil && alt.Granted {
		return g.grantedOfferClaimableLocked(card, srcKind, alt, grant)
	}
	// ADR 0107 §4, CR 712.11d: a disturbed card is judged by the zone
	// its FRONT face opens, though the spell is its back face.
	key := castPathKey(card, alt)
	if alt != nil && alt.boundElsewhere(srcKind) {
		return ErrCastZoneNotAllowed
	}
	// #1665, miracle: an offer that needs a permission to be claimed
	// is claimable only under a live one that names its key. Asked of
	// the grant BEFORE any ForClaim narrowing, because this is the
	// question the grant exists to answer.
	if alt != nil && alt.RequiresGrant && (grant == nil || grant.AltCostKey != alt.Key) {
		return ErrAltCostNotGranted
	}
	// #4628, CR 702.187b: mayhem's price is claimable only for a card
	// its owner discarded this turn, whatever else opens the zone.
	if alt != nil && alt.RequiresDiscardedThisTurn && !g.DiscardedThisTurn(card.InstanceID) {
		return ErrCastZoneNotAllowed
	}
	// ADR 0099: a discover or cascade grant caps the mana value of the
	// spell it opens, judged against the face the caller materialised —
	// CastSpell and the enumerator both SetFace before asking — so a
	// modal DFC's expensive back face is refused here, in the one gate
	// the view, the bot and the engine share.
	//
	// #4509: a HAND grant's cap ("you may cast a spell with mana value 2
	// or less from your hand without paying its mana cost") binds only
	// the cast that claims its offer. The card's ordinary cast from hand
	// needs no permission (CR 601.2), so the grant is not what it is
	// cast under (ForClaim).
	capped := grant
	if grant != nil && grant.Zone == ZoneHand && (alt == nil || !alt.FromPermission) {
		capped = nil
	}
	if !spellManaValueWithinCap(card, capped) {
		return ErrSpellManaValueTooHigh
	}
	// ADR 0103, CR 702.127a: an aftermath half casts from a graveyard
	// and from nowhere else — under any permission — and aftermath
	// itself opens the graveyard for that half, and only that half.
	aftermathOpens, err := aftermathZoneRule(card, srcKind)
	if err != nil {
		return err
	}
	opensItself := aftermathOpens || g.cardOpensZoneLocked(card, key, srcKind)
	switch srcKind {
	case ZoneHand, ZoneCommand:
		return nil
	case ZoneExile:
		// A permission is the ONLY way in, and CastSpell has already
		// checked it. #659 retired the card-level ZoneExile declaration
		// as a second door: it covers every copy in exile, at any time,
		// however the copy got there, which is the wrong shape for
		// suspend, for foretell and for every other exile cast this
		// engine has. A card whose own text opens exile (ADR 0066,
		// 2026-11-05) comes in through the same door, as the permission
		// castPermissionLocked derives for its owner.
		if grant == nil {
			return ErrNoPlayPermission
		}
	default:
		if grant == nil && !opensItself {
			return ErrCastZoneNotAllowed
		}
	}
	// Rule 4, and it applies only when the permission is the REASON
	// this cast is legal. A permission must never take away a path the
	// card already prints: Gravecrawler under an Underworld Breach is
	// castable out of the graveyard for free, as it always was, AND
	// for Breach's escape cost, and the caster picks. Demanding the
	// granted price on a card that opens the zone itself would have
	// made a Breach on the table strictly WORSE for its controller,
	// which is the wrong direction twice over.
	if grant != nil && !opensItself {
		if !permissionClaimOK(card, alt, grant) {
			return ErrCastCostRequired
		}
		return nil
	}
	// Rule 4's mirror (#1987): the card's own price must never take away
	// a path a permission opens either. A permission that lets the card
	// be cast out of this zone at its printed cost (Shaman's Trance,
	// Yawgmoth's Will, Muldrotha) lets a flashback card there be cast for
	// its mana cost OR flashed back, and the caster picks; demanding the
	// flashback cost would make the permission worth nothing on the one
	// card that also prints a way out. A permission with a price of its
	// own (Snapcaster's flashback, escape, a flat Cost) is rule 4's and
	// is not this.
	//
	// The permission a card's OWN text derives in exile (ADR 0066,
	// 2026-11-05; Source is the card itself) is not such a permission:
	// it is the card opening the zone, so the card's own price for that
	// zone stands (Boltfire's flashforward, ADR 0066 amendment
	// 2026-12-02). Another effect's permission over the same card still
	// opens the printed cost.
	ownText := grant != nil && srcKind == ZoneExile && grant.Zone == ZoneExile && grant.Source == card.InstanceID
	if grant != nil && !ownText && alt == nil && grant.AltCostKey == "" && !grant.NamesPrice() {
		return nil
	}
	// Rule 3. Reached for a card that opens the zone itself, whether or
	// not a permission also does: the card's own price is still owed.
	if bound := zoneBoundAlternativeCosts(key, srcKind); len(bound) > 0 && alt == nil {
		return ErrCastCostRequired
	}
	return nil
}
