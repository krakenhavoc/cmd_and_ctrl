package legal

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// castParams is the cast_spell wire payload this package emits. Every
// cast is sent strict + auto_tap: the bot pays for what it casts, and
// affordability is decided here so the engine never has to reject.
type castParams struct {
	InstanceID string `json:"instance_id"`
	FromZone   string `json:"from_zone,omitempty"`
	// AlternativeCost is the key the cast claims (CR 118.9) — the
	// offer a granted permission synthesises for a non-hand cast
	// (ADR 0066), since a zone a permission prices cannot be cast
	// from without paying that price.
	AlternativeCost string `json:"alternative_cost,omitempty"`
	// AltCostIDs are the cards paid to the NON-MANA half of the
	// claimed cost (CR 601.2b) — Force of Will's pitched blue card,
	// Daze's Island, escape's N other cards from the graveyard.
	// Exactly CardPaymentCount entries, or none.
	AltCostIDs []string `json:"alt_cost_ids,omitempty"`

	// AltCostOpponent is the opponent an alternative cost's "have an
	// opponent gain N life" gives the life to (#6256, Invigorate),
	// omitted for every offer that names none.
	AltCostOpponent string `json:"alt_cost_opponent,omitempty"`
	// CounterSourceIDs / CounterCounts / CounterKind / CounterKinds pay
	// the claimed offer's "remove N counters from among creatures you
	// control" (#5390) — CastSpellParams' fields of the same names, in
	// activateParams' wire words.
	CounterSourceIDs []string `json:"counter_source_ids,omitempty"`
	CounterCounts    []int    `json:"counter_counts,omitempty"`
	CounterKind      string   `json:"counter_kind,omitempty"`
	CounterKinds     []string `json:"counter_kinds,omitempty"`
	// PhyrexianLife is how many of the cost's Phyrexian symbols the
	// cast pays with 2 life each instead of mana (CR 107.4f, CR
	// 601.2b, #1677) — CastSpellParams.PhyrexianLife. See
	// castPayment for which counts are offered.
	PhyrexianLife int          `json:"phyrexian_life,omitempty"`
	Targets       []targetWire `json:"targets,omitempty"`
	Modes         []int        `json:"modes,omitempty"`
	XValue        int          `json:"x_value,omitempty"`
	DiscardIDs    []string     `json:"discard_ids,omitempty"`
	SacrificeIDs  []string     `json:"sacrifice_ids,omitempty"`
	// OptionalCosts are the optional additional costs this move pays
	// (CR 601.2b, ADR 0073), as positions in the card's OptionalCosts
	// slice, repeated once per payment for a multikicker.
	OptionalCosts []int `json:"optional_costs,omitempty"`
	// CostBranch is the either/or additional cost's branch this move
	// pays (CR 601.2b, ADR 0100 §6) — CastSpellParams.CostBranch. Nil
	// for every card without one.
	CostBranch *int `json:"cost_branch,omitempty"`
	// TeamworkIDs / BlightIDs pay an announced teamwork or blight cost
	// (#1703) — CastSpellParams.TeamworkIDs / BlightIDs.
	TeamworkIDs []string `json:"teamwork_ids,omitempty"`
	BlightIDs   []string `json:"blight_ids,omitempty"`
	// ConspireIDs are the two creatures an announced conspire cost taps
	// (#5688) — CastSpellParams.ConspireIDs, a list apart from the
	// spell's own taps on teamwork_ids.
	ConspireIDs []string `json:"conspire_ids,omitempty"`
	// RevealIDs is the one card a reveal / behold branch shows —
	// CastSpellParams.RevealIDs.
	RevealIDs []string `json:"reveal_ids,omitempty"`
	// BeholdType is the creature type a behold that prints none chooses
	// (#5406) — CastSpellParams.BeholdType.
	BeholdType string `json:"behold_type,omitempty"`
	// ChosenCreatureType is the creature type a spell names as it is
	// cast (#6245) — CastSpellParams.ChosenCreatureType.
	ChosenCreatureType string `json:"chosen_creature_type,omitempty"`
	// ExilePermanentIDs is the permanent a mandatory exile-a-permanent
	// additional cost exiles (#3402) — CastSpellParams.ExilePermanentIDs.
	ExilePermanentIDs []string `json:"exile_permanent_ids,omitempty"`
	// ReturnIDs is the permanent a mandatory return-a-permanent
	// additional cost returns to its owner's hand (#5247) —
	// CastSpellParams.ReturnIDs.
	ReturnIDs []string `json:"return_ids,omitempty"`
	// ExileFromHandIDs are the hand cards a mandatory hand-exile
	// additional cost exiles (#3175, the Marches) —
	// CastSpellParams.ExileFromHandIDs.
	ExileFromHandIDs []string `json:"exile_from_hand_ids,omitempty"`
	// ExileIDs is the graveyard cards a mandatory exile-cards additional
	// cost exiles (#3536) — CastSpellParams.ExileIDs.
	ExileIDs []string `json:"exile_ids,omitempty"`
	// DelveIDs are the graveyard cards exiled to delve (CR 702.66a,
	// ADR 0100 §6) — CastSpellParams.DelveIDs.
	DelveIDs []string `json:"delve_ids,omitempty"`
	// TapIDs are the permanents tapped for convoke or improvise
	// (CR 702.51a, CR 702.126a; #7706, cast_taps.go) —
	// CastSpellParams.TapIDs. Set only on a cast mana alone can't pay.
	TapIDs []string `json:"tap_ids,omitempty"`
	// Distribution is the division of a "divided as you choose"
	// clause (#1563, CR 601.2d), target id → share. The enumerator
	// always announces game.EvenDistribution — the amount split as
	// evenly as possible, the remainder to the earliest targets — so
	// every divided move it offers is one the gate accepts.
	Distribution map[string]int `json:"distribution,omitempty"`
	// GiftOpponent is the opponent a gift is promised to (CR
	// 702.174a, ADR 0089) — set exactly when OptionalCosts names the
	// card's gift cost.
	GiftOpponent string `json:"gift_opponent,omitempty"`
	Strict       bool   `json:"strict,omitempty"`
	AutoTap      bool   `json:"auto_tap,omitempty"`
	// LockedSources are the seat's mana sources the auto-tapper must
	// leave untapped (#6677, #6678): what Options.KeepManaSources prices
	// worth keeping, each only while the cast stays affordable without it
	// (keepLocks). Omitted without the hook.
	LockedSources []string `json:"locked_sources,omitempty"`
	// FloatFor is the card the seat casts next (own-pool, #10161): what
	// Options.FloatSpareFor names, on every cast of another card. The
	// auto-tapper may float this cast's spare mana for it. Omitted
	// without the option.
	FloatFor string `json:"float_for,omitempty"`
	// Face is the printed face being cast or played (ADR 0034).
	// Omitted — the front — for every single-faced card.
	Face int `json:"face,omitempty"`
	// Fuse casts both halves of a split card with fuse from hand
	// (CR 702.102a, ADR 0103) — CastSpellParams.Fuse.
	Fuse bool `json:"fuse,omitempty"`
	// PermissionType is the card type a cast through a per-type
	// permission spends (#2167) — CastSpellParams.PermissionType. One
	// move per type the card could spend, the type the permission's
	// other cards need least first (game.RankPermissionTypesLocked).
	PermissionType string `json:"permission_type,omitempty"`
}

// castZone is one pile the walk below looks in. `mine` says the pile
// belongs to the seat being enumerated, which is what decides whether
// the card's OWN text can open it: flashback, escape and Gravecrawler
// all say "your graveyard", so in somebody else's a permission is the
// only key (#1022). A library is the same story with CR 401.5's "your
// library" (#1035), and nothing prints a cast surface on a library at
// all, so there `mine` only ever narrows.
type castZone struct {
	z    *game.Zone
	kind game.ZoneKind
	from string
	mine bool
}

// castZones are the places a cast or a land play can come out of, in
// the order the moves are emitted. ONE walk since #673: the zone a
// card is in decides which surfaces have to be checked, never which
// kinds of cost are available, because "where may I cast this from"
// and "what may I pay for it" are separate questions the engine
// answers in separate functions (cast_zones.go).
//
// Every seat's graveyard and library top is walked rather than only
// this one's, and only when something has granted something
// (`anyGrant`): ADR 0066 makes a permission a statement about an
// OBJECT, and CastSpell finds the card in the pile it is actually in
// (#1022, #1035, castSourceZoneLocked). A four-player table with no
// grants in play walks exactly the piles it always did, and one with
// grants pays three extra piles plus three extra CARDS — the loop
// below trims every library to its top (CR 401.5) before it looks at
// anything.
func (e *enumerator) castZones(anyGrant bool) []castZone {
	g, p := e.g, e.p
	out := []castZone{
		{p.Hand, game.ZoneHand, "hand", true},
		{p.Command, game.ZoneCommand, "command", true},
		{p.Graveyard, game.ZoneGraveyard, "graveyard", true},
		{g.Exile, game.ZoneExile, "exile", true},
		{p.Library, game.ZoneLibrary, "library", true},
	}
	if !anyGrant {
		return out
	}
	// #3955: the cards this seat owns outside the game, castable only
	// under a permission (a card's own text opens nothing there). Its
	// OWN container only: another seat's is not reachable.
	out = append(out, castZone{p.Sideboard, game.ZoneOutside, "outside", true})
	// S10-03: the companion container, which only Old Companion's
	// derived permission opens (game/companion_old.go).
	out = append(out, castZone{p.Companion, game.ZoneOutside, "outside", true})
	for _, other := range g.Seats {
		if other == nil || other.ID == e.seat {
			continue
		}
		out = append(out,
			castZone{other.Graveyard, game.ZoneGraveyard, "graveyard", false},
			castZone{other.Library, game.ZoneLibrary, "library", false},
			// #5922: another seat's hand, open only under a stored
			// permission over it (Sen Triplets).
			castZone{other.Hand, game.ZoneHand, "hand", false},
			// S11-09: another seat's sideboard, open only under a stored
			// permission over a card in it (Command the Chaff).
			castZone{other.Sideboard, game.ZoneOutside, "outside", false})
	}
	return out
}

// castMoves enumerates land plays and spell casts from EVERY zone the
// seat can cast out of — hand, the command zone, a graveyard, exile
// and the top of a library — at every price the engine would accept
// for each (#673).
//
// Two questions, two engine functions, and the whole of this method is
// asking them in a loop:
//
//   - MAY this card be cast from this zone: the card's own
//     declaration (CastableZonesFor — flashback, escape, Gravecrawler),
//     or a granted CastPermission (ADR 0066 — Snapcaster, cascade,
//     impulse exile, warp's recast, a foretold or suspended card).
//   - AT WHAT PRICE: game.CastOffersForLocked, which lists the printed
//     mana cost and every alternative cost claimable from that zone,
//     already filtered to the ones payable right now.
//
// Both are the functions CastSpell validates with, so a bot can never
// be offered a cast the engine will refuse, at a zone it will refuse,
// or at a price it will not charge.
func (e *enumerator) castMoves() {
	g := e.g
	if g.SplitSecondActive {
		return
	}
	// CR 305.1's land window, asked of the engine's one sorcery-timing
	// read rather than a copy of it (#1352: the copy that used to live
	// here was right about abilities on the stack while the engine was
	// not, and a copy that is right today is the one that drifts).
	speed := g.SorcerySpeedOpenLocked(e.seat)
	// #500: the allowance is the player's, not a literal one — a
	// controlled Exploration or a one-turn grant raises it. Same
	// helper the engine's own refusal reads, so the enumerator can
	// never offer a land play CastSpell will reject.
	landOwed := g.LandDropsRemainingLocked(e.seat) > 0
	// The fast negative, and the same one the view takes: in almost
	// every game nothing grants anything. It no longer gates the
	// GRAVEYARD walk, because a card's own flashback or escape opens
	// that zone with nothing granted — but exile and the library are
	// reachable only through a grant (cast_zones.go), so skipping
	// them costs nothing and an enumeration runs on every decision.
	anyGrant := g.AnyCastPermissionsForEffect()

	for _, zone := range e.castZones(anyGrant) {
		if zone.z == nil {
			continue
		}
		cards := zone.z.Cards
		switch zone.kind {
		case game.ZoneExile:
			if !anyGrant {
				continue
			}
		case game.ZoneLibrary:
			// CR 401.5: only the top card is ever open, and the top is
			// the LAST element. Checking one card rather than walking
			// the library also keeps this loop from touching hidden
			// information it has no business reading.
			if !anyGrant || len(cards) == 0 {
				continue
			}
			cards = cards[len(cards)-1:]
		}
		for _, c := range cards {
			e.castMovesFromZone(c, zone.kind, zone.from, speed, landOwed, anyGrant, zone.mine)
		}
	}
	// S11-09 (spellmorph): the card under a face-down permanent this seat
	// controls, cast from the battlefield as the card it is.
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			if !g.Battlefield.Cards[i].FaceDown {
				continue
			}
			if c, ok := g.CastFromBattlefieldCandidateLocked(e.seat, g.Battlefield.Cards[i].InstanceID); ok {
				e.castMovesFromZone(c, game.ZoneBattlefield, "battlefield", speed, landOwed, anyGrant, true)
			}
		}
	}
}

// castMovesFromZone expands ONE card sitting in ONE zone: its faces,
// its land play, and one call into castMovesForCard per price the
// engine would let this seat announce.
//
// `mine` is false for another seat's graveyard (#1022) or library
// (#1035), where the card's own declaration opens nothing and a
// permission is the only way in.
func (e *enumerator) castMovesFromZone(c game.Card, kind game.ZoneKind, from string, speed, landOwed, anyGrant, mine bool) {
	g := e.g
	// ADR 0122 §6.2: this card is what a cap below files its cut
	// against, and the card a Source filter asks about.
	if !e.enter(scope{source: c.InstanceID}) {
		return
	}
	// CastPermissionForLocked answers nil unless the window is open
	// for this seat, so there is no second liveness test here — one
	// function reads the duration (#945).
	var perm *game.CastPermission
	if anyGrant {
		perm = g.CastPermissionForLocked(e.seat, c, kind)
	}
	// The per-card fast negative for the three zones that are a cast
	// surface only sometimes. CastOffersForLocked would answer with an
	// empty list anyway — this just declines to build one for every
	// card in a thirty-card graveyard on every bot decision.
	switch kind {
	case game.ZoneGraveyard, game.ZoneExile, game.ZoneLibrary, game.ZoneOutside:
		// A card's own declaration opens ITS OWNER's zone and nobody
		// else's: flashback, escape and Gravecrawler all print "your
		// graveyard" (#1022), and nothing prints a library cast at all
		// (#1035). In another seat's pile the permission is the whole
		// answer, which is also what CastSpell's zone lookup enforces
		// — castSourceZoneLocked finds the card there only under one.
		// #1171: game.CardCastableFromAnyFace, which is the same
		// predicate the VIEW asks now. One question per face rather
		// than one for the card — an MDFC's halves are separate
		// catalog entries and only the back may print flashback — and
		// until #1171 the view asked it of face 0 alone, so a card
		// this loop offered a bot reached the frame with no announce
		// stamps at all.
		if perm == nil && !(mine && g.CardCastableFromAnyFaceLocked(c, kind)) {
			return
		}
	case game.ZoneHand:
		// #5922: a card in ANOTHER seat's hand is open only under a
		// permission (castSourceZoneLocked finds it there only under one).
		if !mine && perm == nil {
			return
		}
	}
	// ADR 0034: a modal DFC is two playable objects sharing one
	// instance, and since #719 so is an ADVENTURE card — CR 715.3 lets
	// the caster choose the creature or the Adventure — so enumerate
	// each face as its own move and let the bot pick between them.
	// CastableFaces returns [0] for everything else, so this loop runs
	// once for every single-faced card and the enumeration is
	// unchanged for them.
	//
	// A grant that NAMES faces NARROWS the choice to exactly those (a
	// defeated Siege's back, CR 715.4's "cast the creature from
	// exile"), which is the same rule faceForCastLocked applies — so
	// the enumerator cannot offer a half the announce path refuses.
	//
	// #992: through game.CastableFacesUnder, which is the same pair of
	// rules the VIEW now walks to publish per-face announce data. Two
	// copies of "the card's layout, unless a grant names faces" is a
	// picker row the enumerator would not offer, or the other way
	// round.
	//
	// #4696: and each face under the permission that opens it
	// (game.CastableFaceGrantsLocked), which is the one CastSpell finds
	// for a cast of that face: two permissions opening different faces
	// of one card (Vizier of the Menagerie's creature spells beside an
	// "instant and sorcery spells" permission, over Bonecrusher Giant)
	// offer both, each priced by its own.
	firstPerm := perm
	for _, fg := range g.CastableFaceGrantsLocked(e.seat, c, kind, firstPerm) {
		face, perm := fg.Face, fg.Permission
		// The face is materialised onto a COPY, exactly as CastSpell
		// does, so all the type, cost and catalog reads below see the
		// chosen half without any of them learning about faces.
		card := c
		card.SetFace(face)
		if card.IsLand() {
			e.landPlayMove(card, kind, from, speed, landOwed, perm)
			continue
		}
		// #5081: each offer under the permission a cast claiming it is
		// made under (game.CastOfferGrantsForLocked), which is not always
		// the face's: Green Goblin's granted mayhem beside Muldrotha is
		// priced and timed under Goblin Formula, and spends none of
		// Muldrotha's types, whichever came first.
		for _, og := range g.CastOfferGrantsForLocked(e.seat, card, kind, perm) {
			offer, under := og.Offer, og.Permission
			// The bot POLICY on top of the rule, and the only thing
			// this package adds to the engine's answer: CR 119.4 lets
			// a player pay life down to exactly zero, the next
			// state-based check then kills them, and a bot offered
			// that line would take it.
			if offer != nil && offer.Life > 0 && e.p.Life <= offer.Life {
				continue
			}
			// #2167: under a per-type permission (Muldrotha, Aminatou's
			// Augury) a card with two types the budget has left is two
			// casts, one per type, and one with none left is no cast.
			// The engine's own list, ranked, so the first move spends
			// the type the permission's other cards need least.
			types, ok := g.PermissionTypeOptionsLocked(e.seat, card, kind, under, offer)
			if !ok {
				continue
			}
			for _, t := range types {
				if len(types) > 1 {
					e.permType = t
				}
				e.castMovesForCard(card, from, kind, under, offer)
			}
			e.permType = ""
		}
	}
	// ADR 0103, CR 702.102a: a split card with fuse in hand may also be
	// cast as both halves, for both costs, with no alternative cost.
	if kind == game.ZoneHand && firstPerm == nil && game.HasFuse(c) && !game.FusedHalvesDeclareExtras(c.OracleID) {
		fused := game.FusedSpell(c)
		for _, offer := range g.CastOffersForLocked(e.seat, fused, kind, firstPerm) {
			if offer == nil {
				e.castMovesForCard(fused, from, kind, firstPerm, nil)
			}
		}
	}
}

// landPlayMove emits the one move for playing a land out of `kind`,
// when CR 305 allows it.
func (e *enumerator) landPlayMove(card game.Card, kind game.ZoneKind, from string, speed, landOwed bool, perm *game.CastPermission) {
	// CR 305: main phase, empty stack, your turn, and the per-turn
	// land-play allowance. The engine enforces all four since #500;
	// the check stays here so a bot is never OFFERED a move that would
	// be refused.
	// ADR 0166: a land Word of Command makes its player play needs only
	// their turn (CR 305.3), not the main phase or an empty stack.
	if !landOwed || !(speed || e.g.LandPlayWindowOpenLocked(e.seat, card.InstanceID)) {
		return
	}
	// CR 903.8 is a permission to CAST a commander, and a land is never
	// cast. The one door is a land commander's own (S82 GAP9, Q24 a): the
	// engine's land-play gate below refuses every other land in the
	// command zone, and the play's commander tax must be payable.
	tax := 0
	if kind == game.ZoneCommand {
		tax = e.g.LandCommanderTaxForEffect(e.seat, card)
		if tax > 0 {
			if _, ok := e.affordableXFrom(game.ParsedCost{Generic: tax}, game.LandCommanderSpendContext(), 0); !ok {
				return
			}
		}
	}
	// CR 305.1: playing a land is not casting, so a cast-only
	// permission strands it.
	if perm != nil && perm.CastOnly {
		return
	}
	// #2167: a per-type permission's land play spends "land" (Muldrotha),
	// and once that is spent it opens no land play, whatever else it
	// still opens.
	if _, ok := e.g.PermissionTypeOptionsLocked(e.seat, card, kind, perm, nil); !ok {
		return
	}
	// ADR 0109 §4, CR 101.2: "can't" beats "can". The engine's own gate,
	// asked before the drop count in castSpellLocked, so a bot is never
	// offered a land a "players can't play lands" effect refuses.
	if e.g.LandPlayGateLocked(e.seat, card, kind) != nil {
		return
	}
	label := "Play " + card.Name
	switch kind {
	case game.ZoneHand:
	case game.ZoneOutside:
		label += " from outside the game"
	case game.ZoneCommand:
		label += " from the command zone"
		if tax > 0 {
			label += fmt.Sprintf(" for {%d}", tax)
		}
	default:
		label += " from " + from
	}
	e.add(Move{
		Type:   TypeCastSpell,
		Player: e.seat,
		Kind:   KindLand,
		Label:  label,
		Source: card.InstanceID,
		Params: mustJSON(castParams{
			InstanceID: card.InstanceID.String(),
			FromZone:   from,
			Face:       card.ActiveFace,
			// A taxed play from the command zone pays strictly and lets
			// the engine tap for the tax, as a priced cast does.
			Strict:  tax > 0,
			AutoTap: tax > 0,
		}),
	})
}

