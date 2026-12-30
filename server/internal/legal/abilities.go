package legal

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// activateParams is the activate_ability wire payload for a catalog
// ability (ability_index set). Free-form S13.1 announcements are not
// enumerated — nothing says what they do.
type activateParams struct {
	SourceCardID string `json:"source_card_id"`
	AbilityIndex int    `json:"ability_index"`
	// Ref is the row's stable ref (ADR 0093 Decision 5), so a move
	// enumerated before a grant appeared or vanished is refused as
	// stale rather than fired on whatever moved to its index (#544).
	Ref     string       `json:"ref,omitempty"`
	Targets []targetWire `json:"targets,omitempty"`
	// Modes is the CR 602.2b mode choice of a modal activated
	// ability (#764), announced with the targets.
	Modes        []int    `json:"modes,omitempty"`
	SacrificeIDs []string `json:"sacrifice_ids,omitempty"`
	CrewIDs      []string `json:"crew_ids,omitempty"`
	// #625: the permanent a RemoveCounters cost removes from (omitted
	// for the self form) and, for "a counter" of any kind, the kind.
	CounterSourceIDs []string `json:"counter_source_ids,omitempty"`
	// #789: the per-permanent split, for a removal that is spread
	// across several permanents or whose count the activator
	// announces. Omitted for a fixed one-permanent cost.
	CounterCounts []int  `json:"counter_counts,omitempty"`
	CounterKind   string `json:"counter_kind,omitempty"`
	// #943: the per-permanent kind, for the one printed cost whose
	// parts may differ in kind (Tekuthal). Omitted whenever the
	// payment is of one kind, which counter_kind says.
	CounterKinds []string `json:"counter_kinds,omitempty"`
	// #660: the cards paid to a "Discard a creature card" cost.
	// Cycling's "Discard this card" sends none — the source is the
	// payment.
	DiscardIDs []string `json:"discard_ids,omitempty"`
	// #2598: the cards revealed to pay a "Reveal X black cards from
	// your hand" cost (Martyr of Bones). Nothing moves, so it is its
	// own list and no other component's pick excludes it.
	RevealIDs []string `json:"reveal_ids,omitempty"`
	// #1297: the cards paid to an "Exile two cards from your
	// graveyard" / "Exile a card from your hand" cost. Its own field,
	// because an exiled card is not discarded.
	ExileIDs []string `json:"exile_ids,omitempty"`
	// ADR 0109 §7 (#1902): the cards paid to a "Put a card from your
	// hand on top of your library" cost. Its own field, because the
	// card is neither discarded nor exiled.
	TopIDs []string `json:"top_ids,omitempty"`
	// #1213: the permanents paid to a "Return a permanent you
	// control to its owner's hand" cost. Omitted for every ability
	// that does not print the clause.
	ReturnIDs []string `json:"return_ids,omitempty"`
	// #1600: the permanents paid to an "Exile a creature you control"
	// cost (The Soul Stone's harness). Omitted for every ability that
	// does not print the clause.
	ExilePermanentIDs []string `json:"exile_permanent_ids,omitempty"`
	// #4799: the Equipment paid to an "Unattach an Equipment from
	// <this>" cost (Captain America, First Avenger). Omitted for every
	// ability that does not print the clause.
	UnattachIDs []string `json:"unattach_ids,omitempty"`
	// S82 GAP12: the division of the sacrificed creature's keyword
	// abilities among the targets (Some Disassembly Required), keyword
	// ability id → target id. Omitted for every other ability.
	KeywordDivision map[string]string `json:"keyword_division,omitempty"`
	// #4684: the creature a "Blight N" cost puts its -1/-1 counters on
	// (Gristle Glutton). Omitted for every ability that does not print
	// the clause.
	BlightIDs []string `json:"blight_ids,omitempty"`
	// #1310: the permanents tapped to pay part of a "Waterbend {N}"
	// cost (CR 701.67a). Omitted when the payment taps none.
	WaterbendIDs []string `json:"waterbend_ids,omitempty"`
	// #759: the permanents tapped to pay a "Tap another untapped
	// creature you control" cost (station, CR 702.184a). Omitted for
	// every ability that does not print the clause.
	TapIDs []string `json:"tap_ids,omitempty"`
	XValue int      `json:"x_value,omitempty"`
	// Distribution is the division of a "divided as you choose"
	// clause (#1563), announced as game.EvenDistribution — see
	// castParams.Distribution.
	Distribution map[string]int `json:"distribution,omitempty"`
	// #917, CR 107.4f: how many of the mana component's Phyrexian
	// symbols this activation pays with 2 life each. Omitted for
	// every ability that prints none, which is nearly all of them.
	PhyrexianLife int `json:"phyrexian_life,omitempty"`
	// #4566: the branch of an either/or cost this move pays
	// (game.ActivateAbilityParams.CostBranch). Omitted for every
	// ability whose cost has none.
	CostBranch *int `json:"cost_branch,omitempty"`
	Strict     bool `json:"strict,omitempty"`
	AutoTap    bool `json:"auto_tap,omitempty"`
}

// activatedMoves enumerates catalog activated abilities on the
// seat's permanents, and since ADR 0106 §1 the "Any player may
// activate this ability" rows on everybody else's. Requires priority
// (checked by the caller).
// Mirrors game.ActivateCatalogAbility's validation: split second,
// the board-wide activation gate (#1210), the CR 602.5d / CR 606.3
// timing read (#1208), activation condition (#743), tap cost
// (untapped + not summoning sick for creatures), sacrifice costs
// payable, life cost payable, mana cost affordable, targets legal.
func (e *enumerator) activatedMoves() {
	g := e.g
	if g.SplitSecondActive {
		return
	}
	// #1210: the board-wide fast negative, taken ONCE for the whole
	// pass. Almost no game has a Cursed Totem in it, and without this
	// every ability row would walk the battlefield to be told so.
	restricted := g.AnyActivationRestrictionsForEffect()
	for i := range g.Battlefield.Cards {
		source := &g.Battlefield.Cards[i]
		// CR 602.2 / ADR 0106 §1 decision 4: another player's permanent
		// is visited only for its "Any player may activate this ability"
		// rows, and abilityMovesForSource holds each row to the same
		// game.MayActivate the engine refuses on. The fast negative
		// keeps the walk off every permanent that has none, which is
		// nearly all of them.
		// S11-13: or an opponent's artifact under a permission to
		// activate it as though the seat controlled it.
		if source.Controller != e.seat && !game.HasAnyPlayerAbility(*source) &&
			!g.ReachesOpponentsArtifactForEffect(e.seat, *source) {
			continue
		}
		// CR 602.5: an Arrested or Fettered permanent's activated
		// abilities are not moves. Same predicate
		// ActivateCatalogAbility gates on, so the engine can never
		// refuse an activation this list offered (#544).
		if !game.CanActivateAbilities(source) {
			continue
		}
		e.abilityMovesForSource(source, game.ZoneBattlefield, restricted)
	}
	// #660, widened by #1221: every OTHER zone an ability can
	// function from. Cycling is an ordinary CR 602 activation whose
	// ability functions from hand (CR 702.29a), unearth is one whose
	// ability functions from a graveyard (CR 702.84a), and both go
	// through the same body below rather than through a second
	// enumerator — the zone predicate is the only thing that differs,
	// which is the whole point of ADR 0062 Decision 1.
	//
	// No CanActivateAbilities call: layer 6 removes a PERMANENT's
	// abilities, and ActivateCatalogAbility does not ask it off the
	// battlefield either. Offering a move the engine refuses, and
	// withholding one it would accept, are both #544.
	for _, zone := range e.abilityZones() {
		if zone.z == nil {
			continue
		}
		for i := range zone.z.Cards {
			src := &zone.z.Cards[i]
			// CR 108.4: off the battlefield and the stack the card's
			// OWNER is the "you" of its printed text, and that is the
			// check ActivateCatalogAbility makes. Free for the
			// per-seat piles, which hold only their owner's cards,
			// and the whole of the answer for exile, which is one
			// shared pile holding everybody's.
			if src.Owner != e.seat {
				continue
			}
			e.abilityMovesForSource(src, zone.kind, restricted)
		}
	}
	// ADR 0232 §7, CR 902.7: the seat's vanguard, whose activated
	// abilities function from the command zone. It is in the emblem
	// container, which no ZoneRef names, so it is walked on its own; the
	// activation verb finds it the way it finds an emblem (#5868).
	if v, ok := g.VanguardOf(e.seat); ok {
		e.abilityMovesForSource(&v, game.ZoneCommand, restricted)
	}
	// S7-21: and the seat's rank, in the same container.
	if r, ok := g.RankOf(e.seat); ok {
		e.abilityMovesForSource(&r, game.ZoneCommand, restricted)
	}
	// S10-04: another seat's rank, while the seat may activate another
	// player's rank ability (First Officer (Rank)).
	for _, r := range g.OtherRanksForEffect(e.seat) {
		e.abilityMovesForSource(&r, game.ZoneCommand, restricted)
	}
	// S9-02, CR 901.7: a face-up plane the seat controls as planar
	// controller, whose activated abilities function from the command
	// zone. The planar zones are outside the card index; the activation
	// verb finds the plane the way it finds an emblem.
	for _, pl := range g.FaceUpPlanarActivationSourcesForEffect(e.seat) {
		e.abilityMovesForSource(&pl, game.ZoneCommand, restricted)
	}
	// CR 113.6 / ADR 0106 §1 amendment 2026-10-16 (#1865): an ability of
	// a SPELL that functions while it is on the stack (Lightning Storm).
	// A spell has a controller (CR 112.2), so the walk is the
	// battlefield's: the seat's own spells, and another player's for its
	// "Any player may activate this ability" rows, each row held to
	// game.MayActivate in the body. The fast negative is a row that
	// functions from the stack at all, which almost no spell has.
	if g.Stack != nil {
		for i := range g.Stack.Cards {
			src := &g.Stack.Cards[i]
			if !game.HasStackAbility(*src) {
				continue
			}
			if src.Controller != e.seat && !game.HasAnyPlayerAbility(*src) {
				continue
			}
			e.abilityMovesForSource(src, game.ZoneStack, restricted)
		}
	}
}

// abilityZone is one non-battlefield pile the activation walk visits,
// with the ZoneKind an ability's declaration is written in.
type abilityZone struct {
	z    *game.Zone
	kind game.ZoneKind
}

// abilityZones are the places a CR 602 activation can come out of
// besides the battlefield, in the order the moves are emitted. The
// activation sibling of castZones (cast.go, #1014), and deliberately
// shaped the same way: one walk, the zone a card is in deciding
// nothing but which declarations match it.
//
// Five piles. The LIBRARY joined in S82 GAP12 (#6479): _____'s
// "Activate anywhere, anytime" works from anywhere in its owner's
// library, and Stroopwafel Cafe's Food ability from its top card (a
// library zone grant). A library card's rows are its owner's (CR 108.4)
// and the view already shows that owner which of their library cards
// have one (PlayerView.library_abilities), so walking it tells the seat
// nothing it is not shown. A "while searching" row is the search
// prompt's and is skipped (abilityMovesForSource).
//
// Exile is the seat's own cards in the one shared pile, filtered by
// the caller: g.Exile holds every seat's exiled cards, and CR 108.4
// gives each of them to its owner.
func (e *enumerator) abilityZones() []abilityZone {
	g, p := e.g, e.p
	if p == nil {
		return nil
	}
	return []abilityZone{
		{p.Hand, game.ZoneHand},
		{p.Graveyard, game.ZoneGraveyard},
		{p.Command, game.ZoneCommand},
		{g.Exile, game.ZoneExile},
		{p.Library, game.ZoneLibrary},
	}
}