// castMovesForCard expands one non-land card at ONE announced price
// into concrete casts: every legal (modes × targets × cost payment)
// combination the seat can afford, capped at MaxExpansionPerSource.
//
// `offer` is the CR 118.9 cost this expansion pays — nil for the
// printed mana cost, otherwise one of the entries
// game.CastOffersForLocked listed for this card in this zone. The
// caller loops the offers; each is its own set of moves, because a
// flashed-back Faithless Looting and a hard-cast one are different
// prices with different consequences, exactly as a kicked and an
// unkicked cast are (ADR 0073 §9).
func (e *enumerator) castMovesForCard(card game.Card, from string, kind game.ZoneKind, perm *game.CastPermission, offer *game.AlternativeCost) {
	// #6245, CR 601.2c: a spell that names a creature type as it is cast
	// is walked once per type a creature on the battlefield has, with the
	// type stamped on the copy as CastSpell stamps it, so every target
	// clause of the chosen type sees it. A type no creature has would only
	// ever find no targets.
	if game.ChoosesCreatureTypeAsCast(card) && card.NamedTribe == "" {
		for _, t := range e.g.CastCreatureTypeOptionsForEffect(card) {
			typed := card
			typed.NamedTribe = t
			e.castMovesForCard(typed, from, kind, perm, offer)
		}
		return
	}
	// CR 708.4, ADR 0082 decision 2: a cast that claims a face-down
	// offer announces a 2/2 CREATURE SPELL with no name and no text,
	// and the engine stamps that onto its own copy of the card before
	// any announce gate reads it. The enumerator's walk is the same
	// walk and has to see the same object, or it offers a morph the
	// modes, targets and optional costs of the card underneath —
	// every one of which CastSpell would then reject.
	//
	// One line, and the timing falls out of it: the stamped copy is a
	// creature that is not an instant and has no flash, so the
	// sorcery-speed gate below demands a sorcery-speed window for a
	// face-down cast without a rule of its own.
	if offer != nil && offer.FaceDown != nil {
		card.SetFaceDown(offer.FaceDown.Kind)
	}
	// ADR 0107 §4, CR 712.11a: the other offer that changes what the
	// spell IS. A disturb cast puts the card on the stack back face up,
	// and CastSpell turns its own copy over before the target, timing
	// and cast gates read it, so this walk reads the back face too —
	// Spectral Binding's "enchant creature", not Binding Geist's empty
	// clause. The move's Face is the back face, which CastSpell accepts
	// for this claim.
	card = offer.CastFaceOf(card)
	// #1665: a HAND permission (miracle) applies to the one offer it
	// opens and to nothing else — the same narrowing CastSpell makes
	// once the claim is known, so the miracle cast is offered at
	// instant speed and the printed cast only where a sorcery could be
	// cast. A no-op for every other zone. See game.CastPermission.ForClaim.
	perm = perm.ForClaim(offer)
	// Timing (CR 307.1 / 702.8), #1195: THE engine's own read, the
	// same one CastSpell calls and the view stamps `castable_here`
	// from — so a bot is never offered a cast the engine will refuse
	// for timing, and never denied one a Vedalken Orrery opens. It
	// folds the card's own timing, the permission's ADR 0066
	// override, the per-player grants and, last, the per-player
	// restrictions (CR 101.2).
	//
	// BELOW THE FACE-DOWN STAMP, and that placement is load-bearing:
	// CR 708.4 makes a face-down cast a 2/2 creature spell with no
	// name and no text whatever the card underneath is, so a morphed
	// INSTANT is sorcery-speed. Asked above the offer loop — where
	// #1195 first put it, before ADR 0082 existed — it would read the
	// face-up card and offer a bot a morph at instant speed that
	// CastSpell refuses. The engine reads the same stamped copy at
	// the same point, which is what keeps the two answers identical.
	//
	// Once per (card, face, offer) rather than once per announced set
	// of optional costs, with ONE exception: an optional cost that says
	// "you may cast this spell as though it had flash if it's cast using"
	// it (Quantum Reduction's teamwork, CR 601.3c) opens the window for
	// the sets that announce it, so a closed answer here drops only the
	// sets that do not (the loop below), and drops the whole walk when
	// no cost could open it.
	optional := e.g.OptionalCostsForCastLocked(e.seat, card)
	timingOpen := e.g.CastTimingForOfferOpenLocked(e.seat, card, kind, perm, offer)
	if !timingOpen && !(game.AnyOptionalCostOpensCastWindow(optional) &&
		e.g.CastTimingForCastOpenLocked(e.seat, card, kind, perm, offer, true)) {
		return
	}
	// ADR 0073 §9: a card with optional additional costs is several
	// casts, not one — an unkicked Burst Lightning and a kicked one
	// are different moves at different prices with different effects,
	// and a bot that was only ever offered the cheap one would never
	// kick anything. Each announced set walks the whole expansion
	// below on its own.
	//
	// optionalCostSets is [nil] for every card that offers none,
	// which is every card in the catalog before #664 — so this loop
	// runs exactly once for them and the enumeration is unchanged.
	for _, chosen := range e.optionalCostSets(optional) {
		// CR 601.3c: a closed window stays closed for a set that
		// announces nothing which opens it.
		if !timingOpen && !game.OptionalCostsOpenCastWindow(optional, chosen) {
			continue
		}
		// #5207, CR 601.3b: a set whose cast is open only because of the
		// card's own "as though it had flash if X is N or less / if it
		// targets <what>" is offered only with the choices that make it
		// apply — CastSpell's own read (FlashIfReliedOnLocked).
		flashIf := e.g.FlashIfReliedOnLocked(e.seat, card, kind, perm, offer, game.OptionalCostsOpenCastWindow(optional, chosen))
		// ADR 0129 §5, CR 118.3: a replicate paid more times than the
		// seat has energy for (with the offer's own, Nissa's eight) is
		// a cast the engine refuses, so it is never offered.
		if game.EnergyShortfall(e.p, game.CastEnergyOwed(offer, nil, optional, chosen)) != nil {
			continue
		}
		// ADR 0089: a set that promises a gift is one announcement
		// per opponent who could receive it — "which opponent" is
		// part of paying the cost (CR 702.174a), and a bot offered
		// only the first seat could never choose to feed the player
		// who is furthest behind.
		for _, to := range giftRecipients(e.g, e.seat, optional, chosen) {
			// ADR 0100 §6: an either/or additional cost is one
			// announcement per branch the seat can pay — at most
			// three — each priced with its own cost_branch. [nil] for
			// every card without branches, so the loop runs once.
			for _, branch := range e.castCostBranches(card) {
				// CR 702.120a: an escalate spell is one announcement per
				// mode COUNT, because each extra mode owes the escalate
				// cost again (#2126). [-1] for every other card.
				for _, extra := range escalateCounts(card) {
					// #3175: a hand-exile cost (the Marches) is one announcement
					// per count offered, each priced with its own discount.
					for _, handExile := range e.handExilePayments(card) {
						// #3961: and a "tap any number of untapped
						// creatures" cost is one per count offered.
						for _, tapAny := range e.tapAnyPayments(card) {
							// #6256: an offer whose price is "have an
							// opponent gain N life" (Invigorate) is one
							// announcement per opponent who could be
							// given it — which opponent is part of
							// paying the cost, as a gift's recipient is.
							for _, gainer := range altCostOpponents(e.g, e.seat, offer) {
								before := len(e.out)
								e.castMovesPayingOptional(card, from, perm, offer, flashIf, chosen, to, gainer, branch, extra, handExile, tapAny)
								// #7706: and, when mana alone paid for
								// nothing, once with convoke or improvise
								// taps (cast_taps.go).
								if len(e.out) == before {
									e.castMovesTapping(card, from, perm, offer, flashIf, chosen, to, gainer, branch, extra, handExile, tapAny)
								}
							}
						}
					}
				}
			}
		}
	}
}

// altCostOpponents is the opponent half of one alternative-cost offer:
// [uuid.Nil] when the offer gives no opponent life, and one entry per
// opponent who could be given it when it does (#6256,
// game.SpliceOpponentsLocked — the list the view shows and the announce
// validator judges the claim against). Nothing at all when the offer
// names one and no opponent can gain life: such a cast is refused (CR
// 614.17b), so it is never offered.
func altCostOpponents(g *game.Game, seat uuid.UUID, offer *game.AlternativeCost) []uuid.UUID {
	if offer == nil || offer.OpponentGainsLife <= 0 {
		return []uuid.UUID{uuid.Nil}
	}
	return g.SpliceOpponentsLocked(seat)
}