// abilityMovesForSource enumerates one card's activated abilities,
// from the zone that card is actually in. Split out of activatedMoves
// so the battlefield loop and the hand loop share every line of the
// cost solve: the mana and Phyrexian affordability, the sacrifice,
// crew, counter and discard payments, the mode and target expansion
// and the per-source budget.
//
// The ability list comes from game.ActivatedAbilitiesForCard, which is
// the one accessor every consumer reads through — so a designation-
// gated ability (ADR 0071) is absent here exactly as it is absent from
// the activation path and the wire.
func (e *enumerator) abilityMovesForSource(source *game.Card, zone game.ZoneKind, restricted bool) {
	g, p := e.g, e.p
	// ADR 0122 §6.2: the scope a cut is filed against (cuts.go).
	if !e.enter(scope{source: source.InstanceID}) {
		return
	}
	abilities, origins := game.ActivatedAbilitiesWithOrigins(*source)
	// #662: an activated ability's source is the permanent — or, since
	// #660, the HAND CARD — that has it, which is what CR 702.16b tests
	// protection against. Never the seat: a red player's colourless
	// artifact ability may still point at a pro-red creature.
	abilitySrc := game.SourceActivating(e.seat, source)
	defer func() {
		e.rowOrigin, e.rowPowerUp, e.rowEquip, e.rowClassLevel, e.rowCostHasX, e.rowCostHasC = game.AbilityOrigin{}, false, false, false, false, false
	}()
	// #4475: an equip ability's {0} twin (game/equip_cost_alternative.go)
	// is offered as a row of its own, addressed by its own index and ref,
	// with the mirrored row's origin for every gate below.
	twins := g.EquipTwinsLocked(e.seat, *source, abilities, origins)
	own := len(abilities)
	if len(twins) > 0 {
		abilities = append(append([]game.ActivatedAbilityShape(nil), abilities...), make([]game.ActivatedAbilityShape, len(twins))...)
		for k, tw := range twins {
			abilities[own+k] = tw.Shape
		}
	}
	// #4566: an either/or cost is one row per branch here, each with the
	// branch folded into its cost (game.ChosenAbilityCost), so every gate
	// and payment below is the ordinary one and a branch nothing can pay
	// offers no move (CR 118.3). The move names its branch (cost_branch).
	// #4799: and an "Unattach an Equipment from <this>" cost is one row
	// per Equipment attached, since a divided amount may read the pick.
	// #4684: and a "Blight N" cost is one row per creature the seat
	// could blight, since that creature is the activation's price.
	for _, er := range e.expandBlightPicks(e.expandUnattachPicks(source.InstanceID, expandCostBranches(abilities))) {
		row, ab, costBranch, unattach, blight := er.row, *er.ab, er.branch, er.unattach, er.blight
		// #6148, CR 606.5: the loyalty cost as the engine charges it,
		// combined with every addition on the board (Carth the Lion).
		ab.Cost = g.LoyaltyAdjustedCostForEffect(e.seat, *source, ab.Cost)
		// #6205: and every sacrifice the board imposes on it (Drought),
		// folded as the activation folds it. A cost the fold can't join
		// can't be activated now.
		var foldOK bool
		if ab.Cost, foldOK = g.ImposedSacrificeAbilityCostWith(&e.imposed, e.seat, *source, ab.Cost); !foldOK {
			continue
		}
		idx, wireIndex, wireRef := row, row, origins.Ref(row)
		if row >= own {
			tw := twins[row-own]
			idx, wireIndex, wireRef = tw.Of, tw.Index, tw.Ref
		}
		e.rowOrigin = origins.At(idx)
		e.rowPowerUp = ab.PowerUp
		e.rowEquip = ab.Equip
		e.rowClassLevel = ab.ClassLevel
		e.rowCostHasX = ab.Cost.XSlots() > 0
		e.rowCostHasC = game.CostStringHasColorless(ab.Cost.Mana)
		// CR 113.6: the ability has to function from the zone the
		// card is in. Same predicate the engine gates on, so a
		// hand card's battlefield abilities are never offered and
		// a permanent's cycling never is either.
		if !game.AbilityFunctionsFromZone(ab, zone) {
			continue
		}
		// S10-17: a "while searching your library" row is offered on the
		// search prompt alone (search_activate.go), never as a move.
		if zone == game.ZoneLibrary && ab.WhileSearchingLibrary {
			continue
		}
		// CR 602.2 / ADR 0106 §1: may this seat activate this row at
		// all — its controller always, anyone else only when the row
		// says "Any player may activate this ability". The predicate
		// ActivateCatalogAbility refuses on (#544).
		if !g.MayActivateForEffect(e.seat, *source, zone, ab, origins.At(idx)) {
			continue
		}
		// #5458 (S82), CR 118.6: "Pay enchanted creature's mana cost" with
		// nothing to pay it with (Merseine) is refused by the activation.
		if g.HostManaCostUnpayableForEffect(*source, ab) {
			continue
		}
		// #3275, CR 118.3: "Sacrifice this" can't be paid by a
		// permanent that can't be sacrificed (validateSacrificeCostLocked
		// refuses it, #544).
		if ab.Cost.SacrificeSelf && zone == game.ZoneBattlefield && g.SacrificeCostBarredWith(source.InstanceID, e.worldBars()) {
			continue
		}
		// #1208: ONE identity for both reads below, built the way
		// the activation path builds it, so CR 606.3's "a loyalty
		// ability is sorcery-speed" cannot be spelled differently
		// here than there.
		abilityID := game.ActivationAbilityOf(ab)
		// #1210, CR 602.5: the board-wide "can't be activated"
		// gate — Cursed Totem, Linvala, Collector Ouphe, Pithing
		// Needle. The SAME function ActivateCatalogAbility calls,
		// in the same place relative to the zone and timing checks,
		// so a policy is never offered an activation the engine
		// refuses (#544). Behind the board-wide fast negative the
		// caller took once: nothing restricts anything in almost
		// every game, and the walk is otherwise per ability.
		if restricted && g.ActivationGateLocked(e.seat, *source, zone, abilityID) != nil {
			continue
		}
		// CR 602.5d / CR 606.3, through the one read the engine and
		// the view share (#1208). This replaced the enumerator's own
		// copy of the rule — `(ab.SorcerySpeed || ab.Cost.Loyalty !=
		// nil) && !speed`, with `speed` threaded down from
		// activatedMoves — so a bot is never denied an equip a
		// Leonin Shikari opens, and never offered one nothing does.
		if !g.ActivationTimingOpenLocked(e.seat, *source, zone, abilityID) {
			continue
		}
		// CR 602.1b (#743): the "Activate only if …" gate, with
		// the same arguments ActivateCatalogAbility passes, so a
		// policy is never offered Tectonic Edge while no
		// opponent has four lands (#544).
		if ab.Condition != nil && !ab.Condition(g, e.seat, source.InstanceID) {
			continue
		}
		// #1181: "Activate each exhaust ability only once". Same
		// reader ActivateCatalogAbility and the view use, so a policy
		// is never offered an exhaust ability this object has already
		// spent (#544).
		if g.AbilityExhausted(e.seat, source.InstanceID, ab) {
			continue
		}
		// CR 702.193a (#4527): a power-up ability this object has
		// already activated, the reader ActivateCatalogAbility refuses on.
		if g.PowerUpUsed(source, ab) {
			continue
		}
		// #5221, CR 602.5b: a plain "Activate only once" this object
		// has already spent, the reader ActivateCatalogAbility refuses on.
		if g.OnlyOnceSpentFor(e.seat, *source, zone, ab) {
			continue
		}
		// ADR 0155 Decision 7: a once-each-turn lent row this borrower
		// has already used, the reader ActivateCatalogAbility refuses on.
		if g.BorrowedRowSpentLocked(source.InstanceID, origins.At(idx)) {
			continue
		}
		// CR 702.142a (#2697): "Activate only if this creature
		// attacked this turn and only once each turn" — the boast
		// gate ActivateCatalogAbility refuses on, including Birgi's
		// raised limit, so a policy is never offered a boast the
		// engine bounces (#544).
		if g.BoastBlockLocked(source, ab) != game.BoastClear {
			continue
		}
		// CR 606.3 / 606.5: a loyalty ability of a PERMANENT you
		// control, one activation per turn, and enough counters to
		// pay a −N. Mirrors ActivateCatalogAbility so a policy never
		// proposes a move the engine will bounce — including the
		// IsPlaneswalker test both sides dropped in #1157, because
		// CR 606 asks about the permanent and its cost symbol, not
		// about the card type.
		if ab.Cost.Loyalty != nil {
			if g.LoyaltySpentLocked(source.InstanceID) {
				continue
			}
			if n := *ab.Cost.Loyalty; n < 0 && source.Counters[ab.Cost.LoyaltyCounter()] < -n {
				continue
			}
			// #4692: a +N cost can't be paid on a permanent that can't
			// have counters put on it, as the engine refuses it.
			if n := *ab.Cost.Loyalty; n > 0 && g.CantHaveCountersForEffect(source.InstanceID) {
				continue
			}
		}
		// #1944: a −X loyalty cost bounds X by the loyalty there
		// (CR 606.6). -1 for every other ability.
		loyaltyCeiling := loyaltyXCeiling(ab.Cost, source.Counters[ab.Cost.LoyaltyCounter()], e.opts.MaxX)
		loyaltyFloor := enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX())
		if ab.Cost.LoyaltyX && loyaltyCeiling < loyaltyFloor {
			continue
		}
		if ab.Cost.Tap {
			// S11-06: one that can't become tapped can't pay {T}.
			if source.Tapped || e.g.CantBecomeTappedLocked(source) {
				continue
			}
			// CR 302.6, through the gate ActivateCatalogAbility
			// refuses with, so an "as though those creatures had
			// haste" static (#3928) opens the same rows here.
			if g.ActivationSummoningSickLocked(source, e.seat) {
				continue
			}
			// S8-31: the "{Q}, {T}" pairs after the {T} (Snow Mercy).
			if !g.TapUntapPairsPayableLocked(source, ab.Cost) {
				continue
			}
		}
		if ab.Cost.UntapSelf {
			// CR 107.6, through the gates ActivateCatalogAbility refuses with.
			if !source.Tapped || g.CantBecomeUntappedLocked(source) || g.ActivationSummoningSickLocked(source, e.seat) {
				continue
			}
		}
		// CR 119.4 and CR 119.8, through the one predicate
		// ActivateCatalogAbility validates with (#544, #1200): a
		// policy is never offered a life cost the engine refuses,
		// including one a locked life total makes unpayable.
		//
		// #1594: the amount is the COMPUTED one — War Room's "pay
		// life equal to the number of colors in your commanders'
		// color identity" — read through the engine's own
		// AbilityLifeCostLocked, so the move the bot is offered and
		// the payment the engine charges are the same number.
		life, lifeOK := g.AbilityLifeCostLocked(e.seat, source.InstanceID, ab.Cost)
		// #5660: the non-mana activation's form of it, which also
		// refuses under "players can't pay life to activate abilities
		// that aren't mana abilities".
		if !lifeOK || !g.CanPayLifeToCastOrActivateWith(p, life, e.worldBars()) {
			continue
		}
		// ADR 0129 §7, CR 118.3: the energy component, through the
		// predicate the engine refuses with, so a policy is never
		// offered an activation the seat is short of energy for (#544).
		// For "Pay X {E}" the printed part is checked here and X is
		// bounded by what is left (energyXCeiling).
		if game.EnergyShortfall(p, ab.Cost.Energy) != nil {
			continue
		}
		// S7-12: a "−N" spark cost the seat has too few counters for.
		if game.PlayerCounterShortfall(p, ab.Cost.PlayerCounter) != nil {
			continue
		}
		energyCeiling := energyXCeiling(ab.Cost, game.PlayerEnergy(p), e.opts.MaxX)
		// S9-06: "Pay X {A}" (Acornelia) bounds X by the seat's counters of
		// the kind the way the energy does.
		counterCeiling := game.PlayerCounterXCeiling(p, ab.Cost.PlayerCounter)
		if counterCeiling > e.opts.MaxX {
			counterCeiling = e.opts.MaxX
		}
		// "Pay X life" (Krumar Initiate): the life left after the printed
		// part bounds X the way the energy does (CR 119.4).
		lifeCeiling := g.LifeXCeilingLocked(p, ab.Cost, life, e.opts.MaxX)
		// S9-12: "Blight X" — X no greater than the greatest toughness
		// among the seat's creatures (BlightXCeilingForEffect).
		blightCeiling := -1
		if ab.Cost.BlightX {
			blightCeiling = min(g.BlightXCeilingForEffect(e.seat), max(e.opts.MaxX, 0))
		}
		// CR 602.2b: X is announced with the activation, so the
		// enumerator has to pick one. It picks the LARGEST
		// affordable value at or above the cost's printed floor,
		// exactly as castMovesForCard does for an {X} spell, and
		// emits ONE move for it.
		//
		// One move, not one per value in 0..MaxX, and that is the
		// #544 lesson applied rather than re-learned: the
		// expansion budget below is shared with the target and
		// sacrifice sets, so an X that added an arity to the
		// cross product would spend the budget on near-duplicate
		// activations of the first target and never reach the
		// second. X consumes no budget at all here.
		//
		// The floor is the other half, and since #810 it has two
		// sources, both settled by enumeratedXFloor (x.go).
		// Helm of Obedience's printed "X can't be 0" means an
		// activator who cannot afford X=1 has no legal
		// activation, and offering one at X=0 would be exactly
		// the bug #544 describes — an enumeration the engine
		// refuses. Soothsaying's "{X}: Look at the top X cards"
		// prints no floor, so X=0 IS legal (CR 602.2b) and the
		// engine accepts it — but it costs nothing, does
		// nothing, and comes straight back, which is CR 732.2a's
		// repeatable no-op. Neither is a move worth offering, so
		// both are answered by the same floor.
		//
		// #1296: when the PRICE reads the targets — Dragonfire Blade's
		// "{1} less for each color of the creature it targets" — one
		// up-front price is not the price, and a nil-targets price is
		// not even a usable gate: a target-reading reduction makes the
		// real activation cheaper than it. So the up-front solve and
		// its early return run only when nothing reads targets, and
		// otherwise each announcement below is priced on its own —
		// ADR 0048 addendum §14's rule for a cast, one path over.
		// #6270: "Exile a creature card from your graveyard and pay its
		// mana cost" has no price until the card is named, so the card
		// is pinned first — the first one the seat can pay for, in the
		// order the exile payment would take them — and the ability is
		// priced with it, as ActivateCatalogAbility prices it.
		var pinnedExile []uuid.UUID
		if ab.Cost.ManaFromExiledCard {
			var ok bool
			if ab, pinnedExile, ok = e.exiledCardCostPick(source, zone, ab); !ok {
				continue
			}
		}
		var basePay abilityManaPayment
		perTarget := false
		// #5382: an activation cost increase (Skyseer's Chariot) can
		// make a cost that prints no mana owe some — a {T}-only, crew or
		// loyalty ability — so the gate is the engine's own question,
		// the one ActivateCatalogAbility pays on. Asked with no targets:
		// a tax that reads them is priced per announcement below.
		chargesMana := g.AbilityChargesManaForEffect(e.seat, *source, zone, ab, nil) ||
			(ab.Cost.Mana == "" && g.AbilityPriceReadsTargetsForEffect(ab))
		if chargesMana {
			perTarget = g.AbilityPriceReadsTargetsForEffect(ab)
			if !perTarget {
				var ok bool
				if basePay, ok = e.abilityManaPayment(source, zone, ab, nil); !ok {
					continue
				}
			}
		}
		// ADR 0129 §7: "Pay X {E}" bounds X by the seat's energy as well
		// as by the mana and Options.MaxX. A price that reads its targets
		// with an energy X has no printed card, so it is left
		// unenumerated rather than guessed at.
		if ab.Cost.EnergyX {
			if perTarget {
				continue
			}
			floor := enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX())
			var ok bool
			if basePay, ok = capEnergyX(basePay, ab.Cost, energyCeiling, floor); !ok {
				continue
			}
			// #9906: the mana is paid first, and the auto-tap holds the
			// X's energy back from an energy-paying mana source (Conversion
			// Apparatus), so the X offered is one whose energy the mana
			// payment leaves.
			if chargesMana {
				if basePay, ok = e.capEnergyXByMana(source, ab, basePay, floor); !ok {
					continue
				}
			}
		}
		if ab.Cost.LifeX {
			if perTarget {
				continue
			}
			var ok bool
			if basePay, ok = capEnergyX(basePay, ab.Cost, lifeCeiling,
				enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX())); !ok {
				continue
			}
		}
		if playerCounterX(ab.Cost) {
			if perTarget {
				continue
			}
			var ok bool
			if basePay, ok = capEnergyX(basePay, ab.Cost, counterCeiling,
				enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX())); !ok {
				continue
			}
		}
		// Crew (CR 702.122a). The engine rejects a crew
		// activation that names no creatures, so an enumerator
		// that skipped this offered a move that could only ever
		// bounce — the same class of defect as #544, one cost
		// component over. The pick is the cheapest set that
		// clears the number; any set the engine accepts is a
		// legal answer, and offering all of them would be a
		// combinatorial expansion for a choice the policy has no
		// information to make.
		var crewIDs []uuid.UUID
		if ab.Cost.Crew > 0 {
			crewIDs = e.crewPayment(ab.Cost.Crew, uuid.Nil, game.CostPowerCrew)
			if crewIDs == nil {
				continue
			}
		}
		// Saddle (CR 702.171a, #2695) is crew's cost over OTHER
		// creatures: the same cheapest-set answer with the Mount left
		// out, which the engine would refuse (ErrInvalidParam).
		if ab.Cost.Saddle > 0 {
			crewIDs = e.crewPayment(ab.Cost.Saddle, source.InstanceID, game.CostPowerSaddle)
			if crewIDs == nil {
				continue
			}
		}
		// S82: "tap any number of untapped creatures you control other
		// than this creature with total power N" (Mossbridge Troll) is
		// saddle's set with plain power (use 0).
		if ab.Cost.TapPower > 0 {
			crewIDs = e.crewPayment(ab.Cost.TapPower, source.InstanceID, 0)
			if crewIDs == nil {
				continue
			}
		}
		sacrificeSets := [][]uuid.UUID{nil}
		if ab.Cost.SacrificeOther != nil {
			// #2028: a return-this cost spends the source as surely as a
			// sacrifice-this one, so it is no sacrifice pick either.
			pool := e.sacrificePool(source.InstanceID, ab.Cost.SacrificeSelf || ab.Cost.ReturnSelf || ab.Cost.BottomSelf, ab.Cost.SacrificeOther)
			// #1213: a VARIABLE count is an announcement, so the
			// enumerator offers a bounded ladder of counts rather
			// than one payment — see variableSacrificePayments.
			if ab.Cost.SacrificeAll {
				// #6208: "Sacrifice all lands you control" has ONE payment,
				// the engine's own set (empty included), named on the move so
				// a policy prices what the activation gives up.
				sacrificeSets = [][]uuid.UUID{g.SacrificeAllCandidatesForEffect(e.seat, ab.Cost.SacrificeOther)}
			} else if game.SacrificeCostVariable(ab.Cost.SacrificeOther) {
				sacrificeSets = e.variableSacrificePayments(pool, ab.Cost.SacrificeOther, source.InstanceID)
			} else {
				sacrificeSets = e.sacrificePayments(pool, ab.Cost.SacrificeOther, source.InstanceID)
			}
			if len(sacrificeSets) == 0 {
				continue
			}
		}
		// #1213: a "Return a permanent you control to its owner's
		// hand" cost. One move per candidate, cheapest-to-keep first
		// and then in payment order, so a capped budget spends itself
		// on the permanent the seat misses least. Nothing payable
		// means no move at all — #544.
		returnSets := [][]uuid.UUID{nil}
		if rc := ab.Cost.ReturnToHand; !rc.Empty() {
			returnSets = e.returnPayments(g.ReturnToHandOptionsForEffect(e.seat, source.InstanceID, rc), rc, source.InstanceID)
			if len(returnSets) == 0 {
				continue
			}
		}
		// #1600: an "Exile a creature you control" cost (The Soul
		// Stone's harness), solved as the return above is — one move per
		// candidate, cheapest-to-keep first — and folded into the same
		// loop, never pairing a permanent with itself across the two
		// components or with a sacrifice (CR 118.3). Nothing payable
		// means no move at all (#544).
		permanentSets := [][]uuid.UUID{nil}
		if ec := ab.Cost.ExilePermanents; !ec.Empty() {
			permanentSets = e.exilePermanentPayments(g.ExilePermanentsOptionsForEffect(e.seat, source.InstanceID, ec), ec, source.InstanceID)
			if len(permanentSets) == 0 {
				continue
			}
		}
		// #5401: the totals those payments announce, ascending, for
		// exileTotalDominated.
		var exileTotals []int
		if ec := ab.Cost.ExilePermanents; game.ExileTotalManaValueX(ec) {
			for _, perms := range permanentSets {
				if t, ok := g.ExileTotalManaValueForEffect(e.seat, ec, perms); ok {
					exileTotals = append(exileTotals, t)
				}
			}
		}
		// #759: a "Tap another untapped creature you control" cost
		// (station). One move per creature for the one-permanent
		// clause, so the policy — not the enumerator — decides which
		// creature is worth more tapped than attacking. Nothing
		// payable means no move at all (#544, CR 118.3).
		tapSets := [][]uuid.UUID{nil}
		if tc := ab.Cost.TapOthers; !tc.Empty() {
			pool := g.TapOthersOptionsForEffect(e.seat, source.InstanceID, tc)
			alsoTaps := ab.Cost.Tap
			// #5669: the untap form on a cost that also taps its source.
			// The source (untapped here, or the row was skipped above)
			// pays both halves (CR 601.2h), on the engine's own terms,
			// as the view offers it.
			if alsoTaps && game.TapOthersUntaps(tc) {
				alsoTaps = false
				if g.UntapOthersSourcePaysForEffect(e.seat, source.InstanceID, tc) {
					pool = append(pool, source.InstanceID)
				}
			}
			if game.TapOthersCountFromX(tc) {
				tapSets = e.variableTapOthersPayments(pool, tc, source.InstanceID, alsoTaps)
			} else {
				tapSets = e.tapOthersPayments(pool, tc, source.InstanceID, alsoTaps)
			}
			if len(tapSets) == 0 {
				continue
			}
		}
		// #625: a "remove N counters" cost. One move per (permanent,
		// kind) that could pay, most counters first — so a capped
		// budget spends itself on the payments that hurt least
		// (a 6-loyalty walker before a 1-loyalty one) — and the
		// ability is not offered at all when nothing can pay. The
		// candidates come from the same walk the engine's option
		// view and validation agree with, so an offered payment is
		// one ActivateCatalogAbility accepts (#544).
		counterChoices := []counterChoice{{}}
		if rc := ab.Cost.RemoveCounters; rc != nil {
			holder := game.CounterCostHolder(source.InstanceID, rc, origins.At(idx))
			counterChoices = counterPaymentChoices(g.CounterCostOptionsForEffect(e.seat, holder, rc), rc)
			if len(counterChoices) == 0 {
				continue
			}
		}
		// #789: CR 118.3's other direction — a cost that PUTS a
		// counter on cannot be paid by a permanent that can't
		// have one. Same predicate ActivateCatalogAbility
		// refuses on, so the list never offers what the engine
		// bounces (#544).
		if ac := ab.Cost.AddCounter; ac != nil && !g.CanPlaceCounterForEffect(e.seat, source.InstanceID, ac) {
			continue
		}
		// #660: a "Discard N cards" cost. Solved the way crew is —
		// ONE payment, the cheapest set, rather than one move per
		// subset: a discard's subsets are the powerset of a
		// seven-card hand, and the policy has no information here
		// that a different pick would use. "Cheapest" is hand
		// order over the cards the clause admits, with the source
		// excluded (an ability activated from hand cannot pay
		// itself). Nothing payable means no move at all — #544.
		var discardIDs []uuid.UUID
		// #2527: "Discard X cards" announces its count as X (CR 602.2b),
		// so it is a bounded ladder of payments, not one: the cheapest
		// 1, 2, 3 cards (variableDiscardPayments). Every other form has
		// the single payment above, which is also what the ladder
		// degenerates to.
		discardSets := [][]uuid.UUID{nil}
		// ADR 0109 §7: a random clause names nothing; its gate is below.
		if dc := ab.Cost.DiscardCards; dc != nil && !dc.Random && !dc.CountFromX && !dc.ManaValueX {
			opts := g.DiscardCostOptionsForEffect(e.seat, source.InstanceID, dc)
			if len(opts) < dc.N {
				continue
			}
			// #2016: the cheapest N in the seat's own opinion (Options.OrderCostFuel);
			// hand order when it has none.
			if dc.DifferentNames {
				// #4896: "with different names" — the cheapest N whose
				// names differ, or no move when the hand holds fewer
				// than N names (CR 118.3, #544).
				discardIDs = g.DiscardDifferentNamesPaymentForEffect(e.seat, dc, e.cheapestDiscardCostFirst(opts))
				if discardIDs == nil {
					continue
				}
			} else if dc.SameName {
				// #6264: "with the same name" — the cheapest N that share
				// a name, or no move when no name is held N times.
				discardIDs = g.DiscardSameNamePaymentForEffect(e.seat, dc, e.cheapestDiscardCostFirst(opts))
				if discardIDs == nil {
					continue
				}
			} else {
				discardIDs = e.cheapestDiscardCostFirst(opts)[:dc.N]
			}
		} else if game.DiscardCountFromX(ab.Cost.DiscardCards) {
			discardSets = e.variableDiscardPayments(g.DiscardCostOptionsForEffect(e.seat, source.InstanceID, ab.Cost.DiscardCards),
				enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX()))
			if len(discardSets) == 0 {
				continue
			}
		} else if game.DiscardManaValueX(ab.Cost.DiscardCards) {
			// #2190: "Discard a card with mana value X" announces the
			// discarded card's mana value as X, so which card is
			// discarded decides which targets are legal: one payment per
			// distinct mana value in the hand (manaValueDiscardPayments).
			discardSets = e.manaValueDiscardPayments(g.DiscardCostOptionsForEffect(e.seat, source.InstanceID, ab.Cost.DiscardCards))
			if len(discardSets) == 0 {
				continue
			}
		}
		// #2598: a "Reveal N <quality> cards from your hand" cost. Nothing
		// leaves the hand, so there is no fuel to rank and no other
		// component to avoid: the first N candidates in hand order. The
		// X form (Martyr of Bones) announces its count as X, so it is a
		// bounded ladder like "Discard X cards" — 1, 2, 3 cards, and never
		// the X = 0 no-op for a card that declares XMatters. Nothing
		// payable means no move at all (#544).
		revealSets := [][]uuid.UUID{nil}
		revealMaxX := 0
		if rc := ab.Cost.RevealCards; rc != nil {
			pool := g.RevealCardsOptionsForEffect(e.seat, source.InstanceID, rc)
			if rc.CountFromX {
				revealSets = e.variableCountPayments(pool, enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX()),
					func(int) bool { return true })
				for _, s := range revealSets {
					revealMaxX = max(revealMaxX, len(s))
				}
			} else if pay := g.RevealCardsPaymentForEffect(e.seat, source.InstanceID, rc); len(pay) == rc.N {
				// #6208: the engine's own one payment, not the first N of
				// the walk — a "that share a color" clause's first two
				// candidates need not share one with each other.
				revealSets = [][]uuid.UUID{pay}
			} else {
				revealSets = nil
			}
			if len(revealSets) == 0 {
				continue
			}
		}
		// #1297: an "Exile N cards from your graveyard / hand" cost,
		// solved as the discard above is — ONE payment, not one move
		// per subset — out of the engine's own candidate walk, minus
		// whatever the discard took (one card pays one component,
		// CR 118.3). The cards the seat would miss least go first when
		// a policy has an opinion (Options.OrderCostFuel, the price
		// escape's graveyard is already paid by), zone order when it
		// has none. Nothing payable means no move at all — #544.
		exileIDs, ok := e.exileCardsPayment(ab.Cost.ExileCards, source.InstanceID, discardIDs)
		if !ok {
			continue
		}
		if pinnedExile != nil {
			// #6270: the card the price was read off.
			exileIDs = pinnedExile
		}
		// ADR 0109 §7 (#1902): "Put a card from your hand on top of
		// your library", solved as the discard is — ONE payment, the
		// card the seat would miss least, out of the engine's own walk
		// and never a card the discard or exile took (CR 118.3).
		handTaken := append(append([]uuid.UUID(nil), discardIDs...), exileIDs...)
		topIDs, ok := e.topCardsPayment(ab.Cost.PutFromHandOnLibraryTop, source.InstanceID, handTaken)
		if !ok {
			continue
		}
		handTaken = append(handTaken, topIDs...)
		// ADR 0109 §7: the two components with nothing to choose are
		// gates only. "Exile the top N cards of your library" needs N
		// cards there, and "Discard N cards at random" needs N cards
		// left in hand after the other components (CR 118.3) — the same
		// predicates the engine refuses on, so nothing offered bounces
		// (#544).
		if !g.LibraryExileCostPayableForEffect(e.seat, ab.Cost.ExileFromLibraryTop) {
			continue
		}
		// #3845, CR 701.17b / 118.3: "Mill a card" (The Warring Triad)
		// can't be paid from a library that is short, the predicate the
		// engine refuses with.
		if g.MillCostShortfall(e.seat, ab.Cost.Mill) != nil {
			continue
		}
		if n := ab.Cost.RandomDiscardCount(); n > 0 && len(g.RandomDiscardPoolForEffect(e.seat, source.InstanceID, handTaken)) < n {
			continue
		}
		budget := e.opts.MaxExpansionPerSource
		// #1944: each X a −X loyalty cost may announce is its own move
		// (loyaltyXRungs), so the budget is per rung: every X reaches
		// as many targets as one fixed cost would.
		if ab.Cost.LoyaltyX {
			budget *= loyaltyCeiling - loyaltyFloor + 1
		}
		// #764: a modal activated ability announces its modes with
		// its targets (CR 602.2b), so the enumerator expands the
		// same product a modal cast does.
		modeSets := [][]int{nil}
		if ab.Modes != nil {
			modeSets = e.legalModeSets(abilitySrc, ab.Modes, e.g.ModeQueryForSourceForEffect(*source, e.seat), game.ModeAbilityOf(*source, ab.Label))
			if len(modeSets) == 0 {
				continue
			}
		}
		type announcement struct {
			// sel is the index of its mode selection in modeSets.
			sel     int
			modes   []int
			targets []game.TargetRef
			steps   []game.AnnouncedClause
			// xValue is the X this announcement's target clause was
			// bound to (#1723), or -1 when nothing bound one — the
			// overwhelming majority, which reads pay.xValue exactly as
			// before.
			xValue int
			// bounded marks an announcement whose steps carry an X
			// bound the enumerator built UNBOUND (ADR 0109 §9): the
			// bound's input is a payment chosen further in — the
			// counters removed, or the count a variable sacrifice or
			// tap names — so each (payment, targets) pair is judged in
			// the innermost loop, through the engine's own
			// TargetsWithinBoundForEffect.
			bounded bool
			// xCounted lists the steps whose target COUNT is the
			// announced X (#2598: Martyr of Bones' "up to X target
			// cards"). The announcement was built with those clauses
			// opened to 0..revealMaxX, and each (payment, targets) pair
			// is judged against the payment's X in the innermost loop.
			xCounted []int
			// byCounters lists the steps whose target COUNT is the
			// counters the cost removes (#5602, Waxmane Baku). Built
			// opened to 0..the most a payment removes, and each
			// (payment, targets) pair is held to the payment's total in
			// the innermost loop.
			byCounters []int
		}
		var announcements []announcement
		for si, modes := range modeSets {
			steps := game.AnnouncedClauses(ab.Targets, ab.Modes, modes)
			// #1657: a divided amount read off the board, sized as
			// the activation gate will size it.
			g.BindDivideAmountsForEffect(steps, game.DivideAmountArgs{Controller: e.seat, Source: source.InstanceID, Unattached: unattach})
			// #5458 (S82): an X the text defines as one opponent's count
			// (Bargaining Table) is a short list of values, so it walks the
			// ladder below too, keeping only the counts.
			// #6760: a target count defined by the mana {X} ("Untap X
			// target lands", Magus of the Candelabra) walks the ladder too,
			// each X with exactly X targets, the count the engine's
			// resolveStepCountsFromX pins the activation to.
			xCountedByMana := ab.Cost.XSlots() > 0 && len(stepsCountedByX(steps)) > 0
			if game.StepsBoundByX(steps) || ab.Cost.DefinedX != nil || xCountedByMana {
				// #1723: an X-bound target clause ("with mana value
				// X") is NOT monotonic in X the way "X or less" is —
				// a larger X can have FEWER legal targets, not more —
				// so the single "largest affordable X" cast.go picks
				// for the "or less" case would routinely offer
				// nothing here, when a smaller X has a legal target
				// and the largest affordable one does not. So this
				// tries every affordable X from the floor up and
				// keeps only the (X, target) pairs that are actually
				// legal — #544's rule, one dimension over from the
				// count ladders (variableSacrificePayments and
				// friends) already do for a cost's X.
				//
				// ADR 0109 §9: a bound whose input is NOT a mana {X} —
				// the counters removed (Simic Manipulator), or the X a
				// variable sacrifice or tap announces (Ruthless
				// Technomancer, Aryel) — is a dimension of the payment
				// loops below rather than of this one. Its sets are
				// built against the unbound superset and filtered per
				// payment there. Every such printed bound is "or less",
				// so the largest payment admits the most.
				// ADR 0129 §7: "Pay X {E}" with no {X} in the mana
				// (HELIOS One's "destroy target nonland permanent with
				// mana value X") tries every X the seat's energy pays
				// for, floor up, as the mana ladder below does.
				// #1944: and a −X loyalty cost (Liliana, Defiant
				// Necromancer's "mana value X") every X the loyalty pays.
				if (ab.Cost.EnergyX || ab.Cost.LifeX || ab.Cost.LoyaltyX || playerCounterX(ab.Cost) || ab.Cost.BlightX) && ab.Cost.XSlots() == 0 && !game.StepsBoundByCountersRemoved(steps) {
					floor := enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX())
					ceiling := energyCeiling
					if ab.Cost.LifeX {
						ceiling = lifeCeiling
					}
					if playerCounterX(ab.Cost) {
						ceiling = counterCeiling
					}
					if ab.Cost.BlightX {
						ceiling = blightCeiling
					}
					if ab.Cost.LoyaltyX {
						ceiling = loyaltyCeiling
					}
					for x := floor; x <= ceiling; x++ {
						xs := game.AnnouncedClauses(ab.Targets, ab.Modes, modes)
						g.BindDivideAmountsForEffect(xs, game.DivideAmountArgs{Controller: e.seat, Source: source.InstanceID, Unattached: unattach})
						game.BindStepsXForEffect(xs, x)
						for _, ts := range e.legalStepSets(abilitySrc, xs, budget) {
							announcements = append(announcements, announcement{sel: si, modes: modes, targets: ts, steps: xs, xValue: x})
						}
					}
					continue
				}
				// #5458 (S82): "{X}, …, Exile an artifact card with mana value X"
				// (Osgir) announces X with the card it exiles, so there is no
				// ladder to walk: the payment below sets it.
				if game.StepsBoundByCountersRemoved(steps) || ab.Cost.XSlots() == 0 || game.ExileManaValueX(ab.Cost.ExileCards) {
					if !game.StepsBoundByCountersRemoved(steps) && !game.ExileManaValueX(ab.Cost.ExileCards) &&
						!game.SacrificeCountFromX(ab.Cost.SacrificeOther) && !game.TapOthersCountFromX(ab.Cost.TapOthers) &&
						!game.DiscardCountFromX(ab.Cost.DiscardCards) && !game.DiscardManaValueX(ab.Cost.DiscardCards) &&
						!game.ExileTotalManaValueX(ab.Cost.ExilePermanents) &&
						!game.SacrificeManaValueX(ab.Cost.SacrificeOther) {
						continue
					}
					for _, ts := range e.legalStepSets(abilitySrc, steps, budget) {
						announcements = append(announcements, announcement{sel: si, modes: modes, targets: ts, steps: steps, xValue: -1, bounded: true})
					}
					continue
				}
				// A price that reads its targets has no catalog card
				// combining it with an X-bound target yet, so it is
				// left unenumerated rather than guessed at.
				if perTarget {
					continue
				}
				floor := enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX())
				// X = 0 on an X-counted clause names no targets: an
				// activation that does nothing (#810's rule, as cast.go's
				// openXCountedSteps keeps for spells).
				if xCountedByMana {
					floor = max(floor, 1)
				}
				// #5458 (S82), CR 107.3c: "X is the number of cards in an
				// opponent's hand" (Bargaining Table) — only the counts.
				allowedX := g.DefinedXValuesForEffect(e.seat, ab.Cost.DefinedX)
				for x := floor; x <= basePay.xValue; x++ {
					if ab.Cost.DefinedX != nil && !slices.Contains(allowedX, x) {
						continue
					}
					xs := game.AnnouncedClauses(ab.Targets, ab.Modes, modes)
					g.BindDivideAmountsForEffect(xs, game.DivideAmountArgs{Controller: e.seat, Source: source.InstanceID, Unattached: unattach})
					game.BindStepsXForEffect(xs, x)
					pinXCountedSteps(xs, x)
					sets := e.legalStepSets(abilitySrc, xs, budget)
					// The X-counted sets grow with X, so the low rungs would
					// spend the whole budget before a larger X is offered:
					// each affordable X gets its share.
					if xCountedByMana {
						share := max(1, budget/max(1, basePay.xValue-floor+1))
						sets = sets[:min(len(sets), share)]
					}
					for _, ts := range sets {
						announcements = append(announcements, announcement{sel: si, modes: modes, targets: ts, steps: xs, xValue: x})
					}
				}
				continue
			}
			// #2598: a target count defined by the X a reveal cost
			// announces. Opened to "up to the largest X on offer" here
			// and held to the payment's own X below; the engine's
			// resolveStepCountsFromX / xCountMismatch is the gate this
			// mirrors, so nothing offered bounces (#544).
			var xCounted []int
			if game.RevealCardsCountFromX(ab.Cost.RevealCards) {
				if xCounted = stepsCountedByX(steps); len(xCounted) > 0 {
					steps = openRevealCountedSteps(steps, xCounted, revealMaxX)
				}
			}
			// #5602: a count defined by the counters the cost removes,
			// opened to the most any payment removes and held to each
			// payment's own total below (the engine's
			// resolveStepCountsFromCounters).
			var byCounters []int
			if byCounters = stepsCountedByCountersRemoved(steps); len(byCounters) > 0 {
				most := 0
				for _, cc := range counterChoices {
					most = max(most, cc.total)
				}
				steps = openCountersCountedSteps(steps, byCounters, most)
			}
			sets := e.legalStepSets(abilitySrc, steps, budget)
			for _, ts := range sets {
				announcements = append(announcements, announcement{sel: si, modes: modes, targets: ts, steps: steps, xValue: -1, xCounted: xCounted, byCounters: byCounters})
			}
		}
		if len(announcements) == 0 {
			continue
		}
		// #2681, ADR 0065 §6: the budget below is spent MODES-outermost,
		// so the announcements are taken round-robin across the mode
		// selections: every selection's first target set before any
		// selection's second.
		if len(modeSets) > 1 {
			rank := make([]int, len(announcements))
			seen := make([]int, len(modeSets))
			for i, ann := range announcements {
				rank[i] = seen[ann.sel]
				seen[ann.sel]++
			}
			idx := make([]int, len(announcements))
			for i := range idx {
				idx[i] = i
			}
			sort.SliceStable(idx, func(a, b int) bool {
				ia, ib := idx[a], idx[b]
				if rank[ia] != rank[ib] {
					return rank[ia] < rank[ib]
				}
				return announcements[ia].sel < announcements[ib].sel
			})
			ordered := make([]announcement, len(announcements))
			for i, j := range idx {
				ordered[i] = announcements[j]
			}
			announcements = ordered
		}
		// #74: the life and loyalty components ride the Move
		// rather than the params, because the params are the
		// action payload and the dispatcher reads neither — it
		// reads them off the ability. Without this a policy
		// cannot tell "Pay 7 life: Draw seven cards" from a
		// free ability and activates itself to death.
		for _, ann := range announcements {
			targets := ann.targets
			pay := basePay
			if perTarget {
				// #1296: priced with THIS announcement's targets, the
				// ones ActivateCatalogAbility will price with. An
				// unaffordable set is skipped before any budget is
				// spent on it, so a Dragonfire Blade the seat can pay
				// for on its two-colour commander is not hidden
				// behind the colourless creature it cannot.
				var ok bool
				if pay, ok = e.abilityManaPayment(source, zone, ab, targets); !ok {
					continue
				}
			}
			abilityMana, abilityExcluded := pay.mana, pay.excluded
			phyrexianLife, waterbendIDs := pay.phyrexianLife, pay.waterbendIDs
			for _, revealIDs := range revealSets {
				for _, pair := range sacrificeDiscardPairs(sacrificeSets, discardSets, discardIDs) {
					sacs, discardIDs := pair.sacs, pair.discards
					// #1213: "Sacrifice X Treasures" announces its count
					// as X (CR 602.2b), so the move's x_value IS the
					// payment it carries. Register refuses a cost that
					// also puts {X} in its mana component, so there is
					// never a second claimant on this number.
					//
					// #1723: `ann.xValue >= 0` only for an ability whose
					// mana cost has {X} (the ladder above requires
					// ab.Cost.XSlots() > 0), and effects.Register already
					// refuses {X} in the mana cost alongside
					// SacrificeCountFromX (#1213) — one announced X
					// cannot pay both. So the two conditions below can
					// never both hold for the same ability, and reading
					// one after the other here is never a clobber.
					xValue := pay.xValue
					if ann.xValue >= 0 {
						xValue = ann.xValue
					}
					if game.SacrificeCountFromX(ab.Cost.SacrificeOther) {
						xValue = len(sacs)
					}
					// #2527: and "Discard X cards" announces its count the
					// same way. Register refuses it beside either of the
					// other two claimants.
					if game.DiscardCountFromX(ab.Cost.DiscardCards) {
						xValue = len(discardIDs)
					}
					// #2598: and "Reveal X cards" announces its count the same
					// way. A target count defined by that X must agree with it.
					if game.RevealCardsCountFromX(ab.Cost.RevealCards) {
						xValue = len(revealIDs)
						if len(ann.xCounted) > 0 && !xCountedTargetsFit(ann.steps, ann.xCounted, targets, xValue) {
							continue
						}
					}
					// #2190: and "Discard a card with mana value X" announces
					// the discarded card's mana value.
					if game.DiscardManaValueX(ab.Cost.DiscardCards) && len(discardIDs) == 1 {
						if dc, ok := g.LookupCardForEffect(discardIDs[0]); ok {
							xValue, _ = dc.ParsedManaValue()
						}
					}
					// #5458 (S82): and "Exile an artifact card with mana value
					// X from your graveyard" (Osgir) announces the exiled
					// card's mana value.
					if mv, ok := g.ExileManaValueXForEffect(e.seat, ab.Cost.ExileCards, exileIDs); ok {
						xValue = mv
					}
					// "Sacrifice a creature with mana value X" (Sidisi): the
					// announced X is the sacrificed permanent's mana value.
					if game.SacrificeManaValueX(ab.Cost.SacrificeOther) && len(sacs) == 1 {
						if sc, ok := g.LookupCardForEffect(sacs[0]); ok {
							if mv, known := g.ManaValueForEffect(sc); known {
								xValue = mv
							}
						}
					}
					// #1242: the engine's auto-tap will not spend what this
					// payment names (AbilityAutoTapExclusions), so the
					// affordability answered above — with nothing named —
					// has to hold with these named too. An Eldrazi Spawn
					// that is both the sacrifice and the mana is a move the
					// engine refuses; offering it is #544.
					if chargesMana && (len(sacs) > 0 || len(discardIDs) > 0 || len(exileIDs) > 0 || len(topIDs) > 0) &&
						!e.payableExcluding(abilityMana, xValue, phyrexianLife, e.abilitySpend(source),
							game.WithAutoTapExclusions(abilityExcluded, sacs, discardIDs, exileIDs, topIDs)) {
						continue
					}
					for _, moved := range permanentCostPairs(returnSets, permanentSets, sacs, source.InstanceID, ab.Cost) {
						rets, perms := moved.returned, moved.exiled
						for _, tr := range tapsAtRungs(tapSets, loyaltyXRungs(ab.Cost, ann.xValue, loyaltyFloor, loyaltyCeiling)) {
							taps := tr.taps
							tapXValue := xValue
							// #5401: "with total mana value X" announces the
							// exiled artifacts' total as X.
							if game.ExileTotalManaValueX(ab.Cost.ExilePermanents) {
								if total, ok := g.ExileTotalManaValueForEffect(e.seat, ab.Cost.ExilePermanents, perms); ok {
									tapXValue = total
								}
							}
							if game.TapOthersCountFromX(ab.Cost.TapOthers) {
								tapXValue = len(taps)
							}
							// #1944: a −X loyalty cost's X, one move per
							// value the loyalty pays.
							if tr.rung >= 0 {
								tapXValue = tr.rung
							}
							// #759: the same #1242 rule for the tapped
							// permanents — the auto-tapper will not spend a
							// creature the payment has already named, so a
							// mana creature that is both the tap and the mana
							// is a move the engine refuses. #1600: and for the
							// exiled permanents (ActivationAutoTapExclusions).
							if chargesMana && (len(taps) > 0 || len(perms) > 0) &&
								!e.payableExcluding(abilityMana, tapXValue, phyrexianLife, e.abilitySpend(source),
									game.WithAutoTapExclusions(abilityExcluded, sacs, discardIDs, exileIDs, topIDs, taps, perms)) {
								continue
							}
							// #1563: the division this activation announces
							// under its X — none refused by the gate (#544).
							dist, ok := game.EvenDistribution(ann.steps, targets, tapXValue)
							if !ok {
								continue
							}
							dist = lethalFirstDistribution(e.g, e.seat, targets, dist)
							ccs := counterChoices
							if game.CounterCountIsX(ab.Cost.RemoveCounters) {
								// #6085: the counters removed are the
								// announced X, so the two are chosen together.
								ccs, tapXValue = counterChoicesAtX(counterChoices, tapXValue, counterCountIsXFloor(source, ab.Cost))
							}
							for _, cc := range ccs {
								if budget <= 0 {
									// ADR 0122 §6.2: a payment the budget
									// never built.
									e.budgetSpent()
									break
								}
								// ADR 0109 §9: the bound this payment sets —
								// the counters it removes, or the X its
								// sacrifice or tap count announces. A pair
								// the engine would refuse is never offered
								// (#544), and costs no budget.
								if len(ann.byCounters) > 0 && !countersCountedTargetsFit(ann.steps, ann.byCounters, targets, cc.total) {
									continue
								}
								if ann.bounded && !g.TargetsWithinBoundForEffect(ann.steps, targets,
									game.AnnouncedBound{X: tapXValue, CountersRemoved: cc.total}) {
									continue
								}
								// #5401: a larger exile than these targets
								// need is never offered.
								if ann.bounded && exileTotalDominated(g, ann.steps, targets, exileTotals, tapXValue, cc.total) {
									continue
								}
								budget--
								label := abilityMoveLabel(g, source, e.seat, ab.Label)
								if tapXValue > 0 {
									label += fmt.Sprintf(" for X=%d", tapXValue)
								}
								if phyrexianLife > 0 {
									label += phyrexianLifeLabel(phyrexianLife)
								}
								if len(waterbendIDs) > 0 {
									label += fmt.Sprintf(" waterbending with %d", len(waterbendIDs))
								}
								label += sacrificeLabel(g, sacs)
								// #4566: a discard branch names its card, as
								// the sacrifice branch's label already does.
								if costBranch != nil {
									label += discardLabel(g, discardIDs)
								}
								label += returnLabel(g, rets)
								label += exileLabel(g, perms)
								if game.TapOthersUntaps(ab.Cost.TapOthers) {
									label += untapLabel(g, taps)
								} else {
									label += tapLabel(g, taps)
								}
								label += randomDiscardLabel(ab.Cost)
								handN := e.handDiscardCount(ab.Cost.DiscardCards, source.InstanceID)
								label += handDiscardLabel(ab.Cost.DiscardCards, handN)
								label += cc.label(g)
								label += modesLabel(ab.Modes, ann.modes)
								label += targetLabel(g, targets, e.seat)
								label += unattachLabel(g, unattach)
								label += blightLabel(g, blight)
								// #74: the life on the Move is what the
								// controller pays at announce, so the
								// Phyrexian half counts — a policy that saw
								// only the printed component would read a
								// four-life activation as free. #1594: and
								// the computed component is `life`, the
								// amount the engine will charge.
								// "Pay X life" (Krumar Initiate): the announced X is
								// part of the price the engine will charge.
								lifeAtX := life
								if ab.Cost.LifeX && tapXValue > 0 {
									lifeAtX += tapXValue
								}
								cost := withPhyrexianLife(moveCost(lifeAtX, ab.Cost.LoyaltyDelta(tapXValue)), phyrexianLife)
								// ADR 0129 §7: the energy this move removes.
								cost = withEnergy(cost, game.AbilityEnergyCost(ab.Cost, tapXValue))
								// ADR 0130 §4: and whether it exerts its source.
								cost = withExert(cost, ab.Cost.Exert)
								for _, price := range cc.prices() {
									cost = withCounterPrice(cost, price)
								}
								// #1600: the hand a "Discard your hand"
								// cost throws away, which the params cannot
								// name.
								cost = withHandDiscard(cost, handN)
								// #3250: and "Reveal your hand", which names no card.
								cost = withRevealHand(cost, ab.Cost.RevealHand)
								// #3870: and the cards a "Mill N cards" cost
								// takes off the library, which it names none of.
								cost = withMill(cost, ab.Cost.Mill)
								// #3966: and the top cards an "Exile the top N
								// cards of your library" cost takes, likewise.
								cost = withLibraryExile(cost, ab.Cost.ExileFromLibraryTop)
								// #4684: and the -1/-1 counters a blight cost
								// puts on the creature this row names.
								cost = withBlight(cost, blight, ab.Cost.Blight)
								if ab.Cost.RevealHand {
									label += " revealing your hand"
								}
								// ADR 0122 §6.2: an open X, where nothing else in
								// the move is fixed by it — no X-bound or
								// X-counted target, no count of sacrificed or
								// tapped permanents, no waterbend taps, no
								// division.
								var xv *MoveValue
								if (ab.Cost.XSlots() > 0 || ab.Cost.EnergyX || ab.Cost.LifeX || playerCounterX(ab.Cost)) && ann.xValue < 0 && !ann.bounded && dist == nil &&
									len(waterbendIDs) == 0 && !game.SacrificeCountFromX(ab.Cost.SacrificeOther) &&
									!game.TapOthersCountFromX(ab.Cost.TapOthers) && !game.DiscardCountFromX(ab.Cost.DiscardCards) &&
									!game.CounterCountIsX(ab.Cost.RemoveCounters) {
									xv = openX(enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX()), tapXValue)
								}
								// ADR 0142: the row's declared answers, by tier
								// (an undeclared row interacts).
								interacts, combat := untargetedFlags(g, e.seat, source, zone, ab, targets)
								targetsStack := targetsStackObject(g, targets)
								// S82 GAP12: a keyword division is announced
								// with the targets; a target set the
								// sacrificed creature cannot share among
								// (more targets than keyword abilities) is no
								// move.
								var keywordDivision map[string]string
								if ab.DividesSacrificedKeywords {
									if len(sacs) != 1 {
										continue
									}
									div, ok := g.SuggestKeywordDivisionLocked(sacs[0], targets)
									if !ok {
										continue
									}
									for k, id := range div {
										if keywordDivision == nil {
											keywordDivision = make(map[string]string, len(div))
										}
										keywordDivision[k] = id.String()
									}
								}
								move := Move{
									Type:   TypeActivateAbility,
									Player: e.seat,
									Kind:   KindActivate,
									Label:  label,
									Source: source.InstanceID,
									Cost:   cost,
									Value:  xv,
									// See the same note on the cast emitter:
									// a modal ability's stack-targeting mode
									// is flagged on its own.
									TargetsStack: targetsStack,
									HasTargets:   hasTargets(targets),
									Interacts:    interacts,
									// #2871: a combat ability, counted only in combat.
									CombatInteracts:    combat.any,
									CombatDefenderOnly: combat.defenderOnly,
									// #4734: whether the row's declared answers
									// match the window, a targeted row's included.
									// #6523: and a move aimed at the seat's own
									// trigger on top of the stack answers it.
									// #6941: and a ninjutsu row matches while
									// the seat has an unblocked attacker.
									// #7077: and a pump that raises only
									// power matches only where power counts
									// (#7194: for firebreathing, where its
									// own creature fights).
									// #7109: and "can't be blocked" only
									// while its creature attacks, before blocks.
									// #7132: and a move with no verdict that
									// targets a creature in the seat's fight,
									// once blockers are declared.
									// #7457: and a damage-only row at a player
									// or a creature outside the fight waits,
									// in the seat's own declare blockers.
									// #7391: and "target creature can't be
									// blocked" only at the seat's attacker,
									// before blocks.
									// #7416: and a redirect (Spellskite) only
									// when it moves an opponent's item off
									// the seat or something of the seat's.
									// #7467: and not when its every target
									// is the seat's own spell or ability,
									// under an opponent's item.
									// #7543: and an activation from an
									// over-size hand at the seat's own empty
									// end step that discards or exiles its
									// own card (cycling, channel).
									// #7542: and an untargeted {T} row that would
									// be lost at the end step before the seat's turn.
									// #7758: a {T} row whose every target is a
									// player follows the same rule.
									// #7751, #7759: and an untargeted loyalty
									// ability not yet used this turn, at an
									// opponent's empty end step.
									// #7991: and false with no verdict in the
									// seat's own declare attackers step with
									// nothing attacking.
									// #8258: and a row that only taps a creature,
									// only while the tap can keep it from
									// attacking or blocking.
									// #7906: and false when every target is an
									// opponent's item under their harmless
									// items.
									// #7787, #7805: and false for a counter
									// whose every target can't be countered or
									// is the target of the seat's own counter,
									// unless its payment is an answer.
									AnswersNow: e.answerWindow().buriedTargetVerdict(targets, e.answerWindow().ownDeclareIdleVerdict(e.lastTapVerdict(source, zone, ab, targets, phyrexianLife > 0, tapXValue, e.loyaltyEndStepVerdict(source, zone, ab, targets,
										e.tapCreatureVerdict(ab.Purpose, targets, selfSacrificed(source, zone, ab.Cost.SacrificeSelf), e.answerWindow().ownTriggerVerdict(targets, ab.Purpose.Targets, true,
											e.answerWindow().ownStackOnlyVerdict(targets, ab.Purpose.Targets,
												e.answerWindow().handSizeActivationVerdict(source, zone, ab.Cost,
													e.answerWindow().ninjutsuVerdict(ab.Ninjutsu,
														e.answerWindow().outsideDamageVerdict(ab.Purpose, source, len(sacs) > 0,
															e.answerWindow().combatTargetVerdict(targets, ab.Purpose.Targets, pickedUnder{ab.Targets, ab.Modes, ann.modes}, ab.Purpose.Answers.Has(game.AnswerRemove),
																e.answerWindow().targetedEvasionVerdict(ab.Purpose, targets, ab.Cost.SacrificeSelf || len(sacs) > 0,
																	e.answerWindow().redirectVerdict(g, targets, ab.Purpose.Targets,
																		e.answerWindow().playerTapVerdict(ab, targets, selfSacrificed(source, zone, ab.Cost.SacrificeSelf),
																			e.emptyBlockerVerdict(source, ab.Purpose, e.counterActivationVerdict(source, zone, ab, targets, taps, cc,
																				e.answerWindow().removeTargetVerdict(targets, ab.Purpose.Answers, targetsStack, e.answerWindow().activationVerdict(ab.Purpose, targetsStack, source, e.rowPrinter(source),
																					selfSacrificed(source, zone, ab.Cost.SacrificeSelf),
																					// #7925: a payment that gives up none of
																					// the targeted permanents answers no
																					// target-only sac_outlet.
																					// #10095: removeTargetVerdict, a removal
																					// aimed at a contested permanent.
																					sacs, rets, perms, selfPayment(source, ab.Cost.SacrificeSelf && zone == game.ZoneBattlefield))),
																				sacs, rets, perms)))))))))))))))),
									Params: mustJSON(activateParams{
										SourceCardID:      source.InstanceID.String(),
										AbilityIndex:      wireIndex,
										Ref:               wireRef,
										Targets:           wireTargets(targets),
										Modes:             ann.modes,
										SacrificeIDs:      idStrings(sacs),
										CrewIDs:           idStrings(crewIDs),
										CounterSourceIDs:  cc.wireIDs(),
										CounterCounts:     cc.wireCounts(),
										CounterKind:       cc.wireKind(),
										CounterKinds:      cc.wireKinds(),
										DiscardIDs:        idStrings(discardIDs),
										RevealIDs:         idStrings(revealIDs),
										ExileIDs:          idStrings(exileIDs),
										TopIDs:            idStrings(topIDs),
										ReturnIDs:         idStrings(rets),
										ExilePermanentIDs: idStrings(perms),
										UnattachIDs:       idStrings(unattach),
										KeywordDivision:   keywordDivision,
										BlightIDs:         idStrings(blight),
										WaterbendIDs:      idStrings(waterbendIDs),
										TapIDs:            idStrings(taps),
										XValue:            tapXValue,
										Distribution:      distributionWire(dist),
										PhyrexianLife:     phyrexianLife,
										CostBranch:        costBranch,
										Strict:            true,
										AutoTap:           true,
									}),
								}
								e.add(move)
								// #8753: and at the other X values the policy names.
								budget = e.offerHandRowXs(source, zone, ab, pay, move, tapXValue, budget)
								// #8946: more announcements of an energy-paid X (activation_x_offer.go).
								e.offerActivationX(move, ab.Cost)
							}
						}
					}
				}
			}
		}
	}
}