// giftWire is the wire form of a gift recipient: omitted for
// uuid.Nil, which is every cast that promises nothing.
func giftWire(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

// giftRecipients is the gift half of one announced optional-cost set:
// [uuid.Nil] when the set promises no gift, one entry per opponent
// who may receive it when it does, and nothing at all when a gift is
// announced and nobody is left to promise it to — that set is not a
// legal announcement (the engine's validateGiftChoiceLocked).
//
// The list is game.GiftOpponentsLocked verbatim, the one the engine
// and the view read, so a bot can never be offered a recipient the
// server refuses.
func giftRecipients(g *game.Game, seat uuid.UUID, optional []game.AdditionalCost, chosen []int) []uuid.UUID {
	gift := false
	for _, i := range chosen {
		if i >= 0 && i < len(optional) && optional[i].ChoosesOpponent {
			gift = true
			break
		}
	}
	if !gift {
		return []uuid.UUID{uuid.Nil}
	}
	return g.GiftOpponentsLocked(seat)
}

// maxEnumeratedCostPayments caps how many ways the enumerator will
// offer to pay the CARD-shaped half of one alternative cost — which
// blue card Force of Will pitches, which five cards an Uro escapes
// with. Not a rule; a policy, documented in docs/bot.md beside
// maxEnumeratedRepeats.
//
// THREE since #1013, and it was ONE before, for ADR 0033 §1's
// corollary rather than squeamishness about combinatorics: a variable
// in a COST must not become an arity of the target/mode cross product.
// Escape-five over a twenty-card graveyard is 15,504 payments, every
// one of them the same spell with the same targets, so a cap of twelve
// spent on payments would never offer the second target of anything.
//
// Two things changed and the corollary still holds.
//
// The payments are no longer INDISTINGUISHABLE. That was a statement
// about the POLICY rather than about Magic — the heuristic priced the
// battlefield and the seats and a card in a graveyard was worth
// nothing to it, so it could only pick between payments by index, and
// an Uro over a graveyard holding a second Uro, a Snapcaster target
// and three lands ate whichever three were oldest. A policy that
// implements aiseat.CostFuelPricer now prices a card as FUEL, and
// cheapestFuelFirst sorts the pool by it, so payment number one is the
// best one the policy can name.
//
// And the extra payments spend NO TARGET BUDGET. They are offered in a
// second pass, out of whatever MaxExpansionPerSource the target walk
// did not use, against the FIRST announcement it made — the same spell
// with the same targets at a different price, which is what they all
// are. An Uro with no targets has eleven unspent and gets its
// alternatives; a removal spell with an escape cost over a wide board
// spends its budget on targets and gets none, which is the corollary
// enforced rather than restated.
const maxEnumeratedCostPayments = 3

// maxEnumeratedRepeats caps how many times the enumerator will offer
// to pay one REPEATABLE optional cost (multikicker) in a single
// announcement. Not a rule — multikicker is unbounded in paper — but
// the expansion here is already modes × targets × cost payments, and
// multiplying it by the seat's available mana is how a bot decision
// stops terminating. Documented as policy in docs/bot.md.
const maxEnumeratedRepeats = 3

// optionalCostSets is the bot's announcement policy for optional
// additional costs (ADR 0073 §9): decline everything, or pay exactly
// ONE of the offered costs — once, or up to maxEnumeratedRepeats
// times for a repeatable one — or, on a card with two kicker costs,
// both of them.
//
// The kicker pair is the one combination enumerated (#2153): "Kicker
// {R} and/or {W}" (CR 702.33b) prints lines that need both paid —
// Archangel of Wrath's "if it was kicked twice", Thornscape
// Battlemage's two linked enters abilities — and it is one extra
// announcement, not a power set. Any OTHER pair of different optional
// costs (a kicker beside a buyback) is still NOT enumerated, for the
// reason escape's card component is not: a power-set search whose
// every member also needs its own affordability probe. A bot simply
// does not take that line; it is never offered one it cannot pay for.
//
// ADR 0122 §6.2: both caps file their cuts — the repeats a multikicker
// was not offered, and the announcements the budget stopped.
func (e *enumerator) optionalCostSets(costs []game.AdditionalCost) [][]int {
	if len(costs) == 0 {
		return [][]int{nil}
	}
	budget := e.opts.MaxExpansionPerSource
	repeats := e.capOr(maxEnumeratedRepeats)
	out := [][]int{nil}
	for i := range costs {
		reps := min(costs[i].MaxPayments(), repeats)
		if more := costs[i].MaxPayments() - reps; more > 0 {
			e.noteCut(CapRepeats, more, false)
		}
		for k := 1; k <= reps; k++ {
			if budget > 0 && len(out) >= budget {
				e.budgetSpent()
				return out
			}
			set := make([]int, k)
			for j := range set {
				set[j] = i
			}
			out = append(out, set)
		}
	}
	if kickers := game.KickerIndices(costs); len(kickers) == 2 && !game.SameExclusiveGroup(costs, kickers[0], kickers[1]) {
		if budget > 0 && len(out) >= budget {
			e.budgetSpent()
			return out
		}
		out = append(out, kickers)
	}
	return out
}

// optionalCostLabel spells the announced optional costs into the
// move's label — " (Kicker {4})", " (Multikicker {G} ×3)" — so the
// kicked and unkicked casts of one card are distinguishable in the
// move log and in a bot-eval trace. Empty for a move that pays none.
func optionalCostLabel(optional []game.AdditionalCost, chosen []int) string {
	if len(chosen) == 0 {
		return ""
	}
	counts := make(map[int]int, len(chosen))
	for _, i := range chosen {
		counts[i]++
	}
	out := ""
	for i := range optional {
		n, ok := counts[i]
		if !ok {
			continue
		}
		if out != "" {
			out += ", "
		}
		out += optional[i].Label
		if n > 1 {
			out += fmt.Sprintf(" ×%d", n)
		}
	}
	if out == "" {
		return ""
	}
	return " (" + out + ")"
}

// costPaymentDemands sums what one cast owes in CARDS across its
// CR 601.2f payment plan (ADR 0073 §4): the mandatory additional cost
// plus each announced optional one. Reports the total discard count
// and the single sacrifice clause to expand.
//
// `ok` is false when the plan carries TWO sacrifice clauses, which
// this package does not enumerate — see the call site.
//
// `discardLand` is the clause whose discard takes only land cards
// (game.AdditionalCost.DiscardLand, #5457), nil when no clause filters.
func costPaymentDemands(mandatory *game.AdditionalCost, optional []game.AdditionalCost, chosen []int) (discards int, sacrifice *game.TargetSpec, discardLand *game.AdditionalCost, ok bool) {
	add := func(c *game.AdditionalCost) bool {
		if c == nil || c.Empty() {
			return true
		}
		// #5626, #5631: a random or whole-hand discard is the engine's to
		// name; the move sends no ids for it.
		discards += c.DiscardCount(0)
		if c.DiscardFiltered() && c.DiscardCards > 0 {
			discardLand = c
		}
		if c.Sacrifice == nil {
			return true
		}
		if sacrifice != nil {
			return false
		}
		sacrifice = c.Sacrifice
		return true
	}
	if !add(mandatory) {
		return 0, nil, nil, false
	}
	for _, i := range chosen {
		if i < 0 || i >= len(optional) {
			continue
		}
		if !add(&optional[i]) {
			return 0, nil, nil, false
		}
	}
	return discards, sacrifice, discardLand, true
}

// castMovesPayingOptional is castMovesForCard for ONE announced set
// of optional additional costs — the unkicked cast, or the kicked
// one. `chosen` is nil for every card that offers none.
//
// `flashIf` is the card's own "as though it had flash if …" when this
// cast is open only because of it (#5207, game.FlashIfReliedOnLocked),
// else nil: its X ceiling and target clause bind the moves built here.
//
// `giftTo` is the opponent a gift is promised to when `chosen` names a
// gift cost, and uuid.Nil otherwise (ADR 0089).
//
// `branch` is the either/or branch this expansion pays (ADR 0100 §6),
// nil for a card without one.
//
// `extra` is how many modes beyond the first this expansion announces
// when the card has escalate (CR 702.120a), -1 otherwise: only mode
// selections of exactly extra+1 modes are built, and the escalate
// cost's discards and taps are demanded that many times — so a mode
// count the seat cannot pay is not offered (#2126).
func (e *enumerator) castMovesPayingOptional(card game.Card, from string, perm *game.CastPermission, offer *game.AlternativeCost, flashIf *game.FlashIf, chosen []int, giftTo, altOpponent uuid.UUID, branch *int, extra int, handExile, tapAny []uuid.UUID) {
	g, p := e.g, e.p
	// #662: the spell IS its own source (CR 702.16b), so every legal
	// set below is computed against the card's colour and type. An
	// enumerator that passed only the seat would offer the bot a
	// pro-red creature for its red spell and the server would refuse
	// the move — the #347 / #544 failure mode.
	// #4869, CR 601.2a: SourceCast, so the card is never offered as a
	// target of its own clauses in the zone it is being cast from.
	castSrc := game.SourceCast(e.seat, &card)

	// Timing is NOT re-asked here. It was a copy of the engine's
	// three lines until #1195 — `!card.IsInstant() &&
	// !HasKeyword(&card, "flash")` plus the permission's override —
	// and it is now one call to game.CastTimingOpenLocked, made once
	// per (card, face) by castMovesFromZone above. Nothing about the
	// offer or the announced optional costs can change the answer.

	// The clause this cast announces under, which is the offer's
	// business as much as the card's: overload DELETES the target
	// clause ("change 'target' to 'each'") and cleave SWAPS it for a
	// wider one, and the engine reads the same function at announce
	// (CR 601.2c) and again at resolution. An enumerator that offered
	// an overloaded Cyclonic Rift with a target would have every one
	// of those moves refused with ErrInvalidParam.
	cardSpec := game.TargetSpecUnderAlternativeCost(game.TargetSpecFor(game.CatalogKey(card)), offer)
	// ADR 0089 §3: and a paid optional cost may swap it again — a
	// promised gift's "instead … target …" (CR 702.174m). The same
	// function, in the same order, the engine applies at announce.
	cardSpec = game.TargetSpecUnderOptionalCosts(cardSpec, e.g.OptionalCostsForCastLocked(e.seat, card), chosen)
	// #5207: and a cast that needs the card's own "as though it had flash
	// if it targets <what>" names only targets that make it apply.
	cardSpec = flashIf.TargetSpecUnder(cardSpec)

	// A card the catalog marks as targeted the S13.1 way (free-form
	// target_mode, no structured spec) cannot be enumerated: the
	// engine demands a target but nothing says which are legal. Under
	// an offer that clears the clause there is no target to demand,
	// so the cast is enumerable after all.
	if game.TargetModeFor(game.CatalogKey(card)) != "" && cardSpec == nil && !offer.Clears() {
		return
	}

	// Cost. A cost the parser can't read is not enumerable: since
	// #289 the engine rejects such a cast with ErrUnparseableCost
	// (split and adventure cards import a joined "{1}{R} // {1}{U}"),
	// so offering the move would hand the client an action that is
	// guaranteed to fail. Enumerating it free — what this used to
	// do, mirroring the engine's old silent downgrade — is worse:
	// it advertises a free spell that isn't one.
	//
	// #696: THE engine's pricer, called with the announcement this
	// move will actually send. It settles the CR 118.9 swap (the
	// permission's price, when it has one, IS the cost this cast pays
	// — ADR 0066), the commander tax, the mana half of the announced
	// optional costs (ADR 0073 §3) and the "spend mana as though any
	// colour" fold, in that order, so a bot is never offered a cast at
	// a price the engine will not charge. A copy of the first three
	// used to live here.
	//
	// #673: `offer` is the entry game.CastOffersForLocked listed for
	// this card in this zone — the card's own flashback or overload as
	// readily as the one a permission synthesises — and the pricer
	// takes it off the announcement below, so both kinds reach the
	// same walk.
	fromZone := game.ZoneHand
	switch from {
	case "command":
		fromZone = game.ZoneCommand
	case "graveyard":
		fromZone = game.ZoneGraveyard
	case "exile":
		fromZone = game.ZoneExile
	case "library":
		fromZone = game.ZoneLibrary
	}
	// The announcement, built once and reused for every repricing
	// below — the target-set loop reprices against it and changes
	// nothing but Targets.
	announce := game.CastSpellParams{
		FromZone:        from,
		AlternativeCost: offerKey(offer),
		OptionalCosts:   chosen,
		GiftOpponent:    giftTo,
		// #6256: the opponent an "have an opponent gain N life" offer
		// gives the life to, the half of its claim the engine requires.
		AltCostOpponent: altOpponent,
		// ADR 0100 §2: the branch's mana joins the price here, in the
		// one pricer, so Lightning Axe's "pay {5}" move is priced at
		// {5}{R} exactly as CastSpell charges it.
		CostBranch: branch,
		// ADR 0034: `card` has already had SetFace applied by the
		// caller, so this is the face the move announces.
		Face: card.ActiveFace,
		// ADR 0103: and a fused copy announces the fused cast.
		Fuse: card.Fused,
		// #3175: the hand cards this expansion exiles to a March.
		ExileFromHandIDs: handExile,
		// #3961: and the creatures it taps to a "tap any number" cost,
		// whose count Explosive Singularity's discount reads.
		TeamworkIDs: tapAny,
	}
	price, err := e.g.PriceCastForEffect(e.seat, card, announce)
	if err != nil {
		return
	}
	// CastPrice.Base, not .Total: the convoke / waterbend subtraction
	// is a PAYMENT (CR 601.2h) and this package enumerates no tap
	// payments, so the cost it searches an X against must still carry
	// its {X} slot. Reading Total would settle X into generic and
	// Chord of Calling would only ever be offered at X=0.
	cost := price.Base
	// CR 118.6: a spell with no mana cost (Ancestral Vision, Living
	// End) can't be cast by paying it, and ParseCost reads that empty
	// string as a free {0}. Every move this function builds pays the
	// printed cost, so none of them is legal; the engine refuses the
	// cast with ErrNoManaCost.
	if game.HasNoManaCost(card) && offer == nil && !perm.NamesPrice() {
		return
	}
	optional := e.g.OptionalCostsForCastLocked(e.seat, card)
	// S28: the board's cost modifiers (CR 601.2f). Same reasoning as
	// the parse gate above — a move enumerated at the printed price
	// while a Sphere of Resistance sits on the table is a move the
	// engine will reject for insufficient mana, and a bot that keeps
	// picking rejected moves stalls. A modifier the engine refuses to
	// price (ErrCostModifier) makes the cast unenumerable for the
	// same reason an unparseable cost does.
	//
	// Applied below rather than read off price.Total because this
	// package prices the SAME cast once per candidate target set (a
	// per-target surcharge, ADR 0048 addendum §14), and they all apply
	// to the one pre-modifier total above.
	//
	// Priced at X=0 unless a modifier in play reads the X: then each X
	// tried is priced as announced (#9406, x_price.go).
	// #760, ADR 0073 §7: the one announce-time cast gate, the twin of
	// the split-second check at the top of castMoves and beside it
	// for the same reason — a bot offered a move the engine will
	// refuse keeps picking it and stalls. THE SAME FUNCTION CastSpell
	// calls, so the two cannot disagree about what is banned.
	//
	// The announced optional costs ride along because the gate takes
	// the announcement: CR 601.3a lets a choice made while proposing
	// the spell lift a ban, and this is the choice that has been made
	// by now.
	if err := g.CastGateLocked(e.seat, card, fromZone, announce); err != nil {
		return
	}
	// ADR 0048 addendum §14: when something on the board or the card
	// itself prices by target (Fireball's surcharge, Price of Fame's
	// discount), one price up front is not the price — and a
	// nil-targets price cannot even be used as a gate, because a
	// target-reading REDUCTION makes the real cast cheaper than it.
	// So the up-front price and its early return run only when
	// nothing reads targets, which is every board without such a
	// card; otherwise each (modes, targets) set below is priced on its
	// own and carries its own X.
	// #2575: off the announcement, which names the offer, so an
	// alternative cost's own "spend only mana produced by …" (Security
	// Rhox) is read as CastSpell reads it.
	spend := e.g.WithSpellNumberForEffect(game.ManaSpendForCastParams(card, announce).PaidBy(e.seat))
	// #3860: and a permanent that adds life to the cost of a spell that
	// targets it (Terror of the Peaks) makes the price a function of the
	// targets too, so each set is solved against the life it leaves the
	// seat -- the same rule, and the same reason, as a mana price that
	// reads targets.
	// #6157: a permission whose surcharge reads the targets prices per set
	// too (game.TargetSurchargeFor).
	// #6206: and a spell that charges ITSELF life for each target
	// (Phyrexian Purge) prices by the targets for the same reason.
	perTarget := e.g.CastPriceReadsTargetsForEffect(card) || e.g.TargetTaxesExistForEffect() ||
		(perm != nil && perm.CostMoreUnlessTargetsYourCreature > 0) ||
		e.g.CastLifePerTargetForEffect(card) > 0
	// Additional costs (CR 601.2f). Read before the X search because
	// one of them can PRICE X: Toxic Deluge's "pay X life" is the
	// whole of its X, and the mana cost it prints has no {X} slot at
	// all (#957). The payments themselves are expanded below.
	//
	// ADR 0100 §2: for an either/or cost, the branch this expansion
	// announces — the one ChosenAdditionalCost hands CastSpell's plan.
	addCost, err := game.ChosenAdditionalCost(game.AdditionalCostFor(game.CatalogKey(card)), branch)
	if err != nil {
		return
	}
	// #6205: with every sacrifice the board imposes (Drought) folded
	// in, as CastSpell folds it; a cost the fold can't join is no cast.
	addCost, foldOK := g.ImposedSacrificeCastCostForEffect(e.seat, card, addCost)
	if !foldOK {
		return
	}
	// #810: the one X rule. A spell whose whole effect is X (Fireball,
	// Stroke of Genius) is not offered at X=0, where it would resolve
	// for nothing; a spell with a fixed rider still is. #957 is the
	// same rule reaching the non-mana half of the price: the floor is
	// the same one, and xCeilingFromCost is what a "pay X life" cost
	// can pay for (CR 119.4, less one so the seat survives its own
	// sweep). Both live in x.go.
	xFloor := enumeratedXFloor(game.CatalogKey(card), game.OptionalCostsXFloor(optional, chosen))
	// #5660: under "players can't pay life to cast spells" a "pay X life"
	// cost is payable at X = 0 only, which is what no life to spend says.
	payableLife := p.Life
	if e.worldBars().CantPayLifeToCastOrActivate() {
		payableLife = 0
	}
	xLifeCeiling := xCeilingFromCost(addCost, payableLife)
	if bx := e.blightXCeiling(addCost); bx != noXCeiling {
		// #2174: "blight X" is the other non-mana price on X.
		xLifeCeiling = bx
	}
	if dx := e.discardXCeiling(card.InstanceID, addCost); dx != noXCeiling {
		// #6145: and "discard X cards" — X is what the hand can pay.
		xLifeCeiling = dx
	}
	if rx := e.returnXCeiling(card.InstanceID, addCost); rx != noXCeiling {
		// #6122: and "return X Swamps you control" — X is what the board
		// can pay.
		xLifeCeiling = rx
	}
	if ex := e.exileXCeiling(card.InstanceID, addCost); ex != noXCeiling {
		// #1948: and "exile X cards from your graveyard" — X is what the
		// graveyard can pay. Skeletal Scrying's {X} in its mana cost is
		// the same X, so the smaller of the two bounds it.
		xLifeCeiling = ex
	}
	if addCost != nil && addCost.ChoosesNumber {
		// S82: "choose a number between 0 and N" (Liquid Fire) — the
		// number is the X, and the card's printed ceiling is N. It is
		// the whole bound: choosing costs nothing.
		if c := e.printedXCeiling(game.CatalogKey(card), offer, noXCeiling); c != noXCeiling {
			xLifeCeiling = c
		} else {
			xLifeCeiling = 0
		}
	}
	// #2581: and a printed "X can't be greater than <count>" bounds
	// the same announcement without pricing it (x.go). Only where the
	// cost this cast pays has an {X} to announce: a free cast's X is
	// locked at 0 (CR 107.3b), and announcedX reads a ceiling on a cost
	// with no {X} slot as the PRICE of X, which this is not.
	if cost.XSlots > 0 {
		xLifeCeiling = e.printedXCeiling(game.CatalogKey(card), offer, xLifeCeiling)
		// #5458 (S82): and a spell whose X is one opponent's count (Spoils
		// of War) announces at most the largest count; the emitter keeps
		// only an X that is one of them.
		if vals := g.DefinedXValuesForEffect(e.seat, game.DefinedXFor(game.CatalogKey(card))); len(vals) > 0 {
			if top := vals[len(vals)-1]; xLifeCeiling == noXCeiling || top < xLifeCeiling {
				xLifeCeiling = top
			}
		}
		// #5207: and "as though it had flash if X is N or less", when the
		// cast needs that permission (CR 601.3b).
		if c, ok := flashIf.XCeilingUnder(0, false); ok && (xLifeCeiling == noXCeiling || c < xLifeCeiling) {
			xLifeCeiling = c
		}
		// #6085, CR 202.3e: and a ban on mana value (Lavinia, Azorius
		// Renegade) — the gate above passed this cast at X=0, and
		// refuses it at CastSpell above the X its ceiling leaves.
		if c, ok := e.g.CastGateXCeilingForEffect(e.seat, card, fromZone); ok && (xLifeCeiling == noXCeiling || c < xLifeCeiling) {
			xLifeCeiling = c
		}
	}
	// #6125: "Choose X" (Doomsday Confluence) — the mode count is the X,
	// so a move announces X = 1 with one mode: the smallest count that
	// does anything, and one the seat can pay for or it is not offered.
	chooseX := false
	if ms := game.ModeSpecFor(game.CatalogKey(card)); ms != nil && ms.CountIsX {
		chooseX = true
		xFloor = 1
		xLifeCeiling = 1
	}
	// #1677: Phyrexian symbols paid with life (CR 107.4f). The offer's
	// own life (Force of Will's "pay 1 life") is held back so the two
	// together never claim more than the seat has (CR 119.4). A "pay X
	// life" additional cost turns the life path off: X and the symbol
	// count would both be priced out of one life total, no printed
	// card prints both, and the mana path is still offered.
	// ADR 0100 §2: a branch's fixed "pay 3 life" is held back the same
	// way.
	lifeReserved := offerLife(offer) + branchLife(addCost)
	// #5659: an announced optional cost's fixed life (a Defiler's "you
	// may pay 2 life", Slaughter's "Buyback—Pay 4 life", #5782) is owed
	// too, and a set whose life the seat can't pay (CR 119.4, a locked
	// life total, "can't pay life to cast spells") is a cast the engine
	// refuses. On top of the rule, the policy the branches' life follows
	// (castCostBranches): an optional payment that would leave the seat
	// at 0 life is never offered, because the next state-based check
	// would kill it (CR 704.5a) for a kicker or a buyback.
	// #6151: a commander tax paid in life (CR 903.8, Liesa) is owed by
	// every move from the command zone, under the same policy: never at
	// the cost of the seat's last life.
	if owed := e.g.CommanderTaxLifeForEffect(e.seat, card, from); owed > 0 {
		lifeReserved += owed
		if !e.g.CanPayLifeToCastOrActivateWith(e.p, lifeReserved, e.worldBars()) || e.p.Life <= lifeReserved {
			return
		}
	}
	if owed := optionalLife(optional, chosen); owed > 0 {
		lifeReserved += owed
		if !e.g.CanPayLifeToCastOrActivateWith(e.p, lifeReserved, e.worldBars()) || e.p.Life <= lifeReserved {
			return
		}
	}
	lifeAllowed := addCost == nil || !addCost.PayLifeX

	// Modes → each choice of modes yields its own clause list, and
	// each clause its own picks (#764). Options with no legal target
	// are dropped before any combination is built, so the budget is
	// never spent on selections the engine would refuse (ADR 0065
	// §6).
	//
	// Computed BEFORE the price search below, which used to run once
	// for the whole card: ADR 0065's 2026-09-23 amendment lets a mode
	// carry its own cost (CR 702.172a, Spree), so — unlike every modal
	// card before it — the price this cast owes can depend on WHICH
	// modes are chosen, and the search has to run once per mode
	// selection rather than once for the card.
	modeSpec := game.ModeSpecFor(game.CatalogKey(card))
	modeSets := [][]int{nil}
	// #5771, CR 700.2e: "An opponent chooses one" — the caster names no
	// mode and no target; the engine parks the cast and asks. The one
	// move is the cast with none, offered while some opponent could
	// choose a bullet (the same gate the park asks).
	if modeSpec != nil && modeSpec.ChosenByOpponent {
		if !e.g.OpponentCouldChooseModeForEffect(castSrc, modeSpec) {
			return
		}
	} else if modeSpec != nil {
		// #1655: under THIS announcement's optional costs — a kicked
		// Inscription of Ruin may take every bullet, an unkicked one
		// exactly one, and each is its own move.
		q := game.ModeCountQuery{
			Chooser:       e.seat,
			OracleID:      game.CatalogKey(card),
			OptionalCosts: chosen,
		}
		if chooseX {
			q.X = 1
		}
		modeSets = e.legalModeSets(castSrc, modeSpec, q, game.ModeAbility{})
		if extra >= 0 {
			kept := modeSets[:0:0]
			for _, ms := range modeSets {
				if len(ms) == extra+1 {
					kept = append(kept, ms)
				}
			}
			modeSets = kept
		}
		if len(modeSets) == 0 {
			return
		}
	}

	// The additional cost's PAYMENTS (CR 601.2f), read above. Discards
	// choose from the rest of the hand; a sacrifice chooses from the
	// seat's own permanents matching the clause. A pay-X-life needs no
	// payment set of its own — the announced X is the payment, and it
	// was priced with the rest of X above.
	//
	// ADR 0073: the demands are summed across the mandatory cost AND
	// whichever optional ones this move announces, so a kicked
	// Gatekeeper of Malakir expands its kicker's sacrifice exactly as
	// a mandatory one would. The wire lists are flat and the engine
	// walks them in the same order.
	discards, sacrifice, discardLand, ok := costPaymentDemands(addCost, optional, chosen)
	// #5626: a random discard draws from the hand the named discards
	// leave (CR 118.3); a hand too short is no cast.
	if !e.g.RandomCastDiscardsPayableForEffect(e.seat, card.InstanceID, addCost, optional, chosen, discards, 0) {
		return
	}
	// #6145: a "discard X cards" clause beside a fixed discard (an
	// optional cost's, escalate's) would need the two pools walked in the
	// engine's order. No printed card has both, so it is not enumerated.
	if addCost != nil && addCost.DiscardX && (discards > 0 || (modeSpec != nil && extra > 0 && modeSpec.Escalate.DiscardCards > 0)) {
		return
	}
	// #5457: a land-only discard clause beside another discard (a second
	// clause, escalate's) needs two pools walked in the engine's order.
	// No printed card has both, so it is not enumerated.
	if discardLand != nil && (discards != discardLand.DiscardCards || (modeSpec != nil && extra > 0 && modeSpec.Escalate.DiscardCards > 0)) {
		return
	}
	// CR 702.120a: escalate's card-shaped half, once per extra mode.
	var escalate *game.EscalateCost
	if modeSpec != nil && extra > 0 {
		escalate = modeSpec.Escalate
		discards += extra * escalate.DiscardCards
	}
	if !ok {
		// Two card-shaped sacrifice clauses on one cast (a mandatory
		// one AND a kicker's). Not enumerated: the two pools have to
		// be searched together and written into one flat list, and no
		// card in the catalog asks for it. The bot does not take the
		// line; it is never offered one it cannot pay.
		return
	}
	// CR 601.2b's card component of the ALTERNATIVE cost, which is a
	// different list on the wire from the additional cost's (they are
	// paid at different steps and one of them vanishes when the offer
	// is declined — see CastSpellParams.AltCostIDs).
	//
	// The candidates come from the engine's own acceptance predicate,
	// so a payment this builds is a payment
	// validateAlternativeCostPaymentLocked accepts; and the whole
	// search collapses to ONE payment by policy — see
	// maxEnumeratedCostPayments.
	altCostSets := [][]uuid.UUID{nil}
	// #3175: the X each payment in altCostSets announces, for an offer
	// whose card is bound to X (Shining Shoal); nil for every other offer.
	// #5679: or the one X an offer that removes X counters announces.
	var altXs []int
	if ec := offer.AnyNumberGraveyardExile(); ec != nil {
		// Conspiracy Unraveler's "collect evidence 10 rather than pay the
		// mana cost": the cheapest fuel first until the floor is reached,
		// the one payment the ability cost's collect evidence enumerates
		// (exileCardsPayment). Unreachable short, since
		// CastOffersForLocked drops an offer the graveyard can't pay.
		// #6084: Nethergoyf's "four or more card types among them" is the
		// same walk, kept to a minimal set of the cheapest cards that each
		// add a type (ExileCostCheapestSufficientForEffect).
		pay, ok := e.exileCardsPayment(ec, card.InstanceID, nil)
		if !ok || len(pay) == 0 {
			return
		}
		altCostSets = [][]uuid.UUID{pay}
	} else if offer.CardCountFromX() {
		// #6122: "Exile X cards from your graveyard" (Summons of Saruman's
		// flashback) — the cards ARE the X announcement, so each payment
		// carries its own X: the cheapest X cards, X from the floor up to
		// a small ceiling.
		altCostSets, altXs = e.exileXAltPayments(e.cheapestFuelFirst(g.AltCostCandidatesLocked(e.seat, card.InstanceID, offer)), xFloor)
		if len(altCostSets) == 0 {
			return
		}
	} else if want := offer.CardPaymentCount(); want > 0 {
		// #1013: the candidates come back in ZONE order, which is an
		// arbitrary answer to "which three cards does this Uro eat".
		// cheapestFuelFirst asks the seat's own policy what each one is
		// worth to KEEP and sorts the cheapest to the front, so the
		// first combination below is the best payment the policy can
		// name and the next few are that payment with its last card
		// swapped for the next-cheapest.
		pool := g.AltCostCandidatesLocked(e.seat, card.InstanceID, offer)
		if offer.ReducedBySacrificedManaValue {
			// ADR 0135 §4 (owner decision 5): an emerge payment is priced
			// on its own, because what it saves is the sacrificed
			// permanent's mana value — and offered best first, up to the
			// cap, among the payments the seat can afford.
			altCostSets = e.emergePayments(card, offer, pool, cost, fromZone, spend, xFloor)
		} else if offer.ReducedByTappedPower {
			// #3931: harmonize's tap is priced per creature as emerge's
			// sacrifice is (CR 702.180a), and tapping none is legal.
			altCostSets = e.harmonizePayments(card, offer, pool, cost, fromZone, spend, xFloor)
		} else if offer.Beholds() {
			// #4689: "behold three Elementals" spends nothing, so there is no
			// cheapest fuel to sort by. The permanents go first (choosing one
			// shows the table nothing it has not seen), then the hand cards,
			// as the additional cost's behold pays (revealPayment).
			altCostSets = e.combos(beholdOrder(g, e.seat, pool), want, want, e.capOr(maxEnumeratedCostPayments), CapCostPayments)
		} else if offer.PaymentDefinesX() {
			// #3175: "a white card with mana value X" — the card is the X
			// announcement, so each payment carries its own X.
			altCostSets, altXs = e.manaValueXPitchPayments(e.cheapestFuelFirst(pool), xFloor)
		} else {
			if offer.TapOthers != nil {
				// ADR 0135 §1: a tap price spends no card, so the policy
				// prices each candidate as TAPPED, not as lost — a blocker
				// it no longer has, and its attack before combat on its
				// own turn (TargetCandidate.Tap).
				pool = e.cheapestTapFirst(pool)
			} else {
				pool = e.cheapestFuelFirst(pool)
			}
			if pay, ok := g.AltCostSetPaymentLocked(offer, pool); ok {
				// ADR 0135 §2: a set rule (Foil's "an Island card and
				// another card") — the first N of the pool may be two
				// non-Islands. One payment from #2526's set search, fed
				// the pool in the policy's order, as sacrificePayments
				// does for a sacrifice clause.
				altCostSets = nil
				if pay != nil {
					altCostSets = [][]uuid.UUID{pay}
				}
			} else {
				altCostSets = e.combos(pool, want, want, e.capOr(maxEnumeratedCostPayments), CapCostPayments)
			}
		}
		if len(altCostSets) == 0 {
			// Unreachable through CastOffersForLocked, which already
			// dropped an offer with too few candidates. Kept because
			// this function is the one that writes the payment: a
			// future caller that skips the offer filter must not be
			// able to emit a cast with an unpayable cost.
			return
		}
	}
	if offer.CountersDefineX() {
		// #5679: "Remove X loyalty counters from among planeswalkers you
		// control" — the counters removed ARE the X this cast announces,
		// so the one payment the emitter writes fixes it.
		counters, ok := castCounterChoice(g, e.seat, card, offer)
		if !ok {
			return
		}
		altXs = []int{counters.total}
	}
	// ADR 0135 §4: the reduction the FIRST payment buys, priced into
	// every announcement below; the other payments are repriced on their
	// own when they are offered against it (first.base).
	altMV := emergeManaValue(g, offer, altCostSets[0])
	// #3931: and harmonize's, by the tapped creature's power.
	altPower := harmonizePower(g, offer, altCostSets[0])
	// #3787: the permission's own "cost {N} less" (Urianger Augurelt), read
	// off the permission the announcement is made under, as the engine's
	// pricer reads it off the one the cast claims.
	grantLess, grantMore := 0, 0
	var grantMoreMana *game.ParsedCost
	if perm != nil {
		grantLess, grantMore = perm.CostLess, perm.CostMore
		// #6091: the permission's coloured additional cost.
		grantMoreMana = game.CostMoreManaOf(perm)
	}
	discardSets := [][]uuid.UUID{nil}
	sacrificeSets := [][]uuid.UUID{nil}
	// ADR 0100 §6: a VARIABLE sacrifice clause on a cast — "sacrifice X
	// lands", "you may sacrifice any number of creatures". Its count is
	// part of the announcement, so each count is its own move, priced on
	// its own: Torgaar's "{2} less for each creature sacrificed this way"
	// reads the count at CR 601.2f (CostQuery.Sacrificing), and for the X
	// form the count IS the X (CR 107.3i). Register holds such a plan to
	// this one sacrifice clause, so the payment is the whole list.
	varSac := sacrifice != nil && game.SacrificeCostVariable(sacrifice)
	sacFromX := varSac && game.SacrificeCountFromX(sacrifice)
	// #5657, CR 702.48a: an announced offering is priced per payment for
	// the same reason — the sacrificed permanent's mana cost comes off
	// the total (CostQuery.SacrificedManaCost), so a Hellkite the seat
	// cannot afford at nine mana may be affordable over a six-drop.
	perSac := varSac || game.AnySacrificeReducesByManaCost(optional, chosen)
	var sacOrdered []uuid.UUID
	if discards > 0 {
		var pool []uuid.UUID
		for _, h := range p.Hand.Cards {
			if h.InstanceID != card.InstanceID && discardLand.DiscardAccepts(h) {
				pool = append(pool, h.InstanceID)
			}
		}
		discardSets = e.combos(pool, discards, discards, e.opts.MaxExpansionPerSource, CapPerSource)
		if len(discardSets) == 0 {
			return
		}
	}
	if sacrifice != nil {
		// Cost, not target — see SacrificeCostCandidatesForEffect,
		// which also leaves out what can't be sacrificed (#3275).
		pool := g.SacrificeCostCandidatesForEffect(e.seat, uuid.Nil, sacrifice)
		if addCost != nil && addCost.SacrificeAll && addCost.Sacrifice == sacrifice {
			// #2097: "sacrifice all" has one payment, the engine's own
			// set (empty included). It is named on the move so a policy
			// prices what the cast gives up (sacrificeCost), and priced
			// per payment below as a variable clause is.
			sacrificeSets = [][]uuid.UUID{g.SacrificeAllCandidatesForEffect(e.seat, sacrifice)}
		} else if addCost != nil && addCost.SacrificeHalfRoundedUp && addCost.Sacrifice == sacrifice {
			// #5075: "sacrifice half, rounded up" has one count, the
			// engine's; one payment of it, cheapest fuel first. Nothing
			// is offered when the seat can't sacrifice that many.
			n := g.SacrificeHalfCountForEffect(e.seat, sacrifice)
			ordered := g.SacrificePaymentOrderForEffect(e.cheapestFuelFirst(pool), uuid.Nil)
			if n > len(ordered) {
				return
			}
			sacrificeSets = [][]uuid.UUID{ordered[:n:n]}
		} else if varSac {
			sacOrdered = g.SacrificePaymentOrderForEffect(e.cheapestFuelFirst(pool), uuid.Nil)
			sacrificeSets = e.castVariableSacrificePayments(sacOrdered, sacrifice, xFloor)
		} else {
			// #747: N from the clause, one payment per cast for N ≥ 2,
			// nothing offered when the caster controls fewer than N.
			sacrificeSets = e.sacrificePayments(pool, sacrifice, uuid.Nil)
		}
		if len(sacrificeSets) == 0 {
			return
		}
	}

	// #1703: teamwork's taps and blight's creature. ONE payment each,
	// not every subset — crewPayment's discipline, and for crew's
	// reason: the number is a floor, and the policy has nothing to
	// choose between two sets that clear it. A set of optional costs
	// the seat cannot pay is not announced at all.
	// ADR 0100 §2: a branch's blight is paid through the same walk.
	teamIDs, blightIDs, ok := e.teamworkBlightPayment(addCost, optional, chosen)
	if !ok {
		return
	}
	// ADR 0100 amendment 2026-10-07: a reveal / behold branch names one
	// card. A seat with none is not offered the branch.
	revealIDs, beholdType, ok := e.revealPayment(card.InstanceID, addCost, optional, chosen)
	if !ok {
		return
	}
	// #3402: an exile-a-permanent cost names its permanent from the
	// engine's own walk. A seat with none to exile is not offered the cast.
	exileIDs, ok := e.exileCastPayment(card.InstanceID, addCost)
	if !ok {
		return
	}
	// S9-12: or the claimed offer's exile-a-permanent half (Lunar
	// Hatchling's escape); effects.Register keeps the two apart.
	if offer != nil && !offer.ExilePermanents.Empty() {
		if exileIDs, ok = e.exileCastPayment(card.InstanceID, &game.AdditionalCost{ExilePermanents: offer.ExilePermanents}); !ok {
			return
		}
	}
	// #5247: and a return-a-permanent cost names its permanent the same
	// way. A seat with nothing to return is not offered the cast (CR 118.3).
	// #5358: the clause may be an announced kicker's.
	returnIDs, ok := e.returnCastPayment(card.InstanceID, addCost, optional, chosen)
	if !ok {
		return
	}
	// #3536: and an exile-N-cards-from-your-graveyard cost names its cards
	// the same way. A graveyard too small to pay it drops the cast.
	exileCardIDs, ok := e.exileCardsCastPayment(card.InstanceID, addCost, optional, chosen)
	if !ok {
		return
	}
	// #3868: a mandatory "tap an untapped Vampire you control" names its
	// permanents on the same list. effects.Register keeps it off a card
	// with teamwork or escalate taps, so nothing else is on the list.
	if tapIDs, ok := e.tapCastPayment(card.InstanceID, addCost, tapAny); !ok {
		return
	} else if len(tapIDs) > 0 {
		teamIDs = tapIDs
	}
	// #4092: or a replicate cost's, one Horror per payment announced.
	if tapIDs, ok := e.optionalTapCastPayment(card.InstanceID, optional, chosen); !ok {
		return
	} else if len(tapIDs) > 0 {
		teamIDs = tapIDs
	}
	// CR 702.120a: Collective Effort's taps, one creature per extra mode,
	// on the same list teamwork's ride.
	if escalate != nil && escalate.TapCreatures > 0 {
		teamIDs = e.tapCreaturesPayment(extra * escalate.TapCreatures)
		if teamIDs == nil {
			return
		}
	}
	// #5688: conspire's two creatures, on their own list, from what the
	// spell's own taps left. A set the seat cannot pay beside them is
	// not announced.
	conspireIDs, ok := e.conspireCastPayment(card.InstanceID, optional, chosen, teamIDs)
	if !ok {
		return
	}

	// ADR 0100 §6: delve's graveyard. The candidates are the engine's
	// own walk, in the seat's fuel order when a policy supplies one, so
	// the cards a payment eats first are the ones the seat misses
	// least. An empty graveyard is no delve at all.
	var delvePool []uuid.UUID
	if g.DelveForLocked(e.seat, card) {
		delvePool = withoutIDs(e.cheapestFuelFirst(g.DelveOptionsForEffect(e.seat, card.InstanceID)), exileCardIDs)
	}

	// One announcement's price: the modifiers over its modes' cost, at the
	// X, targets and sacrifices it names. `targets` and `sacs` are nil when
	// nothing in play reads them.
	castQuery := func(x int, targets []game.TargetRef, sacs []uuid.UUID) game.CostQuery {
		return game.CostQuery{
			Card:                  card,
			Controller:            e.seat,
			FromZone:              fromZone,
			XValue:                x,
			Targets:               targets,
			Sacrificing:           len(sacs),
			SacrificedManaCost:    g.SacrificedManaCostForEffect(addCost, optional, chosen, sacs),
			AltSacrificeManaValue: altMV,
			AltTappedPower:        altPower,
			AltBlitz:              offer != nil && offer.Blitz,
			AltFlashback:          offer != nil && offer.Key == "flashback",
			AltDash:               offer != nil && offer.Dash,
			GrantReduction:        grantLess,
			GrantIncrease:         grantMore + e.g.TargetSurchargeFor(perm, e.seat, targets),
			GrantIncreaseMana:     grantMoreMana,
			ExilingFromHand:       len(handExile),
			TappingToPay:          len(tapAny),
			OptionalCosts:         chosen,
		}
	}
	priceAt := func(modeCost game.ParsedCost, x int, targets []game.TargetRef, sacs []uuid.UUID) (game.ParsedCost, error) {
		priced, err := e.g.ApplyCostModifiersForEffect(modeCost, castQuery(x, targets, sacs))
		if err != nil {
			return game.ParsedCost{}, err
		}
		// #7706: less what the cast's convoke or improvise taps pay.
		return e.afterCastTaps(card, from, priced), nil
	}
	// #9406: asked only of a cast that announces an X, because it walks
	// every modifier in play. A pitched card fixes the X (altXs).
	readsX := (cost.XSlots > 0 || xLifeCeiling != noXCeiling || altXs != nil || sacFromX) &&
		e.g.CastPriceReadsXForEffect(cost, castQuery(0, nil, nil))
	fixedX := 0
	if altXs != nil {
		fixedX = altXs[0]
	}
	solve := func(modeCost game.ParsedCost, targets []game.TargetRef, sacs []uuid.UUID, floor, ceiling, reserved int) (pricedCast, bool) {
		if readsX && altXs == nil {
			return e.solveCastPerX(func(x int) (game.ParsedCost, error) {
				return priceAt(modeCost, x, targets, sacs)
			}, spend, floor, ceiling, reserved, lifeAllowed, delvePool)
		}
		priced, err := priceAt(modeCost, fixedX, targets, sacs)
		if err != nil {
			return pricedCast{}, false
		}
		return e.solveCastAtPrice(priced, spend, floor, ceiling, reserved, lifeAllowed, delvePool)
	}

	total := e.opts.MaxExpansionPerSource
	emit := e.castMoveEmitter(g, card, cardSpec, from, offer, optional, chosen, giftTo, altOpponent, teamIDs, conspireIDs, blightIDs, revealIDs, beholdType, exileIDs, returnIDs, handExile, exileCardIDs, branch, addCost, spend)
	// #1013: the first announcement the expansion makes, kept so the
	// ALTERNATIVE cost payments can be offered against it below.
	var first *announcedCast
	// #2681, ADR 0065 §6: the budget is spent MODES-outermost. Each
	// mode selection is walked on its own, up to the whole budget, into
	// queued[i]; the moves offered are then taken round-robin across
	// the selections, so every selection gets one announcement before
	// any gets a second. Before this the first selection's target
	// product could spend the whole budget: Mystic Confluence's
	// [bounce, bounce, bounce] over ten creatures crowded out
	// [draw, draw, draw].
	queued := make([][]announcedCast, len(modeSets))
modeLoop:
	for si, modes := range modeSets {
		budget := total
		// Spree (CR 702.172a): this selection's own mana joins the
		// base cost at the same point printedCostLocked adds it
		// (ADR 0073 §3's precedence), so the price this candidate is
		// judged against is exactly what CastSpell will charge for it
		// (#544). A no-op — modeCost equals cost — for a ModeSpec with
		// no Cost on any option, which is every modal card before S45.
		modeCost, err := game.AddModeCostMana(cost, modeSpec, modes)
		if err != nil {
			continue
		}
		x, xMin := 0, xFloor
		// #1677: how many Phyrexian symbols this announcement pays with
		// life — solved with X, because striking a symbol changes what
		// X the pool can afford (the same pair affordablePayment solves
		// for an ability).
		phyLife := 0
		// #1242: the priced cost the X was solved against, kept for the
		// per-payment affordability check in the expansion below. Solved
		// per MODE SELECTION now rather than once for the card, because
		// modeCost — and so this price — can differ between selections
		// (Spree, S45). Since #1677 it is the cost LEFT FOR MANA once
		// the life has struck its symbols; printedAll is the cost
		// before the strike, which the all-life payment below reads.
		var pricedAll, printedAll game.ParsedCost
		// ADR 0100 §6: the delve payment the X was solved with — the
		// fewest cards that make the cast affordable — and the full
		// budget, which is offered once, against the first announcement.
		var delveIDs []uuid.UUID
		var delveFull *delvePayment
		// ADR 0100 §6: a variable sacrifice is priced per payment below,
		// because its count changes the price — so there is no one
		// up-front price to gate on. A Torgaar the seat cannot afford at
		// full price may well be affordable with three creatures
		// sacrificed.
		if !perTarget && !perSac {
			pay, ok := solve(modeCost, nil, nil, xFloor, xLifeCeiling, lifeReserved)
			if !ok {
				continue
			}
			x, xMin, phyLife, pricedAll, printedAll = pay.x, pay.xMin, pay.phyrexianLife, pay.cost, pay.printed
			delveIDs, delveFull = pay.delve, pay.delveFull
		}
		// The budget is spent MODES-outermost: every mode selection
		// gets at least one target set before any gets a second, so a
		// bot is never offered only the first bullet of a charm
		// (ADR 0065 §6).
		steps := game.AnnouncedClauses(cardSpec, modeSpec, modes)
		// #1657: a divided amount read off the board or off the offer
		// this expansion claims (Avacyn's Judgment's madness X), sized
		// exactly as CastSpell's gate will size it.
		e.g.BindDivideAmountsForEffect(steps, game.DivideAmountArgs{
			Controller: e.seat, Source: card.InstanceID, AltCost: offerKey(offer),
		})
		// #619, CR 601.2c. Crackle with Power's target count IS X
		// ("deals five times X damage to each of up to X targets"),
		// and the announce path refuses any cast where the two
		// disagree. So for such a step the enumerator does not pick an
		// X and a target list independently — it picks the targets,
		// and the X it announces is how many it picked.
		xSteps := stepsCountedByX(steps)
		if len(xSteps) > 0 {
			if modeCost.XSlots == 0 && !sacFromX {
				// The step's X is announced by a cost this package
				// cannot price — Waterbender's Restoration's
				// waterbend {X}, paid by tapping artifacts and
				// creatures. The only announcement the enumerator
				// could make for it is X=0, which buys no targets and
				// a spell that does nothing, and any larger one would
				// be a move the engine refuses for an unpaid cost. So
				// the cast is not enumerable, the same answer an
				// unparseable cost gets.
				continue
			}
			// The arities to generate are bounded by the largest X
			// the seat could announce. Under a per-target price that
			// is not known until each set is priced, so open the step
			// to MaxX and let the affordability check below drop what
			// cannot be paid; the budget caps the expansion either
			// way.
			bound := x
			if perTarget {
				bound = e.opts.MaxX
				// ADR 0122 §6.2: a step with more legal targets than
				// MaxX had arities the cap closed.
				e.noteXCountedTargets(castSrc, steps, xSteps)
			}
			// ADR 0100 §6: "Sacrifice X creatures. Destroy X target
			// creatures" — X is the sacrifice count, so the arities are
			// bounded by the permanents the seat can sacrifice.
			if sacFromX {
				bound = min(len(sacOrdered), e.opts.MaxX)
				if len(sacOrdered) > e.opts.MaxX {
					e.noteCut(CapMaxX, len(sacOrdered)-e.opts.MaxX, true)
				}
			}
			if bound < 1 {
				continue
			}
			steps = openXCountedSteps(steps, bound)
		}
		// #1559: "with mana value X or less" is judged under the X
		// the cast will announce. Bound to the largest X the seat can
		// pay, so the sets built below are ones the engine accepts at
		// that X; a set priced lower per target is re-checked in the
		// loop against its own X.
		xBound := game.StepsBoundByX(steps)
		if xBound {
			game.BindStepsXForEffect(steps, x)
		}
		// bot281: what each chosen bullet declares it does to its pick
		// is told to the seat's order (mode_step_facts.go).
		targetSets := e.legalStepSetsWith(castSrc, steps, budget, modeStepFactsOf(modeSpec, steps))
		// #9974: "up to X" whose X does more than count the targets
		// (TargetSpec.XBeyondTargets: Pest Infestation's Pests) is also
		// offered with no targets at the largest X the seat can pay. It
		// is walked last, so it displaces no target set the budget took
		// before, and it is the one cast left when nothing is targetable.
		noTargetX := !sacFromX && xStepsBeyondTargets(steps, xSteps)
		if noTargetX {
			targetSets = append(targetSets, nil)
		}
		if len(targetSets) == 0 {
			continue
		}
		for _, targets := range targetSets {
			// #3860, CR 601.2f: the life the targets add to the cast.
			// A seat that can't pay it (CR 119.4, once, of the whole
			// total) is not offered the set -- a player who can't pay
			// can't target it -- and the life it does pay is held back
			// from every other use of the life total: the Phyrexian
			// symbols, and the "pay X life" ceiling.
			// #5240: a collect evidence X sized by the targets is paid
			// from the graveyard, and a set whose X the graveyard can't
			// reach is a cast the engine refuses (CR 118.3).
			if _, ok := e.exileCardsForTargets(addCost, exileCardIDs, targets); !ok {
				continue
			}
			taxLife := e.g.CastTargetTaxForEffect(e.seat, card, targets)
			setReserved, setLifeCeiling := lifeReserved, xLifeCeiling
			if taxLife > 0 {
				setReserved += taxLife
				if !e.g.CanPayLifeToCastOrActivateWith(e.p, setReserved, e.worldBars()) {
					continue
				}
				if lc := xCeilingFromCost(addCost, payableLife-taxLife); lc < setLifeCeiling {
					setLifeCeiling = lc
				}
			}
			setX, setXMin, setLife := x, xMin, phyLife
			setCost, setPrinted := pricedAll, printedAll
			setDelve, setDelveFull := delveIDs, delveFull
			if perTarget {
				// §14: priced with this set's targets. An unaffordable
				// set is skipped before any budget is spent on it, so
				// a Fireball the seat can pay for at one target is not
				// crowded out by the three-target sets it cannot.
				pay, ok := solve(modeCost, targets, nil, xFloor, setLifeCeiling, setReserved)
				if !ok {
					continue
				}
				setX, setXMin, setLife, setCost, setPrinted = pay.x, pay.xMin, pay.phyrexianLife, pay.cost, pay.printed
				setDelve, setDelveFull = pay.delve, pay.delveFull
			}
			// The payments this target set is offered with. For
			// "sacrifice X … destroy X target …" the targets fix X, and
			// so the ONE payment: the first X of the payment order (ADR
			// 0100 §6 — for the X form the X search and the payment are
			// a single dimension).
			sacSets := sacrificeSets
			if len(xSteps) > 0 {
				// setX is the largest announcement this seat can pay
				// for; a set that filled more X-counted slots than
				// that is a cast it cannot make. The cost is monotonic
				// in X, so the comparison is the whole affordability
				// check. For a sacrifice-X card the bound is the
				// permanents it can sacrifice instead.
				k, ok := announcedXCount(steps, xSteps, targets)
				if ok && k == 0 && noTargetX && len(targets) == 0 {
					k = setX
				}
				if !ok || k < 1 {
					continue
				}
				if sacFromX {
					if k > len(sacOrdered) {
						continue
					}
					sacSets = [][]uuid.UUID{sacOrdered[:k]}
				} else if k > setX {
					continue
				} else if readsX && k < setX {
					// #9406: the smaller X has a price of its own.
					var tgts []game.TargetRef
					if perTarget {
						tgts = targets
					}
					pay, ok := solve(modeCost, tgts, nil, k, k, setReserved)
					if !ok {
						continue
					}
					setLife, setCost, setPrinted = pay.phyrexianLife, pay.cost, pay.printed
					setDelve, setDelveFull = pay.delve, pay.delveFull
				}
				setX = k
			}
			if xBound && setX != x && !e.g.TargetsWithinXForEffect(steps, targets, setX) {
				continue
			}
			// #1563: a divided clause needs a share of at least 1 per
			// target out of the amount this X gives, so a set with more
			// targets than that is a cast the engine refuses (#544).
			dist, ok := game.EvenDistribution(steps, targets, setX)
			if !ok {
				continue
			}
			dist = lethalFirstDistribution(e.g, e.seat, targets, dist)
			for _, discards := range discardSets {
				for _, sacs := range sacSets {
					if budget <= 0 {
						e.budgetSpent()
						continue modeLoop
					}
					payX, payXMin, payLife, payCost, payPrinted := setX, setXMin, setLife, setCost, setPrinted
					payDelve, payDelveFull := setDelve, setDelveFull
					if perSac {
						// ADR 0100 §6: priced with THIS payment's count,
						// through the pricer CastSpell charges with — the
						// discount (CostQuery.Sacrificing) and, for the X
						// form, the X the count announces.
						if sacFromX {
							payX = len(sacs)
						}
						var tgts []game.TargetRef
						if perTarget {
							tgts = targets
						}
						floor, ceiling := xFloor, setLifeCeiling
						if readsX && (sacFromX || len(xSteps) > 0) {
							floor, ceiling = payX, payX
						}
						pay, ok := solve(modeCost, tgts, sacs, floor, ceiling, setReserved)
						if !ok {
							continue
						}
						if !sacFromX {
							if len(xSteps) == 0 {
								payX, payXMin = pay.x, pay.xMin
							} else if pay.x < payX {
								continue
							}
						}
						payLife, payCost, payPrinted = pay.phyrexianLife, pay.cost, pay.printed
						payDelve, payDelveFull = pay.delve, pay.delveFull
					}
					if altXs != nil {
						// #3175: the pitched card's mana value IS the X this
						// cast announces. The offer's price has no {X} slot,
						// so the mana the move charges does not move with it.
						payX = altXs[0]
					}
					// #1242: CastSpell's auto-tap will not spend a card
					// or permanent this cast names to its additional cost
					// (game.CastAutoTapExclusions), so the affordability
					// solved above — with nothing named — has to hold with
					// these named. Village Rites naming the Eldrazi Spawn
					// that was also its {B} is a cast the engine refuses;
					// offering it is #544.
					//
					// #1703: and the same for the creatures tapped to
					// teamwork — a Llanowar Elves in the team cannot
					// also make the {G}.
					//
					// #1727: and for the alternative cost's own card
					// component — an Eldrazi Spawn named to Dread
					// Return's "sacrifice three creatures" cannot also
					// make the {1} a Thalia adds to the flashback.
					//
					// #5247: and for the permanent a return cost names — a
					// Treasure returned to Fear of Isolation cannot also be
					// cracked for its {U} (it may still tap for mana, as a
					// sacrificed one may).
					if len(discards)+len(sacs)+len(teamIDs)+len(conspireIDs)+len(blightIDs)+len(altCostSets[0])+len(returnIDs) > 0 &&
						!e.canPayExcluding(payCost, payX, spend.WithLifeOwed(castLifeOwed(setReserved, payLife, payX, lifeAllowed, payCost)), game.CastAutoTapExclusions(game.CastSpellParams{
							DiscardIDs:   discards,
							SacrificeIDs: sacs,
							TeamworkIDs:  teamIDs,
							ConspireIDs:  conspireIDs,
							BlightIDs:    blightIDs,
							AltCostIDs:   altCostSets[0],
							ReturnIDs:    returnIDs,
						}, offer)) {
						continue
					}
					budget--
					// ADR 0122 §6.2: the X this cast announces is an open
					// set from the offer floor up to the largest X the
					// seat can pay — but only where nothing else in the
					// move is fixed by that X: a target count or a
					// "mana value X or less" bound, a division, a
					// sacrifice count, a delve payment sized to it — or
					// the graveyard cards an "exile X cards" cost names
					// (#1948), which number exactly the announced X.
					var xv *MoveValue
					exileX := addCost != nil && ((addCost.ExileCards != nil && addCost.ExileCards.CountFromX) || addCost.DiscardX)
					if (modeCost.XSlots > 0 || (addCost != nil && (addCost.PayLifeX || addCost.BlightX || addCost.ChoosesNumber))) &&
						len(xSteps) == 0 && !xBound && !varSac && dist == nil && len(payDelve) == 0 && !exileX {
						xv = openX(payXMin, payX)
					}
					queued[si] = append(queued[si], announcedCast{
						modes:     modes,
						targets:   targets,
						x:         payX,
						life:      payLife,
						base:      modeCost,
						cost:      payCost,
						printed:   payPrinted,
						dist:      dist,
						discards:  discards,
						sacs:      sacs,
						team:      teamIDs,
						conspire:  conspireIDs,
						blight:    blightIDs,
						alt:       altCostSets[0],
						delve:     payDelve,
						delveFull: payDelveFull,
						xv:        xv,
						offer:     offer,
						bound:     boundSteps(xBound, steps),
					})
				}
			}
		}
	}
	budget := total
	take := roundRobin(queued, budget)
	for si, n := range take {
		budget -= n
		if n < len(queued[si]) {
			// ADR 0122 §6.2: an announcement the budget never offered.
			e.budgetSpent()
		}
		for i := range queued[si][:n] {
			a := &queued[si][i]
			if first == nil {
				first = a
			}
			emit(altCostSets[0], a.modes, a.targets, a.x, a.life, a.cost, a.dist, a.discards, a.sacs, a.delve, a.xv)
		}
	}
	// #9783: a target set whose mana values the X bounds ("with mana value
	// X or less": Finale of Promise) was announced at the largest X the
	// mana pays. The smallest X the policy names (Options.OfferX) that
	// still fits the set's targets is offered too, out of the leftover
	// budget for the #1013 reason, so the rest of the mana is left for
	// another cast. Only where nothing else in the cast reads the X.
	if e.opts.OfferX != nil {
		for si, n := range take {
			for i := range queued[si][:n] {
				a := &queued[si][i]
				if len(a.bound) == 0 || len(a.targets) == 0 || a.life > 0 || a.dist != nil || len(a.delve) > 0 || a.cost.XSlots == 0 {
					continue
				}
				x, ok := e.smallestBoundX(card.InstanceID, a, xFloor, spend)
				if !ok {
					continue
				}
				if budget <= 0 {
					e.budgetSpent()
					break
				}
				budget--
				emit(altCostSets[0], a.modes, a.targets, x, a.life, a.cost, a.dist, a.discards, a.sacs, a.delve, a.xv)
			}
		}
	}
	// #1013: the ALTERNATIVE payments, out of whatever expansion budget
	// the target walk did not use — never out of ITS budget. ADR 0033
	// §1's corollary is that a variable in a COST must not become an
	// arity of the target cross product, and a payment that displaced
	// a target would be exactly that. An Uro with no targets has
	// eleven unspent and gets its alternatives; a removal spell with an
	// escape cost over a wide board spends its budget on targets and
	// gets none.
	//
	// They repeat the FIRST announcement, because that is what they
	// are: the same spell with the same targets at a different price.
	if first == nil {
		return
	}
	// #1677: the ALL-LIFE payment of the first announcement, out of
	// the same leftover budget and for the same reason — it is the
	// same spell with the same targets at a different price, so it
	// must not displace a target set. See castPayment for why this is
	// the one extra count offered.
	if (budget > 0 || e.report) && lifeAllowed {
		if n, reduced, ok := e.allLifePayment(first, spend, lifeReserved+e.g.CastTargetTaxForEffect(e.seat, card, first.targets)); ok {
			if budget <= 0 {
				// ADR 0122 §6.2: offered out of the leftover budget,
				// and there was none.
				e.budgetSpent()
			} else {
				budget--
				emit(altCostSets[0], first.modes, first.targets, first.x, n, reduced, first.dist, first.discards, first.sacs, first.delve, first.xv)
			}
		}
	}
	// ADR 0100 owner decision 3: the FULL delve payment of the first
	// announcement, out of the leftover budget for the #1013 reason — it
	// is the same spell with the same targets, paid with more of the
	// graveyard and less mana, and must not displace a target set.
	// Murktide Regent and Soulflayer want it; the policy prices the fuel
	// either way.
	if (budget > 0 || e.report) && first.delveFull != nil && e.delveFullAffordable(first, spend) {
		if budget <= 0 {
			e.budgetSpent()
		} else {
			budget--
			emit(altCostSets[0], first.modes, first.targets, first.delveFull.x, first.life, first.delveFull.cost, first.dist, first.discards, first.sacs, first.delveFull.ids, nil)
		}
	}
	// #6711: more announcements of an open X, named by the policy
	// (Options.OfferX), out of the leftover budget for the #1013 reason.
	// An X paid in life is offered only where the mana cost has no {X}
	// slot, so the price the first announcement solved is the price of
	// every one. #8259: an X paid in mana alone (Thieving Skydiver's
	// kicker {X}) is offered at the mana it charges, which the emitter
	// stamps for each. The move's open range (ADR 0122 §6.2) already says
	// each is payable with the rest of its params unchanged; the mana one
	// is checked again below, because mana that pays only for a large
	// enough spell (#4694) can pay for the largest X and not a smaller.
	lifeX := addCost != nil && addCost.PayLifeX && first.cost.XSlots == 0
	manaX := first.cost.XSlots > 0 && (addCost == nil || !addCost.PayLifeX && !addCost.BlightX && !addCost.ChoosesNumber)
	if e.opts.OfferX != nil && first.xv != nil && first.xv.Min != nil && first.xv.Max != nil && (lifeX || manaX) {
		lo, hi := *first.xv.Min, *first.xv.Max
		seen := map[int]bool{first.x: true}
		for _, x := range e.opts.OfferX(card.InstanceID, lo, hi) {
			if x < lo || x > hi || seen[x] {
				continue
			}
			seen[x] = true
			if manaX && !e.canPayExcluding(first.cost, x, spend, first.autoTapExclusions(first.alt)) {
				continue
			}
			if budget <= 0 {
				e.budgetSpent()
				break
			}
			budget--
			emit(altCostSets[0], first.modes, first.targets, x, first.life, first.cost, first.dist, first.discards, first.sacs, first.delve, first.xv)
		}
	}
	for i, altPaid := range altCostSets[1:] {
		if budget <= 0 {
			e.budgetSpent()
			return
		}
		// #3175: a pitch bound to X announces its own card's mana value.
		payX := first.x
		if altXs != nil {
			payX = altXs[i+1]
		}
		// #1727: the same affordability, with THIS payment's cards
		// kept away from the auto-tapper (game.CastAutoTapExclusions) —
		// a different three creatures may include the Spawn the first
		// payment left free to make the mana.
		//
		// ADR 0135 §4: and an emerge payment at ITS price, which is the
		// first announcement's less this permanent's mana value.
		payCost, ok := e.altPaymentCost(card, fromZone, first, altPaid, perTarget, varSac, g.SacrificedManaCostForEffect(addCost, optional, chosen, first.sacs))
		if ok && readsX && altXs != nil && first.life == 0 {
			// #9406: and one that announces another X at that X's price.
			var tgts []game.TargetRef
			if perTarget {
				tgts = first.targets
			}
			payCost, err = priceAt(first.base, payX, tgts, first.sacs)
			ok = err == nil
		}
		altOwed := castLifeOwed(lifeReserved+e.g.CastTargetTaxForEffect(e.seat, card, first.targets), first.life, payX, lifeAllowed, payCost)
		if !ok || !e.canPayExcluding(payCost, payX, spend.WithLifeOwed(altOwed), first.autoTapExclusions(altPaid)) {
			continue
		}
		budget--
		emit(altPaid, first.modes, first.targets, payX, first.life, payCost, first.dist, first.discards, first.sacs, first.delve, first.xv)
	}
}

// announcedCast is one announcement the expansion has already emitted:
// what an alternative-cost payment is offered AGAINST (#1013).
type announcedCast struct {
	// bound is the announcement's target steps when one of them is
	// bounded by the announced X (#9783), nil otherwise.
	bound   []game.AnnouncedClause
	modes   []int
	targets []game.TargetRef
	x       int
	// life is how many Phyrexian symbols the announcement pays with
	// life (#1677); printed is its cost before that strike, and cost
	// the mana it pays after it.
	life int
	// base is the announcement's cost before the board's modifiers (its
	// modes' mana included), the cost an emerge payment is repriced
	// from (ADR 0135 §4).
	base     game.ParsedCost
	cost     game.ParsedCost
	printed  game.ParsedCost
	dist     map[uuid.UUID]int
	discards []uuid.UUID
	sacs     []uuid.UUID
	// team and blight are the #1703 payments, excluded from the
	// auto-tap plan the all-life payment is re-checked against.
	team   []uuid.UUID
	blight []uuid.UUID
	// conspire is the creatures tapped for conspire (#5688), excluded
	// the same way.
	conspire []uuid.UUID
	// alt is the alternative cost's card payment the announcement was
	// emitted with (#1727) — excluded from the auto-tap plan like the
	// rest.
	alt []uuid.UUID
	// delve is the announcement's delve payment (ADR 0100 §6), and
	// delveFull the full-budget one offered beside it — nil when the
	// two are the same set.
	delve     []uuid.UUID
	delveFull *delvePayment
	// xv is the announcement's open X (ADR 0122 §6.2), nil when its X is
	// fixed by something else in the move.
	xv *MoveValue
	// offer is the alternative cost the announcement claims, nil for
	// none: what its payments are excluded from the auto-tap plan by.
	offer *game.AlternativeCost
}

// castEmitter writes one concrete cast move.
//
// Lifted out of the expansion loop by #1013 so the alternative-payment
// pass reuses it verbatim rather than growing a second copy of the
// label and the params — the #815 / #866 lesson at the move layer: two
// writers of one move shape drift, and the one that drifts is the one
// nobody reads.
//
// `mana` is the cost the move's affordability check paid, with its {X}
// slot still open: what the move charges once setX is announced (ADR
// 0136 §2, castManaCost).
type castEmitter func(altPaid []uuid.UUID, modes []int, targets []game.TargetRef, setX, phyLife int, mana game.ParsedCost, dist map[uuid.UUID]int, discards, sacs, delve []uuid.UUID, xv *MoveValue)

// castMoveEmitter builds that writer for one (card, zone, offer,
// optional-cost) announcement. Everything it closes over is fixed for
// the whole expansion; everything that varies is an argument.
func (e *enumerator) castMoveEmitter(
	g *game.Game,
	card game.Card,
	cardSpec *game.TargetSpec,
	from string,
	offer *game.AlternativeCost,
	optional []game.AdditionalCost,
	chosen []int,
	giftTo uuid.UUID,
	altOpponent uuid.UUID,
	teamIDs, conspireIDs, blightIDs, revealIDs []uuid.UUID,
	beholdType string,
	exileIDs, returnIDs, handExile, exileCardIDs []uuid.UUID,
	branch *int,
	paying *game.AdditionalCost,
	spend game.ManaSpendContext,
) castEmitter {
	// #1918: fixed for the whole expansion — it reads the offer and the
	// board, never the targets (a cast it applies to has none).
	idle := e.idleCastHint(card, offer, chosen)
	modeSpec := game.ModeSpecFor(game.CatalogKey(card))
	// #2877: what the face being cast declares it answers, read once;
	// the modes vary per announcement (castAnswersOf).
	ownPurpose := game.CardPurposeOfPtr(&card)
	ownAnswers := ownPurpose.Answers
	permType := e.permType
	exilePool := exileCardIDs
	var discardXPool []uuid.UUID
	if paying != nil && paying.DiscardX {
		discardXPool = g.AdditionalDiscardOptionsForEffect(e.seat, card.InstanceID, paying)
	}
	// #6122: "return X …" — the permanents a move at X returns, in the
	// payment order the view ships.
	var returnXPool []uuid.UUID
	if paying != nil && game.ReturnToHandCountFromX(paying.ReturnToHand) {
		returnXPool = g.SacrificePaymentOrderForEffect(
			g.ReturnToHandOptionsForEffect(e.seat, card.InstanceID, paying.ReturnToHand), card.InstanceID)
	}
	// #5390: the offer's counter removal, ONE payment by the activation's
	// own rule (counterPaymentChoices: drain the creatures holding the
	// most first), from the walk the engine validates against. An offer
	// the board cannot pay was dropped by CastOffersForLocked; the check
	// is kept because this is the function that writes the payment.
	counters, ok := castCounterChoice(g, e.seat, card, offer)
	if !ok {
		return func([]uuid.UUID, []int, []game.TargetRef, int, int, game.ParsedCost, map[uuid.UUID]int, []uuid.UUID, []uuid.UUID, []uuid.UUID, *MoveValue) {
		}
	}
	// #5458 (S82), CR 107.3c: a spell whose X is one opponent's count
	// (Spoils of War) is offered only at one of the counts.
	definedX := game.DefinedXFor(game.CatalogKey(card))
	allowedX := g.DefinedXValuesForEffect(e.seat, definedX)
	return func(altPaid []uuid.UUID, modes []int, targets []game.TargetRef, setX, phyLife int, mana game.ParsedCost, dist map[uuid.UUID]int, discards, sacs, delve []uuid.UUID, xv *MoveValue) {
		if definedX != nil && !slices.Contains(allowedX, setX) {
			return
		}
		// #1948: an "exile X cards" cost names exactly the announced X.
		exileCardIDs := exileCardsForX(paying, exilePool, setX)
		// #6122: and a "return X …" cost names exactly X permanents.
		returnIDs := append(append([]uuid.UUID(nil), returnIDs...), returnPermanentsForX(paying, returnXPool, setX)...)
		// #6145: a "discard X cards" cost names exactly the announced X.
		discards = append(discards, discardCardsForX(paying, discardXPool, setX)...)
		// #5240: or the cards a collect evidence X sized by these targets
		// exiles. The target loop has already dropped a set the graveyard
		// cannot pay for.
		exileCardIDs, ok := e.exileCardsForTargets(paying, exileCardIDs, targets)
		if !ok {
			return
		}
		label := "Cast " + card.Name
		switch from {
		case "command":
			label += " from the command zone"
		case "graveyard", "exile", "library":
			label += " from " + from
		case "outside":
			// #3955: a model tier reads this line, and "outside" alone
			// is not a place.
			label += " from outside the game"
		}
		// #2167: which of the card's types a per-type permission spends.
		if permType != "" {
			label += " as " + game.PermissionTypeArticle(permType)
		}
		if setX > 0 {
			label += fmt.Sprintf(" for X=%d", setX)
		}
		// #673: the price. A flashed-back Faithless Looting, an escaped
		// Uro and a hard-cast one are otherwise the same line in the
		// move log, and a bot eval that cannot tell them apart cannot
		// explain why the bot escaped.
		label += altCostLabel(g, offer, altPaid)
		// ADR 0073: the kicked and unkicked casts are otherwise the
		// same line in the move log, and a bot eval that cannot tell
		// them apart cannot explain why the bot kicked.
		label += optionalCostLabel(optional, chosen)
		// ADR 0100: the two branches of an either/or cost are otherwise
		// the same line in the move log.
		if branch != nil && paying != nil {
			label += " (" + paying.Label + ")"
		}
		if giftTo != uuid.Nil {
			label += " → " + playerName(g, giftTo)
		}
		if phyLife > 0 {
			label += phyrexianLifeLabel(phyLife)
		}
		// #3860: and the life a taxed permanent among the targets
		// charges, so the move log, a model seat and an MCP client read
		// what naming it costs.
		targetTax := g.CastTargetTaxForEffect(e.seat, card, targets)
		if targetTax > 0 {
			label += fmt.Sprintf(" paying %d life for what it targets", targetTax)
		}
		// #3402: the creature an exile-a-permanent cost gives up, named in
		// the move so a bot trace, a model seat and an MCP client read it.
		label += exileLabel(g, exileIDs)
		// #5247: and the permanent a return-a-permanent cost sends back.
		label += returnLabel(g, returnIDs)
		// #3175: and the hand cards a March exiles for its discount.
		label += exileLabel(g, handExile)
		// #3536: and the graveyard cards an exile-cards cost gives up.
		label += exileLabel(g, exileCardIDs)
		// #3868: and the permanents a mandatory tap cost taps — a Vampire
		// tapped for New Blood is a blocker the seat gives up.
		// #4092: or a replicate cost's Horrors.
		if paying != nil && !paying.TapOthers.Empty() || optionalTaps(optional, chosen) {
			label += tapLabel(g, teamIDs)
		}
		// #5688: and the two creatures conspire taps.
		label += tapLabel(g, conspireIDs)
		// #7706: and the creatures or artifacts convoke or improvise taps.
		label += tapLabel(g, e.castTaps)
		// ADR 0100: the delved and the undelved casts are otherwise the
		// same line in the move log.
		if len(delve) > 0 {
			label += fmt.Sprintf(" delving %d", len(delve))
		}
		// ADR 0100 §6: the counts of a variable sacrifice are otherwise
		// the same line in the move log.
		if paying != nil && paying.SacrificeAll {
			// #2097: said outright, so a model seat or an MCP client
			// reading the move list sees it gives up its whole board.
			label += sacrificeAllLabel(g, paying, sacs)
		} else {
			// Every sacrifice is named, a fixed "sacrifice a creature"
			// too: until 2026-10-14 only a variable count was, so
			// Village Rites and Diabolic Intent were a run of identical
			// "Cast" moves and an agent seat sacrificed its own
			// commander without knowing.
			label += sacrificeLabel(g, sacs)
		}
		// The same for a discard paid as an additional cost.
		label += discardLabel(g, discards)
		// #5390: and for the counters the offer removes.
		label += castCounterLabel(g, counters)
		// #2681: the modes, so two moves with the same targets and
		// different modes are told apart (Prismari Command's [0,1] and
		// [0,2] at the same two targets).
		label += modesLabel(modeSpec, modes)
		label += targetLabel(g, targets, e.seat)
		targetsStack := targetsStackObject(g, targets)
		answers := castAnswersOf(ownAnswers, modeSpec, modes, offer)
		// #7705: an extra-combat grant answers no combat of an opponent's.
		if castExtraCombatGrant(ownPurpose, modeSpec, modes, offer) {
			defer e.ownCombatGrantsOnly()()
		}
		// #6677, #6678: the sources the policy would rather keep, kept
		// away from the auto-tapper while this payment stays affordable.
		// The exclusions are CastSpell's own for these payments
		// (game.CastAutoTapExclusions), so the affordability asked here
		// is the one the engine plans against.
		locks := e.keepLocks(card.InstanceID, mana, setX, spend, game.CastAutoTapExclusions(game.CastSpellParams{
			DiscardIDs:        discards,
			SacrificeIDs:      sacs,
			TeamworkIDs:       teamIDs,
			ConspireIDs:       conspireIDs,
			BlightIDs:         blightIDs,
			AltCostIDs:        altPaid,
			ReturnIDs:         returnIDs,
			ExilePermanentIDs: exileIDs,
		}, offer))
		valueOnly := castValueOnly(g, answers, targetsStack, sacs, exileIDs, returnIDs, altPaid)
		e.add(Move{
			Type:   TypeCastSpell,
			Player: e.seat,
			Kind:   KindCast,
			Label:  label,
			Source: card.InstanceID,
			// CR 119.4: the life half of the offer is a price Params
			// cannot name, so a policy reading only the payload would
			// price Force of Will's pitch as free. See MoveCost.
			// #1677: and the Phyrexian symbols this move pays with
			// life, which Params names only as a count.
			// ADR 0100: and a branch's fixed "pay 3 life", and an
			// announced optional cost's ("Buyback—Pay 4 life", #5782).
			// ADR 0129 §5: and the energy the cast pays — the offer's
			// and a replicate's, once per payment.
			// ADR 0136 §2: and the mana it charges in all, which the
			// printed cost on the CardView is not (castManaCost), so a
			// cast always carries a Cost.
			// #5390: and the counters the offer removes, priced against
			// the creatures they come off as an activation's are.
			Cost: withCounterPrices(withTargetTax(withCastMana(withEnergy(withPhyrexianLife(moveCost(offerLife(offer)+branchLife(paying)+optionalLife(optional, chosen)+g.CommanderTaxLifeForEffect(e.seat, card, from), 0), phyLife),
				game.CastEnergyOwed(offer, nil, optional, chosen)), castManaCost(mana, setX)), targetTax), counters.prices()),
			// A modal spell may have a counter mode and a burn mode
			// in the same expansion (Cryptic Command); the flag is
			// per ANNOUNCEMENT, not per card, so only the modes that
			// actually chose a stack target come back flagged.
			TargetsStack: targetsStack,
			HasTargets:   hasTargets(targets),
			// #2877: an announcement declared to answer nothing.
			ValueOnly: valueOnly,
			// #4734: whether the announcement's declared answers match
			// the window.
			// #6523: and a cast aimed at the seat's own trigger on top
			// of the stack answers it.
			// #7048: and a cast from an over-size hand at the seat's own
			// empty end step answers the cleanup discard.
			// #7132: and a cast with no verdict that targets a creature
			// in the seat's fight, once blockers are declared.
			// #7391: and "target creature can't be blocked" only at the
			// seat's attacker, before blocks.
			// #7416: and a redirect only when it moves an opponent's
			// item off the seat or something of the seat's.
			// #7467: and not when its every target is the seat's own
			// spell or ability, under an opponent's item.
			// #7816: and a value cast answers nothing in the seat's own
			// combat, with its postcombat main phase to come.
			// #7991: nor does any cast with no verdict in the seat's own
			// declare attackers step with nothing attacking.
			// #7906: and a cast whose every target is an opponent's item
			// under their harmless items waits until it is on top.
			// #7787: and a counter whose every target can't be countered
			// answers nothing. #7805: nor does one at a spell the seat's
			// own counter already targets.
			// #10095: and a removal aimed at a permanent an opponent's
			// ability is equipping or protecting answers it.
			AnswersNow: e.answerWindow().buriedTargetVerdict(targets, e.answerWindow().ownDeclareIdleVerdict(e.answerWindow().ownTriggerVerdict(targets, ownPurpose.Targets, false,
				e.answerWindow().ownStackOnlyVerdict(targets, ownPurpose.Targets,
					e.answerWindow().handSizeVerdict(card.InstanceID,
						e.answerWindow().combatTargetVerdict(targets, ownPurpose.Targets, pickedUnder{cardSpec, modeSpec, modes}, answers.Has(game.AnswerRemove),
							e.answerWindow().targetedEvasionVerdict(ownPurpose, targets, len(sacs) > 0,
								e.answerWindow().redirectVerdict(g, targets, ownPurpose.Targets,
									e.answerWindow().ownCombatValueVerdict(g, valueOnly, castCombatCounts(ownPurpose, modeSpec, modes, offer), targets,
										e.answerWindow().counterVerdict(g, e.seat, targets, ownPurpose.Targets, answers, modeSpec != nil,
											e.answerWindow().removeTargetVerdict(targets, answers, targetsStack, e.answerWindow().castAnswersNow(g, &card, answers, targetsStack, castDraws(ownPurpose, modeSpec, modes, offer), castBlockersFromCombat(ownPurpose, modeSpec, modes, offer), castPreventsCombatOnly(ownPurpose, modeSpec, modes, offer), castPreventsYouOnly(ownPurpose, modeSpec, modes, offer), castManaOnly(ownPurpose, offer), sacs, exileIDs, returnIDs, altPaid)),
											sacs, exileIDs, returnIDs, altPaid, blightIDs)))))))))),
			IdleHint: idle,
			Value:    xv,
			Params: mustJSON(castParams{
				InstanceID:         card.InstanceID.String(),
				FromZone:           from,
				AlternativeCost:    offerKey(offer),
				AltCostIDs:         idStrings(altPaid),
				CounterSourceIDs:   counters.wireIDs(),
				CounterCounts:      counters.wireCounts(),
				CounterKind:        counters.wireKind(),
				CounterKinds:       counters.wireKinds(),
				PhyrexianLife:      phyLife,
				Targets:            wireTargets(targets),
				Modes:              modes,
				XValue:             setX,
				DiscardIDs:         idStrings(discards),
				SacrificeIDs:       idStrings(sacs),
				OptionalCosts:      chosen,
				CostBranch:         branch,
				TeamworkIDs:        idStrings(teamIDs),
				ConspireIDs:        idStrings(conspireIDs),
				BlightIDs:          idStrings(blightIDs),
				RevealIDs:          idStrings(revealIDs),
				BeholdType:         beholdType,
				ChosenCreatureType: castCreatureTypeWire(card),
				ExilePermanentIDs:  idStrings(exileIDs),
				ReturnIDs:          idStrings(returnIDs),
				ExileFromHandIDs:   idStrings(handExile),
				ExileIDs:           idStrings(exileCardIDs),
				DelveIDs:           idStrings(delve),
				TapIDs:             idStrings(e.castTaps),
				Distribution:       distributionWire(dist),
				GiftOpponent:       giftWire(giftTo),
				AltCostOpponent:    giftWire(altOpponent),
				Strict:             true,
				AutoTap:            true,
				LockedSources:      idStrings(locks),
				FloatFor:           e.floatForWire(card.InstanceID),
				// ADR 0034: `card` has already had SetFace applied by
				// the caller, so ActiveFace IS the face this move casts.
				Face: card.ActiveFace,
				Fuse: card.Fused,
				// #2167: set only when the card has a choice to make.
				PermissionType: permType,
			}),
		})
	}
}

// castCounterChoice is the one counter payment a cast under `offer`
// writes (#5390): the activation's own rule (counterPaymentChoices: drain
// the permanents holding the most first), from the walk the engine
// validates against. The zero choice and true for an offer that removes
// no counters; false when the board cannot pay.
//
// #5679: an offer that removes X counters (Light Up the Night's
// flashback) has no printed count to cover, and the activation's answer
// for a variable among cost, every counter there is, would spend every
// planeswalker the seat controls. The cast's payment leaves one counter
// on each permanent instead, so a planeswalker pays without dying, and
// falls back to every counter only when that would remove fewer than the
// floor. The total is the X the cast announces.
func castCounterChoice(g *game.Game, seat uuid.UUID, card game.Card, offer *game.AlternativeCost) (counterChoice, bool) {
	if offer == nil || offer.RemoveCounters == nil {
		return counterChoice{}, true
	}
	rc := offer.RemoveCounters
	opts := g.CounterCostOptionsForEffect(seat, card.InstanceID, rc)
	if offer.CountersDefineX() {
		spare := counterChoice{fromOther: true, explicitCounts: true}
		for _, o := range opts {
			for _, k := range o.Kinds {
				if k.Kind != rc.Counter || k.Count < 2 {
					continue
				}
				spare.parts = append(spare.parts, counterPart{cardID: o.CardID, kind: k.Kind, n: k.Count - 1})
				spare.total += k.Count - 1
				if k.Count > spare.count {
					spare.count = k.Count
				}
			}
		}
		if spare.total >= rc.N && spare.total > 0 {
			return spare, true
		}
	}
	choices := counterPaymentChoices(opts, rc)
	if len(choices) == 0 {
		return counterChoice{}, false
	}
	return choices[0], true
}

// castCounterLabel names the counters a cast's counter removal takes
// (#5390): " (removing 4 +1/+1 counters from Grizzly Bears, 2 oil
// counters from Steel Golem)". Empty for a cast that removes none, so
// every other move's label is unchanged.
func castCounterLabel(g *game.Game, cc counterChoice) string {
	if len(cc.parts) == 0 {
		return ""
	}
	parts := make([]string, len(cc.parts))
	for i, p := range cc.parts {
		kind := ""
		if p.kind != "" {
			kind = p.kind + " "
		}
		word := "counters"
		if p.n == 1 {
			word = "counter"
		}
		parts[i] = fmt.Sprintf("%d %s%s from %s", p.n, kind, word, cardName(g, p.cardID))
	}
	return " (removing " + strings.Join(parts, ", ") + ")"
}

// withCounterPrices adds every part of a counter payment to a
// (possibly nil) MoveCost, as an activation's are (#5390).
func withCounterPrices(c *MoveCost, prices []CounterPrice) *MoveCost {
	for _, p := range prices {
		c = withCounterPrice(c, p)
	}
	return c
}

// idleCastHint is Move.IdleHint for a cast under `offer` (#1918): the
// player-facing reason an overloaded spell would do nothing right now,
// or "" when it would do something, or when the cast is not one this
// asks about.
//
// Only an offer that DELETES the target clause is asked about — the
// one shape where the engine knows exactly what the spell would touch
// without being told: CR 702.96a turns "target X" into "each X", so the
// set is the clause's own filter. And it is read without the targeting
// gate (SpecCandidatesForEffect, not LegalTargetsForEffect): "each" is
// not targeting (CR 702.96b), so a hexproof or shrouded permanent, or
// one with protection, is still something an overloaded Cyclonic Rift
// returns. The clause is the one the cast would have announced without
// the offer, after any optional cost that swaps it (ADR 0089 §3), as
// castMovesPayingOptional reads it.
//
// Caller holds g.mu, as for the rest of the enumeration.
func (e *enumerator) idleCastHint(card game.Card, offer *game.AlternativeCost, chosen []int) string {
	if !offer.Clears() {
		return ""
	}
	key := game.CatalogKey(card)
	spec := game.TargetSpecUnderOptionalCosts(game.TargetSpecFor(key), e.g.OptionalCostsForCastLocked(e.seat, card), chosen)
	if spec == nil {
		return ""
	}
	lt := e.g.SpecCandidatesForEffect(e.seat, spec)
	if len(lt.Players)+len(lt.Cards) > 0 {
		return ""
	}
	how := "Cast this way"
	if offer.Key == "overload" {
		how = "Overloaded"
	}
	what := "there's nothing for it to affect."
	if noun, ok := strings.CutPrefix(spec.Label, "target "); ok && noun != "" {
		what = "there's no " + noun + "."
	}
	return how + ", this does nothing right now: " + what
}

// distributionWire is a division on the wire: target id string →
// share. Nil for the announcement that divides nothing.
func distributionWire(dist map[uuid.UUID]int) map[string]int {
	if len(dist) == 0 {
		return nil
	}
	out := make(map[string]int, len(dist))
	for id, v := range dist {
		out[id.String()] = v
	}
	return out
}

// cheapestFuelFirst orders the candidates for a cost's CARD-shaped half
// so the payment the enumerator builds first is the one the seat would
// miss least (#1013).
//
// The pool arrives in ZONE order — the oldest cards in the graveyard,
// the left of the hand — which is an arbitrary answer to "which three
// cards does this Uro eat", and arbitrary is what the cap of one made
// permanent: an escape over a graveyard holding a second Uro, a
// Snapcaster target and three lands ate whichever three were oldest.
//
// A HOOK rather than a scorer here, for the reason Options.OrderTargets
// is one (ADR 0033 §1): what a card in a graveyard is worth to a seat
// is a POLICY question, and `legal` may not import `aiseat`. A seat
// with no opinion gets zone order, which is byte-identical to what it
// got before this existed.
//
// The sort is STABLE and ASCENDING in "worth keeping", so equal prices
// keep zone order and two enumerations of one board produce the same
// move list. The returned slice is fresh: the pool comes from the
// engine and must not be reordered under it.
func (e *enumerator) cheapestFuelFirst(pool []uuid.UUID) []uuid.UUID {
	return e.cheapestByFuel(pool, TargetCandidate{})
}

// cheapestDiscardCostFirst is cheapestFuelFirst for an activated ability's
// discard cost (#8544): the policy is told the card would be discarded
// (TargetCandidate.Discard), so it may credit what the card does in the
// graveyard, and the payment offered is the one it would miss least.
func (e *enumerator) cheapestDiscardCostFirst(pool []uuid.UUID) []uuid.UUID {
	return e.cheapestByFuel(pool, TargetCandidate{Discard: true})
}

// cheapestTapFirst is cheapestFuelFirst for a cost that TAPS its
// permanents rather than spending them (ADR 0135 §1: Orim's Cure's
// creature, Battle Screech's three): the policy is asked what tapping
// each costs (TargetCandidate.Tap), and the cheapest is tapped first.
func (e *enumerator) cheapestTapFirst(pool []uuid.UUID) []uuid.UUID {
	return e.cheapestByFuel(pool, TargetCandidate{Tap: true})
}

// cheapestByFuel orders pool by the policy's OrderCostFuel, asking about
// each card as `as` with its ID filled in.
func (e *enumerator) cheapestByFuel(pool []uuid.UUID, as TargetCandidate) []uuid.UUID {
	if e.opts.OrderCostFuel == nil || len(pool) < 2 {
		return pool
	}
	out := append([]uuid.UUID(nil), pool...)
	price := make(map[uuid.UUID]float64, len(out))
	for _, id := range out {
		c := as
		c.ID = id
		price[id] = e.opts.OrderCostFuel(c)
	}
	sort.SliceStable(out, func(i, j int) bool { return price[out[i]] < price[out[j]] })
	return out
}

// affordableXFrom reports whether the seat can pay cost right now —
// from the floating pool, by the auto-tapper's plan, or by the two
// together — and, for an {X} cost, the largest X it can pay, at or
// above `floor`, up to MaxX. Mirrors the engine's auto_tap + strict
// path: the pool is consulted first, then a plan is sought for what
// the pool is missing (ADR 0118 §1, the pool top-up).
//
// The floor is the announcement's lower bound, and it has two sources,
// both settled by enumeratedXFloor (x.go) before the call: a printed
// "X can't be 0" (Helm of Obedience), and #810's rule that a move
// whose whole effect is X is not worth offering at X=0. A seat that
// cannot pay for the floor has no move at all rather than a free one.
//
// The scan still starts at the floor and still breaks on the first
// unaffordable value, because the cost is monotonic in X: every
// extra point of X buys the same XSlots generic symbols. Nothing
// here enumerates a RANGE — exactly one X comes back, so X never
// enters an expansion cross product (see activatedMoves for why
// that matters).
func (e *enumerator) affordableXFrom(cost game.ParsedCost, spend game.ManaSpendContext, floor int) (int, bool) {
	return e.affordableXExcluding(cost, spend, floor, nil)
}

// affordableXExcluding is affordableXFrom with sources the payment
// may not use — the one caller is an activated ability whose cost
// includes {T}, which cannot tap its own source for mana.
func (e *enumerator) affordableXExcluding(
	cost game.ParsedCost,
	spend game.ManaSpendContext,
	floor int,
	excluded map[uuid.UUID]bool,
) (int, bool) {
	if cost.XSlots == 0 {
		// No {X}: the floor is meaningless and X is always zero.
		return 0, e.canPayExcluding(cost, 0, spend, excluded)
	}
	if floor < 0 {
		floor = 0
	}
	best, ok := -1, false
	for x := floor; x <= e.opts.MaxX; x++ {
		if e.canPayExcluding(cost, x, spend, excluded) {
			best, ok = x, true
			continue
		}
		// #4694: mana spendable only on a spell with mana value N or
		// greater pays for this spell from some larger X on, so the cost
		// is not monotonic in X across that threshold. Jump to it and
		// scan on; with no such mana floating there is nothing to jump to.
		if next, found := spend.NextManaValueX(e.p.ManaPool, x+1); found && next <= e.opts.MaxX &&
			e.canPayExcluding(cost, next, spend, excluded) {
			best, ok, x = next, true, next
			continue
		}
		break
	}
	e.noteMaxX(best, func(x int) bool { return e.canPayExcluding(cost, x, spend, excluded) })
	return best, ok
}

// `spend` is the #352 spend context — what the mana would be paid
// for — so restricted mana in the pool counts toward a cast it may
// legally fund and toward no other.
func (e *enumerator) canPay(cost game.ParsedCost, x int, spend game.ManaSpendContext) bool {
	return e.canPayExcluding(cost, x, spend, nil)
}

// canPayExcluding is canPay with sources the auto-tapper may not
// reach for. It has to mirror exactly what the engine excludes, or
// the enumerator's answer and the engine's answer disagree — which
// is the #544 failure mode, one cost component over.
func (e *enumerator) canPayExcluding(
	cost game.ParsedCost,
	x int,
	spend game.ManaSpendContext,
	excluded map[uuid.UUID]bool,
) bool {
	// #1600: the cost as this seat may pay it — widened under Chromatic
	// Orrery's "you may spend mana as though it were mana of any color"
	// — through the function every engine payment reads it with. Here,
	// in the one affordability probe the cast, activation, special
	// action, delve, waterbend and pay-unless moves all ask, so none of
	// them can offer a payment the engine would refuse or hide one it
	// would accept. #2575: with the exclusions, which a "no more than one
	// mana of each color" clause chooses its colours around, as the
	// engine's cast auto-tap does.
	//
	// #4694: and with the spell's mana value recounted for this X (CR
	// 202.3e), so mana spendable only on a spell with mana value N or
	// greater pays for an X spell whose X is large enough. A no-op for
	// anything but a cast.
	// S10-15: a {D} is paid with a land play left this turn, never with
	// mana (game.GiveUpLandDropsLocked), and the engine refuses a cast
	// that can't give one up.
	if !e.g.CanGiveUpLandDropsLocked(e.seat, cost.LandDrops) {
		return false
	}
	// #7706: a convoke or improvise payment's taps are no source of mana.
	excluded = game.WithAutoTapExclusions(excluded, e.castTaps)
	spend = spend.WithX(x)
	cost = e.g.CostAsPaidByExcludingForEffect(e.seat, spend, cost, x, excluded)
	if e.p.ManaPool.CanPayFor(cost, x, spend) {
		return true
	}
	// ADR 0118 §1: the pool and a plan TOGETHER, through the function
	// every engine auto-tap payer reads — {G} floating plus one Forest
	// pays {1}{G}, where asking the pool alone and the lands alone
	// called it unpayable twice.
	return e.canAutoTap(cost, x, spend, excluded)
}

// castLifeOwed is the life an announcement pays besides its mana (tap71,
// #8664): `reserved` (its offer's, branch's, optional costs', commander
// tax's and targets' life), 2 for each of its `phyrexian` symbols paid
// with life, and a "pay X life" X (`lifeAllowed` false and no {X} in the
// mana cost, castPayment's reading). CastSpell's auto-tap plans with it
// off its pain budget, so every re-check of an announcement does too.
func castLifeOwed(reserved, phyrexian, x int, lifeAllowed bool, cost game.ParsedCost) int {
	owed := game.WithPhyrexianLife(reserved, phyrexian)
	if !lifeAllowed && cost.XSlots == 0 && x > 0 {
		owed += x
	}
	return owed
}

// castPaymentSolve is one priced way to pay a cast's mana cost: the X
// it announces, how many Phyrexian symbols it pays with life, and the
// cost left for mana once those symbols are struck.
type castPaymentSolve struct {
	x             int
	phyrexianLife int
	cost          game.ParsedCost
}

// castPayment solves a cast's mana cost for the pair CR 601.2b makes
// the caster announce: the X, and how many of the cost's Phyrexian
// symbols are paid with 2 life each (CR 107.4f, #1677). The spell
// twin of affordablePayment, which does the same for an activated
// ability (#917); before #1677 a cast was priced on the mana path only,
// so a bot holding Dismember and one Swamp was never offered it, at
// any life total.
//
// WHICH COUNTS, and why only these. A cost printing n Phyrexian
// symbols has n+1 legal announcements, and every one of them is the
// same spell with the same targets at a different price, so offering
// all of them would make the symbol count an arity of the target
// cross product — the thing ADR 0033 §1's corollary forbids a cost
// variable to become. Two are enough to carry every decision a policy
// has to make:
//
//   - The PRIMARY payment, solved here: all mana when the seat can pay
//     it, otherwise the FEWEST symbols by life that make the cast
//     affordable. Mana first because life is a real cost and the
//     enumerator never spends it to save mana the board could produce;
//     fewest because every further symbol is 2 life that buys nothing
//     the smaller count did not already buy.
//   - The ALL-LIFE payment (allLifePayment), offered once per card out
//     of whatever budget the target walk left: the free cast that
//     saves the mana for something else — Gitaxian Probe with an
//     Island untapped, Dismember off an empty board before a second
//     spell.
//
// Every intermediate count (more than the fewest, fewer than all) is
// the same trade as one of those two, paid partly, and is not offered.
//
// Bounded by the same two things the engine validates against, so an
// offered payment is one CastSpell accepts: the symbols the cost
// actually prints, and game.CanPayLifeLocked — CR 119.4's "down to 0"
// and CR 119.8's locked total. `reserved` is life the announcement
// already owes elsewhere (the offer's own life component), so the two
// together can never claim more than the seat has. The strike itself
// is game.PhyrexianLifePlan, the function the engine reduces the cost
// with, read against the same pool.
func (e *enumerator) castPayment(
	priced game.ParsedCost,
	spend game.ManaSpendContext,
	floor, lifeCeiling, reserved int,
	lifeAllowed bool,
) (castPaymentSolve, bool) {
	// tap71 (#8664): the life the cast pays besides its mana comes off
	// the auto-tapper's pain budget, as CastSpell's auto-tap plans it, so
	// City of Brass never makes affordable a cast whose own life would
	// then take the seat to 0.
	if x, ok := e.announcedX(priced, spend.WithLifeOwed(reserved), floor, lifeCeiling); ok {
		if !lifeAllowed && priced.XSlots == 0 {
			if x, ok = e.lifeXWithPain(priced, spend, x, floor, reserved); !ok {
				return castPaymentSolve{}, false
			}
		}
		return castPaymentSolve{x: x, cost: priced}, true
	}
	if !lifeAllowed && (priced.XSlots > 0 || lifeCeiling == noXCeiling) {
		return castPaymentSolve{}, false
	}
	// ADR 0131: count the symbols a life-for-mana grant (K'rrik) makes
	// payable with life, marked by the function the payment uses.
	priced = e.g.LifeGrantedCostForEffect(e.seat, priced)
	for n := 1; n <= priced.PhyrexianSymbols(); n++ {
		_, life := game.PhyrexianLifePlan(priced, e.p.ManaPool, spend, n)
		// #5660: the cast's form, which refuses every life payment under
		// "players can't pay life to cast spells".
		if !e.g.CanPayLifeToCastOrActivateWith(e.p, reserved+life, e.worldBars()) {
			break
		}
		ceiling := lifeCeiling
		if !lifeAllowed {
			// #9403: a "pay X life" X (Toxic Deluge under K'rrik) has only
			// the life these symbols leave.
			if ceiling -= life; ceiling < 0 {
				break
			}
		}
		// tap86 (#9283): every strike the claim allows, the first
		// PhyrexianLifePlan's; the cast's auto-tap picks one the board
		// funds, so a claim is offered when any of them is affordable.
		// Every strike costs the same life, so the #9403 ceiling and the
		// pain check apply to each alike.
		for _, reduced := range game.PhyrexianLifeStrikes(priced, e.p.ManaPool, spend, n) {
			x, ok := e.announcedX(reduced, spend.WithLifeOwed(reserved+life), floor, ceiling)
			if !ok {
				continue
			}
			if !lifeAllowed {
				if x, ok = e.lifeXWithPain(reduced, spend, x, floor, reserved+life); !ok {
					continue
				}
			}
			return castPaymentSolve{x: x, phyrexianLife: n, cost: reduced}, true
		}
	}
	return castPaymentSolve{}, false
}

// lifeXWithPain is the largest "pay X life" X from `x` down to `floor`
// whose own life, on top of `owed`, leaves the auto-tapper's plan its
// pain (tap71, #8664).
func (e *enumerator) lifeXWithPain(cost game.ParsedCost, spend game.ManaSpendContext, x, floor, owed int) (int, bool) {
	for ; x >= max(floor, 0); x-- {
		if e.canPay(cost, x, spend.WithLifeOwed(owed+x)) {
			return x, true
		}
	}
	return 0, false
}

// allLifePayment is the second count castPayment's comment names:
// every Phyrexian symbol of an announcement already emitted paid with
// life, at that announcement's X and with its additional-cost
// payments. Reports false when the first announcement already paid
// every symbol with life, when the seat cannot pay that much life, or
// when the mana left over is somehow unaffordable — striking more
// symbols only removes requirements, so the last is a belt, but the
// enumerator offers nothing it has not priced. The cost it returns is
// the mana left once those symbols are struck (ADR 0136 §2).
func (e *enumerator) allLifePayment(first *announcedCast, spend game.ManaSpendContext, reserved int) (int, game.ParsedCost, bool) {
	printed := e.g.LifeGrantedCostForEffect(e.seat, first.printed)
	n := printed.PhyrexianSymbols()
	if n == 0 || n <= first.life {
		return 0, game.ParsedCost{}, false
	}
	reduced, life := game.PhyrexianLifePlan(printed, e.p.ManaPool, spend, n)
	if !e.g.CanPayLifeToCastOrActivateWith(e.p, reserved+life, e.worldBars()) {
		return 0, game.ParsedCost{}, false
	}
	if !e.canPayExcluding(reduced, first.x, spend.WithLifeOwed(reserved+life), first.autoTapExclusions(first.alt)) {
		return 0, game.ParsedCost{}, false
	}
	return n, reduced, true
}

// autoTapExclusions is what CastSpell's auto-tap will not spend on this
// announcement's mana (game.CastAutoTapExclusions): its additional-cost
// payments, its teamwork and blight creatures, and `alt`, the
// alternative cost's card payment it is being offered with (#1727).
func (a *announcedCast) autoTapExclusions(alt []uuid.UUID) map[uuid.UUID]bool {
	return game.CastAutoTapExclusions(game.CastSpellParams{
		DiscardIDs:   a.discards,
		SacrificeIDs: a.sacs,
		TeamworkIDs:  a.team,
		ConspireIDs:  a.conspire,
		BlightIDs:    a.blight,
		AltCostIDs:   alt,
	}, a.offer)
}

// legalModeSets lists every distinct mode selection of size lo..hi,
// the bounds the announce gate will hold this announcement to — the
// printed Min / Max, or the raised ones while a conditional mode count
// holds (#1590, #1655, game.ModeBoundsForEffect). A seat without a
// commander is never offered Jeska's Will's "both", and a kicked
// Depth Defiler-shaped count is never offered one bullet.
//
// `ab` names the ability whose "that hasn't been chosen" memory
// applies (ADR 0097); a spell passes the zero value. A used mode is
// never offered, because the filter below is the one the activation
// gate and the trigger's mode_pick read (#544).
func (e *enumerator) legalModeSets(src game.TargetSource, ms *game.ModeSpec, q game.ModeCountQuery, ab game.ModeAbility) [][]int {
	// ADR 0065 §6, "prefer the modes that have legal targets": an
	// option whose clause cannot be filled is dropped before any
	// combination is built, so the budget never goes on a selection
	// the engine would refuse at announce.
	options := e.g.ChoosableModeOptionsForEffect(src, ms, ab)
	if !game.EnoughChoosableModes(len(options), ms) {
		return nil
	}
	lo, hi := e.g.ModeBoundsForEffect(ms, q)
	if !ms.Repeatable && lo > len(options) {
		// A forced count the board cannot fill: the gate refuses every
		// selection, so there is no move (#544).
		return nil
	}
	if hi <= 0 || (!ms.Repeatable && hi > len(options)) {
		hi = len(options)
	}
	limit := e.opts.MaxExpansionPerSource
	out := modeSelections(options, lo, hi, ms.Repeatable, limit+1, ms.WithinPawprints)
	if ms.ExactTotal {
		// S9-12: "that total exactly 4" — the walk prunes by the ceiling,
		// and only a selection that reaches the total is a move.
		out = slices.DeleteFunc(out, func(sel []int) bool { return !ms.TotalReached(sel) })
	}
	// S10-10: Far Out's widened count also reaches repeated selections
	// it does not allow; only what the gate accepts is a move (#544).
	out = slices.DeleteFunc(out, func(sel []int) bool { return e.g.ValidateModeChoiceForEffect(ms, q, sel) != nil })
	if len(out) > limit {
		// ADR 0122 §6.2: the walk was asked for one selection past the
		// budget, which leaves the first ones as they were; a spare one
		// means the budget cut.
		out = out[:limit]
		e.noteCut(CapPerSource, 1, true)
	}
	return out
}

// modeSelections is legalModeSets' walk over the choosable options:
// every selection of size lo..hi, all-one-option first, up to budget.
//
// `fits` is the selection's other bound, the CR 700.2i pawprint budget
// (game.ModeSpec.WithinPawprints, #4786): a selection that spends more
// {P} than the card allows is neither offered nor extended, because
// every pawprint mode costs at least one {P} and a longer selection
// can only spend more. Nil means no other bound.
func modeSelections(options []int, lo, hi int, repeatable bool, budget int, fits func([]int) bool) [][]int {
	if fits == nil {
		fits = func([]int) bool { return true }
	}
	var out [][]int
	add := func(sel []int) bool {
		out = append(out, append([]int(nil), sel...))
		return len(out) < budget
	}
	if lo == 0 {
		if !add(nil) {
			return out
		}
	}
	if lo < 1 {
		lo = 1
	}
	// CR 700.2d: the all-one-option selections first, so a
	// repeatable spec whose only legal option is one mode is not
	// crowded out by mixed multisets.
	if repeatable {
		for _, opt := range options {
			for n := lo; n <= hi; n++ {
				sel := make([]int, n)
				for i := range sel {
					sel[i] = opt
				}
				if !fits(sel) {
					break
				}
				if !add(sel) {
					return out
				}
			}
		}
	}
	// Then the rest: distinct combinations, or for a repeatable spec
	// every multiset (CR 700.2d, #2681) — [bounce, bounce, draw] as
	// well as [bounce, draw, draw]. The all-one-option ones were
	// emitted above.
	var rec func(start int, cur []int) bool
	rec = func(start int, cur []int) bool {
		if !fits(cur) {
			return true
		}
		if len(cur) >= lo && len(cur) <= hi {
			if !(repeatable && game.SameModeThroughout(cur)) && !add(cur) {
				return false
			}
		}
		if len(cur) == hi {
			return true
		}
		for i := start; i < len(options); i++ {
			next := i + 1
			if repeatable {
				next = i
			}
			if !rec(next, append(cur, options[i])) {
				return false
			}
		}
		return true
	}
	rec(0, nil)
	return out
}

// legalStepSets is the cartesian product of each clause's legal
// picks, in step order, capped at `budget` (#764, ADR 0065 §6). An
// announcement with no steps yields the single empty set, which is
// how an untargeted cast stays one move.
//
// #2746: the budget is spent across the earlier clauses' picks
// round-robin, like #2681's mode selections: every prefix gets one
// extension before any gets a second. Before this the product was
// prefix-major, so when a bot's OrderTargets ranked one candidate
// first (the caster's own seat, on some boards) and the next clause
// had a budget's worth of picks, every offered pair started with
// that candidate — Arc Trail's 2 damage could only be aimed at its
// caster. Under the budget nothing changes: every prefix keeps every
// extension, in the same order.
func (e *enumerator) legalStepSets(src game.TargetSource, steps []game.AnnouncedClause, budget int) [][]game.TargetRef {
	return e.legalStepSetsWith(src, steps, budget, nil)
}

// legalStepSetsWith is legalStepSets with facts[i] told to the seat's
// order for step i (TargetCandidate.Helps and Damage, bot281). Nil
// tells nothing.
func (e *enumerator) legalStepSetsWith(src game.TargetSource, steps []game.AnnouncedClause, budget int, facts []modeStepFacts) [][]game.TargetRef {
	out := [][]game.TargetRef{nil}
	for i := range steps {
		clause := steps[i].Clause
		// #2055: an "of an opponent's choice" clause is not the
		// controller's to pick. The announcement names nothing for it
		// (the engine asks an opponent), so it adds no refs; it only
		// keeps the prefixes some opponent could still complete
		// (CR 601.2c), which is the engine's own gate.
		// #4051: a "target … chosen at random" clause is not the
		// controller's either. The engine draws it at announce, so the
		// move names nothing for it and keeps only the prefixes it has
		// something to draw from (CR 601.2c).
		if game.StepChosenByOpponent(steps[i]) || game.StepChosenAtRandom(steps[i]) {
			fillable := e.g.OpponentStepFillableForEffect
			if game.StepChosenAtRandom(steps[i]) {
				fillable = e.g.RandomStepFillableForEffect
			}
			kept := make([][]game.TargetRef, 0, len(out))
			for _, prefix := range out {
				if fillable(src, steps, i, prefix) {
					kept = append(kept, prefix)
				}
			}
			if len(kept) == 0 {
				return nil
			}
			out = kept
			continue
		}
		var fact modeStepFacts
		if i < len(facts) {
			fact = facts[i]
		}
		lt := e.g.LegalTargetsForAnnouncedClauseForEffect(src, steps, i, nil)
		picks := e.legalTargetSetsFrom(&clause, budget, lt, fact)
		if len(picks) == 0 {
			return nil
		}
		queues := make([][][]game.TargetRef, len(out))
		for qi, prefix := range out {
			prefixPicks := picks
			if clause.Relation != nil {
				lt := e.g.LegalTargetsForAnnouncedClauseForEffect(src, steps, i, append([]game.TargetRef{}, prefix...))
				prefixPicks = e.legalTargetSetsFrom(&clause, budget, lt, fact)
			}
			// #5628, CR 601.2b: a ceiling read off an earlier pick is
			// bound from this prefix's anchor, as the cast path binds it.
			if !clause.MaxFromPick.IsZero() {
				bound := []game.AnnouncedClause{steps[i]}
				e.g.BindPickCountsForEffect(bound, src.Controller, prefix)
				lt := e.g.LegalTargetsForAnnouncedClauseForEffect(src, bound, 0, nil)
				prefixPicks = e.legalTargetSetsFrom(&bound[0].Clause, budget, lt, fact)
			}
			for _, pick := range prefixPicks {
				combined := append([]game.TargetRef(nil), prefix...)
				skip := false
				for _, p := range pick {
					p.Mode, p.Slot = steps[i].Mode, steps[i].Slot
					// CR 601.2c: a Distinct clause may not repeat an
					// object an earlier clause took.
					if clause.Distinct {
						for _, seen := range prefix {
							if seen.ID == p.ID {
								skip = true
							}
						}
					}
					combined = append(combined, p)
				}
				if skip {
					continue
				}
				queues[qi] = append(queues[qi], combined)
			}
		}
		emptyAfterFirstPick(queues, out, budget)
		take := roundRobin(queues, budget)
		next := make([][]game.TargetRef, 0, budget)
		for qi, n := range take {
			if n < len(queues[qi]) {
				// ADR 0122 §6.2: a pairing the budget never built.
				e.budgetSpent()
			}
			next = append(next, queues[qi][:n]...)
		}
		if len(next) == 0 {
			return nil
		}
		out = next
	}
	// #6236, CR 601.2c: an announcement an opponent's Flagbearer rule
	// refuses is no move (Coalition Flag, Standard Bearer).
	kept := out[:0:0]
	for _, ts := range out {
		if e.g.FlagbearerTargetsAllowedForEffect(src, steps, ts) {
			kept = append(kept, ts)
		}
	}
	return kept
}

// stepsCountedByX lists the indexes of the announcement's steps whose
// target count is the announced X rather than a printed constant
// (Crackle with Power, Doppelgang, Heliod's Intervention's first
// mode). Empty — the overwhelming majority — means nothing here ties
// X to anything.
func stepsCountedByX(steps []game.AnnouncedClause) []int {
	var out []int
	for i := range steps {
		if steps[i].Clause.CountFromX {
			out = append(out, i)
		}
	}
	return out
}

// openXCountedSteps returns a copy of `steps` with every X-counted
// clause opened to 1..bound, so legalStepSets expands one target set
// per arity and the caller can read the arity back off the set.
//
// The engine's own resolveStepCountsFromX pins the same clauses to a
// single announced X; this is that operation with the X still unknown,
// which is the whole difference between validating an announcement and
// building one.
//
// The floor is 1, not 0. X=0 on such a step is a spell cast with no
// targets, which for every card in the catalog that has one means a
// spell that does nothing — #810's rule, and the reason this needs no
// zero case of its own. A CountFromX card with a fixed rider would
// want one; none exists, and x.go is where that would be decided.
func openXCountedSteps(steps []game.AnnouncedClause, bound int) []game.AnnouncedClause {
	out := append([]game.AnnouncedClause(nil), steps...)
	for _, i := range stepsCountedByX(out) {
		// #5514: "up to twice X" opens to twice the X bound.
		out[i].Clause.Min, out[i].Clause.Max = 1, bound*game.XFactorOf(&out[i].Clause)
		out[i].Clause.CountFromX = false
	}
	return out
}

// xStepsBeyondTargets reports whether every announced clause is an
// X-counted "up to X" one whose X does more than count its targets
// (TargetSpec.XBeyondTargets, #9974), so a cast with none of them is
// worth offering. A card with any other clause is left as it was: its
// no-target set would need the other clauses' picks walked without the
// X-counted ones, and no catalog card wants that yet.
func xStepsBeyondTargets(steps []game.AnnouncedClause, xSteps []int) bool {
	if len(xSteps) == 0 || len(xSteps) != len(steps) {
		return false
	}
	for _, i := range xSteps {
		if !steps[i].Clause.UpToX || !steps[i].Clause.XBeyondTargets {
			return false
		}
	}
	return true
}

// announcedXCount reads the X a target set is announcing: how many
// refs answer the X-counted steps. False when two such steps disagree,
// which is a set no announcement could cover — one X, one count
// (CR 601.2c).
//
// Matched on (Mode, Slot), the coordinates legalStepSets stamps onto
// every ref, which is exactly what the engine's stepTargetCount reads.
func announcedXCount(steps []game.AnnouncedClause, xSteps []int, targets []game.TargetRef) (int, bool) {
	k := -1
	for _, i := range xSteps {
		n := 0
		for _, t := range targets {
			if t.Kind == game.TargetSelf || t.Kind == game.TargetNone {
				continue
			}
			if t.Mode == steps[i].Mode && t.Slot == steps[i].Slot {
				n++
			}
		}
		// #5514: a "twice X" step announces the X its picks need: the
		// least X whose 2X holds them when the step is "up to", and
		// exactly a half otherwise.
		if f := game.XFactorOf(&steps[i].Clause); f > 1 {
			if !steps[i].Clause.UpToX && n%f != 0 {
				return 0, false
			}
			n = (n + f - 1) / f
		}
		if k >= 0 && n != k {
			return 0, false
		}
		k = n
	}
	return k, k >= 0
}

// legalTargetSets expands a target clause into concrete target
// lists: the empty list when Min is 0, then every k-subset of the
// legal candidates for k in max(Min,1)..Max, players before cards,
// stopping at budget entries.
//
// `src` is the spell or ability doing the targeting, not just the
// seat: CR 702.16b tests protection against the SOURCE, so an
// enumerator that passed only a seat would offer the bot a pro-red
// creature as a target for its red spell and the server would then
// refuse the move — the #347 / #544 failure mode.
func (e *enumerator) legalTargetSetsFrom(spec *game.TargetSpec, budget int, lt game.LegalTargets, fact modeStepFacts) (out [][]game.TargetRef) {
	cands := make([]game.TargetRef, 0, len(lt.Players))
	for _, id := range lt.Players {
		cands = append(cands, game.TargetRef{Kind: game.TargetPlayer, ID: id})
	}
	for _, id := range lt.Cards {
		cands = append(cands, game.TargetRef{Kind: game.TargetCard, ID: id})
	}
	e.orderCandidates(cands, spec.Beneficial, fact)
	// #1559: a clause with a set rule ("each with a different mana
	// value") never yields a set two of whose picks share a key — the
	// engine refuses that set at announce, and offering it is #544.
	// #1807: nor one whose picks hold two keys under a sameness rule
	// ("from a single graveyard"), so every set stays in one group.
	// #4616: nor one whose picks' values total more than a total rule
	// allows ("total mana value 6 or less").
	keys := setRuleKeys{
		different: e.g.TargetDifferenceKeysForEffect(spec, lt.Cards),
		same:      e.g.TargetSamenessKeysForEffect(spec, lt.Cards),
		total:     totalBudgetOf(spec.Total, e.g.TargetTotalValuesForEffect(spec, lt.Cards)),
	}
	lo, hi := e.g.ClauseMinForEffect(e.seat, spec), spec.Max
	if hi <= 0 || hi > len(cands) {
		hi = len(cands)
	}
	// ADR 0122 §6.2: asked for one set past the budget when the cut is
	// wanted. The walk's order is fixed, so the first `budget` sets are
	// the ones it always offered; a spare one means the budget cut.
	limit := budget
	if e.report {
		limit = budget + 1
	}
	defer func() {
		if len(out) > budget {
			out = out[:budget]
			e.noteSetCut(len(cands), spec.Min, hi, budget, keys)
		}
	}()
	if lo == 0 {
		out = append(out, nil)
	}
	// #6716: an "up to N" clause's fullest sets, ahead of the walk.
	full := e.fullestSets(cands, lo, hi, keys)
	out = append(out, full...)
	if lo < 1 {
		lo = 1
	}
	if lo > len(cands) {
		return out
	}
	for k := lo; k <= hi && len(out) < limit; k++ {
		var rec func(start int, cur []game.TargetRef)
		rec = func(start int, cur []game.TargetRef) {
			if len(out) >= limit {
				return
			}
			if len(cur) == k {
				if !isOneOfSets(full, cur) {
					out = append(out, append([]game.TargetRef(nil), cur...))
				}
				return
			}
			for i := start; i < len(cands); i++ {
				if keys.breaks(cur, cands[i]) {
					continue
				}
				rec(i+1, append(cur, cands[i]))
			}
		}
		rec(0, nil)
	}
	return out
}

// fullestSets is #6716's answer to a multi-target clause under the cap.
// The walk below offers every 1-set before any 2-set, so a clause of
// "up to six target nonland permanents" over a busy board filled the
// cap with single picks: Lord Windgrace's −11 destroyed one permanent
// when it could have destroyed six. With Options.OrderTargets (a bot's
// ranking, ADR 0033 §1), the clause also offers, first, its fullest set
// on each side of the table: the best-ranked candidates the seat does
// not control, as many as the clause takes, and the same of the
// candidates it does (its own permanents and cards, and itself). Each
// set is built in ranking order and skips a pick a set rule refuses, so
// it is one the engine accepts. A side with fewer than two candidates,
// or fewer than the clause's minimum, offers no set: its 1-sets are in
// the walk. Without a ranking it offers nothing, so a human's list and
// every non-bot caller's are as they were. The sets are legal ones the
// walk would reach with a cap big enough; they only move inside it.
func (e *enumerator) fullestSets(cands []game.TargetRef, lo, hi int, keys setRuleKeys) [][]game.TargetRef {
	if !e.opts.FullestTargetSets || e.opts.OrderTargets == nil || hi < 2 {
		return nil
	}
	var mine, theirs []game.TargetRef
	for _, c := range cands {
		if e.candidateIsOwn(c) {
			mine = append(mine, c)
		} else {
			theirs = append(theirs, c)
		}
	}
	var out [][]game.TargetRef
	for _, side := range [][]game.TargetRef{theirs, mine} {
		var set []game.TargetRef
		for _, c := range side {
			if len(set) == hi {
				break
			}
			if keys.breaks(set, c) {
				continue
			}
			set = append(set, c)
		}
		if len(set) >= 2 && len(set) >= lo {
			out = append(out, set)
		}
	}
	return out
}

// candidateIsOwn reports whether a target candidate is on the
// enumerating seat's side: the seat itself, or a card it controls. At a
// team table (ADR 0248) a teammate and its cards are on that side too
// (CR 102.3): data119 saw Lord Windgrace's −11 offered "six opposing
// permanents" that held the teammate's two planeswalkers, and no set of
// the other team's alone (seed 1190200).
func (e *enumerator) candidateIsOwn(c game.TargetRef) bool {
	if c.Kind == game.TargetPlayer {
		return c.ID == e.seat || e.g.AreTeammates(c.ID, e.seat)
	}
	ctl, ok := e.g.ControllerOfCardForEffect(c.ID)
	return ok && (ctl == e.seat || e.g.AreTeammates(ctl, e.seat))
}

// isOneOfSets reports whether set holds the same picks, in the same
// order, as one of sets. fullestSets builds in the walk's candidate
// order, so a set the walk reaches again compares equal.
func isOneOfSets(sets [][]game.TargetRef, set []game.TargetRef) bool {
	for _, s := range sets {
		if len(s) != len(set) {
			continue
		}
		same := true
		for i := range s {
			if s[i].Kind != set[i].Kind || s[i].ID != set[i].ID {
				same = false
				break
			}
		}
		if same {
			return true
		}
	}
	return false
}

// setRuleKeys is a clause's set-rule keys, per legal card: `different`
// for a rule no two picks may share a key under (#1559), `same` for
// one every pick must share a key under (#1807), `total` for one whose
// picks' values may not exceed a ceiling (#4616). Each is nil when the
// clause has no such rule.
type setRuleKeys struct {
	different map[uuid.UUID]string
	same      map[uuid.UUID]string
	total     *totalBudget
}

// totalBudget is a total rule's ceiling and each legal card's value
// under it (#4616). A card absent from values has none the engine can
// read, and fits no total.
type totalBudget struct {
	max    int
	values map[uuid.UUID]int
}

// totalBudgetOf is the enumerator's copy of a clause's total rule, or
// nil when it has none.
func totalBudgetOf(r *game.TargetTotal, values map[uuid.UUID]int) *totalBudget {
	if r == nil {
		return nil
	}
	return &totalBudget{max: r.Max, values: values}
}

// breaks reports whether adding cand to cur would give a set the
// engine's announce gate refuses.
func (k setRuleKeys) breaks(cur []game.TargetRef, cand game.TargetRef) bool {
	return (k.different != nil && sharesSetKey(k.different, cur, cand)) ||
		(k.same != nil && leavesSetKey(k.same, cur, cand)) ||
		(k.total != nil && k.total.exceeds(cur, cand))
}

// any reports whether the clause has a set rule of any kind.
func (k setRuleKeys) any() bool {
	return k.different != nil || k.same != nil || k.total != nil
}

// exceeds reports whether adding cand to cur would take the set's total
// past the ceiling, or cand has no value to add (#4616). The picks in
// cur were each admitted by this check, so each has a value.
func (b *totalBudget) exceeds(cur []game.TargetRef, cand game.TargetRef) bool {
	v, ok := b.values[cand.ID]
	if !ok {
		return true
	}
	for _, p := range cur {
		v += b.values[p.ID]
	}
	return v > b.max
}

// sharesSetKey reports whether cand's set-rule key is already held by
// a pick in cur (#1559). A pick with no key shares nothing.
func sharesSetKey(keys map[uuid.UUID]string, cur []game.TargetRef, cand game.TargetRef) bool {
	k, ok := keys[cand.ID]
	if !ok {
		return false
	}
	for _, p := range cur {
		if pk, ok := keys[p.ID]; ok && pk == k {
			return true
		}
	}
	return false
}

// leavesSetKey reports whether cand's sameness key differs from one a
// pick in cur holds (#1807): a card from a second graveyard. A pick
// with no key fits any group.
func leavesSetKey(keys map[uuid.UUID]string, cur []game.TargetRef, cand game.TargetRef) bool {
	k, ok := keys[cand.ID]
	if !ok {
		return false
	}
	for _, p := range cur {
		if pk, ok := keys[p.ID]; ok && pk != k {
			return true
		}
	}
	return false
}

// orderCandidates sorts a clause's candidates so the ones the seat's
// policy cares most about are the ones that survive
// MaxExpansionPerSource (#687, ADR 0033 §1).
//
// The cap is spent in candidate order, so before this the answer to
// "which twelve of an opponent's twenty permanents may the bot point
// a removal spell at" was whatever order LegalTargetsForEffect
// happened to walk the battlefield in — and the table leader's
// Blightsteel Colossus could simply be absent from the move list, at
// which point no policy could pick it.
//
// A no-op without Options.OrderTargets, which is every caller but a
// bot seat. Sorted STABLY, so the engine's order is the tiebreak and
// two enumerations of one board agree. `beneficial` is the clause's own
// flag, told to the hook (#7854); `fact` is what its mode declares it
// does to its pick (bot281, mode_step_facts.go).
func (e *enumerator) orderCandidates(cands []game.TargetRef, beneficial bool, fact modeStepFacts) {
	if e.opts.OrderTargets == nil || len(cands) < 2 {
		return
	}
	// Priced once per candidate rather than inside the comparator: a
	// policy's score is a board read, and sort.SliceStable would ask
	// for it O(n log n) times.
	score := make(map[uuid.UUID]float64, len(cands))
	for _, c := range cands {
		score[c.ID] = e.opts.OrderTargets(TargetCandidate{
			ID:         c.ID,
			Player:     c.Kind == game.TargetPlayer,
			Source:     e.scope.source,
			Beneficial: beneficial,
			Helps:      fact.helps,
			Damage:     fact.damage,
		})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		return score[cands[i].ID] > score[cands[j].ID]
	})
}