// pinXCountedSteps pins every X-counted clause of `steps` to the count an
// announced X defines (#6760): exactly X targets (times the clause's
// factor), or up to that many for an "up to X" clause. It is the
// engine's resolveStepCountsFromX, applied before the targets are chosen.
func pinXCountedSteps(steps []game.AnnouncedClause, x int) {
	for _, i := range stepsCountedByX(steps) {
		c := &steps[i].Clause
		n := x * game.XFactorOf(c)
		c.Min, c.Max = n, n
		if c.UpToX {
			c.Min = 0
		}
		c.CountFromX = false
	}
}

// openRevealCountedSteps returns a copy of `steps` with every
// X-counted clause opened to its ceiling (#2598): at most `bound`
// targets, none required when the clause is "up to X". The announced
// X is not known yet — it is the number of cards a payment reveals —
// so each (payment, targets) pair is judged afterwards by
// xCountedTargetsFit. Zero targets stays on offer for an "up to X"
// clause, which is the X = 0 case resolveStepCountsFromX allows.
func openRevealCountedSteps(steps []game.AnnouncedClause, idx []int, bound int) []game.AnnouncedClause {
	out := append([]game.AnnouncedClause(nil), steps...)
	for _, i := range idx {
		c := &out[i].Clause
		c.CountFromX = false
		if c.UpToX {
			c.Min = 0
		} else {
			c.Min = 1
		}
		c.Max = max(bound, 1)
	}
	return out
}

// xCountedTargetsFit reports whether a target set answers every
// X-counted step with the payment's own X: exactly X, or at most X for
// an "up to X" clause (the engine's xCountMismatch, one place over).
func xCountedTargetsFit(steps []game.AnnouncedClause, idx []int, targets []game.TargetRef, x int) bool {
	for _, i := range idx {
		n := 0
		for _, t := range targets {
			if t.Kind == game.TargetSelf || t.Kind == game.TargetNone {
				continue
			}
			if t.Mode == steps[i].Mode && t.Slot == steps[i].Slot {
				n++
			}
		}
		if steps[i].Clause.UpToX {
			if n > x {
				return false
			}
		} else if n != x {
			return false
		}
	}
	return true
}

// abilityMoveLabel is the head of an activate move's label: the
// source's name and the ability's text. For a permanent the seat does
// not control — an "Any player may activate" row on somebody else's
// permanent (ADR 0106 §1 decision 8) — it names that controller too,
// "Xantcha, Sleeper Agent (controlled by Alice): …", so a model tier
// reading the list knows whose permanent it is reaching across to.
func abilityMoveLabel(g *game.Game, source *game.Card, seat uuid.UUID, abilityLabel string) string {
	if source.Controller == seat || source.Controller == uuid.Nil {
		return source.Name + ": " + abilityLabel
	}
	who := "another player"
	if p := g.PlayerByIDForEffect(source.Controller); p != nil && p.Name != "" {
		who = p.Name
	}
	return source.Name + " (controlled by " + who + "): " + abilityLabel
}

// abilityManaPayment is the solved mana half of one activation: the
// priced mana component, the auto-tap exclusions, and the announcement's
// X, Phyrexian life and waterbend taps. The zero value is the answer
// for an ability with no mana component.
type abilityManaPayment struct {
	// mana and excluded are kept for the per-payment affordability
	// check in the expansion (#1242).
	mana     game.ParsedCost
	excluded map[uuid.UUID]bool
	xValue   int
	// phyrexianLife is how many Phyrexian symbols are paid with life.
	phyrexianLife int
	// waterbendIDs are the permanents a waterbend cost taps (#1310).
	waterbendIDs []uuid.UUID
}