// combinations returns every k-subset of pool for k in min..max, in
// pool order, up to limit entries. Returns nil when the pool is too
// small for min.
func combinations(pool []uuid.UUID, lo, hi, limit int) [][]uuid.UUID {
	if lo > len(pool) {
		return nil
	}
	if hi > len(pool) {
		hi = len(pool)
	}
	var out [][]uuid.UUID
	for k := lo; k <= hi && len(out) < limit; k++ {
		var rec func(start int, cur []uuid.UUID)
		rec = func(start int, cur []uuid.UUID) {
			if len(out) >= limit {
				return
			}
			if len(cur) == k {
				out = append(out, append([]uuid.UUID(nil), cur...))
				return
			}
			for i := start; i < len(pool); i++ {
				rec(i+1, append(cur, pool[i]))
			}
		}
		rec(0, nil)
	}
	return out
}

// offerKey is the wire key of a resolved alternative cost, or "" when
// the cast pays the printed price. Nil-safe so the emit site needs no
// guard.
func offerKey(offer *game.AlternativeCost) string {
	if offer == nil {
		return ""
	}
	return offer.Key
}

// offerLife is the life an offer charges (CR 119.4), or 0. Nil-safe.
func offerLife(offer *game.AlternativeCost) int {
	if offer == nil {
		return 0
	}
	return offer.Life
}

// altCostLabel spells the claimed alternative cost into the move's
// label — " (Flashback {2}{R})", " (Escape—{1}{G}{U}, Exile five
// other cards from your graveyard, exiling Mountain, Opt, …)".
//
// Empty for a cast that pays the printed price, which is every cast
// in almost every game. The cards paid are NAMED rather than counted:
// #673 asks for it explicitly, and an escape line whose log entry did
// not say what it ate is unreviewable.
func altCostLabel(g *game.Game, offer *game.AlternativeCost, paid []uuid.UUID) string {
	if offer == nil {
		return ""
	}
	label := offer.Label
	if label == "" {
		label = offer.Key
	}
	if len(paid) > 0 {
		names := make([]string, 0, len(paid))
		for _, id := range paid {
			names = append(names, cardName(g, id))
		}
		// The verb is the component's, not a generic "paying": a Daze
		// that logged "exiling Island" would be describing a different
		// card. The cases follow the precedence of the game's own
		// cardComponent and beholdComponent, so the verb is the one the
		// named cards are paid with (#9598: emerge and Dread Return's
		// flashback sacrifice, CR 702.119a; jump-start discards, CR
		// 702.133a; a behold reveals or chooses, CR 701.4a).
		verb := ", exiling "
		switch {
		case offer.Behold != nil:
			verb = ", beholding "
		case offer.ExileFromHand != nil:
		case offer.DiscardFromHand != nil:
			verb = ", discarding "
		case offer.ReturnToHand != nil:
			verb = ", returning "
		case offer.ExileFromGraveyard != nil:
		case offer.Sacrifice != nil:
			verb = ", sacrificing "
		case offer.TapOthers != nil:
			verb = ", tapping "
		}
		label += verb + strings.Join(names, ", ")
	}
	return " (" + label + ")"
}