// abilityManaPayment solves the mana half of activating `ab` from
// `source` with `targets` announced, or reports false when the seat
// cannot pay it. Split out of abilityMovesForSource by #1296 so the
// same solve runs once up front, or once per target set when the price
// reads the targets (game.AbilityPriceReadsTargetsForEffect). Nil
// targets is the up-front price.
func (e *enumerator) abilityManaPayment(source *game.Card, zone game.ZoneKind, ab game.ActivatedAbilityShape, targets []game.TargetRef) (abilityManaPayment, bool) {
	// #1184: the PRICED cost, not the printed one — the same function
	// ActivateCatalogAbility pays through, so a Boom Scholar's "{2}
	// less to activate" is visible to the policy as an activation it
	// can now afford rather than one it is never offered. #544's rule
	// with the sign the other way round: an enumerator that priced at
	// the printed cost would silently hide legal moves. #1296: with the
	// announcement's targets, for the same reason.
	cost, err := e.g.AbilityManaCostForTargetsForEffect(e.seat, *source, zone, ab, targets)
	if err != nil {
		return abilityManaPayment{}, false
	}
	// #352: an activated ability's mana is paid under an activation
	// context keyed on the SOURCE permanent, mirroring
	// payAbilityManaCostLocked. So is the exclusion: a {T} ability
	// cannot tap its own source for mana, and an enumerator that
	// thought it could would offer activations the engine refuses.
	//
	// #1242: through the engine's own list, which also excludes the
	// source when the cost SACRIFICES it — a sacrifice-only mana source
	// is plannable now, so the planner must not crack the permanent the
	// ability is about to sacrifice anyway. The per-payment half (the
	// permanents and cards the move names) is checked by the caller,
	// once those payments are chosen.
	excluded := game.AbilityAutoTapExclusions(source.InstanceID, ab.Cost, nil, nil, nil, nil)
	pay := abilityManaPayment{mana: cost, excluded: excluded}
	floor := enumeratedXFloor(game.CatalogAbilityKey(*source), ab.Cost.FloorX())
	// #917, CR 107.4f: the announcement has TWO numbers when the cost
	// prints a Phyrexian symbol — the X and how many symbols are paid
	// with 2 life each — and they are solved together, because
	// striking a symbol changes what X the pool can afford.
	if !ab.Cost.Waterbend.Empty() {
		// #1310, CR 701.67a: a waterbend cost may be paid partly by
		// tapping artifacts and creatures, so the affordability
		// question is the pair (X, taps) rather than X alone — see
		// waterbend.go. The move carries the taps, and every later
		// affordability re-check reads the REDUCED cost with the taps
		// excluded, the two things the engine will charge.
		x, taps, ok := e.waterbendAbilityPayment(source, ab, cost, floor, excluded)
		if !ok {
			return abilityManaPayment{}, false
		}
		pay.xValue, pay.waterbendIDs = x, taps
		pay.mana = game.WaterbendReduced(cost, x, len(taps))
		pay.excluded = game.WithAutoTapExclusions(excluded, taps)
		return pay, true
	}
	// #1594: the life held back from the Phyrexian strike is the
	// COMPUTED component, the amount the engine charges beside it. The
	// caller already refused an unpriceable one, so ok is not re-read.
	reserved, _ := e.g.AbilityLifeCostLocked(e.seat, source.InstanceID, ab.Cost)
	// #9906: and the printed energy, which the auto-tap keeps away from an
	// energy-paying mana source, as payAbilityManaCostNoteLocked plans it.
	x, life, ok := e.affordablePayment(cost, e.abilitySpend(source).WithEnergyOwed(ab.Cost.Energy), floor, reserved, excluded)
	if !ok {
		return abilityManaPayment{}, false
	}
	pay.xValue, pay.phyrexianLife = x, life
	return pay, true
}

// maxEnumeratedVariableCounts caps how many different COUNTS the
// enumerator offers for one variable-count cost — "Sacrifice one or
// more artifacts" (Radiant Lotus), "Sacrifice X Treasures" (Grim
// Hireling), or "Tap X untapped Foods" (Apothecary White). Not a
// rule; a policy, documented in docs/bot.md beside
// maxEnumeratedCostPayments and maxEnumeratedRepeats.
//
// THREE, and the reason is maxEnumeratedCostPayments' corollary
// (ADR 0033 §1) rather than squeamishness about combinatorics: a
// variable in a COST must not become an arity of the target/mode cross
// product. An open count over a ten-artifact board is ten counts, each
// of them the same ability with the same target at a different size,
// and a budget spent ten ways here would never reach a second target.
//
// The counts offered are the SMALLEST ones: the floor, and the next
// two above it. Small is the conservative direction for a cost — it
// spends the least board — and the permanents inside each payment are
// already the cheapest the seat's own policy can name
// (cheapestFuelFirst), so payment number one is the best answer the
// policy has and the next two are that answer paying more.
const maxEnumeratedVariableCounts = 3

// variableSacrificePayments turns a VARIABLE sacrifice clause's
// candidate pool into the payments the enumerator offers (#1213).
//
// One payment per COUNT, from the clause's floor upward, capped at
// maxEnumeratedVariableCounts and at what the board can actually pay.
// Each payment is a prefix of one order: the seat's own fuel price
// first (cheapestFuelFirst — what is this permanent worth to KEEP),
// then game.SacrificePaymentOrderForEffect's policy-neutral tie-break
// (tokens, then lower mana value, then the source last). So the counts
// nest, and a bot asked to sacrifice three eats the same two it would
// have eaten to sacrifice two.
//
// The floor is at least ONE even for "Sacrifice X", whose printed
// floor is zero: an announcement of X=0 sacrifices nothing and does
// nothing, which is #810's "a move whose whole effect is X is not
// worth offering at X=0" one component over.
//
// Nil when the board cannot reach the floor, so the ability is not
// offered at all (#544).
func (e *enumerator) variableSacrificePayments(pool []uuid.UUID, spec *game.TargetSpec, sourceID uuid.UUID) [][]uuid.UUID {
	lo, _ := game.SacrificeCostBounds(spec, 0)
	if lo < 1 {
		lo = 1
	}
	if len(pool) < lo {
		return nil
	}
	ordered := e.g.SacrificePaymentOrderForEffect(e.cheapestFuelFirst(pool), sourceID)
	// The engine validates the count with the same predicate, so a
	// payment offered here is one the announce path accepts. For a
	// CountFromX clause the announced X IS the count, which is why both
	// arguments are n.
	return e.variableCountPayments(ordered, lo, func(n int) bool { return game.SacrificeCountLegal(spec, n, n) })
}

// variableDiscardPayments turns a "Discard X cards" clause's candidate
// hand cards into the payments the enumerator offers (#2527): the
// cheapest `lo`, `lo+1`, … cards (cheapestFuelFirst, the seat's own
// opinion of what it misses least), at most maxEnumeratedVariableCounts
// of them. `lo` is the announcement floor (enumeratedXFloor): zero would
// be a legal payment, but for a card whose whole effect is X it is the
// repeatable no-op #810 keeps off the list. Nil when the hand cannot
// reach the floor, so the ability is not offered at all (#544).
func (e *enumerator) variableDiscardPayments(pool []uuid.UUID, lo int) [][]uuid.UUID {
	if len(pool) < lo {
		return nil
	}
	return e.variableCountPayments(e.cheapestDiscardCostFirst(pool), lo, func(int) bool { return true })
}

// manaValueDiscardPayments turns a "Discard a card with mana value X"
// clause's candidate hand cards into the payments the enumerator
// offers (#2190): one single-card payment per DISTINCT mana value, the
// card the seat would miss least (cheapestFuelFirst) standing for its
// value, because two cards of one value announce the same X and admit
// the same targets. The values are in the order the fuel ranking first
// reaches them. A card whose cost cannot be read has no value to
// announce and is skipped. Nil when none can pay, so the ability is
// not offered at all (#544).
func (e *enumerator) manaValueDiscardPayments(pool []uuid.UUID) [][]uuid.UUID {
	seen := map[int]bool{}
	var out [][]uuid.UUID
	for _, id := range e.cheapestDiscardCostFirst(pool) {
		c, ok := e.g.LookupCardForEffect(id)
		if !ok {
			continue
		}
		mv, ok := c.ParsedManaValue()
		if !ok || seen[mv] {
			continue
		}
		seen[mv] = true
		out = append(out, []uuid.UUID{id})
	}
	return out
}

// sacrificePair is one (sacrifice payment, discard payment) the
// activated-ability emitter prices, so the two variable-count ladders
// ("Sacrifice X", "Discard X") share one loop without nesting a second
// one around the emitter.
type sacrificePair struct{ sacs, discards []uuid.UUID }

// sacrificeDiscardPairs crosses the sacrifice payments with the
// discard ladder. A non-variable discard clause has the one entry
// `fixed` (possibly nil), so every ability but "Discard X cards" gets
// exactly the pairs the sacrifice loop used to walk.
func sacrificeDiscardPairs(sacrificeSets, discardSets [][]uuid.UUID, fixed []uuid.UUID) []sacrificePair {
	out := make([]sacrificePair, 0, len(sacrificeSets))
	for _, sacs := range sacrificeSets {
		for _, ds := range discardSets {
			if ds == nil {
				ds = fixed
			}
			out = append(out, sacrificePair{sacs: sacs, discards: ds})
		}
	}
	return out
}

// variableCountPayments is the ladder both variable-count costs offer:
// a prefix of `ordered` for each count from lo up, while `legal` admits
// it, at most maxEnumeratedVariableCounts of them. ADR 0122 §6.2: the
// counts past the cap that `legal` still admits are filed as the cut,
// exactly — each is a count the validator accepts.
func (e *enumerator) variableCountPayments(ordered []uuid.UUID, lo int, legal func(n int) bool) [][]uuid.UUID {
	counts := e.capOr(maxEnumeratedVariableCounts)
	var out [][]uuid.UUID
	n := lo
	for ; n <= len(ordered) && len(out) < counts; n++ {
		if !legal(n) {
			return out
		}
		out = append(out, ordered[:n])
	}
	left := 0
	for ; e.report && n <= len(ordered) && legal(n); n++ {
		left++
	}
	if left > 0 {
		e.noteCut(CapVariableCounts, left, false)
	}
	return out
}

// returnPayments turns a return-to-hand clause's candidate pool into
// the payments the enumerator offers (#1213) — one move per candidate
// for the one-permanent clause every printed card has, and the first
// Count of the order for a hypothetical larger one.
//
// The order is cheapestFuelFirst then SacrificePaymentOrderForEffect,
// the same two-stage order the sacrifice payments use, because the
// question is the same one: which permanent does this seat miss least.
// A capped budget therefore returns the token before the bomb.
//
// Nil when the pool cannot reach the clause's count, so the ability is
// not offered at all (#544) — which is CR 118.3 read through the
// enumerator.
func (e *enumerator) returnPayments(pool []uuid.UUID, rc *game.ReturnToHandCost, sourceID uuid.UUID) [][]uuid.UUID {
	if rc.Empty() || len(pool) < rc.Count {
		return nil
	}
	ordered := e.g.SacrificePaymentOrderForEffect(e.cheapestFuelFirst(pool), sourceID)
	if rc.Count > 1 {
		return [][]uuid.UUID{ordered[:rc.Count]}
	}
	return e.combos(ordered, 1, 1, e.opts.MaxExpansionPerSource, CapPerSource)
}

// exilePermanentPayments is returnPayments one destination over
// (#1600): one move per candidate for the one-permanent clause every
// printed card has ("Exile a creature you control"), cheapest to keep
// first, and the first Count of that order for a larger one. Nil when
// the pool cannot reach the count, so the ability is not offered (#544).
//
// ADR 0137's amendment (#2709), craft's variants:
//
//   - "Two that share a card type": one payment per card type enough
//     candidates share, the cheapest Count of each, because the type
//     the pair shares is what Apex Observatory may later name.
//   - "A Dinosaur, a Merfolk, a Pirate, and a Vampire": the one
//     matching game.ExilePermanentsPaymentForEffect finds, a changeling
//     kept for the entry nothing else fills.
//   - "One or more" / "four or more": the floor (one move per candidate
//     at a floor of one, as above), then every graveyard material on
//     offer when that is more than the floor — cheap fuel that grows a
//     Wretched Bonemass or a Sunbird Effigy — then everything on offer.
//     Two or three counts, never every subset: ADR 0100 §6's
//     discipline for a variable sacrifice.
func (e *enumerator) exilePermanentPayments(pool []uuid.UUID, ec *game.ExilePermanentsCost, sourceID uuid.UUID) [][]uuid.UUID {
	if ec.Empty() || len(pool) < ec.Count {
		return nil
	}
	ordered := e.g.SacrificePaymentOrderForEffect(e.cheapestFuelFirst(pool), sourceID)
	switch {
	case game.ExileTotalManaValueX(ec):
		// #5401: "with total mana value X" announces the payment's total
		// as X, so which artifacts are exiled decides which targets are
		// legal: one payment per total the candidates reach, the
		// cheapest to keep standing for it, as Kozilek's discard offers
		// one per mana value (manaValueDiscardPayments).
		// Every total is offered: the emitter keeps a (payment, target)
		// pair only when no smaller total admits the same target
		// (exileTotalDominated), so each target is paired with the
		// cheapest payment that reaches it.
		return e.g.ExileTotalManaValuePaymentsForEffect(e.seat, ec, ordered, 0)
	case ec.ShareCardType:
		var out [][]uuid.UUID
		seen := map[string]bool{}
		for _, grp := range e.g.ExileSharedTypeGroupsForEffect(e.seat, ec, ordered) {
			pick := grp.Candidates[:ec.Count]
			key := fmt.Sprint(pick)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, pick)
		}
		return out
	case len(ec.EachSubtype) > 0:
		if pick := e.g.ExilePermanentsPaymentForEffect(e.seat, sourceID, ec, ordered); pick != nil {
			return [][]uuid.UUID{pick}
		}
		return nil
	}
	var out [][]uuid.UUID
	if ec.Count > 1 {
		out = [][]uuid.UUID{ordered[:ec.Count]}
	} else {
		out = e.combos(ordered, 1, 1, e.opts.MaxExpansionPerSource, CapPerSource)
	}
	if !ec.OrMore {
		return out
	}
	var graveyard []uuid.UUID
	for _, id := range ordered {
		if !e.onBattlefield(id) {
			graveyard = append(graveyard, id)
		}
	}
	if len(graveyard) > ec.Count {
		out = append(out, graveyard)
	}
	if len(ordered) > ec.Count && len(ordered) > len(graveyard) {
		out = append(out, ordered)
	}
	return out
}

// exileTotalDominated reports whether a "with total mana value X"
// payment announcing `x` (#5401) exiles more than `targets` need: some
// smaller total in `totals` (the payments on offer, ascending) admits
// the same targets, so that cheaper payment is the move and this one is
// not offered. False for every other cost (`totals` is empty).
func exileTotalDominated(g *game.Game, steps []game.AnnouncedClause, targets []game.TargetRef, totals []int, x, countersRemoved int) bool {
	best := -1
	for _, t := range totals {
		if t < x && t > best {
			best = t
		}
	}
	return best >= 0 && g.TargetsWithinBoundForEffect(steps, targets, game.AnnouncedBound{X: best, CountersRemoved: countersRemoved})
}

// onBattlefield reports whether `id` names a permanent on the
// battlefield.
func (e *enumerator) onBattlefield(id uuid.UUID) bool {
	for i := range e.g.Battlefield.Cards {
		if e.g.Battlefield.Cards[i].InstanceID == id {
			return true
		}
	}
	return false
}

// permanentCostPair is one payment of an ability's permanent-MOVING
// components besides the sacrifice: the permanents a return-to-hand
// clause names and the permanents an exile-a-permanent clause names.
type permanentCostPair struct {
	returned, exiled []uuid.UUID
}

// permanentCostPairs crosses the return payments with the exile
// payments (#1600), dropping every pair the engine refuses
// (validateExilePermanentsCostLocked): an exiled permanent that is also
// returned, also sacrificed, or is the source when the cost already
// sacrifices, exiles or returns it — one permanent pays one component
// (CR 118.3). A return pick that is the source of a return-this cost
// (#2028) is dropped the same way.
// Each list is [nil] when the ability has no such component, so an
// ability with neither yields the one empty pair and the loop it feeds
// runs exactly as it did before.
func permanentCostPairs(returnSets, exileSets [][]uuid.UUID, sacs []uuid.UUID, sourceID uuid.UUID, cost game.AbilityCost) []permanentCostPair {
	spent := make(map[uuid.UUID]bool, len(sacs))
	for _, id := range sacs {
		spent[id] = true
	}
	if cost.SacrificeSelf || cost.ExileSelf || cost.ReturnSelf || cost.BottomSelf {
		spent[sourceID] = true
	}
	var out []permanentCostPair
	for _, rets := range returnSets {
		// #2028: a return-this cost already returns the source, so a
		// "return a permanent you control" pick may not name it again
		// (validateReturnSelfCostLocked).
		if (cost.ReturnSelf || cost.BottomSelf) && overlapsAny(rets, nil, map[uuid.UUID]bool{sourceID: true}) {
			continue
		}
		for _, exs := range exileSets {
			if overlapsAny(exs, rets, spent) {
				continue
			}
			out = append(out, permanentCostPair{returned: rets, exiled: exs})
		}
	}
	return out
}

// overlapsAny reports whether any of `ids` is in `other` or in `spent`.
func overlapsAny(ids, other []uuid.UUID, spent map[uuid.UUID]bool) bool {
	for _, id := range ids {
		if spent[id] {
			return true
		}
		for _, o := range other {
			if o == id {
				return true
			}
		}
	}
	return false
}

// tapOthersPayments turns a TapOthers clause's candidate pool into the
// payments the enumerator offers (#759) — returnPayments one verb
// over: one move per candidate for the one-permanent clause station
// prints, and the first Count of the pool for a larger one (Heritage
// Druid's three Elves), where which three is not a choice the policy
// has any information to make.
//
// The order is the pool's battlefield order, deliberately NOT the
// fuel order the sacrifice and return payments use: tapping does not
// spend the permanent, and which creature is best tapped — the
// biggest, for station — is the POLICY's judgement, made by scoring
// each move, not the enumerator's.
//
// `alsoTapsSource` drops the source for the CR 118.3 rule the engine
// enforces when the same ability also taps it with {T}.
//
// Nil when the pool cannot reach the clause's count, so the ability is
// not offered at all (#544).
func (e *enumerator) tapOthersPayments(pool []uuid.UUID, tc *game.TapOthersCost, sourceID uuid.UUID, alsoTapsSource bool) [][]uuid.UUID {
	if tc.Empty() {
		return nil
	}
	if alsoTapsSource {
		kept := pool[:0:0]
		for _, id := range pool {
			if id != sourceID {
				kept = append(kept, id)
			}
		}
		pool = kept
	}
	if len(pool) < tc.Count {
		return nil
	}
	if tc.Count > 1 {
		return [][]uuid.UUID{pool[:tc.Count]}
	}
	return e.combos(pool, 1, 1, e.opts.MaxExpansionPerSource, CapPerSource)
}

// variableTapOthersPayments offers one nested payment for each of the
// first three useful X values. X=0 is legal but omitted as a no-op,
// matching variableSacrificePayments and enumeratedXFloor. The same
// policy-supplied fuel price orders each nested prefix, so a bounded
// enumeration taps what the seat would miss least.
func (e *enumerator) variableTapOthersPayments(pool []uuid.UUID, tc *game.TapOthersCost, sourceID uuid.UUID, alsoTapsSource bool) [][]uuid.UUID {
	if tc.Empty() || !game.TapOthersCountFromX(tc) {
		return nil
	}
	if alsoTapsSource {
		kept := pool[:0:0]
		for _, id := range pool {
			if id != sourceID {
				kept = append(kept, id)
			}
		}
		pool = kept
	}
	pool = e.g.SacrificePaymentOrderForEffect(e.cheapestFuelFirst(pool), sourceID)
	return e.variableCountPayments(pool, 1, func(n int) bool { return game.TapOthersCountLegal(tc, n, n) })
}

// anyNumberTapOthersPayments is variableTapOthersPayments for a mana
// ability's "Tap X untapped <permanents> you control" (#5447), where X is
// the number tapped: one nested payment for each of the first useful
// counts, cheapest fuel first. Tapping none is legal and omitted, as X=0
// is there: it pays the rest of the cost for no mana.
func (e *enumerator) anyNumberTapOthersPayments(pool []uuid.UUID, sourceID uuid.UUID, alsoTapsSource bool) [][]uuid.UUID {
	if alsoTapsSource {
		kept := pool[:0:0]
		for _, id := range pool {
			if id != sourceID {
				kept = append(kept, id)
			}
		}
		pool = kept
	}
	pool = e.g.SacrificePaymentOrderForEffect(e.cheapestFuelFirst(pool), sourceID)
	return e.variableCountPayments(pool, 1, func(int) bool { return true })
}

// tapLabel is sacrificeLabel one verb over (#759).
func tapLabel(g *game.Game, ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = cardName(g, id)
	}
	return " (tapping " + strings.Join(names, ", ") + ")"
}

// untapLabel is tapLabel for an "Untap N tapped creatures you control"
// cost (#5669).
func untapLabel(g *game.Game, ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = cardName(g, id)
	}
	return " (untapping " + strings.Join(names, ", ") + ")"
}

// sacrificeLabel names what a payment eats, so two moves that differ
// only in which permanent paid read differently in a log or a trace.
// Empty for a payment of nothing.
func sacrificeLabel(g *game.Game, ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = cardName(g, id)
	}
	return " (sacrificing " + strings.Join(names, ", ") + ")"
}

// discardLabel is sacrificeLabel one verb over: the cards a cast's
// additional cost discards.
func discardLabel(g *game.Game, ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = cardName(g, id)
	}
	return " (discarding " + strings.Join(names, ", ") + ")"
}

// exileLabel is sacrificeLabel one verb over (#1600): the permanents
// an "Exile a creature you control" cost names.
func exileLabel(g *game.Game, ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = cardName(g, id)
	}
	return " (exiling " + strings.Join(names, ", ") + ")"
}

// returnLabel is sacrificeLabel one verb over (#1213).
func returnLabel(g *game.Game, ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = cardName(g, id)
	}
	return " (returning " + strings.Join(names, ", ") + ")"
}

// affordablePayment solves an activated ability's mana component for
// the pair CR 602.2b makes the activator announce: the X, and how
// many of the cost's Phyrexian symbols are paid with 2 life each
// (CR 107.4f, #917). Returns false when nothing the activator can
// announce pays for it, which is what stops the ability being offered
// at all (#544).
//
// MANA FIRST, always. A life payment is a real cost, so the
// enumerator never spends a life total to save mana the board could
// have produced — it reaches for life only when the mana half alone
// cannot pay, and then takes the FIRST count that works, which is the
// cheapest in life. Without this Birthing Pod would simply not be
// offered to a seat holding {1} and no green source, which is the
// gap #917 names.
//
// Bounded twice, and both bounds are the ones the engine validates
// against, so an offered payment is one ActivateCatalogAbility
// accepts: by the symbols the cost actually prints, and by CR 119.4 —
// a player may pay life only down to 0. `reservedLife` is the
// ability's own printed Life component, held back so the two
// together can never claim more than the seat has.
//
// The strike itself is game.PhyrexianLifePlan — the same function the
// engine reduces the cost with, reading the same pool — so the
// enumerator and the payment cannot disagree about which symbol the
// life buys.
// payableExcluding re-asks affordability for a payment already chosen
// by affordablePayment — the same X and the same number of Phyrexian
// symbols paid with life — against a WIDER exclusion set (#1242): the
// permanents and cards the move names for its other cost components,
// which the engine's auto-tap will not also spend on mana.
func (e *enumerator) payableExcluding(
	cost game.ParsedCost,
	x, phyrexianLife int,
	spend game.ManaSpendContext,
	excluded map[uuid.UUID]bool,
) bool {
	if phyrexianLife > 0 {
		// ADR 0131: the symbols a life-for-mana grant (K'rrik) makes
		// payable with life count here as they do at the payment.
		cost = e.g.LifeGrantedCostForEffect(e.seat, cost)
		cost, _ = game.PhyrexianLifePlan(cost, e.p.ManaPool, spend, phyrexianLife)
	}
	return e.canPayExcluding(cost, x, spend, excluded)
}

func (e *enumerator) affordablePayment(
	cost game.ParsedCost,
	spend game.ManaSpendContext,
	floor int,
	reservedLife int,
	excluded map[uuid.UUID]bool,
) (int, int, bool) {
	// #7937: the life the activation pays beside its mana comes off the
	// auto-tapper's pain budget, as payAbilityManaCostNoteLocked plans it.
	if x, ok := e.affordableXExcluding(cost, spend.WithLifeOwed(reservedLife), floor, excluded); ok {
		return x, 0, true
	}
	// ADR 0131: count the symbols a life-for-mana grant (K'rrik) makes
	// payable with life, the function the payment marks them with.
	cost = e.g.LifeGrantedCostForEffect(e.seat, cost)
	for n := 1; n <= cost.PhyrexianSymbols(); n++ {
		reduced, life := game.PhyrexianLifePlan(cost, e.p.ManaPool, spend, n)
		// #1677: the engine's own predicate — CR 119.4's "down to 0"
		// and CR 119.8's locked life total — rather than a bare
		// subtraction that knew only the first half, so a seat under
		// a life lock is not offered a Phyrexian activation the
		// strike refuses.
		// #5660: and "players can't pay life to activate abilities that
		// aren't mana abilities" (this prices no mana ability).
		if !e.g.CanPayLifeToCastOrActivateWith(e.p, reservedLife+life, e.worldBars()) {
			break
		}
		if x, ok := e.affordableXExcluding(reduced, spend.WithLifeOwed(reservedLife+life), floor, excluded); ok {
			return x, n, true
		}
	}
	return 0, 0, false
}

// counterPart is one permanent's share of a counter payment: which
// kind comes off it, and how many. The kind is per part because
// #943's any-kind among cost is paid in whatever kinds the
// permanents hold; every other shape repeats one kind.
type counterPart struct {
	cardID uuid.UUID
	kind   string
	n      int
}

// counterChoice is one way to pay a RemoveCounters cost: the zero
// value stands for "the ability has no counter component".
type counterChoice struct {
	parts []counterPart
	total int
	// count orders the choices: the counters on the permanent the
	// payment comes off, so a capped budget spends itself on the
	// payments that hurt least (a 6-loyalty walker before a
	// 1-loyalty one).
	count int
	// fromOther is true for the "from a permanent you control" and
	// "from among …" forms, which name the permanents on the wire;
	// the self form does not.
	fromOther bool
	// anyKind is true when the COST prints no kind, so the payment
	// has to name the kinds it removed — counter_kind when the parts
	// share one, counter_kinds when they do not (#943).
	anyKind bool
	// explicitCounts is true when the payment has to spell out the
	// per-permanent split — an among payment, and a variable one,
	// where there is no printed count for the engine to assume.
	explicitCounts bool
}

// oneKind is the kind every part removes, or "" when the parts mix
// kinds — which only an any-kind among payment can do.
func (cc counterChoice) oneKind() string {
	if len(cc.parts) == 0 {
		return ""
	}
	kind := cc.parts[0].kind
	for _, p := range cc.parts[1:] {
		if p.kind != kind {
			return ""
		}
	}
	return kind
}

// counterPaymentChoices turns the engine's (permanent, kinds) options
// into the payments the enumerator offers — one move per payment, and
// the same "one answer, not every answer" discipline crewPayment and
// sacrificePayments follow (#544: an expansion the budget cannot
// afford starves the target loop).
//
//	fixed, one permanent   one choice per (permanent, kind), most
//	                       counters first — unchanged from #625.
//	among                  ONE payment: take from the permanents
//	                       holding the most first until the clause's
//	                       N is covered. The sets differ only in which
//	                       permanents are drained, and the policy has
//	                       nothing to choose between them with.
//	any-kind among         the same walk, with every kind in the pool
//	                       rather than one (#943, Tekuthal): the parts
//	                       carry the kinds they drain, and the order
//	                       is still most counters first, within a
//	                       permanent as well as across them.
//	variable               ONE payment per permanent: every counter it
//	                       holds. A variable removal is printed on
//	                       cards that turn counters into mana, so the
//	                       largest payment is the only one worth
//	                       offering — a bot that took fewer would be
//	                       choosing to waste them.
//
// Empty when the cost cannot be paid at all, which is what stops the
// ability being offered (#544).
func counterPaymentChoices(opts []game.CounterCostOption, rc *game.CounterRemovalCost) []counterChoice {
	if rc == nil {
		return []counterChoice{{}}
	}
	if rc.Among && rc.Variable && rc.OnePermanent {
		// Every counter off ONE permanent, whatever its kinds: one payment
		// per permanent that can pay, the largest first (the policy's pick
		// is the permanent holding the most).
		var out []counterChoice
		for _, o := range opts {
			var parts []counterPart
			total, best := 0, 0
			for _, k := range o.Kinds {
				parts = append(parts, counterPart{cardID: o.CardID, kind: k.Kind, n: k.Count})
				total += k.Count
				if k.Count > best {
					best = k.Count
				}
			}
			if total < rc.N || total < 1 {
				continue
			}
			out = append(out, counterChoice{parts: parts, total: total, count: total,
				fromOther: true, anyKind: true, explicitCounts: true})
		}
		sort.SliceStable(out, func(i, j int) bool { return out[i].count > out[j].count })
		return out
	}
	if rc.Among && rc.Variable {
		// #3276: a variable among cost is printed on cards that turn
		// counters into mana, so, as for the single-permanent
		// variable form below, the one payment worth offering is the
		// largest: every counter of the kind on every matched
		// permanent, in one part each. The announced total is their
		// sum, and it must reach the floor.
		var parts []counterPart
		total, best := 0, 0
		for _, o := range opts {
			for _, k := range o.Kinds {
				if rc.Counter != "" && k.Kind != rc.Counter {
					continue
				}
				parts = append(parts, counterPart{cardID: o.CardID, kind: k.Kind, n: k.Count})
				total += k.Count
				if k.Count > best {
					best = k.Count
				}
			}
		}
		if total < rc.N || total < 1 {
			return nil
		}
		return []counterChoice{{
			parts: parts, total: total, count: best,
			fromOther: true, anyKind: rc.Counter == "", explicitCounts: true,
		}}
	}
	if rc.Among {
		// One pool, drained biggest first. For a printed kind the
		// pool is that kind's counters; for an any-kind among cost
		// every kind on every matched permanent is in it, and a part
		// records which kind it took (#943). Bounded by the board
		// either way: at most one part per (permanent, kind), and
		// still exactly ONE payment.
		var parts []counterPart
		need, best := rc.N, 0
		for _, o := range opts {
			if need <= 0 {
				break
			}
			for _, k := range o.Kinds {
				if need <= 0 {
					break
				}
				if rc.Counter != "" && k.Kind != rc.Counter {
					continue
				}
				take := k.Count
				if take > need {
					take = need
				}
				parts = append(parts, counterPart{cardID: o.CardID, kind: k.Kind, n: take})
				need -= take
				if k.Count > best {
					best = k.Count
				}
			}
		}
		if need > 0 {
			return nil
		}
		// #3987's self form ("Remove two counters from Ghost-Spider")
		// has the source as its one option, so the same walk drains its
		// kinds; like every self payment it names no permanents.
		return []counterChoice{{
			parts: parts, total: rc.N, count: best,
			fromOther: rc.From != nil, anyKind: rc.Counter == "", explicitCounts: true,
		}}
	}
	fromOther := rc.From != nil
	var out []counterChoice
	for _, o := range opts {
		for _, k := range o.Kinds {
			n := rc.N
			if rc.Variable {
				n = k.Count
			}
			if n < 1 {
				continue
			}
			out = append(out, counterChoice{
				parts:          []counterPart{{cardID: o.CardID, kind: k.Kind, n: n}},
				total:          n,
				count:          k.Count,
				fromOther:      fromOther,
				anyKind:        rc.Counter == "",
				explicitCounts: rc.Variable,
			})
		}
	}
	if len(out) == 0 && rc.Variable && rc.N <= 0 && rc.From == nil {
		// "Any number" includes none: a floor-zero cost with nothing
		// to remove is still payable, by announcing zero (the empty
		// payment). Black Mana Battery taps for its {B} this way.
		return []counterChoice{{}}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].count > out[j].count })
	return out
}

func (cc counterChoice) wireIDs() []string {
	if !cc.fromOther {
		return nil
	}
	out := make([]string, 0, len(cc.parts))
	for _, p := range cc.parts {
		out = append(out, p.cardID.String())
	}
	return out
}

// wireCounts is the per-permanent split, sent only when the engine
// cannot assume the printed count: an among payment and a variable
// one. A fixed single-permanent payment sends nothing, which is the
// shape every #625 client already speaks.
func (cc counterChoice) wireCounts() []int {
	if !cc.explicitCounts {
		return nil
	}
	out := make([]int, 0, len(cc.parts))
	for _, p := range cc.parts {
		out = append(out, p.n)
	}
	return out
}

// wireKind is the kind sent as counter_kind: set only when the COST
// prints no kind and the payment is of ONE kind, which is every
// any-kind payment but a mixed Tekuthal split.
func (cc counterChoice) wireKind() string {
	if !cc.anyKind {
		return ""
	}
	return cc.oneKind()
}

// wireKinds is #943's per-part kind array, sent only when the parts
// do not share a kind — an any-kind AMONG payment that mixes them.
// Everything else says its kind once in counter_kind, so a move this
// enumerator builds is a payload every client already speaks.
func (cc counterChoice) wireKinds() []string {
	if !cc.anyKind || cc.oneKind() != "" {
		return nil
	}
	out := make([]string, 0, len(cc.parts))
	for _, p := range cc.parts {
		out = append(out, p.kind)
	}
	return out
}

// prices is the counter component of the move's cost, one entry per
// permanent the payment drains, in the kind it drains, so a policy
// sees what the payment costs IT rather than only what the card
// charges.
func (cc counterChoice) prices() []CounterPrice {
	out := make([]CounterPrice, 0, len(cc.parts))
	for _, p := range cc.parts {
		out = append(out, CounterPrice{CardID: p.cardID, Counter: p.kind, N: p.n})
	}
	return out
}

// label names the payment in the move label when it is a choice the
// reader could not infer from the ability text: which permanents, how
// many came off each, and for "a counter", which kind.
func (cc counterChoice) label(g *game.Game) string {
	if cc.total == 0 {
		return ""
	}
	if len(cc.parts) == 1 && !cc.fromOther && !cc.anyKind && !cc.explicitCounts {
		// A printed self cost with a printed count: the ability text
		// already says it.
		return ""
	}
	kind := cc.oneKind()
	froms := make([]string, 0, len(cc.parts))
	for _, p := range cc.parts {
		name := cardName(g, p.cardID)
		switch {
		case kind == "":
			// A payment that mixes kinds names the kind per part —
			// "2 +1/+1 from Bear, 1 loyalty from Jace" — because the
			// reader cannot infer it from the ability text or from
			// the total (#943).
			name = fmt.Sprintf("%d %s from %s", p.n, p.kind, name)
		case len(cc.parts) > 1 || cc.total != p.n:
			name = fmt.Sprintf("%d from %s", p.n, name)
		default:
			name = "from " + name
		}
		froms = append(froms, name)
	}
	if kind == "" {
		return fmt.Sprintf(" (removing %d counters: %s)", cc.total, strings.Join(froms, ", "))
	}
	what := kind + " counter"
	if cc.total > 1 {
		what = fmt.Sprintf("%d %s counters", cc.total, kind)
	}
	return " (removing " + what + " " + strings.Join(froms, ", ") + ")"
}

// sacrificePool lists the seat's permanents that satisfy a
// SacrificeOther clause, excluding the source itself when the cost
// also sacrifices the source (the engine rejects paying one
// permanent twice).
func (e *enumerator) sacrificePool(sourceID uuid.UUID, selfToo bool, spec *game.TargetSpec) []uuid.UUID {
	// Sacrificing is a cost, not targeting, so this is the
	// candidate walk rather than the legal-TARGET walk — the
	// hexproof / shroud gate must not shrink the pool. It is the
	// seat's own permanents that can be sacrificed (#3275).
	var pool []uuid.UUID
	for _, id := range e.g.SacrificeCostCandidatesForEffect(e.seat, sourceID, spec) {
		if (selfToo || spec.ExcludeSource) && id == sourceID {
			continue
		}
		if !e.g.AttachedToSourceOKForEffect(spec, sourceID, id) {
			continue
		}
		pool = append(pool, id)
	}
	return pool
}

// sacrificePayments turns a sacrifice clause's candidate pool into the
// payments the enumerator offers, one per move (#747, ADR 0020
// addendum §15). `sourceID` is the ability's source, or uuid.Nil for a
// spell's additional cost.
//
//   - N = 1: every candidate is its own payment, up to
//     MaxExpansionPerSource, cheapest to keep first when the seat has an
//     opinion (cheapestFuelFirst, #7849) and in board order when it has
//     none. The target walk shares that budget, so a later target is
//     offered only the first few payments: in board order those were
//     the seat's own creatures, and Laurine, the Diversion's second goad
//     target was offered Laurine and no Blood token.
//   - N ≥ 2: ONE payment, the first N of
//     game.SacrificePaymentOrderForEffect (tokens first, then lower
//     mana value, then the source last, then board order). The sets
//     differ only in which permanents are lost, and the target and
//     sacrifice loops share one budget: ten Treasures choose five is
//     252 sets, which would spend the whole budget on the first target
//     and never reach the second (#544). crewPayment answers the same
//     kind of choice with one answer.
//
// Nil when the pool has fewer than N candidates, so the ability or
// spell is not offered at all (#544).
//
// #2526: a clause with a SET RULE (TargetSpec.EachOf — "a Swamp and a
// Forest") is the case where "the first N" is wrong, because the first
// two of the payment order may both be Swamps. It is one payment found
// by game.SacrificeSetPaymentForEffect, which searches for a set that
// fills every entry; nil when the board has none, so the ability is not
// offered (#544).
//
// #3940: a clause with a DIFFERENCE rule ("three artifact tokens with
// different names", TargetSpec.Different) is the same case: the first
// three of the payment order may be two Clues. It is one payment from
// game.SacrificeDifferentPaymentForEffect, the first permanent of each
// key in payment order; nil when the board holds too few keys.
func (e *enumerator) sacrificePayments(pool []uuid.UUID, spec *game.TargetSpec, sourceID uuid.UUID) [][]uuid.UUID {
	if spec.Different != nil {
		pay := e.g.SacrificeDifferentPaymentForEffect(spec, e.g.SacrificePaymentOrderForEffect(pool, sourceID))
		if pay == nil {
			return nil
		}
		return [][]uuid.UUID{pay}
	}
	if len(spec.EachOf) > 0 {
		ordered := e.g.SacrificePaymentOrderForEffect(pool, sourceID)
		pay := e.g.SacrificeSetPaymentForEffect(sourceID, spec, ordered)
		if pay == nil {
			return nil
		}
		return [][]uuid.UUID{pay}
	}
	n := game.SacrificeCostCount(spec)
	if n <= 1 {
		return e.combos(e.cheapestFuelFirst(pool), 1, 1, e.opts.MaxExpansionPerSource, CapPerSource)
	}
	if len(pool) < n {
		return nil
	}
	ordered := e.g.SacrificePaymentOrderForEffect(pool, sourceID)
	return [][]uuid.UUID{ordered[:n]}
}