// escalateCounts lists the mode counts to expand for a card: for an
// escalate spell, "extra modes" 0 up to the most modes it can choose
// less one; [-1] for every other card, which means "no filter".
func escalateCounts(card game.Card) []int {
	ms := game.ModeSpecFor(game.CatalogKey(card))
	if ms == nil || ms.Escalate == nil {
		return []int{-1}
	}
	most := min(ms.Max, len(ms.Options))
	out := make([]int, 0, most)
	for x := 0; x < most; x++ {
		out = append(out, x)
	}
	return out
}

// tapCreaturesPayment names n untapped creatures to tap for an
// escalate cost: the engine's TapCreaturesOptionsForEffect walk,
// cheapest first (least power, so the policy keeps its attackers). Nil
// when the seat has fewer than n — the mode count is then not offered.
func (e *enumerator) tapCreaturesPayment(n int) []uuid.UUID {
	pool := e.g.TapCreaturesOptionsForEffect(e.seat)
	if len(pool) < n {
		return nil
	}
	sort.SliceStable(pool, func(i, j int) bool {
		return e.g.TeamworkPowerForEffect(pool[i]) < e.g.TeamworkPowerForEffect(pool[j])
	})
	return pool[:n]
}

// emptyAfterFirstPick is #10451: when the budget will cut a later "up to"
// clause, each prefix's first extension is the clause's first real pick,
// and its empty pick (the prefix alone) comes second.
//
// legalTargetSetsFrom puts an "up to" clause's empty pick first, so
// round-robin's first round gave every prefix that empty pick. Unexplained
// Absence's first clause (the caster's own permanents) yields the whole
// budget of prefixes on a board of a dozen, so the first round spent it and
// no move ever named another player's permanent. Under the budget nothing
// changes: every prefix keeps every extension, in the same order.
func emptyAfterFirstPick(queues [][][]game.TargetRef, prefixes [][]game.TargetRef, budget int) {
	if len(queues) < 2 {
		return
	}
	total := 0
	for _, q := range queues {
		total += len(q)
	}
	if total <= budget {
		return
	}
	for qi, q := range queues {
		if len(q) > 1 && len(q[0]) == len(prefixes[qi]) && len(q[1]) > len(prefixes[qi]) {
			q[0], q[1] = q[1], q[0]
		}
	}
}