// crewPayment picks a set of untapped creatures the seat controls
// whose total effective power reaches `crew` (CR 702.122a), or nil
// when no such set exists.
//
// One creature that pays it alone is taken when there is one (#6663):
// a summoning-sick one first, since it could not attack this turn
// anyway, then the one with the least real power, so Smuggler's
// Copter's crew 1 taps the 1/1 or the creature cast this turn, not
// the 5/5 that would swing. Otherwise greedy from the biggest power
// down, the summoning-sick ones first, so the set is as small as the
// board allows and the fewest attackers and blockers are spent. Summoning sickness
// is deliberately NOT filtered — tapping to crew is not paying a
// {T} cost, so a creature cast this turn may crew (CR 702.122b), and
// game.validateCrewCostLocked agrees.
//
// One answer, not every answer: the printed number is a floor, so a
// five-power creature crews a Vehicle that says 3 and so does a pair
// of two-power ones. Enumerating the subsets would be an exponential
// expansion for a choice the policy has nothing to decide it with.
//
// Each creature is counted for what the engine counts it for: use names
// the cost (game.CostPowerCrew or game.CostPowerSaddle), and Card.
// CountedPower applies the creature's "as though its power were N
// greater" and "using its toughness" rules (ADR 0186 Decision 4). Zero
// means plain power, which is what teamwork pays with. Among creatures
// that count the same, the one with the lower REAL power is taken first,
// so a Pilot token is tapped before a 3/3 that would otherwise attack.
func (e *enumerator) crewPayment(crew int, except uuid.UUID, use game.CostPowerUse) []uuid.UUID {
	type candidate struct {
		id    uuid.UUID
		power int
		real  int
		sick  bool
	}
	var pool []candidate
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		if c.Controller != e.seat || !c.IsCreature() || c.Tapped || e.g.CantBecomeTappedLocked(c) || c.InstanceID == except {
			continue
		}
		// CR 702.122d: a creature that can't crew Vehicles pays no crew
		// cost. Saddle and teamwork (use 0) still take it.
		if use == game.CostPowerCrew && !game.CanCrewVehicles(c) {
			continue
		}
		pool = append(pool, candidate{id: c.InstanceID, power: c.CountedPower(use), real: c.CurrentPower(), sick: game.HasSummoningSickness(c)})
	}
	// #6663: one creature that pays it alone, the cheapest to tap.
	best := -1
	for i, c := range pool {
		if c.power < crew || c.power <= 0 {
			continue
		}
		if best < 0 || cheaperCrew(c.sick, c.real, c.power, pool[best].sick, pool[best].real, pool[best].power) {
			best = i
		}
	}
	if best >= 0 {
		return []uuid.UUID{pool[best].id}
	}
	sort.SliceStable(pool, func(i, j int) bool {
		if pool[i].sick != pool[j].sick {
			return pool[i].sick
		}
		if pool[i].power != pool[j].power {
			return pool[i].power > pool[j].power
		}
		return pool[i].real < pool[j].real
	})
	total := 0
	var out []uuid.UUID
	for _, c := range pool {
		if total >= crew {
			break
		}
		// A 0-power creature can never move the total, and naming it
		// would only tap a blocker for nothing.
		if c.power <= 0 {
			continue
		}
		out = append(out, c.id)
		total += c.power
	}
	if total < crew {
		return nil
	}
	return out
}

// cheaperCrew reports whether a crew creature (sick, real power, counted
// power) costs less to tap than another that also pays the crew alone:
// a summoning-sick one first, then the least real power, then the least
// counted power.
func cheaperCrew(sick bool, real, power int, oSick bool, oReal, oPower int) bool {
	if sick != oSick {
		return sick
	}
	if real != oReal {
		return real < oReal
	}
	return power < oPower
}

type manaParams struct {
	CardID       string `json:"card_id"`
	AbilityIndex int    `json:"ability_index"`
	// Ref: see activateParams.Ref (ADR 0093 Decision 5).
	Ref          string   `json:"ref,omitempty"`
	SacrificeIDs []string `json:"sacrifice_ids,omitempty"`
	// #758: permanents paying the mana ability's TapOthers component.
	TapIDs []string `json:"tap_ids,omitempty"`
	// #789: a mana ability's counter cost is paid with exactly the
	// fields an activated ability's is — one component, one payment
	// shape, whichever ability kind carries it.
	CounterSourceIDs []string `json:"counter_source_ids,omitempty"`
	CounterCounts    []int    `json:"counter_counts,omitempty"`
	CounterKind      string   `json:"counter_kind,omitempty"`
	CounterKinds     []string `json:"counter_kinds,omitempty"`
	// #1213: a mana ability's discard cost is paid with exactly the
	// field an activated ability's is, for the same reason the
	// counter fields above share theirs — Skirge Familiar's
	// "Discard a card: Add {B}" is #660's component with a second
	// owner, not a second component.
	DiscardIDs []string `json:"discard_ids,omitempty"`
	// #1283: Cadaverous Bloom's "Exile a card from your hand" — its
	// own field, because an exiled card is not discarded.
	ExileIDs []string `json:"exile_ids,omitempty"`
	// #1600: Food Chain's "Exile a creature you control" — the field
	// activateParams carries under the same name.
	ExilePermanentIDs []string `json:"exile_permanent_ids,omitempty"`
	// #6085: the cards Rosheen, Roaring Prophet's "Reveal any number of
	// …" shows — the field activateParams' reveal cost uses.
	RevealIDs []string `json:"reveal_ids,omitempty"`
	// #2215: the activation tops up a mana component of its cost from
	// the seat's other sources. Set on every move whose ability has one.
	AutoTap bool `json:"auto_tap,omitempty"`
	// ADR 0131 §2: how many symbols of the mana component are paid with
	// 2 life each — ManaAbilityParams.PhyrexianLife.
	PhyrexianLife int `json:"phyrexian_life,omitempty"`
	// #6125: the X a mana ability with X in its cost announces —
	// ManaAbilityParams.XValue.
	XValue int `json:"x_value,omitempty"`
	// #5397: the branch of an either/or cost the move pays (forage: 0
	// exiles three graveyard cards named in exile_ids, 1 sacrifices the
	// Food named in sacrifice_ids) — activateParams.CostBranch's field.
	CostBranch *int `json:"cost_branch,omitempty"`
}

// manaMoves enumerates mana abilities on the seat's permanents and —
// since #1228 — on the seat's own cards in every other zone a mana
// ability can function from (CR 113.6).
// Casts already auto-tap, so a policy rarely needs these for plain
// "{T}: Add" sources; they matter for the sources the auto-tapper
// reaches for last (a Treasure, a Gold, an Eldrazi Spawn — #1215,
// #1242) or never (Ashnod's Altar, Skirge Familiar, Cadaverous Bloom:
// each asks which card or permanent pays).
// Requires priority (checked by the caller). Mana abilities ignore
// split second (CR 702.61b).
func (e *enumerator) manaMoves() {
	g := e.g
	// #1210: the board-wide "can't be activated" fast negative, taken
	// once for the whole pass, exactly as activatedMoves takes it.
	restricted := g.AnyActivationRestrictionsForEffect()
	for i := range g.Battlefield.Cards {
		source := &g.Battlefield.Cards[i]
		// #1864 (ADR 0106 §1 amendment 2026-10-16): another player's
		// permanent is visited only for its "Any player may activate
		// this ability" mana rows (Mana Cache), and manaMovesForSource
		// holds each row to game.MayActivateMana, the predicate
		// ActivateManaAbility refuses with.
		// #6204: and a land under the seat's Piracy permission.
		if source.Controller != e.seat && !g.MayReachManaAcrossLocked(e.seat, *source) {
			continue
		}
		// CR 602.5, the mana half: Arrest stops these too, Faith's
		// Fetters deliberately does not. Same predicate
		// ActivateManaAbility gates on (#544).
		if !game.CanActivateManaAbilities(source) {
			continue
		}
		e.manaMovesForSource(source, game.ZoneBattlefield, restricted)
	}
	// #1228: the walk activatedMoves has made since #660, for the
	// CR 605 ability kind. A Spirit Guide's "Exile this card from
	// your hand: Add {R}" is an ordinary mana ability whose ability
	// functions from a hand, so it goes through the same body below
	// rather than through a second enumerator — the zone predicate is
	// the only thing that differs.
	//
	// abilityZones() is reused whole rather than trimmed to the one
	// pile game.supportedManaAbilityZones admits: the per-ability
	// predicate inside the body is what decides, and walking the same
	// four piles the activated half already walks keeps ONE list of
	// "where can an ability come from" in this file. The piles are
	// scanned either way, for the abilities loop above them.
	//
	// No CanActivateManaAbilities call, for the reason the activated
	// walk makes none: layer 6 removes a PERMANENT's abilities, and
	// ActivateManaAbility does not ask it off the battlefield either.
	for _, zone := range e.abilityZones() {
		if zone.z == nil {
			continue
		}
		for i := range zone.z.Cards {
			src := &zone.z.Cards[i]
			// CR 108.4: off the battlefield the card's OWNER is the
			// "you" of its printed text, and that is the check
			// ActivateManaAbility makes. Free for the per-seat piles
			// and the whole of the answer for exile, which is one
			// shared pile holding everybody's cards.
			if src.Owner != e.seat {
				continue
			}
			e.manaMovesForSource(src, zone.kind, restricted)
		}
	}
	// S10-06, CR 311.4 / CR 605.1a: a face-up plane the seat controls as
	// planar controller, whose mana abilities function from the command
	// zone (The Food Court), walked as its CR 602 rows are.
	for _, pl := range g.FaceUpPlanarActivationSourcesForEffect(e.seat) {
		e.manaMovesForSource(&pl, game.ZoneCommand, restricted)
	}
	// #4885: the mana abilities the seat has as a PLAYER (Channel).
	e.playerManaMoves()
}

// manaMovesForSource enumerates one card's mana abilities, from the
// zone that card is actually in. Split out of manaMoves (#1228) so
// the battlefield loop and the other-zone loop share every line of
// the cost solve — the sacrifice, counter and discard payments, the
// affordability of a mana component, the CR 903.4f narrowing, the
// exhaust gate and the per-source budget — exactly as
// abilityMovesForSource is shared by the CR 602 pair.
//
// The ability list comes from game.ManaAbilitiesForCard, which is the
// one accessor every consumer reads through, so the intrinsic
// basic-land half (CR 305.6) is present here as it is on the
// activation path — and filtered out again by the zone predicate for
// a land sitting in a hand, which is exactly what should happen.
func (e *enumerator) manaMovesForSource(source *game.Card, zone game.ZoneKind, restricted bool) {
	g := e.g
	// ADR 0122 §6.2: the scope a cut is filed against (cuts.go).
	if !e.enter(scope{source: source.InstanceID}) {
		return
	}
	abilities, origins := game.ManaAbilitiesWithOrigins(*source)
	// #5397: an either/or cost (forage) is walked once per branch, each
	// folded by game.ChosenManaAbilityShape — the engine's own fold — so
	// a move pays exactly the branch it names, and a branch the seat
	// can't pay is no move (CR 118.3).
	for _, mr := range expandManaCostBranches(abilities) {
		idx, ab := mr.row, mr.ab
		// #6205: a sacrifice the board imposes (Drought on a filter
		// land's {B/R}) folds into the row's sacrifice clause, as
		// ActivateManaAbility folds it.
		var foldOK bool
		if ab, foldOK = g.ImposedSacrificeManaAbilityWith(&e.imposed, e.seat, *source, ab); !foldOK {
			continue
		}
		// CR 113.6 (#1228): the ability has to function from the zone
		// the card is in. Same predicate the engine gates on, so a
		// Forest sitting in a hand is never offered as a mana source
		// and a Spirit Guide's hand ability is never offered from the
		// battlefield either.
		if !game.ManaAbilityFunctionsFromZone(ab, zone) {
			continue
		}
		// CR 602.2 (#1864): who may activate this row — the one
		// predicate ActivateManaAbility asks.
		if !g.MayActivateManaLocked(e.seat, *source, zone, ab) {
			continue
		}
		// #1183: "Activate each exhaust ability only once", and
		// this object has. First, exactly as ActivateManaAbility
		// checks it, and through the same one reader — #544's
		// rule is that a bot is never offered a move the engine
		// refuses.
		if g.ManaAbilityExhausted(e.seat, source.InstanceID, ab) {
			continue
		}
		// #3275, CR 118.3: a Treasure that can't be sacrificed can't
		// pay its own sacrifice (validateSacrificeCostLocked).
		if ab.SacrificeCost && zone == game.ZoneBattlefield && g.SacrificeCostBarredWith(source.InstanceID, e.worldBars()) {
			continue
		}
		// ADR 0155 Decision 7: the lent once-each-turn row, as
		// ActivateManaAbility refuses it.
		if g.BorrowedRowSpentLocked(source.InstanceID, origins.At(idx)) {
			continue
		}
		// #1210, CR 602.5: the board-wide "can't be activated"
		// gate. Cursed Totem does NOT exempt mana abilities, so a
		// Birds of Paradise under one is not a move — the same
		// function ActivateManaAbility calls, with Mana: true, so
		// the restriction decides and not this call site (#544).
		if restricted && g.ActivationGateLocked(e.seat, *source, zone,
			game.ManaActivationAbilityOf(ab)) != nil {
			continue
		}
		// #352: the activation gate first, exactly as
		// ActivateManaAbility checks it — Temple of the False
		// God is not a move with four lands out.
		if ab.Condition != nil && !ab.Condition(g, e.seat, source.InstanceID) {
			continue
		}
		// CR 903.4f (#844): "any color in your commander's color
		// identity" adds nothing for a seat with no commander, or
		// a colourless one. Tapping Command Tower for no mana is
		// legal and pointless; it is not a move worth offering,
		// and a bot that took it would just lose a land.
		if game.ManaAbilityAddsNoMana(g, e.seat, source.InstanceID, ab) {
			continue
		}
		if ab.TapCost {
			if source.Tapped || g.CantBecomeTappedLocked(source) {
				continue
			}
			// CR 302.6, the gate ActivateManaAbility asks (#3928).
			if g.ActivationSummoningSickLocked(source, e.seat) {
				continue
			}
		}
		// #5458 (S82): {Q} (CR 107.6) needs a tapped source that can
		// become untapped, and CR 302.6 for a creature.
		if ab.UntapCost && (!source.Tapped || g.CantBecomeUntappedLocked(source) || g.ActivationSummoningSickLocked(source, e.seat)) {
			continue
		}
		// CR 119.4 and CR 119.8, the same predicate one path
		// over (#544, #1200).
		if !g.CanPayLifeForManaAbilityLocked(e.p, ab.LifeCost) {
			continue
		}
		// ADR 0129 §5, CR 118.3: the energy component, through the
		// predicate ActivateManaAbility refuses with (#544).
		if game.EnergyShortfall(e.p, ab.EnergyCost) != nil {
			continue
		}
		// A mana component in the cost is paid from the pool and,
		// for what the pool is missing, from the seat's other
		// sources (#2215: the move carries auto_tap). Affordability
		// is asked of the SAME top-up the engine pays through, with
		// the same exclusions (game.ManaActivationAutoTapExclusions,
		// the source itself, since this arm names no other pick), so
		// a Signet with an empty pool and two untapped lands is a
		// move and one with nothing else to tap is not.
		//
		// #1191: the PRICED cost, not the printed one — the same
		// function ActivateManaAbility pays through, so Boom
		// Scholar's "{2} less to activate" reaching Loot, the
		// Pathfinder's mana half is visible to the policy as an
		// activation it can now afford, mirroring the CR 602 arm
		// above (#544, sign reversed: pricing at the printed cost
		// would silently hide a legal move).
		var (
			manaCostAsPaid game.ParsedCost
			manaSpend      game.ManaSpendContext
			// manaLife is how many symbols of the mana component the
			// move pays with life (ADR 0131 §2): the fewest that make
			// it affordable, and none when mana pays.
			manaLife int
		)
		// #5382: a tap-only mana ability an activation cost increase
		// taxes owes mana too (CR 605.3 through 602.2b).
		manaCharged := g.ManaAbilityChargesManaForEffect(e.seat, *source, ab)
		// #6125: an {X} in the mana (Wizard's Rockets) is offered at X = 1,
		// the smallest activation that makes mana; a sacrifice-X clause
		// (Springjack Pasture) announces the number its payment sacrifices.
		manaX := 0
		if ab.DemandsX() && !game.SacrificeCountFromX(ab.SacrificeOther) {
			manaX = 1
		}
		if manaCharged {
			cost, err := g.ManaAbilityManaCostForEffect(e.seat, *source, ab)
			if err != nil {
				continue
			}
			// #1600: widened as ActivateManaAbility widens it.
			manaSpend = game.ManaSpendForManaAbilityRow(*source, origins.At(idx))
			manaSpend.CostHasX = manaSpend.CostHasX || cost.XSlots > 0
			manaCostAsPaid = g.CostAsPaidByForEffect(e.seat, manaSpend, cost, manaX)
			sourceOnly := game.ManaActivationAutoTapExclusions(source.InstanceID, game.ManaAbilityParams{})
			if !e.canAutoTap(manaCostAsPaid, manaX, manaSpend, sourceOnly) {
				// ADR 0131 §2: a printed {B/P} on the cost, or a {B} a
				// life-for-mana grant (K'rrik) makes payable with life,
				// may pay what the board cannot. Mana first, then the
				// fewest symbols paid with life; the strike is the
				// engine's own (game.PhyrexianLifePlan) and the bound
				// is its life predicate with the ability's printed life
				// held back, so an offered payment is one
				// ActivateManaAbility accepts (#544).
				lifeCost := g.LifeGrantedCostForEffect(e.seat, manaCostAsPaid)
				found := false
				for n := 1; n <= lifeCost.PhyrexianSymbols(); n++ {
					reduced, life := game.PhyrexianLifePlan(lifeCost, e.p.ManaPool, manaSpend, n)
					if !g.CanPayLifeForManaAbilityLocked(e.p, ab.LifeCost+life) {
						break
					}
					if e.canAutoTap(reduced, manaX, manaSpend, sourceOnly) {
						manaCostAsPaid, manaLife, found = reduced, n, true
						break
					}
				}
				if !found {
					continue
				}
			}
		}
		sacrificeSets := [][]uuid.UUID{nil}
		if ab.SacrificeOther != nil {
			pool := e.sacrificePool(source.InstanceID, ab.SacrificeCost, ab.SacrificeOther)
			// #1213: the same two-way split the CR 602 path makes.
			// A mana ability announces no X, so only the OPEN form
			// can reach here (effects.Register refuses CountFromX
			// on a mana ability).
			if game.SacrificeCostVariable(ab.SacrificeOther) {
				sacrificeSets = e.variableSacrificePayments(pool, ab.SacrificeOther, source.InstanceID)
			} else {
				sacrificeSets = e.sacrificePayments(pool, ab.SacrificeOther, source.InstanceID)
			}
			if len(sacrificeSets) == 0 {
				continue
			}
		}
		tapSets := [][]uuid.UUID{nil}
		if tc := ab.TapOthers; !tc.Empty() {
			pool := g.TapOthersOptionsForEffect(e.seat, source.InstanceID, tc)
			if game.TapOthersAnyNumber(tc) {
				// #5447: "Tap X untapped tokens you control: Add X mana".
				tapSets = e.anyNumberTapOthersPayments(pool, source.InstanceID, ab.TapCost)
			} else {
				tapSets = e.tapOthersPayments(pool, tc, source.InstanceID, ab.TapCost)
			}
			if len(tapSets) == 0 {
				continue
			}
		}
		// #1600: an "Exile a creature you control" cost (Food Chain),
		// one move per candidate out of the engine's own walk, as the
		// CR 602 path offers it. Nothing payable means no move (#544).
		exileSets := [][]uuid.UUID{nil}
		if ec := ab.ExilePermanents; !ec.Empty() {
			exileSets = e.exilePermanentPayments(g.ExilePermanentsOptionsForEffect(e.seat, source.InstanceID, ec), ec, source.InstanceID)
			if len(exileSets) == 0 {
				continue
			}
		}
		// #1213: a "Discard N cards" cost on a mana ability
		// (Skirge Familiar). Solved exactly as the activated
		// path solves its own — ONE payment, the cheapest set in
		// hand order, rather than one move per subset of the
		// hand. Nothing payable means no move at all (#544), and
		// the walk is the engine's own so an offered payment is
		// one ActivateManaAbility accepts.
		var manaDiscardIDs []uuid.UUID
		if dc := ab.DiscardCards; dc != nil && dc.N > 0 {
			opts := g.DiscardCostOptionsForEffect(e.seat, source.InstanceID, dc)
			if len(opts) < dc.N {
				continue
			}
			manaDiscardIDs = e.cheapestDiscardCostFirst(opts)[:dc.N] // #2016
		}
		// #1283: an "Exile a card from your hand" cost (Cadaverous
		// Bloom), solved exactly as the discard above — ONE payment
		// out of the engine's own walk — and from what the discard
		// left, because one card pays one component. The same solver
		// the CR 602 path uses (#1297), so the two owners of the
		// component cannot pay it two ways.
		manaExileIDs, ok := e.exileCardsPayment(ab.ExileCards, source.InstanceID, manaDiscardIDs)
		if !ok {
			continue
		}
		// #6085: "Reveal any number of …" (Rosheen, Roaring Prophet) —
		// ONE move, revealing every matching card, the most mana the
		// ability can make. Revealing moves nothing, so it does not
		// compete with the discard or the exile above.
		var manaRevealIDs []uuid.UUID
		if game.RevealCardsAnyNumber(ab.RevealCards) {
			manaRevealIDs = g.RevealCardsOptionsForEffect(e.seat, source.InstanceID, ab.RevealCards)
		}
		// #789: the counter components, enumerated by the SAME
		// functions the activated path uses, because it is the
		// same component. A Vivid land with no charge counters is
		// not a five-colour move, and Ramos with four +1/+1
		// counters is not a move at all.
		counterChoices := []counterChoice{{}}
		if rc := ab.RemoveCounters; rc != nil {
			counterChoices = counterPaymentChoices(g.CounterCostOptionsForEffect(e.seat, source.InstanceID, rc), rc)
			if len(counterChoices) == 0 {
				continue
			}
		}
		if ac := ab.AddCounter; ac != nil && !g.CanPlaceCounterForEffect(e.seat, source.InstanceID, ac) {
			continue
		}
		for _, sacs := range sacrificeSets {
			// #1600: the exile picks, minus any the sacrifice already
			// took (the source among them for a sacrifice-this cost) —
			// the pairs validateExilePermanentsCostLocked refuses.
			for _, moved := range permanentCostPairs([][]uuid.UUID{nil}, exileSets, sacs, source.InstanceID,
				game.AbilityCost{SacrificeSelf: ab.SacrificeCost, ExileSelf: ab.ExileSelf}) {
				exiles := moved.exiled
				for _, taps := range tapSets {
					// #2215: the mana component again, now that this
					// payment's picks are known — none of them may be
					// tapped for it (ManaActivationAutoTapExclusions).
					if manaCharged && (len(sacs) > 0 || len(taps) > 0 || len(exiles) > 0 ||
						len(manaDiscardIDs) > 0 || len(manaExileIDs) > 0) &&
						!e.canAutoTap(manaCostAsPaid, manaX, manaSpend,
							game.ManaActivationAutoTapExclusions(source.InstanceID, game.ManaAbilityParams{
								SacrificeIDs: sacs, TapIDs: taps, DiscardIDs: manaDiscardIDs,
								ExileIDs: manaExileIDs, ExilePermanentIDs: exiles,
							})) {
						continue
					}
					for _, cc := range counterChoices {
						// #1864: another player's permanent is named
						// with its controller, as an activated row is.
						text := ab.Label
						if text == "" {
							text = "add " + ab.Produced
						}
						label := source.Name + ": " + text
						if zone == game.ZoneBattlefield {
							label = abilityMoveLabel(g, source, e.seat, text)
						}
						label += sacrificeLabel(g, sacs)
						label += exileLabel(g, exiles)
						// #5397: a forage's graveyard branch names its
						// cards, as the Food branch's sacrifice label does.
						if mr.branch != nil {
							label += exileLabel(g, manaExileIDs)
						}
						label += tapLabel(g, taps)
						label += cc.label(g)
						handN := e.handDiscardCount(ab.DiscardCards, source.InstanceID)
						label += handDiscardLabel(ab.DiscardCards, handN)
						// Mana Confluence's "Pay 1 life" is the same
						// invisible cost an activated ability's is (#74),
						// and so is a charge counter: the params name the
						// permanent but never the price. #1600: and so is
						// Lion's Eye Diamond's hand.
						cost := withEnergy(moveCost(ab.LifeCost, 0), ab.EnergyCost)
						// ADR 0130 §4: Arena of Glory's "Exert this land".
						cost = withExert(cost, ab.ExertCost)
						cost = withPhyrexianLife(cost, manaLife)
						if manaLife > 0 {
							label += phyrexianLifeLabel(manaLife)
						}
						for _, price := range cc.prices() {
							cost = withCounterPrice(cost, price)
						}
						cost = withHandDiscard(cost, handN)
						e.add(Move{
							Type:   TypeActivateManaAbility,
							Player: e.seat,
							Kind:   KindMana,
							Label:  label,
							Source: source.InstanceID,
							Cost:   cost,
							// #2853: a sacrifice outlet that makes mana
							// still answers removal (ADR 0142: declared,
							// or read from the cost).
							Interacts: manaMoveInteracts(g, e.seat, source, zone, ab),
							// #4734: a declared or read sacrifice outlet,
							// matched to the window.
							// #7925: a payment that gives up none of the
							// targeted permanents answers no target-only
							// sac_outlet.
							AnswersNow: e.answerWindow().ownTopHold(e.answerWindow().verdict(manaAnswersOf(ab), false,
								selfSacrificed(source, zone, ab.SacrificeCost),
								sacs, exiles, selfPayment(source, ab.SacrificeCost && zone == game.ZoneBattlefield))),
							Params: mustJSON(manaParams{
								CardID:            source.InstanceID.String(),
								AbilityIndex:      idx,
								Ref:               origins.Ref(idx),
								SacrificeIDs:      idStrings(sacs),
								TapIDs:            idStrings(taps),
								CounterSourceIDs:  cc.wireIDs(),
								CounterCounts:     cc.wireCounts(),
								CounterKind:       cc.wireKind(),
								CounterKinds:      cc.wireKinds(),
								DiscardIDs:        idStrings(manaDiscardIDs),
								ExileIDs:          idStrings(manaExileIDs),
								ExilePermanentIDs: idStrings(exiles),
								RevealIDs:         idStrings(manaRevealIDs),
								AutoTap:           manaCharged,
								PhyrexianLife:     manaLife,
								XValue:            manaMoveX(ab, manaX, sacs),
								CostBranch:        mr.branch,
							}),
						})
					}
				}
			}
		}
	}
}

// topCardsPayment solves a PutFromHandOnLibraryTop cost component (ADR
// 0109 §7, #1902) into ONE payment: n cards out of the engine's own
// candidate walk (PutOnTopCostOptionsForEffect — the list the view
// stamps and the validator accepts, #544), skipping any card another
// component of the same payment names (`taken`, CR 118.3), cheapest to
// keep first when the seat has an opinion (cheapestFuelFirst) and hand
// order when it has none. A card put on top is drawn again, so it is
// not lost; the policy still prices which card it would rather not hold.
//
// n <= 0 is a payment of nothing and ok. ok is false when the hand
// can't cover the count, which means the ability is not offered.
func (e *enumerator) topCardsPayment(n int, sourceID uuid.UUID, taken []uuid.UUID) ([]uuid.UUID, bool) {
	if n <= 0 {
		return nil, true
	}
	skip := make(map[uuid.UUID]bool, len(taken))
	for _, id := range taken {
		skip[id] = true
	}
	var out []uuid.UUID
	for _, id := range e.cheapestFuelFirst(e.g.PutOnTopCostOptionsForEffect(e.seat, sourceID, n)) {
		if len(out) == n {
			break
		}
		if !skip[id] {
			out = append(out, id)
		}
	}
	if len(out) < n {
		return nil, false
	}
	return out, true
}

// randomDiscardLabel says a move's cost discards at random (ADR 0109
// §7), so a model tier reading the label knows which cards it is
// spending is not its choice. Empty for every other cost.
func randomDiscardLabel(cost game.AbilityCost) string {
	switch n := cost.RandomDiscardCount(); {
	case n == 1:
		return " discarding a card at random"
	case n > 1:
		return fmt.Sprintf(" discarding %d cards at random", n)
	}
	return ""
}

// handDiscardCount is how many cards a "Discard your hand" cost (#1600)
// would discard if the move were made now: the activator's whole hand,
// less the source when the ability is activated from that hand (the
// engine's own reading, validateDiscardCostLocked). Zero for every
// other cost — and for an empty hand, which pays the clause in full.
//
// The params name none of those cards (the engine refuses ids for the
// clause), so this is the only place a policy learns what the move
// throws away: MoveCost.Hand carries it, and the label says it.
func (e *enumerator) handDiscardCount(dc *game.DiscardCost, sourceID uuid.UUID) int {
	if !dc.DiscardsHand() || e.p.Hand == nil {
		return 0
	}
	n := 0
	for i := range e.p.Hand.Cards {
		if e.p.Hand.Cards[i].InstanceID != sourceID {
			n++
		}
	}
	return n
}

// handDiscardLabel is randomDiscardLabel's sibling for the hand clause.
func handDiscardLabel(dc *game.DiscardCost, n int) string {
	if !dc.DiscardsHand() {
		return ""
	}
	if n == 1 {
		return " discarding your hand (1 card)"
	}
	return fmt.Sprintf(" discarding your hand (%d cards)", n)
}

// exileCardsPayment solves an ExileCards cost component (#1283, #1297)
// into ONE payment: exactly N cards out of the engine's own candidate
// walk (ExileCostOptionsForEffect — the same list the view stamps and
// the validator accepts, #544), skipping any card another component of
// the same payment already names (`taken`, the discards — CR 118.3).
//
// The order is the seat's CostFuelOrder when it has one, cheapest to
// keep first, and pile order otherwise. For the graveyard form that is
// the difference between a Grim Lavamancer eating two lands and one
// eating the flashback spell the seat was saving; the policy prices it
// exactly as it prices escape's exiled graveyard (#1013), which is the
// same resource spent the same way.
//
// A nil component is a payment of nothing and ok. ok is false when the
// pile cannot cover the count, which means the ability is not offered.
func (e *enumerator) exileCardsPayment(ec *game.ExileCost, sourceID uuid.UUID, taken []uuid.UUID) ([]uuid.UUID, bool) {
	if ec != nil && ec.AnyNumber && ec.CountIsX {
		// "Exile X <kind> cards" (Winter, Cursed Rider): the number named is
		// X. A bot announces X = 1, the cheapest fuel, and does not offer
		// the ability with nothing to exile: an exhaust ability is spent
		// once, and X = 0 does nothing.
		skip := make(map[uuid.UUID]bool, len(taken))
		for _, id := range taken {
			skip[id] = true
		}
		for _, id := range e.cheapestFuelFirst(e.g.ExileCostOptionsForEffect(e.seat, sourceID, ec)) {
			if !skip[id] {
				return []uuid.UUID{id}, true
			}
		}
		return nil, false
	}
	if ec != nil && ec.AnyNumber {
		// "Exile any number of … with a total" (Baron Helmut Zemo's boast):
		// the cheapest fuel first, until the floor is reached; the ability
		// is not offered when the whole pile falls short.
		skip := make(map[uuid.UUID]bool, len(taken))
		for _, id := range taken {
			skip[id] = true
		}
		var pool []uuid.UUID
		for _, id := range e.cheapestFuelFirst(e.g.ExileCostOptionsForEffect(e.seat, sourceID, ec)) {
			if !skip[id] {
				pool = append(pool, id)
			}
		}
		return e.g.ExileCostCheapestSufficientForEffect(e.seat, ec, pool)
	}
	need := e.g.ExileCostCountForEffect(e.seat, ec)
	if ec == nil || need <= 0 {
		return nil, true
	}
	if ec.SingleGraveyard {
		return e.singleGraveyardExilePayment(ec, sourceID, taken, need)
	}
	skip := make(map[uuid.UUID]bool, len(taken))
	for _, id := range taken {
		skip[id] = true
	}
	var out []uuid.UUID
	for _, id := range e.cheapestFuelFirst(e.g.ExileCostOptionsForEffect(e.seat, sourceID, ec)) {
		if len(out) == need {
			break
		}
		if !skip[id] {
			out = append(out, id)
		}
	}
	if len(out) < need {
		return nil, false
	}
	return out, true
}

// singleGraveyardExilePayment is exileCardsPayment for "from a single
// graveyard" (Night Soil, S82 #5458): `need` cards all out of one
// graveyard, so the validator accepts it (#544). An opponent's graveyard
// first, in seat order, since exiling their cards spends nothing of the
// seat's own; the seat's own last, cheapest fuel first. ok is false when no
// graveyard holds enough.
func (e *enumerator) singleGraveyardExilePayment(ec *game.ExileCost, sourceID uuid.UUID, taken []uuid.UUID, need int) ([]uuid.UUID, bool) {
	skip := make(map[uuid.UUID]bool, len(taken))
	for _, id := range taken {
		skip[id] = true
	}
	groups := e.g.ExileCostGraveyardGroupsForEffect(e.seat, sourceID, ec)
	pick := func(ids []uuid.UUID) []uuid.UUID {
		var out []uuid.UUID
		for _, id := range ids {
			if len(out) == need {
				break
			}
			if !skip[id] {
				out = append(out, id)
			}
		}
		if len(out) < need {
			return nil
		}
		return out
	}
	for _, grp := range groups {
		if grp.Seat == e.seat {
			continue
		}
		if out := pick(grp.Cards); out != nil {
			return out, true
		}
	}
	for _, grp := range groups {
		if grp.Seat != e.seat {
			continue
		}
		if out := pick(e.cheapestFuelFirst(grp.Cards)); out != nil {
			return out, true
		}
	}
	return nil, false
}

// exiledCardCostPick is #6270's pin: the first card of the exile
// component's candidates (cheapest fuel first, as exileCardsPayment
// takes them) whose mana cost the seat can pay, with `ab` priced off it
// (game.AbilityWithExiledCardCostForEffect, the activation's own
// pricer). ok is false when no candidate is affordable.
func (e *enumerator) exiledCardCostPick(source *game.Card, zone game.ZoneKind, ab game.ActivatedAbilityShape) (game.ActivatedAbilityShape, []uuid.UUID, bool) {
	for _, id := range e.cheapestFuelFirst(e.g.ExileCostOptionsForEffect(e.seat, source.InstanceID, ab.Cost.ExileCards)) {
		priced := e.g.AbilityWithExiledCardCostForEffect(e.seat, ab, []uuid.UUID{id})
		if priced.Cost.Mana == "" {
			return priced, []uuid.UUID{id}, true
		}
		if _, ok := e.abilityManaPayment(source, zone, priced, nil); ok {
			return priced, []uuid.UUID{id}, true
		}
	}
	return ab, nil, false
}

// manaMoveX is the X a mana move announces (#6125): the number a
// sacrifice-X clause sacrifices, or the {X} the move pays (`manaX`).
// Zero for an ability with no X.
func manaMoveX(ab game.ManaAbilityShape, manaX int, sacs []uuid.UUID) int {
	if game.SacrificeCountFromX(ab.SacrificeOther) {
		return len(sacs)
	}
	return manaX
}

// stepsCountedByCountersRemoved lists the steps whose target count is the
// counters the activation's cost removes (#5602).
func stepsCountedByCountersRemoved(steps []game.AnnouncedClause) []int {
	var out []int
	for i := range steps {
		if steps[i].Clause.CountFromCountersRemoved {
			out = append(out, i)
		}
	}
	return out
}

// openCountersCountedSteps returns a copy of `steps` with every
// counters-counted clause opened to 0..most (#5602): the count is not
// known until a payment is chosen, so each (payment, targets) pair is
// judged by countersCountedTargetsFit. With nothing removable the clause
// takes none, held to a Max of 1 with nothing to pick (Max 0 reads as
// unbounded).
func openCountersCountedSteps(steps []game.AnnouncedClause, idx []int, most int) []game.AnnouncedClause {
	out := append([]game.AnnouncedClause(nil), steps...)
	for _, i := range idx {
		c := &out[i].Clause
		c.CountFromCountersRemoved = false
		c.Min, c.Max = 0, max(most, 1)
		if most < 1 {
			c.Zones, c.Players = nil, false
		}
	}
	return out
}

// countersCountedTargetsFit reports whether a target set answers every
// counters-counted step with exactly the payment's total, the engine's
// exact-count check (#5602, CR 602.2b).
func countersCountedTargetsFit(steps []game.AnnouncedClause, idx []int, targets []game.TargetRef, removed int) bool {
	for _, i := range idx {
		n := 0
		for _, t := range targets {
			if t.Kind == game.TargetSelf || t.Kind == game.TargetNone {
				continue
			}
			if t.Mode == steps[i].Mode && t.Slot == steps[i].Slot {
				n++
			}
		}
		if n != removed {
			return false
		}
	}
	return true
}