// roundRobin is how many of each queue's entries a budget offers when
// it is spent across the queues in turn: one from each queue that has
// one, then a second from each, and so on (ADR 0065 §6's
// modes-outermost order, #2681).
func roundRobin[T any](queues [][]T, budget int) []int {
	take := make([]int, len(queues))
	for more := true; more && budget > 0; {
		more = false
		for i := range queues {
			if budget <= 0 {
				break
			}
			if take[i] < len(queues[i]) {
				take[i]++
				budget--
				more = true
			}
		}
	}
	return take
}

// boundSteps is the steps an announcement keeps for #9783's smaller X: its
// steps when the X bounds one of them, nil otherwise.
func boundSteps(xBound bool, steps []game.AnnouncedClause) []game.AnnouncedClause {
	if !xBound {
		return nil
	}
	return steps
}

// smallestBoundX is the smallest X below a's that the policy names, that
// a's targets still meet and that the seat can pay for (#9783).
func (e *enumerator) smallestBoundX(card uuid.UUID, a *announcedCast, floor int, spend game.ManaSpendContext) (int, bool) {
	best := -1
	for _, x := range e.opts.OfferX(card, floor, a.x-1) {
		if x < floor || x >= a.x || best >= 0 && x >= best {
			continue
		}
		if !e.g.TargetsWithinXForEffect(a.bound, a.targets, x) || !e.canPayExcluding(a.cost, x, spend, a.autoTapExclusions(a.alt)) {
			continue
		}
		best = x
	}
	return best, best >= 0
}
