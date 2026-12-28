package game

import (
	"slices"

	"github.com/google/uuid"
)

// alternative_cost.go — S22: a cost paid *instead of* a spell's mana
// cost (CR 118.9). The fourth kind of cost the engine models, after
// a spell's mana cost (S15), an activated ability's cost (S21
// sub-PR 2) and an additional cost (S21 sub-PR 5).
//
// The distinction from AdditionalCost is the whole point of the
// file. An additional cost is paid ALONGSIDE the mana cost; an
// alternative cost is paid INSTEAD of it. "Overload {6}{U}" does not
// mean "{1}{U} and also {6}{U}" — it means the spell costs {6}{U}
// and nothing else. Additional costs survive the swap, because CR
// 601.2f is evaluated independently of the cost chosen at 601.2b, so
// a card that charged both would still charge both.
//
// Three things an alternative cost may carry beyond the price,
// because the keywords that grant one rarely stop there:
//
//   - Overload rewrites the targeting clause out of existence
//     ("change 'target' to 'each'"), so paying it must CLEAR the
//     spell's TargetSpec rather than widen it — otherwise the
//     announce gate would still demand a target the spell no longer
//     has. That is ClearsTargets.
//   - Cleave rewrites the clause into a different one ("remove the
//     words in square brackets"), so paying it SWAPS IN another
//     TargetSpec. That is Targets.
//   - Evoke attaches a triggered ability to the permanent's entry
//     ("it's sacrificed when it enters"). That is SacrificeOnEntry.
//
// Modelled as a slice on the card rather than a single struct: a
// card can offer more than one (spree, and the modal-cost cards),
// and growing a struct into a slice later would churn every
// signature.
//
// Modelled as components rather than a parsed cost string, for the
// same reason AbilityCost and AdditionalCost are: the shapes are
// few, and a cost mini-language has to be maintained against a
// handful of cards.

// AlternativeCost is one "you may cast this spell for X rather than
// its mana cost" option.
type AlternativeCost struct {
	// Key is the stable wire identifier the caster names to claim
	// this cost — "overload", "evoke", "cleave". Rides
	// CastSpellParams.AlternativeCost, lands on StackItem.AltCost,
	// and is read back at resolution so a card whose text changes
	// with the cost can branch on it. Required, and unique among a
	// card's alternative costs.
	Key string

	// Label is the clause as printed ("Overload {4}{R}"), shown in
	// the client's picker so the prompt reads like the card rather
	// than like a schema.
	Label string

	// ManaCost is what the caster pays instead of the printed cost,
	// in the same Scryfall brace notation Card.ManaCost uses. Empty
	// means free ("without paying its mana cost") — ParseCost reads
	// an empty string as the zero cost, which is exactly right.
	//
	// Commander tax still applies on top: CR 903.8 adds {2} per
	// prior cast to whatever the cost is, alternative or not. So
	// effectiveCostLocked layers the tax after the swap, not before.
	ManaCost string

	// XIs fixes the spell's X while this cost is claimed: "You may pay
	// {W}{U}{B}{R}{G} rather than pay this spell's mana cost. If you do, X
	// is 5" (Bringer of Green Zenith's Twilight; CR 107.3, CR 601.2b). The
	// caster announces nothing: the cast, its price and the stack item all
	// read X as this number, whatever X the wire carried. Zero leaves X to
	// the caster, as it always was (additive, S82 gap7 f053).
	XIs int

	// Targets replaces the card's target clause when this cost is
	// paid. Cleave's "remove the words in square brackets" turns
	// "counter target spell that wasn't cast from its owner's hand"
	// into "counter target spell" — a different, wider clause, not
	// an absent one. Nil leaves the printed clause alone.
	Targets *TargetSpec

	// ClearsTargets removes the target clause outright — overload's
	// "change 'target' in its text to 'each'". A cast that claims
	// such a cost and still sends targets is rejected rather than
	// ignored: the spell has none, and a client that thinks
	// otherwise is confused about which cost it is paying.
	ClearsTargets bool

	// Condition gates the OFFER — "IF YOU CONTROL A COMMANDER, you
	// may cast this spell without paying its mana cost" (Fierce
	// Guardianship), "IF YOU CONTROL A SWAMP, you may pay 4 life
	// rather than pay this spell's mana cost" (Snuff Out).
	//
	// Checked at announce and again in the view, so an offer the
	// caster cannot take is neither shown nor accepted. Nil means
	// unconditional, which is what overload, evoke and cleave are.
	//
	// Read-only, under g.mu. Added in S28.
	Condition func(g *Game, controller uuid.UUID) bool

	// SpellCondition is Condition for a gate that reads the SPELL being
	// cast: prowl's "a source that ... had any of this spell's creature
	// types" (CR 702.76a, Enigma Thief, #5509). `spell` is the card in the
	// zone it is cast from, read through the zone layers (zone_layers.go),
	// so a type an effect gives it there (Maskwood Nexus, Leyline of
	// Transformation) counts, as the prowl ruling says. Both readers ask it
	// before the card moves (CR 601.2a): the view's offer stamp and
	// CastSpell's validator. A nil spell, a card the engine cannot find,
	// is refused. Nil means no such gate; an offer may carry both.
	//
	// Read-only, under g.mu.
	SpellCondition func(g *Game, controller uuid.UUID, spell *Card) bool

	// Life is a "pay N life" component of the alternative cost (CR
	// 119.4) — Force of Will's 1 life, Snuff Out's 4.
	//
	// A COST, not a drawback: it is validated before anything is
	// paid, so a player below N life cannot claim the offer at all —
	// and #695 made that true of the OFFER as well as the payment.
	// AlternativeCostPayableLocked is the predicate; lifePayableBy is
	// the line, and since #1200 it also carries CR 119.8 — a player
	// whose life total can't change cannot pay any of it. (CR 119.4
	// lets a player pay life down to exactly zero, and the
	// state-based action kills them afterwards — that is a legal, if
	// unwise, Force of Will. The stale 118.4 citation here was the
	// #693 renumbering tail.)
	Life int

	// OpponentGainsLife is "rather than pay this spell's mana cost, you
	// may have an opponent gain N life" (Invigorate, #6256): the amount
	// one opponent the CASTER names gains. The choice rides
	// CastSpellParams.AltCostOpponent, the way gift's recipient and an
	// "an opponent gains 5 life" splice cost's do
	// (SpliceCost.OpponentGainsLife), and it is paid as that opponent's
	// life change through gainLifeAsCostLocked — one the CR 614 window
	// sees, and one an opponent who cannot gain life cannot be given (CR
	// 614.17b), so such a player is not offered and the offer is
	// withheld when no opponent is left who could gain it (CR 118.3).
	//
	// The card's own gate ("if you control a Forest") is a Condition,
	// not part of this.
	OpponentGainsLife int
	// RevealHand is "you may reveal your hand rather than pay this
	// spell's mana cost" (Land Grant, #6214): the whole payment is
	// showing the hand to every player, which costs nothing material and
	// is therefore always payable. The card's own gate ("if you have no
	// land cards in hand") is a Condition, not part of this.
	//
	// Paid in payAlternativeCostLocked, with the spell already on the
	// stack, so the hand every seat sees is the one that paid: the
	// Land Grant itself has left it (CR 601.2a).
	RevealHand bool

	// EachOtherPlayerGainsLife is "rather than pay this spell's mana
	// cost, you may have each other player gain N life" (Reverent
	// Silence's 6, Skyshroud Cutter's 5, #6214). A cost like Life, but
	// paid by the other players gaining rather than by the caster losing
	// — so nothing withholds the offer: a player who cannot gain life
	// simply gains none, and the cost is still paid (CR 118.9 lists no
	// payability test for it beyond the gain being possible).
	EachOtherPlayerGainsLife int

	// Energy is a "pay N {E}" component of the alternative cost (CR
	// 107.14, CR 118.9): Nissa, Worldsoul Speaker's eight, Primal
	// Prayers' one, and Amped Raptor's "an amount of {E} equal to its
	// mana value" (ADR 0129 §5, PR 4). Removed from the caster through
	// payEnergyLocked, the one path that pays energy, with the cast's
	// other non-mana costs.
	//
	// A COST, like Life: AlternativeCostPayableLocked withholds the
	// offer from a caster short of it (CR 118.3) and the announce
	// validator refuses the claim. Never waived: Cast anyway and the
	// permissive posture decide only the mana (ADR 0129 §4).
	Energy int

	// SpendOnlySources is "Spend only mana produced by <sources> to cast
	// it this way" (Security Rhox's Treasures, #2575): the mana paid
	// while this cost is claimed must come from one of these kinds of
	// source. The card-wide Spec.SpendOnlySources (#2556, ADR 0040's
	// 2026-10-07 amendment) restricts every way of casting the card;
	// this restricts only this one. ManaSpendForCastParams reads it into
	// the cast's ManaSpendContext.SourceOnly, so the pool
	// (allowsToken), the auto-tapper (excludeNonQualifyingSourcesLocked),
	// internal/legal's probe and the preview hold the payment to it
	// exactly as they hold the card-wide one. Catalog data on a printed
	// offer; effects refuses it beside a card-wide restriction, since one
	// payment has one SourceOnly.
	SpendOnlySources ManaSourceKinds

	// ExileFromHand is "exile a blue card from your hand" (Force of
	// Will) or "exile a white card from your hand" (Solitude's evoke
	// cost), as a spec matched against the caster's hand. The caster
	// names the card in CastSpellParams.AltCostIDs.
	//
	// The spell being cast is never a legal choice: CR 601.2a moves
	// it to the stack before costs are paid, so it is no longer in
	// hand. Force of Will cannot pitch itself.
	//
	// The count is the spec's Min, one when unset — the same reading
	// ExileFromGraveyard's N has. Commandeer's "exile two blue cards
	// from your hand" is a spec of Min 2 (#1745); every other pitch
	// names one card.
	//
	// #3175: the spec may carry ManaValueEqualsX — Shining Shoal's "exile
	// a white card with mana value X from your hand rather than pay this
	// spell's mana cost". That makes the price an alternative cost that
	// INCLUDES X (CR 107.3a), so CR 107.3b does not lock X at 0: the
	// caster announces X (CR 601.2b) and the named card's mana value must
	// equal it. The offer is shown whenever a matching card of any mana
	// value is in hand, since X is the caster's to choose (PaymentDefinesX).
	ExileFromHand *TargetSpec

	// ReturnToHand is "return an Island you control to its owner's
	// hand" (Daze), matched against the caster's permanents. Also
	// named in CastSpellParams.AltCostIDs.
	//
	// The count is the spec's Min, one when unset (#5837): Gush's
	// "return two Islands you control to their owner's hand" is a spec
	// of Min == Max == 2, and the caster names exactly that many
	// distinct permanents. A board with fewer can't pay it (CR 118.3),
	// so the offer is not shown. Each goes to its owner's hand (CR
	// 400.3), with the spell already on the stack (CR 601.2h).
	ReturnToHand *TargetSpec

	// ExileFromGraveyard is escape's "Exile N other cards from your
	// graveyard" (CR 702.138a) — the half of the escape cost that is
	// not mana, and the reason escape is priced rather than merely
	// permitted. Added in S29.
	//
	// The COUNT is the spec's Min (which equals its Max): "exile five
	// other cards" is one five-slot payment, not five one-slot ones,
	// and the caster names all five in CastSpellParams.AltCostIDs.
	// The spell being cast is never among them — CR 601.2a has
	// already moved it to the stack, which is precisely what the
	// printed word "other" means, so nothing has to special-case it
	// beyond the castID guard every card component already carries.
	//
	// Matched against the CASTER's graveyard only ("your graveyard"),
	// the same way ExileFromHand is matched against their hand. That
	// it happens to be the zone the cast also comes out of is a
	// coincidence of escape rather than a rule: FromZone is the
	// place, this is the price, and the two are still independent.
	ExileFromGraveyard *TargetSpec

	// GraveyardTopOnly narrows ExileFromGraveyard to the topmost N
	// cards of the caster's graveyard that match it (#6194: Spinning
	// Darkness's "You may exile the top three black cards of your
	// graveyard rather than pay this spell's mana cost"). The cards are
	// not the caster's to pick (CR 404.2, the pile's order): the walk
	// offers exactly those, and the validator refuses any other. With
	// fewer than N matches it can't be paid, as before. False is every
	// offer before it, additive.
	GraveyardTopOnly bool

	// Sacrifice is a "sacrifice N <permanents>" component of the
	// price — Dread Return's "Flashback—Sacrifice three creatures",
	// Fireblast's "you may sacrifice two Mountains rather than pay this
	// spell's mana cost" (#1727). Added after the four card components
	// above, and the first of them that pays with a SACRIFICE: a
	// ReturnToHand with a graveyard destination would emit no
	// EventSacrifice, so Blood Artist would never see the three
	// creatures Dread Return ate.
	//
	// The clause is the SAME shape the additional cost's sacrifice and
	// the activated ability's SacrificeOther carry — a TargetSpec over
	// permanents whose count is its Min == Max, built by effects'
	// sacrificeSpec — and it is validated by the same
	// validateSacrificeCostLocked those two use: exactly N, all
	// distinct, each on the battlefield under the CASTER's control (CR
	// 701.21a) and each matching the clause. Matched, never targeted
	// (CR 601.2h), so hexproof does not hide your own creature from
	// your own flashback cost.
	//
	// The caster names the permanents in CastSpellParams.AltCostIDs,
	// not SacrificeIDs: they pay THIS offer, which vanishes when the
	// caster declines it, and SacrificeIDs is the additional cost's
	// list — the one PaidCost.Sacrificed and a per-sacrifice discount
	// (CostQuery.Sacrificing) count. Paid with the spell already on the
	// stack and as one simultaneous exit (payCostSacrificesLocked), so
	// every dies trigger lands ABOVE the spell, and a countered Dread
	// Return leaves the three creatures dead.
	//
	// A fixed count only: effects.Register refuses "sacrifice X" and
	// "any number" here, because no printed alternative cost has a
	// variable sacrifice that the announce path could price.
	Sacrifice *TargetSpec

	// ExilePermanents is a second, battlefield component of an offer
	// whose card component is elsewhere (S9-12): Lunar Hatchling's
	// "Escape—{4}{G}{U}, Exile a land you control, Exile five other cards
	// from your graveyard". The mandatory additional cost's clause and
	// list (#3402): the caster names the permanents on
	// CastSpellParams.ExilePermanentIDs, the claimed offer joins the
	// cast's payment plan (altCostPlanPayments), so the one validator and
	// the one payer see it, and AlternativeCostPayableLocked withholds
	// the offer while nothing could pay it (CR 118.3). Data, no func.
	// effects.Register allows it only on an offer that is not beside a
	// mandatory exile-a-permanent cost (one list cannot pay two).
	ExilePermanents *ExilePermanentsCost

	// ReducedBySacrificedManaValue is emerge's "its total cost is reduced
	// by an amount of generic mana equal to the sacrificed creature's
	// mana value" (CR 702.119a, ADR 0135 §4, #2416). Only beside a
	// Sacrifice of exactly one permanent; effects.Register refuses it
	// anywhere else.
	//
	// CR 702.119c settles the permanent as the cost is chosen (601.2b)
	// and CR 601.2f totals the cost while it is still on the
	// battlefield, so the reduction is a cost REDUCTION: the pricer reads
	// the named permanent's mana value into CostQuery.AltSacrificeManaValue
	// and applyCostModifiersLocked takes it off the generic part (CR
	// 118.7a) with the board's other reductions, after the increases and
	// the commander tax and never below {0} (CR 601.2f). The price
	// therefore depends on which permanent is named, and every reader of
	// it (the payment, the auto-tap preview, the view's per-candidate
	// price and the enumerator) prices from CastSpellParams.AltCostIDs.
	ReducedBySacrificedManaValue bool

	// ReducedByTappedPower is harmonize's "If you cast this spell using
	// its harmonize ability, its total cost is reduced by an amount of
	// generic mana equal to the tapped creature's power" (CR 702.180a,
	// #3931, ADR 0135 amendment 2026-10-16). Only beside a TapOthers of
	// up to one creature (TapOthersCost.UpTo, Count 1); effects.Register
	// refuses it anywhere else.
	//
	// Emerge's shape with a tap for a sacrifice: CR 702.180b chooses
	// the creature as the cost is chosen (601.2b) and taps it as the
	// total is paid (601.2h), so CR 601.2f totals the cost while it is
	// untapped and on the battlefield. The pricer reads its power
	// (clamped at zero) into CostQuery.AltTappedPower and
	// applyCostModifiersLocked takes it off the generic part with the
	// board's reductions. Naming no creature is a legal payment and
	// reduces nothing.
	ReducedByTappedPower bool

	// DiscardFromHand is retrace's "discarding a land card in addition
	// to paying its other costs" (CR 702.81a, #2528): a card from the
	// caster's HAND, named in CastSpellParams.AltCostIDs and DISCARDED
	// rather than exiled, so a discard payoff (Waste Not, Mary Read and
	// Anne Bonny, Marauding Mako) sees it and a graveyard card (Wrenn
	// and Six's own land, Crucible) gets it. The spec's Min is the count,
	// one when unset; no printed cost discards more.
	//
	// It is an ALTERNATIVE-cost field carrying an ADDITIONAL cost's
	// rule, and the one place the model bends (ADR 0066, 2026-10-07
	// amendment). Retrace is not an alternative cost (CR 702.81a): the
	// mana cost is still paid. The offer is built to say so — ManaCost
	// is the card's printed cost, never empty — and claiming it is what
	// opens the graveyard, so the discard is owed exactly when the cast
	// is a retrace cast and never on the hand cast of the same card.
	// What the model gives up is combining retrace with another
	// alternative cost on one cast, which no card in the catalog can do.
	//
	// The spell being cast is never a legal discard: CR 601.2a has
	// already moved it to the stack, and it is not in hand anyway.
	//
	// ADR 0135 §2 (#2412) also uses it for a true alternative cost:
	// Snag's "You may discard a Forest card rather than pay this spell's
	// mana cost" is an offer with an empty ManaCost and this component
	// (effects.DiscardInstead). Foil's "an Island card and another card"
	// is two cards under a set rule (TargetSpec.EachOf), which the
	// validator and the payability check read from the hand.
	DiscardFromHand *TargetSpec

	// DiscardSharesColorWithSpell narrows a DiscardFromHand component to
	// a card that shares a colour with the SPELL being cast (#6214,
	// Dream Halls' granted "discard a card that shares a color with that
	// spell"). The colours are the spell's as it is cast, read off the
	// stack object, so an effect that changed them counts. Unused by
	// every other offer.
	DiscardSharesColorWithSpell bool

	// Forage marks the non-mana payment of this cost as a forage (CR
	// 701.61a): exile three cards from your graveyard, or sacrifice a Food
	// (Osteomancer Adept's "cast creature spells from your graveyard by
	// foraging in addition to paying their other costs"). Paying it emits
	// EventForage, which "whenever you forage" watches. Runtime only.
	Forage bool

	// TapOthers is "tap N untapped [permanents] you control" as the price
	// (CR 118.9, ADR 0135 §1, #2030): Orim's Cure's creature, Battle
	// Screech's three white creatures, Zahid's artifact. The same struct
	// an activated ability's cost carries (#758), so the options walk,
	// the validator and the payer are the ones abilities already use:
	// untapped (CR 118.3, 701.26a), under the caster's control, matched
	// without targeting, and with no summoning-sickness check (CR 302.6:
	// tapping a creature to pay a spell's cost is not the {T} symbol).
	// The permanents ride CastSpellParams.AltCostIDs, which the
	// auto-tapper already leaves alone (CastAutoTapExclusions), so
	// Sephara's {W} can't be paid by a creature tapped for her price.
	//
	// ExcludeSource and the X count are refused by effects.Register: the
	// spell is not on the battlefield, and no printed alternative cost
	// taps X.
	TapOthers *TapOthersCost

	// Behold is "behold N <quality>" as part of the price (CR 701.4a,
	// #4689): Kindle the Inner Flame's "Flashback—{1}{R}, Behold three
	// Elementals". The caster names BeholdCount DISTINCT objects on
	// CastSpellParams.AltCostIDs, each a matching permanent they control
	// or a matching card in their hand, through the one candidate walk
	// the additional cost's behold reads (RevealCostOptionsForEffect), so
	// a changeling counts and the spell itself, already on the stack (CR
	// 601.2a), never does. Paying it reveals the hand cards to the table
	// and moves nothing (payBeholdLocked); a chosen permanent is neither
	// revealed nor tapped. The auto-tapper still leaves the named objects
	// alone, as it does every alt_cost_ids pick (CastAutoTapExclusions). It
	// is a card component like the six above, so effects.Register refuses
	// it beside another one. Built with effects.FlashbackBehold.
	Behold *RevealCost

	// BeholdCount is how many objects Behold names: the printed N.
	// Zero reads as one.
	BeholdCount int

	// CollectEvidence is "collect evidence N rather than pay the mana
	// cost" (CR 701.59a; Conspiracy Unraveler's granted "You may collect
	// evidence 10 rather than pay the mana cost for spells you cast"):
	// the graveyard clause collect evidence is (CollectEvidenceCost), as
	// the WHOLE price. The caster names any number of their own
	// graveyard cards with total mana value N or more on
	// CastSpellParams.AltCostIDs, validated by the exile-cards validator
	// every other collect evidence reads, so a pick below the floor is
	// refused and a caster whose graveyard falls short can't claim the
	// offer (CR 701.59b). The spell being cast is on the stack (CR
	// 601.2a), so a card cast from the graveyard can't pay for itself.
	// Paying it exiles the cards with the spell on the stack and emits
	// EventCollectEvidence. It is not the spell's own optional collect
	// evidence cost: "if evidence was collected" never reads it (CR
	// 701.59c). A card component like the seven above, so
	// effects.Register refuses it beside another one.
	CollectEvidence *ExileCost

	// ExileAnyFromGraveyard is escape's graveyard exile when it prints no
	// count but a floor on the cards named (#6084): Nethergoyf's "Escape—
	// {2}{B}, Exile any number of other cards from your graveyard with
	// four or more card types among them" (CR 702.138a). An AnyNumber
	// graveyard ExileCost with a CardTypesAtLeast floor: the caster names
	// any number of their own graveyard cards on CastSpellParams.AltCostIDs,
	// validated by the exile-cards validator (validateExileCardsCostLocked),
	// whose FloorMet refuses a set short of the floor (CR 601.2h), and a
	// graveyard whose cards hold too few types between them can't claim the
	// offer (CR 118.3). The spell being cast is on the stack (CR 601.2a),
	// which is what "other" means. Paid as escape's fixed count is (the
	// same exile route and CR 607.2q link), not as collect evidence: no
	// EventCollectEvidence. A card component like the eight above, so
	// effects.Register refuses it beside another one. Build it with
	// effects.EscapeWithCardTypes. Nil for every offer before it, additive.
	ExileAnyFromGraveyard *ExileCost

	// RemoveCounters is "by removing N counters from among creatures you
	// control in addition to paying its other costs" (#5390, CR 601.2b,
	// 601.2h): Quilled Greatwurm's graveyard cast. It is the activated
	// ability's counter component (AbilityCost.RemoveCounters, #625,
	// #789, #943), carried by a cast: the same option walk
	// (CounterCostOptionsForEffect), validator
	// (validateCounterRemovalLocked) and payer (payCounterRemovalLocked),
	// with the spell being cast as the "source" the walk is asked about.
	// The cast is not on the battlefield, so the self form has nothing to
	// name; effects.Register holds the component to the among form with a
	// "from" clause and a fixed count.
	//
	// It is not a card component: the payment rides cast_spell's own
	// counter_source_ids / counter_counts / counter_kind / counter_kinds
	// (CastSpellParams.CounterSourceIDs and friends), the names
	// activate_ability already uses, and never alt_cost_ids. A caster who
	// cannot remove N counters in all cannot claim the offer (CR 118.3):
	// AlternativeCostPayableLocked withholds it, and announce refuses a
	// payment that does not total exactly N. The counters come off with
	// the spell already on the stack, before any other board cost, so a
	// creature both drained and sacrificed by the one cast pays both.
	//
	// #5679: the count may be the caster's to announce (Variable, with N
	// the floor) — Light Up the Night's "Flashback—{3}{R}, Remove X
	// loyalty counters from among planeswalkers you control. If you cast
	// this spell this way, X can't be 0." That X is the spell's X: the
	// offer is an alternative cost that includes X (CR 107.3a), so CR
	// 107.3b does not lock X at 0 (CountersDefineX, PaymentDefinesX), the
	// caster announces X (CR 601.2b) and the payment must total exactly
	// it. The printed floor is N, so "X can't be 0" is N: 1.
	RemoveCounters *CounterRemovalCost

	// PayLabel is the picker's prompt copy for the card component —
	// ExileFromHand, ReturnToHand, ExileFromGraveyard, DiscardFromHand,
	// Sacrifice, TapOthers or Behold ("a blue card", "an Island you
	// control", "three creatures"). Empty falls back to Label.
	PayLabel string

	// SacrificeOnEntry is evoke's "it's sacrificed when it enters".
	// Modelled as what CR 702.74a says it is — a triggered ability —
	// rather than as an immediate sacrifice inside the resolution.
	// The difference is observable and is the entire reason to evoke
	// a Slithermuse: the sacrifice uses the stack, so opponents get
	// a window, and the creature's own leaves-the-battlefield
	// trigger goes on the stack above nothing and draws the cards.
	SacrificeOnEntry bool

	// FromZone binds this offer to one cast source zone (S29). The
	// zero value — the overwhelming majority — means "from hand",
	// which is where overload, evoke and cleave are paid.
	//
	// Flashback and escape set ZoneGraveyard, and that single field
	// is what makes them alternative costs rather than a new kind of
	// thing: "cast this from your graveyard for {2}{R}" is a price
	// plus a place. The binding cuts BOTH ways and both halves
	// matter. A cast out of the graveyard may not claim overload,
	// and a cast out of hand may not claim flashback — the second
	// being the one that would hand the player a cheaper Faithless
	// Looting for free.
	//
	// A card that declares a bound offer must also list the zone in
	// Spec.CastableZones; Register panics otherwise, because an
	// offer bound to a zone the card cannot be cast from is
	// unclaimable and the card file meant one or the other.
	FromZone ZoneKind

	// OrCommandZone lets an offer bound to the hand (FromZone) be claimed
	// from the command zone as well. A commander is cast from there for
	// any alternative cost it prints (CR 118.9, 903.8), so a card that
	// binds its ordinary mutate or blitz offer to the hand only to tell it
	// from a second, graveyard one (Brokkos, Sabin) sets it. An offer whose
	// own text says "from your hand" (warp, miracle) never does.
	OrCommandZone bool

	// ExileOnLeavingStack is flashback's "if the flashback cost was
	// paid, exile this card instead of putting it anywhere else any
	// time it would leave the stack" (CR 702.34a).
	//
	// It is the half of flashback that keeps it from being infinite,
	// and it is a REPLACEMENT rather than an exile bolted onto the
	// resolution — the difference is observable on every path out of
	// the stack that isn't a resolution. A flashed-back spell that
	// fizzles is exiled. A flashed-back spell answered by Hinder is
	// exiled rather than shuffled into its owner's library, because
	// CR 614 replaces the counter's destination too.
	//
	// Escape does NOT set this: an escaped Uro exiles itself through
	// its own printed text, and an escaped Kroxa does not exile at
	// all. Flashback is the keyword that carries the clause.
	ExileOnLeavingStack bool

	// ExileInsteadOfGraveyard is the narrower "if that spell would be
	// put into your graveyard, exile it instead" a granted cast carries
	// (CastPermission.ExileInsteadOfGraveyard, #3863): only a move to
	// its owner's graveyard is replaced. Stamped onto the stack item.
	ExileInsteadOfGraveyard bool

	// BottomInsteadOfGraveyard is the same clause with the owner's
	// library bottom as the destination (CastPermission.
	// BottomInsteadOfGraveyard, Quintorius, Loremaster). Stamped onto the
	// stack item.
	BottomInsteadOfGraveyard bool

	// WarpExile is warp's "exile this permanent at the beginning of
	// the next end step, then you may cast it from exile on a later
	// turn" (CR 702.185a).
	//
	// The sibling of SacrificeOnEntry, and modelled the same way:
	// the cost attaches a clause to the permanent's ENTRY, and the
	// clause uses the ordinary machinery rather than a bespoke one.
	// Evoke queues a triggered ability; warp schedules a CR 603.7
	// delayed trigger, and the grant it leaves behind is the same
	// CastPermission airbend uses — CR 611.2b's "for as long as it
	// remains exiled" (Duration.WhileInZone) with a NotBeforeSeq
	// floor for the "on a later turn" clause.
	//
	// A warped creature is therefore a two-for-one paid in tempo:
	// the cheap body now, the real body later. Nothing about the
	// second cast is special — it is an ordinary cast from exile,
	// for the printed mana cost, through the same grant the impulse
	// button already renders.
	WarpExile bool

	// Dash is dash's "it gains haste, and it's returned from the
	// battlefield to its owner's hand at the beginning of the next end
	// step" (CR 702.109a, #3172). The third sibling of SacrificeOnEntry
	// and WarpExile, with the same shape: the clause attaches to the
	// permanent's ENTRY and uses ordinary machinery — a scoped haste
	// effect and a CR 603.7 delayed trigger (dash.go). Set it with
	// effects.Dash, never by hand: a hand-rolled {1}{R} offer would be a
	// discounted creature that keeps its haste and never goes home.
	Dash bool

	// Blitz is blitz's "it gains haste and 'When this creature dies,
	// draw a card.' Sacrifice it at the beginning of the next end step"
	// (CR 702.152a, #3772). Dash's sibling with the same shape: the
	// clause attaches to the permanent's ENTRY — one layer-6 scoped
	// effect granting haste and the BlitzDrawGrant bundle, and a CR 603.7
	// delayed sacrifice (blitz.go). Set it with effects.Blitz, never by
	// hand: a hand-rolled offer would be a discounted creature that keeps
	// its haste and never dies.
	Blitz bool

	// Sneak is sneak's two riders (CR 702.190, #4586), set with
	// effects.Sneak, never by hand. The price is ManaCost plus the
	// ReturnToHand component narrowed to an unblocked creature you
	// control; this bit adds what the price alone cannot say:
	//
	//   - the window (CR 702.190a): the offer may be claimed only in its
	//     caster's own declare blockers step, any time they could cast an
	//     instant then. CastTimingForOfferOpenLocked reads it, so
	//     CastSpell, the enumerator and the view agree (sneak.go);
	//   - the entry (CR 702.190b): a permanent spell cast this way enters
	//     tapped and attacking whatever the returned creature was
	//     attacking. The cast reads that defender before the return
	//     clears it and keeps it on PaidCost.ReturnedAttacking, ninjutsu's
	//     field; the resolution seeds both onto the entry event.
	Sneak bool

	// EntersWithCounterName / EntersWithCounterCount is "this
	// creature escapes with a +1/+1 counter on it" (CR 702.138c) —
	// the clause most escape creatures print directly under the
	// cost, and the reason an escaped Voracious Typhon is a 7/7
	// rather than the 4/4 in the corner. Added in S29.
	//
	// It hangs off the COST for the same reason SacrificeOnEntry and
	// WarpExile do: it happens only when that cost was paid, and the
	// resolving StackItem is the last place that fact is reachable.
	// A card-level declaration would have to be re-checked against
	// the cost anyway, and would fire on a Typhon reanimated out of
	// the graveyard, which never escaped anything.
	//
	// The counter is a NAME rather than a bare number because
	// "escapes with a flying counter" is printed too (Tizerus
	// Charger), even though "+1/+1" is the case that matters.
	//
	// Applied through the CR 614 entry pipeline — the same
	// ReplacementEvent.EntersWithCounters map the card-printed clause
	// writes (Hangarback Walker's X, Etched Oracle's sunburst; see
	// entry_counters.go) — rather than stapled on after the permanent
	// lands. So a creature escaping under Doubling Season
	// gets twice the counters (CR 616), and an ETB trigger already
	// sees them.
	EntersWithCounterName  string
	EntersWithCounterCount int

	// FaceDown is CR 708.4: paying this cost casts the card FACE
	// DOWN. Morph's "you may cast this card as a 2/2 face-down
	// creature spell for {3}" (CR 702.37b), megamorph's (CR 702.37b)
	// and disguise's (CR 702.168a) — nil for every other alternative
	// cost in the game.
	//
	// The sixth clause a keyword staples to a price, and the one that
	// changes what the SPELL IS rather than what it costs or what it
	// targets. `alt.FaceDown != nil` is the predicate CastSpell
	// branches on, once, and everything after that line reads the
	// CR 708.2 object because CatalogKey has gone silent for it
	// (ADR 0069 decision 4, ADR 0082 decision 2).
	//
	// It carries the price of turning the permanent back up as well,
	// and that is deliberate — see FaceDownCast.
	FaceDown *FaceDownCast

	// RequiresGrant makes this printed offer claimable only while a
	// live CastPermission for the card OBJECT carries the same Key —
	// miracle's "when you reveal this card this way, you may cast it
	// by paying [cost]" (CR 702.94a, #1665). The offer is the PRICE;
	// the permission the miracle trigger's resolution grants is the
	// RIGHT to pay it, and without it a Terminus in a hand is not
	// castable for {W}.
	//
	// Checked by validateCastPathLocked, which CastSpell and
	// CastOffersForLocked (the view's stamp and the bot's offer list)
	// both call, so an offer this gates is neither shown, enumerated
	// nor accepted. See miracle.go.
	RequiresGrant bool

	// RequiresDiscardedThisTurn makes this printed offer claimable only
	// while the player discarded THIS card object this turn — Mayhem's
	// "as long as you discarded this card this turn, you may cast it
	// from your graveyard by paying [cost]" (CR 702.187b, #4628). The
	// record is Game.DiscardedThisTurn: per object (CR 400.7), so a card
	// that left the graveyard and came back is a new object that was not
	// discarded, and flushed with the turn tally.
	//
	// Checked by validateCastPathLocked beside RequiresGrant, so it
	// holds for the engine, the view's offer stamp and the bot's offer
	// list alike, and under a permission that opens the same zone (a
	// Yawgmoth's Will in front of a card that was milled) too. The card
	// still opens its own graveyard through Spec.CastableZonesIf with
	// effects.MayhemCastableZone; this flag is what keeps the PRICE from
	// being claimed where only another permission opens the zone.
	RequiresDiscardedThisTurn bool

	// CastsFace is the face this offer casts — disturb's "you may cast
	// this card TRANSFORMED from your graveyard" (CR 702.146a, ADR 0107
	// §4). Zero, the overwhelming majority, casts the face the caster
	// chose, exactly as before.
	//
	// The seventh clause a keyword staples to a price, and the second,
	// after FaceDown, that changes what the SPELL IS. The offer is
	// printed on the FRONT face, so it is read off the card as it sits
	// in its zone (CR 712.8a: a double-faced card in a graveyard has
	// only its front face's characteristics), and claiming it puts the
	// card on the stack back face up (CR 712.11a) with only the back
	// face's characteristics (CR 712.8c). CR 712.11d is the rule that
	// joins the two halves: the front face's ability "is also
	// considered when evaluating that spell to determine if it can be
	// cast", so the zone and the price come from the front face
	// (castOfferByKey, castPathKey) and every other announce gate — the
	// target clause, the timing, the cast restrictions — reads the back.
	//
	// faceForCastLocked turns the claim into the face, and refuses it
	// on a card that is not a `transform` card or has no such face.
	// effects.Register refuses it on a back-face entry, since CR
	// 702.146a puts disturb on the front face.
	CastsFace int

	// Granted marks an offer a battlefield static applies to the spell
	// rather than one the card prints (ADR 0118 §3, #2163: Jodah,
	// Archmage Eternal's {W}{U}{B}{R}{G}, Omniscience's free cast).
	// Set only on the copies grantedAlternativeCostsLocked derives, and
	// read by validateCastPathLocked, which lets a granted offer be
	// claimed only where the printed mana cost could be paid (CR
	// 118.9a). Never serialised: an offer is catalog data built per
	// query, and a claim reaches the stack as its key alone.
	Granted bool

	// FromPermission marks the offer CastPermission.AlternativeCostFor
	// synthesised: the price a cast permission charges under its own
	// key (#3785). A claim of it is made BY the permission, which is
	// what castUsesGrantLocked answers even when the card also opens
	// its own zone (a flashback card cast through Emet-Selch's grant).
	// Never serialised: built per query.
	FromPermission bool

	// onceEachTurnKey is the TurnTally.GrantedAltCostsClaimed key a
	// claim of this granted offer spends (#3174, GrantedAlternativeCost.
	// OnceEachTurn): set only on a derived copy, naming the source
	// object that made it. Never serialised.
	onceEachTurnKey string

	// AsThoughFlash is "if you cast a spell this way, you may cast it as
	// though it had flash" (Primal Prayers, ADR 0129 §5). CR 601.3c: an
	// effect that lets a spell be cast as though it had flash only if an
	// alternative cost is paid lets its caster BEGIN to cast it at
	// instant speed. So a claim of this offer opens the instant-speed
	// window and a cast of the same card for its printed cost does not.
	// Read by CastTimingForOfferOpenLocked, which CastSpell, the bot
	// enumerator and the view's per-offer timing stamp all call. A
	// per-player restriction (Teferi, Time Raveler) still closes it, as
	// for any other flash grant (CR 101.2).
	AsThoughFlash bool

	// XCeiling is a ceiling on the X announced WHILE THIS OFFER IS
	// CLAIMED — "you may cast this spell as though it had flash if X is
	// 3 or less" (Silver Scrutiny, #3225). Zero, the overwhelming
	// majority, is no ceiling; Register refuses a negative.
	//
	// CR 601.3b: an effect that lets a spell with certain qualities be
	// cast as though it had flash lets its caster BEGIN to cast it at
	// instant speed when a choice made while casting could give it those
	// qualities, and the condition is then checked against the
	// announcement. So the offer is the spell's printed cost with
	// AsThoughFlash, and this field is the condition: an X above it is
	// refused under the claim (castSpellLocked), the enumerator never
	// offers one (legal/x.go) and the view stamps the ceiling on the
	// offer as `x_max` so the X picker stops at it. The sorcery-speed
	// cast for the printed cost carries no such limit — it is not the
	// offer — which is the whole point of modelling the condition on
	// the offer rather than on the card (Spec.XCeiling).
	//
	// Folded with a printed Spec.XCeiling by SpellXCeilingForOfferLocked,
	// keeping the smaller. Charges nothing, so duplicatesListedPrice
	// treats an offer carrying one as more than a price.
	XCeiling int

	// Bestow is CR 702.103's "cast it bestowed": paying this cost makes
	// the spell an Aura enchantment with enchant creature and not a
	// creature (CR 702.103b), as it is put onto the stack and for every
	// gate after the claim (CR 702.103d). Its target is the enchant
	// creature clause, which effects.Bestow puts on Targets. The spell
	// that resolves attaches to it, or becomes a creature spell if the
	// target is illegal (CR 702.103e, 608.3b), and the Aura it becomes
	// stays on the battlefield as a creature when it becomes unattached
	// (CR 702.103f). ADR 0141; the rules side is bestow.go.
	//
	// The third clause, after FaceDown and CastsFace, that changes what
	// the spell IS rather than what it costs.
	Bestow bool

	// Purpose is what the spell does when cast for this cost, where
	// that differs from the card's own (ADR 0126 §6): overload turns
	// Cyclonic Rift into a bounce sweep. Zero for a cost that leaves the
	// spell's effect alone; the card's Purpose then applies. Catalog
	// data for the view; the engine never reads it.
	Purpose Purpose
}

// CastFaceOf returns the card as a cast claiming this offer puts it on
// the stack: turned to CastsFace for a disturb offer (CR 712.11a),
// bestowed for a bestow offer (CR 702.103b, ADR 0141), and unchanged
// for every other offer and for nil.
//
// The bot enumerator and the view stamp read the card through this so
// that the target clause, the timing and the cast gate they judge are
// the back face's, or the Aura spell's (CR 702.103d) — the same object
// CastSpell materialises before it asks them. Nil-safe.
func (a *AlternativeCost) CastFaceOf(c Card) Card {
	if a == nil {
		return c
	}
	if a.Bestow {
		c.Bestowed = true
	}
	if a.CastsFace == 0 || c.ActiveFace == a.CastsFace {
		return c
	}
	c.SetFace(a.CastsFace)
	return c
}

// cardComponent returns the card-shaped half of this cost: the spec
// candidates are matched against, the zone they are named out of,
// and how many the caster must name. (nil, "", 0) for a cost whose
// only components are mana and life.
//
// One accessor rather than three call sites' worth of if-ladders,
// because escape made the count vary: every pre-S29 component named
// exactly one card, and "exile five other cards from your graveyard"
// is the first that does not. Nil-safe.
func (a *AlternativeCost) cardComponent() (*TargetSpec, ZoneKind, int) {
	if a == nil {
		return nil, "", 0
	}
	switch {
	case a.ExileFromHand != nil:
		n := a.ExileFromHand.Min
		if n < 1 {
			n = 1
		}
		return a.ExileFromHand, ZoneHand, n
	case a.DiscardFromHand != nil:
		// #5458 (S82): "Discard X cards" (Conflagrate's flashback) has no
		// printed count; it is the announced X, as for the graveyard
		// exile below.
		if a.DiscardFromHand.CountFromX {
			return a.DiscardFromHand, ZoneHand, 0
		}
		n := a.DiscardFromHand.Min
		if n < 1 {
			n = 1
		}
		return a.DiscardFromHand, ZoneHand, n
	case a.ReturnToHand != nil:
		// #5837: the count is the spec's Min, one when unset, as for a
		// pitch — Daze's one Island, Gush's two, Thwart's three.
		n := a.ReturnToHand.Min
		if n < 1 {
			n = 1
		}
		return a.ReturnToHand, ZoneBattlefield, n
	case a.ExileFromGraveyard != nil:
		// #6122: "Exile X cards from your graveyard" (Summons of Saruman's
		// flashback) has no printed count; it is the announced X, which
		// the validator reads (AltCostCountFromX).
		if a.ExileFromGraveyard.CountFromX {
			return a.ExileFromGraveyard, ZoneGraveyard, 0
		}
		n := a.ExileFromGraveyard.Min
		if n < 1 {
			n = 1
		}
		return a.ExileFromGraveyard, ZoneGraveyard, n
	case a.Sacrifice != nil:
		// #1727: the count every other sacrifice cost reads, off the
		// same clause shape (#747) — Register holds it to a fixed
		// count, so this is the printed N.
		return a.Sacrifice, ZoneBattlefield, SacrificeCostCount(a.Sacrifice)
	case !a.TapOthers.Empty():
		// ADR 0135 §1: a fixed count (Register refuses the X form), of
		// permanents on the battlefield; altCostCardOKLocked adds the
		// untapped check a sacrifice or a return does not need.
		return a.TapOthers.Filter, ZoneBattlefield, a.TapOthers.Count
	}
	return nil, "", 0
}

// beholdComponent returns the behold half of the price (#4689) and how
// many objects it names, or (nil, 0). It sits beside cardComponent rather
// than inside it because a behold is paid from two zones at once — the
// hand and the battlefield (CR 701.4a) — and names its candidates through
// the reveal walk, not a TargetSpec. Nil-safe.
func (a *AlternativeCost) beholdComponent() (*RevealCost, int) {
	if a == nil || a.Behold == nil {
		return nil, 0
	}
	if a.BeholdCount < 1 {
		return a.Behold, 1
	}
	return a.Behold, a.BeholdCount
}

// Beholds reports whether this offer's card component is a behold
// (#4689): its picks are shown or chosen, never spent. Nil-safe.
func (a *AlternativeCost) Beholds() bool {
	rc, _ := a.beholdComponent()
	return rc != nil
}

// PaymentDefinesX reports whether this offer's card component is bound
// to the announced X — Shining Shoal's "a white card with mana value X"
// (#3175, CR 107.3a). Such an offer is an alternative cost that includes
// X, so CR 107.3b leaves the X announcement open (CastCost.AltIncludesX),
// and the payment validator holds the named card's mana value to it.
// Nil-safe.
//
// #5679: so is an offer that removes X counters (CountersDefineX), where
// the number removed is the X.
func (a *AlternativeCost) PaymentDefinesX() bool {
	if a.CountersDefineX() || a.CardCountFromX() {
		return true
	}
	spec, _, _ := a.cardComponent()
	return spec != nil && spec.ManaValueEqualsX
}

// CardCountFromX reports whether this offer's card component is "exile X
// cards from your graveyard" (#6122, CR 107.3a): Summons of Saruman's
// "Flashback—{3}{U}{R}, Exile X cards from your graveyard." The number of
// cards named is the spell's X, announced with the cast (an alternative
// cost that includes X, so CR 107.3b does not lock it at 0), and the
// spell reads it with ctx.X(). X = 0 exiles nothing. Nil-safe.
//
// #5458 (S82): so is "Sacrifice X <permanents>" (Firecat Blitz's
// "Flashback—{R}{R}, Sacrifice X Mountains"): the number of permanents
// named is the X, and X = 0 sacrifices nothing. And so is "Discard X
// cards" (Conflagrate's "Flashback—{R}{R}, Discard X cards"): the number
// of hand cards named is the X, and X = 0 discards nothing.
func (a *AlternativeCost) CardCountFromX() bool {
	return a != nil && ((a.ExileFromGraveyard != nil && a.ExileFromGraveyard.CountFromX) || SacrificeCountFromX(a.Sacrifice) ||
		(a.DiscardFromHand != nil && a.DiscardFromHand.CountFromX))
}

// AltCostXCeilingForEffect is the largest X an offer whose card count is
// the X (CardCountFromX) lets `playerID` announce for `castID`: every
// card in their graveyard the clause accepts, the spell itself excluded
// (CR 601.2a has moved it to the stack). 0 for every other offer. The
// view and the bot enumerator read it, so neither offers an X the
// validator refuses.
//
// Caller must hold g.mu (read or write).
func (g *Game) AltCostXCeilingForEffect(playerID, castID uuid.UUID, alt *AlternativeCost) int {
	if !alt.CardCountFromX() {
		return 0
	}
	return len(g.AltCostCandidatesLocked(playerID, castID, alt))
}

// CountersDefineX reports whether this offer removes X counters, X being
// the spell's X (#5679, CR 107.3a): Light Up the Night's "Remove X
// loyalty counters from among planeswalkers you control". The counter
// payment must then total exactly the X the cast announces, never less
// than the component's floor. Nil-safe.
func (a *AlternativeCost) CountersDefineX() bool {
	return a != nil && a.RemoveCounters != nil && a.RemoveCounters.Variable
}

// CollectsEvidence reports whether this offer's price is collect
// evidence N (CollectEvidence). Nil-safe.
func (a *AlternativeCost) CollectsEvidence() bool {
	return a != nil && a.CollectEvidence != nil
}

// AnyNumberGraveyardExile is the offer's graveyard exile when it names
// any number of cards up to a floor rather than a printed count: collect
// evidence N (CollectEvidence) or a floor such as Nethergoyf's card types
// (ExileAnyFromGraveyard, #6084). The one clause the payable check, the
// candidate walk, the validator, the view and the bot read for either.
// Nil for any other offer, and nil-safe.
func (a *AlternativeCost) AnyNumberGraveyardExile() *ExileCost {
	switch {
	case a == nil:
		return nil
	case a.CollectEvidence != nil:
		return a.CollectEvidence
	}
	return a.ExileAnyFromGraveyard
}

// Clears reports whether paying this cost deletes the spell's target
// clause. Nil-safe, so the cast path can ask without a guard.
func (a *AlternativeCost) Clears() bool {
	return a != nil && a.ClearsTargets
}

// labelOrEmpty is the offer's printed clause, or "" for no offer
// (StackItem.AltCostLabel, tap99).
func (a *AlternativeCost) labelOrEmpty() string {
	if a == nil {
		return ""
	}
	return a.Label
}

// CatalogAlternativeCosts is the catalog hook the effects package
// wires at init, mirroring CatalogAdditionalCost and CatalogModeSpec.
// Nil, or a nil return, means the card offers no alternative cost —
// which is nearly every card.
var CatalogAlternativeCosts func(oracleID string) []AlternativeCost

// AlternativeCostsFor returns the alternative costs a card offers,
// or nil.
func AlternativeCostsFor(oracleID string) []AlternativeCost {
	if CatalogAlternativeCosts == nil || oracleID == "" {
		return nil
	}
	return CatalogAlternativeCosts(oracleID)
}

// AlternativeCostByKey returns the named alternative cost for a card,
// or nil when the card offers none by that name. The empty key is
// how "I am paying the printed mana cost" is spelled on the wire, so
// it always answers nil.
func AlternativeCostByKey(oracleID, key string) *AlternativeCost {
	if key == "" {
		return nil
	}
	for _, ac := range AlternativeCostsFor(oracleID) {
		if ac.Key == key {
			out := ac
			return &out
		}
	}
	return nil
}

// withAlternativeCostX is params with X set to a claimed alternative cost's
// XIs, when that cost fixes one (CR 107.3). Anything else comes back as it
// was.
func withAlternativeCostX(oracleID string, params CastSpellParams) CastSpellParams {
	if params.AlternativeCost == "" {
		return params
	}
	if ac := AlternativeCostByKey(oracleID, params.AlternativeCost); ac != nil && ac.XIs > 0 {
		params.XValue = ac.XIs
	}
	return params
}

// validateAlternativeCost resolves the caster's claim at announce
// (CR 601.2b — the alternative cost is chosen before targets, and
// everything downstream is judged under it).
//
// A key the card doesn't offer is a rejection rather than a
// fall-back to the printed cost: silently charging full price for a
// cast the player thought was an overload is the worst of the
// available failures. A cost that deletes the target clause arriving
// with targets is rejected for the same reason — the client is
// confused about which cost it is paying.
//
// Returns (nil, nil) for the ordinary "paying the mana cost" case.
func validateAlternativeCost(oracleID, key string, targets []TargetRef) (*AlternativeCost, error) {
	if key == "" {
		return nil, nil
	}
	alt := AlternativeCostByKey(oracleID, key)
	if alt == nil {
		return nil, ErrInvalidParam
	}
	if alt.ClearsTargets && len(targets) > 0 {
		return nil, ErrInvalidParam
	}
	return alt, nil
}

// resolveAlternativeCostLocked is validateAlternativeCost widened by
// ADR 0066: the claim is judged against the card's own offers FIRST
// and against the offer a granted permission synthesises second.
//
// The order is the decision, not an implementation detail. A card
// that both prints and is granted the same key keeps its PRINTED
// cost: Deep Analysis flashed back under Past in Flames costs {1}{U}
// and 3 life, not {3}{U}. A grant that overrode the printed offer
// would make the card cheaper than it is, and the one direction a
// sandbox must never err in is the player's favour (#259).
//
// ADR 0118 §3: and the offers the caster's permanents grant to every
// spell they cast out of `zone` (Jodah, Omniscience) last of all,
// which is the order CastOffersForLocked lists them in. Their keys are
// namespaced, so none can shadow a printed or permission key.
//
// #3938 (ADR 0066 decision 3, amended 2026-10-16): the printed offer
// keeps the bare key, and the permission's offer under the same key is
// still claimable, as a second instance of the keyword (CR 113.2c),
// under GrantedInstanceKey. Lier's flashback on a Faithless Looting is
// claimed as "flashback/granted" and costs {R}; "flashback" is still the
// printed {2}{R}.
//
// Caller must hold g.mu.
func (g *Game) resolveAlternativeCostLocked(caster uuid.UUID, card Card, zone ZoneKind, grant *CastPermission, key string, targets []TargetRef) (*AlternativeCost, error) {
	if key == "" {
		return nil, nil
	}
	// #4509: `card` is the face being cast, and a permission whose filter
	// does not admit that spell offers it nothing to claim (ForSpell).
	grant = g.permissionForSpellLocked(grant, card)
	if base, ok := grantedInstanceClaim(key); ok {
		return grantedInstanceOffer(card, grant, base, key, targets)
	}
	if alt, err := validateAlternativeCost(castOfferKey(card), key, targets); err == nil {
		return alt, nil
	}
	// ADR 0107 §4, CR 712.11d: a disturb claim on a card the cast has
	// already turned to its back face is judged by the offer its FRONT
	// face prints. The back face's own entry has never heard of it.
	if alt := frontFaceCastOffer(card, key); alt != nil && !(alt.ClearsTargets && len(targets) > 0) {
		return alt, nil
	}
	granted := grant.AlternativeCostFor(card)
	if granted == nil || granted.Key != key {
		granted = g.grantedAlternativeCostByKeyLocked(caster, card, zone, key)
	}
	if granted == nil {
		return nil, ErrInvalidParam
	}
	if granted.ClearsTargets && len(targets) > 0 {
		return nil, ErrInvalidParam
	}
	return granted, nil
}

// grantedInstanceOffer resolves a claim of a granted instance (#3938):
// the offer `grant` synthesises under `base`, on a card that prints an
// offer under `base` too (secondInstanceOf), keyed by the claim. Any
// other claim spelled this way is refused, so each offer has exactly one
// spelling: a grant over a card that prints no such offer is claimed
// under the bare key, and one that only repeats the printed price is not
// a second offer at all.
func grantedInstanceOffer(card Card, grant *CastPermission, base, claim string, targets []TargetRef) (*AlternativeCost, error) {
	offer := grant.AlternativeCostFor(card)
	if offer == nil || offer.Key != base || !secondInstanceOf(card, offer) {
		return nil, ErrInvalidParam
	}
	if offer.ClearsTargets && len(targets) > 0 {
		return nil, ErrInvalidParam
	}
	offer.Key = claim
	return offer, nil
}

// validateAltCostCountersLocked resolves the claimed offer's
// counter-removal component (#5390) into the removal to perform,
// without removing anything: validateCounterRemovalLocked, the one
// validator the activated and mana abilities use, with the spell being
// cast as the source. A payment sent with no offer claimed, or with an
// offer that removes no counters, is refused rather than ignored (the
// validator's nil-cost branch), as a stray alt_cost_ids is.
//
// `x` is the X the cast announces. Only an offer that removes X counters
// reads it (#5679, CountersDefineX): the counters named must total
// exactly X (CR 107.3a, 601.2b), and the validator has already held that
// total to the printed floor ("X can't be 0").
//
// Caller must hold g.mu.
func (g *Game) validateAltCostCountersLocked(playerID, castID uuid.UUID, alt *AlternativeCost, pay CounterCostPayment, x int) (counterPayment, error) {
	var rc *CounterRemovalCost
	if alt != nil {
		rc = alt.RemoveCounters
	}
	paid, err := g.validateCounterRemovalLocked(playerID, castID, rc, pay)
	if err != nil {
		return counterPayment{}, err
	}
	if alt.CountersDefineX() && paid.total != x {
		return counterPayment{}, ErrInvalidParam
	}
	return paid, nil
}

// castCounterPayment is the counter half of a cast_spell payload, in
// the shape the validator reads.
func castCounterPayment(params CastSpellParams) CounterCostPayment {
	return CounterCostPayment{
		SourceIDs: params.CounterSourceIDs,
		Counts:    params.CounterCounts,
		Kind:      params.CounterKind,
		Kinds:     params.CounterKinds,
	}
}

// PaysCards reports whether this cost has a component the caster
// must name a card for. Nil-safe.
func (a *AlternativeCost) PaysCards() bool {
	spec, _, _ := a.cardComponent()
	return spec != nil || a.Beholds() || a.AnyNumberGraveyardExile() != nil
}

// CardPaymentCount is how many cards the caster must name in
// CastSpellParams.AltCostIDs to pay this offer's card component: one
// for most pitches and bounces, Gush's two Islands (#5837), escape's N,
// zero for an offer whose only
// components are mana and life.
//
// Exported because the payment is exactly `want` and not "at least"
// (see validateAlternativeCostPaymentLocked), so a caller BUILDING an
// announcement — the bot enumerator, a client picker — has to know
// the number rather than discover it from a rejection. Nil-safe.
func (a *AlternativeCost) CardPaymentCount() int {
	if rc, n := a.beholdComponent(); rc != nil {
		return n
	}
	_, _, n := a.cardComponent()
	return n
}

// Available reports whether a player may claim this offer right now
// — its Condition, and nothing else. The payment components are
// checked separately, at announce, because "you control no Swamp" is
// a reason to hide the offer while "you named the wrong card" is a
// reason to reject a cast.
//
// Nil-safe and nil-Condition-safe: an offer with no condition is
// always available. Caller must hold g.mu.
func (a *AlternativeCost) Available(g *Game, controller uuid.UUID) bool {
	if a == nil {
		return false
	}
	return a.Condition == nil || a.Condition(g, controller)
}

// AvailableFor is Available plus the offer's SpellCondition, asked of
// the card `castID` names (the spell being cast, still in the zone it is
// cast from). An offer with a SpellCondition and no card to ask it of is
// not available. Caller must hold g.mu.
func (a *AlternativeCost) AvailableFor(g *Game, controller, castID uuid.UUID) bool {
	if !a.Available(g, controller) {
		return false
	}
	if a.SpellCondition == nil {
		return true
	}
	spell := g.findCardByIDLocked(castID)
	return spell != nil && a.SpellCondition(g, controller, spell)
}

// lifePayableBy is CR 119.4 and CR 119.8 on this offer's life
// component: may `p` pay it right now?
//
// One line, and it is a FUNCTION rather than a comparison spelled out
// at each reader because it had been spelled out at only one of them
// (#695): announce refused the cast, the view showed the offer anyway,
// and a Force of Will at 0 life was a button that could only fail. It
// forwards to g.CanPayLifeLocked (life_lock.go), the one predicate
// every life-cost validator in the engine reads, so a player whose
// life total can't change (#1200) is refused Snuff Out's "pay 4 life"
// here as well as at the payment.
//
// Nil-safe on both sides. An offer with no life component is payable
// by anybody. Caller must hold g.mu.
func (g *Game) lifePayableBy(a *AlternativeCost, p *Player) bool {
	if a == nil {
		return false
	}
	// #5660: an alternative cost is a cost to cast a spell, so "players
	// can't pay life to cast spells" refuses it too (life_cost_bar.go).
	return g.CanPayLifeToCastOrActivateLocked(p, a.Life)
}

// AlternativeCostPayableLocked reports whether a player could pay
// EVERY component of this offer if they claimed it right now — the
// one predicate behind "is this offer on the table" (#695).
//
// Four questions, in the order announce asks them:
//
//  1. the offer's own Condition (Available) — "if you control a
//     Swamp", "if you control a commander";
//  2. the life component (CR 119.4), which is why this function
//     exists: the view used to ask only (1) and show Snuff Out's
//     "pay 4 life" to a player at 3;
//  3. the energy component (CR 107.14, CR 118.3, ADR 0129 §5) —
//     Nissa, Worldsoul Speaker's eight {E};
//  4. the card component (CR 601.2b) — whether the caster's hand,
//     graveyard or battlefield holds as many cards matching the
//     clause as the cost demands. Force of Will with no other blue
//     card in hand, an escape cost with two cards left in the
//     graveyard.
//
// MANA IS DELIBERATELY NOT ASKED. CR 601.2g lets the caster activate
// mana abilities after the cost is settled, so "you cannot afford it
// yet" is not a reason to withhold the offer — it is what the
// auto-tapper and the strict-mana gate are for. Every other component
// is settled by the board at the moment the offer is read.
//
// `castID` is the spell being cast, which is never a legal payment:
// CR 601.2a has already moved it to the stack by the time the cost is
// paid, and it is what the printed "other" in escape's clause means.
//
// The three readers are the view's offer stamp, the bot enumerator
// and CastSpell's own validator, so a shown offer, an enumerated move
// and an accepted cast cannot disagree. Caller must hold g.mu.
func (g *Game) AlternativeCostPayableLocked(playerID, castID uuid.UUID, alt *AlternativeCost) bool {
	if alt == nil {
		return false
	}
	if !alt.AvailableFor(g, playerID, castID) {
		return false
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return false
	}
	if !g.lifePayableBy(alt, p) {
		return false
	}
	// ADR 0129 §5: the energy component (CR 107.14, CR 118.3), through
	// the predicate the activation and the payment both read.
	if EnergyShortfall(p, alt.Energy) != nil {
		return false
	}
	// #6256, CR 614.17b: "have an opponent gain 3 life" needs an
	// opponent who can gain it — the splice cost's own list.
	if alt.OpponentGainsLife > 0 && len(g.SpliceOpponentsLocked(playerID)) == 0 {
		return false
	}
	// #5390, CR 118.3: "removing six counters from among creatures you
	// control" — the counters the caster's creatures hold, in all kinds,
	// must reach N. The activation's own predicate, with the spell as
	// the source.
	if alt.RemoveCounters != nil && !g.CounterCostPayable(playerID, castID, alt.RemoveCounters) {
		return false
	}
	// S9-12: "Exile a land you control" beside escape's graveyard exile.
	if !alt.ExilePermanents.Empty() && !g.ExilePermanentsPayable(playerID, castID, alt.ExilePermanents) {
		return false
	}
	// #4689: "behold three Elementals" — enough distinct candidates in
	// the hand and on the battlefield together. Register keeps any other
	// card component off a beholding offer.
	if rc, n := alt.beholdComponent(); rc != nil {
		return len(g.RevealCostOptionsForEffect(playerID, castID, rc)) >= n
	}
	// CR 701.59b: collect evidence N — the caster's graveyard, the spell
	// itself excluded, reaches the floor. #6084: so does Nethergoyf's
	// "four or more card types among them" (CR 118.3).
	if ec := alt.AnyNumberGraveyardExile(); ec != nil {
		return g.ExileCostPayableForEffect(playerID, castID, ec)
	}
	spec, zone, want := alt.cardComponent()
	if spec == nil {
		return true
	}
	// #6122: "exile X cards" is paid at X = 0 by exiling nothing.
	if spec.CountFromX && alt.CardCountFromX() {
		return true
	}
	// #3931: harmonize taps UP TO one creature, so naming none pays it
	// and the board never withholds the offer.
	if alt.TapOthers != nil && alt.TapOthers.UpTo {
		return true
	}
	setRule := len(SacrificeSetKinds(spec)) > 0
	var pool []uuid.UUID
	have := 0
	for _, c := range g.zoneForAltCostLocked(p, zone).Cards {
		if c.InstanceID == castID {
			continue
		}
		if g.altCostCardOKForSpellLocked(p, castID, alt, spec, zone, c) {
			if setRule {
				pool = append(pool, c.InstanceID)
				continue
			}
			have++
			if have >= want {
				return true
			}
		}
	}
	// ADR 0135 §2: with a set rule, enough cards is not enough — Foil
	// held beside two non-Island cards can't be paid, so it isn't
	// offered (#695).
	return setRule && g.CostSetPaymentForEffect(spec, zone, pool) != nil
}

// altCostCardOKForSpellLocked is the per-card half of an alternative cost's
// card component: may THIS card pay it?
//
// The one predicate, shared by the payability check above and by
// validateAlternativeCostPaymentLocked's walk of the named IDs, so
// the offer the client is shown and the payment the engine accepts
// are decided by the same three lines.
//
// Not a target — a cost is not targeted (CR 601.2h), so hexproof and
// shroud do not apply and the spec is matched directly against the
// card rather than through the targeting gate. Caller must hold g.mu.
//
// #1727: a PERMANENT is matched by specMatchLocked(…, false), the
// non-targeting match every other battlefield cost component reads —
// validateSacrificeCostLocked, the return / tap-others / counter
// costs. For Daze's Island that is the CardOK call it always was; for
// the sacrifice component it makes the offer the view stamps and the
// candidates the enumerator pays from the same rule the announce
// validator then judges the named permanents by.
// `castID` is the spell being cast, read by an offer whose predicate
// compares a payment with it (#6214: Dream Halls' "discard a card that
// shares a color with that spell"); uuid.Nil where the caller has none.
func (g *Game) altCostCardOKForSpellLocked(p *Player, castID uuid.UUID, alt *AlternativeCost, spec *TargetSpec, zone ZoneKind, c Card) bool {
	if alt != nil && alt.DiscardSharesColorWithSpell {
		// CR 118.9's granted cost reads the spell's colours wherever it
		// is as the cost is offered or paid — its hand as the view
		// asks, the stack once CR 601.2a has moved it — which is how
		// conspire's shares-a-colour clause reads its source
		// (tapOthersColorOKLocked). A spell the engine cannot find
		// shares nothing, so the walk never admits more than printed.
		spell := g.findCardByIDLocked(castID)
		if spell == nil || !sharesColor(spell, &c) {
			return false
		}
	}
	if zone == ZoneBattlefield {
		// CR 701.21a for the sacrifice, "an Island YOU CONTROL" for the
		// bounce: a cost is paid with your own permanents.
		if c.Controller != p.ID {
			return false
		}
		// ADR 0135 §1, CR 118.3 and 701.26a: a permanent that is already
		// tapped can't be tapped to pay a cost. The one check a tap needs
		// that a sacrifice or a return does not.
		if alt != nil && alt.TapOthers != nil && c.Tapped {
			return false
		}
		// #3275, CR 118.3: a permanent that can't be sacrificed can't
		// pay a sacrifice.
		if alt != nil && alt.Sacrifice != nil && g.sacrificeCostBarredLocked(&c) {
			return false
		}
		return g.specMatchLocked(SourceChooser(p.ID), spec, TargetRef{Kind: TargetCard, ID: c.InstanceID}, false)
	}
	return spec.CardOK == nil || spec.CardOK(g, p.ID, c, zone)
}

// validateAltCostOpponentLocked checks the opponent half of an
// alternative cost's claim (#6256, CR 601.2b): required exactly when the
// claimed offer has an OpponentGainsLife component, refused — not
// ignored — when it does not, and otherwise one of the opponents who
// could be given the life (SpliceOpponentsLocked, CR 614.17b).
//
// Caller must hold g.mu.
func (g *Game) validateAltCostOpponentLocked(caster uuid.UUID, alt *AlternativeCost, chosen uuid.UUID) error {
	if alt == nil || alt.OpponentGainsLife <= 0 {
		if chosen != uuid.Nil {
			return ErrInvalidParam
		}
		return nil
	}
	if chosen == uuid.Nil {
		return ErrInvalidParam
	}
	for _, id := range g.SpliceOpponentsLocked(caster) {
		if id == chosen {
			return nil
		}
	}
	return ErrInvalidParam
}

// validateAlternativeCostPaymentLocked checks the non-mana half of a
// claimed alternative cost without paying any of it — the same
// validate-all-then-pay discipline the additional cost follows, so a
// rejected cast never leaves a half-paid cost behind.
//
// `castID` is the spell being cast, which is never a legal pitch: CR
// 601.2a has already moved it to the stack.
//
// An offer whose Condition is false is rejected here rather than
// silently downgraded to the printed cost, for the reason
// validateAlternativeCost gives about unknown keys: charging full
// price for a cast the player thought was free is the worst available
// failure.
//
// `x` is the X the cast announces. It is read only by an offer whose
// card component is bound to it (#3175, PaymentDefinesX): Shining
// Shoal's pitched card must have mana value exactly X, read as the card
// is in hand (CR 202.3e: an {X} in its own cost counts as 0 there).
//
// Caller must hold g.mu.
func (g *Game) validateAlternativeCostPaymentLocked(playerID, castID uuid.UUID, alt *AlternativeCost, ids []uuid.UUID, x int) error {
	if alt == nil {
		if len(ids) > 0 {
			return ErrInvalidParam
		}
		return nil
	}
	if !alt.AvailableFor(g, playerID, castID) {
		return ErrInvalidParam
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	// CR 119.4 and CR 119.8, through the same one-line predicate the
	// view's offer stamp and the bot enumerator read (#695), so an
	// offer the client can see is one this validator will accept.
	if !g.lifePayableBy(alt, p) {
		return ErrInvalidParam
	}
	// ADR 0129 §5: "Not enough energy (have 2, need 8)", the refusal
	// an activation gives (CR 118.3).
	if err := EnergyShortfall(p, alt.Energy); err != nil {
		return err
	}
	if rc, n := alt.beholdComponent(); rc != nil {
		return g.validateBeholdPaymentLocked(playerID, castID, rc, n, ids)
	}
	// CR 701.59a: collect evidence N — any number of distinct cards from
	// the caster's own graveyard, the spell excluded, reaching the floor;
	// the validator every collect evidence cost reads. #6084: Nethergoyf's
	// card-type floor is judged by the same FloorMet there.
	if ec := alt.AnyNumberGraveyardExile(); ec != nil {
		_, err := g.validateExileCardsCostLocked(playerID, castID, ec, ids, nil)
		return err
	}
	spec, zone, want := alt.cardComponent()
	if spec == nil {
		if len(ids) > 0 {
			return ErrInvalidParam
		}
		return nil
	}
	if alt.Sacrifice != nil {
		// #1727: the one sacrifice validator the additional cost, the
		// activated abilities and the mana abilities share — exactly N
		// (SacrificeCountLegal), each named once, each on the
		// battlefield under the caster's control (CR 701.21a) and each
		// matching the clause, with nothing moved on any failure. The
		// spell being cast is on the stack (CR 601.2a), so it cannot be
		// among them; there is no X to announce for a fixed clause.
		// #5458 (S82): "Sacrifice X Mountains" names exactly the X the
		// cast announced (SacrificeCountLegal reads it).
		sx := 0
		if SacrificeCountFromX(alt.Sacrifice) {
			sx = max(x, 0)
		}
		_, err := g.validateSacrificeCostLocked(playerID, castID, AbilityCost{SacrificeOther: alt.Sacrifice}, ids, sx)
		return err
	}
	if alt.TapOthers != nil {
		// ADR 0135 §1 (owner decision 1): the one tap-others validator
		// activated abilities use (#758) — exactly Count, each named
		// once, on the battlefield under the caster's control, untapped
		// (CR 118.3) and matching the clause without targeting, with no
		// summoning-sickness check (CR 302.6). The spell is not on the
		// battlefield, and Register refuses ExcludeSource, so the
		// "source" the validator is handed excludes nothing.
		return g.validateTapOthersCostLocked(playerID, castID, alt.TapOthers, ids)
	}
	// #6122: "exile X cards" names exactly the announced X.
	if alt.CardCountFromX() {
		want = max(x, 0)
	}
	// Exactly `want`, not "at least": escape's five is a price, and
	// a caster who named four has not paid it while one who named
	// six has overpaid by a card the cost never asked for.
	if len(ids) != want {
		return ErrInvalidParam
	}
	// Distinctness is the other half of the count. Without it a
	// five-card escape cost could be paid by naming the same card
	// five times, which is the cheapest possible Uro and not a cost
	// at all.
	seen := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		if id == castID || seen[id] {
			return ErrInvalidParam
		}
		seen[id] = true
		c, ok := g.cardInZoneLocked(g.zoneForAltCostLocked(p, zone), id)
		if !ok {
			return ErrCardNotFound
		}
		// The same per-card predicate AlternativeCostPayableLocked
		// counts candidates with, so "the client was offered this"
		// and "the engine accepts this" are one rule (#695).
		if !g.altCostCardOKForSpellLocked(p, castID, alt, spec, zone, c) {
			return ErrInvalidParam
		}
		// #3175, CR 107.3a / 601.2b: "a white card with mana value X" —
		// the card and the announced X must agree. The offer is judged
		// without X (any white card makes it available), so this is the
		// line that ties the two together.
		if spec.ManaValueEqualsX && !boundAdmitsAt(g, spec, c, x) {
			return ErrInvalidParam
		}
	}
	if alt.GraveyardTopOnly && zone == ZoneGraveyard {
		// #6194: "the top three black cards" are those three, and no
		// matching card below them.
		top := g.AltCostCandidatesLocked(playerID, castID, alt)
		for _, id := range ids {
			if !slices.Contains(top, id) {
				return ErrInvalidParam
			}
		}
	}
	// ADR 0135 §2: a set rule over the picks (Foil's "an Island card
	// and another card"). Each card passed the clause's union predicate
	// above; the SET must still fill every entry, one card each. Two
	// non-Island cards are not an Island card and another card.
	if !g.costSetSatisfiedLocked(spec, zone, ids, nil) {
		return ErrInvalidParam
	}
	return nil
}

// AltCostSetPaymentLocked searches `candidates` (in the caller's
// preferred order) for ONE payment of an offer whose card component has
// a set rule (TargetSpec.EachOf, ADR 0135 §2: Foil's "an Island card
// and another card"). ok is false when the component has no set rule,
// and then the caller pays the first N as before; with a rule, a nil
// payment means the candidates cannot fill it. Caller must hold g.mu.
func (g *Game) AltCostSetPaymentLocked(alt *AlternativeCost, candidates []uuid.UUID) (pay []uuid.UUID, ok bool) {
	spec, zone, _ := alt.cardComponent()
	if len(SacrificeSetKinds(spec)) == 0 {
		return nil, false
	}
	return g.CostSetPaymentForEffect(spec, zone, candidates), true
}

// zoneForAltCostLocked picks the zone an alternative cost's card
// component is paid from: the caster's own hand or graveyard, or the
// shared battlefield.
//
// Hand and graveyard are per-player zones, so resolving them through
// the caster's Player is what enforces "your hand" / "your
// graveyard" — an escape cost can no more exile an opponent's
// graveyard than a Force of Will can pitch from one.
func (g *Game) zoneForAltCostLocked(p *Player, kind ZoneKind) *Zone {
	switch kind {
	case ZoneHand:
		return p.Hand
	case ZoneGraveyard:
		return p.Graveyard
	}
	return g.Battlefield
}

// AltCostCandidatesLocked lists the cards `playerID` may name to the
// CARD-shaped half of `alt` right now — Force of Will's blue card in
// hand, Daze's Island, escape's other cards in the graveyard — in
// zone order, with the spell being cast excluded.
//
// It is AlternativeCostPayableLocked's sibling: that one counts the
// candidates and stops at `want`, this one names them, and both walk
// `zoneForAltCostLocked` through the SAME per-card predicate
// (altCostCardOKLocked) the announce validator judges the caster's
// named IDs with. One rule, three readers, so a payment the bot
// enumerates is a payment the engine accepts.
//
// A copy built out of specCandidatesLocked would be close and not
// equal: that walk visits EVERY seat's graveyard and leans on the
// spec's own "you own it" predicate, which is a second statement of
// "your graveyard" rather than the same one.
//
// `castID` is the spell being cast, which is never a legal payment:
// CR 601.2a has already moved it to the stack by the time the cost is
// paid, and that is precisely what escape's printed "other" means.
//
// Nil for an offer whose only components are mana and life, and for
// nil. Caller must hold g.mu.
func (g *Game) AltCostCandidatesLocked(playerID, castID uuid.UUID, alt *AlternativeCost) []uuid.UUID {
	// #4689: a behold's candidates are the reveal walk's — matching hand
	// cards, then matching permanents the caster controls.
	if rc, _ := alt.beholdComponent(); rc != nil {
		return g.RevealCostOptionsForEffect(playerID, castID, rc)
	}
	// Collect evidence N: every card in the caster's graveyard but the
	// spell, the walk every collect evidence cost reads (and #6084's
	// card-type floor).
	if ec := alt.AnyNumberGraveyardExile(); ec != nil {
		return g.ExileCostOptionsForEffect(playerID, castID, ec)
	}
	spec, kind, _ := alt.cardComponent()
	if spec == nil {
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil
	}
	z := g.zoneForAltCostLocked(p, kind)
	if z == nil {
		return nil
	}
	out := make([]uuid.UUID, 0, len(z.Cards))
	for i := range z.Cards {
		c := z.Cards[i]
		if c.InstanceID == castID {
			continue
		}
		if !g.altCostCardOKForSpellLocked(p, castID, alt, spec, kind, c) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	if alt.GraveyardTopOnly && kind == ZoneGraveyard {
		// #6194: only the topmost N matches, never one below them.
		_, _, want := alt.cardComponent()
		return topOfPileOrder(out, want)
	}
	if alt.Sacrifice != nil || alt.TapOthers != nil {
		// #1727: a sacrifice payment is offered in the order every
		// other sacrifice cost is (#747) — tokens first, then the
		// cheapest — so the bot pays what the client's "Choose for me"
		// would, before a policy re-sorts it. ADR 0135 §1: a tap payment
		// in the order the tap-others picker lists its options
		// (tapOthersCostOptions), which is the same order.
		return g.SacrificePaymentOrderForEffect(out, uuid.Nil)
	}
	return out
}

// payAlternativeCostLocked pays the non-mana components of a claimed
// alternative cost. Call only after
// validateAlternativeCostPaymentLocked has passed and after the spell
// itself has reached the stack (CR 601.2a before 601.2h), so anything
// watching the exile, the life payment or the bounce triggers ABOVE
// the spell and resolves first.
//
// That window is the whole reason this is not folded into the
// resolution: a Daze that returned its Island on resolution would
// hand the opponent a turn of information, and an exiled Force of
// Will pitch that never happened because the spell was countered
// would make Force of Will free.
//
// Caller must hold g.mu.
func (g *Game) payAlternativeCostLocked(playerID, castID uuid.UUID, alt *AlternativeCost, ids []uuid.UUID, opponent uuid.UUID, answers map[uuid.UUID]bool) error {
	if alt == nil {
		return nil
	}
	// #6256, CR 118.9: "have an opponent gain 3 life" — the named
	// opponent's life change, paid as a cost the way an "an opponent
	// gains 5 life" splice cost is (gainLifeAsCostLocked), with the
	// spell as its source.
	if alt.OpponentGainsLife > 0 {
		if err := g.gainLifeAsCostLocked(castID, opponent, alt.OpponentGainsLife); err != nil {
			return err
		}
	}
	// ADR 0129 §5: the energy, through the one path that pays it (CR
	// 107.14), naming the spell as the source so the log reads "pays 8
	// energy (Craterhoof Behemoth)". No replacement window, as for every
	// energy payment.
	if err := g.payEnergyLocked(playerID, alt.Energy, castID); err != nil {
		return err
	}
	// #6214: Land Grant's whole payment — the hand, shown to every
	// seat, with the spell already on the stack.
	if alt.RevealHand {
		g.RevealHandForEffect(playerID)
	}
	// #6214, CR 118.9: Reverent Silence's "have each other player gain
	// 6 life", paid as a cost (gainLifeAsCostLocked, as a splice cost's
	// gain is), in seat order from the caster.
	if alt.EachOtherPlayerGainsLife > 0 {
		for _, other := range g.Seats {
			if other == nil || other.ID == playerID || other.Eliminated {
				continue
			}
			if err := g.gainLifeAsCostLocked(castID, other.ID, alt.EachOtherPlayerGainsLife); err != nil {
				return err
			}
		}
	}
	// #793: the cost path. Snuff Out's "pay 4 life" is a cost, so it
	// runs the CR 614 window (CR 119.4 — paying life is losing life)
	// but settles without a CR 616 prompt: a free spell whose payment
	// paused would be on the stack with nothing paid for it.
	if alt.Life > 0 {
		if err := g.PayLifeForEffect(uuid.Nil, playerID, alt.Life); err != nil {
			return err
		}
	}
	if rc, _ := alt.beholdComponent(); rc != nil {
		// #4689: a behold moves nothing; the hand cards are shown.
		g.payBeholdLocked(playerID, castID, rc, alt.PayLabel, ids)
		return nil
	}
	if len(ids) == 0 {
		return nil
	}
	// #1397: each card's move carries the CR 903.9 answer its owner
	// gave before the cast was paid for (cost_commander_choice.go), so
	// a pitched, returned or escaped commander no longer pauses the
	// payment half way through it. #1420: MustSettleNow extends that
	// indivisible-payment rule to CR 616 ordering prompts; a spell may
	// not sit on the stack while the card paying for it is still in its
	// old zone. #4281: every move here is a cost of the spell being cast
	// (escape's exile, a pitch, a return), so it names that cost.
	move := func(id uuid.UUID, dst ZoneKind) error {
		_, err := g.routeCardToZoneLocked(zoneRoute{
			CardID:          id,
			Dst:             dst,
			Actor:           playerID,
			Source:          castID,
			Cause:           spellCostCause(playerID, castID),
			MustSettleNow:   true,
			commanderAnswer: commanderAnswerFor(answers, id),
		})
		return err
	}
	switch {
	case alt.ExileFromHand != nil:
		// One card for every pitch but Commandeer's two (#1745).
		for _, id := range ids {
			if err := move(id, ZoneExile); err != nil {
				return err
			}
		}
	case alt.DiscardFromHand != nil:
		// Retrace (#2528, CR 702.81a): a discard, paid as a COST, so
		// with the spell already on the stack a discard trigger lands
		// above it, and a countered Flame Jab does not hand the land
		// back. Through the one discard helper's cost path (it may not
		// pause — CR 601.2h) with the CR 903.9 answers the cast
		// collected up front.
		return g.discardCardsLocked(playerID, ids, discardOptions{
			cause:            DiscardCauseCost,
			commanderAnswers: answers,
		})
	case alt.ReturnToHand != nil:
		// One permanent for Daze, two for Gush, three for Thwart
		// (#5837): each to its OWNER's hand (CR 400.3), which is what
		// routeCardToZoneLocked resolves a hand with no named owner to,
		// so an Island the caster controls but does not own goes home.
		for _, id := range ids {
			if err := move(id, ZoneHand); err != nil {
				return err
			}
		}
	case alt.CollectEvidence != nil:
		// CR 701.59a: collect evidence N, exiled as a cost with the
		// spell already on the stack, then announced once, so "whenever
		// you collect evidence" sees it.
		for _, id := range ids {
			if err := move(id, ZoneExile); err != nil {
				return err
			}
		}
		g.noteCollectEvidenceLocked(playerID, castID, ids)
	case alt.ExileFromGraveyard != nil, alt.ExileAnyFromGraveyard != nil:
		// #6084: Nethergoyf's "any number of other cards … with four or
		// more card types among them" is escape's exile too, paid alike.
		//
		// Escape's exiles are a cost, so they happen with the spell
		// already on the stack — which is what makes an escaped Uro
		// visible to anything watching the graveyard shrink, and
		// what makes the cards stay exiled when the spell is
		// countered.
		//
		// #5880, CR 607.2q: for a permanent spell the exiles are linked
		// to the spell object (permanentSpellCostLinkLocked, Fear of
		// Abduction's link), and relinkCostExilesLocked moves the link to
		// the permanent as it enters, so Skyway Robber's "cards exiled
		// with this creature" names the five cards its escape cost
		// exiled. Nothing reads a link but the object it names, so an
		// escaped creature without such an ability is unaffected.
		link := g.permanentSpellCostLinkLocked(castID)
		for _, id := range ids {
			if _, err := g.routeCardToZoneLocked(zoneRoute{
				CardID:          id,
				Dst:             ZoneExile,
				Actor:           playerID,
				Source:          castID,
				Cause:           spellCostCause(playerID, castID),
				MustSettleNow:   true,
				commanderAnswer: commanderAnswerFor(answers, id),
				ExiledWith:      link,
			}); err != nil {
				return err
			}
		}
		if alt.Forage {
			g.noteForageLocked(playerID, castID)
		}
	case alt.Sacrifice != nil:
		// #1727: the additional cost's payer, verbatim. Each permanent
		// is SACRIFICED — EventSacrifice, then its own route to its
		// owner's graveyard — and the N leave as one simultaneous exit,
		// so a Blood Artist among them sees every death (CR 603.10a).
		// With the spell already on the stack, so the dies triggers
		// resolve first; and nothing gives them back if it is
		// countered. The CR 903.9 answers ride along as they do for the
		// moves above (#1397).
		if err := g.payCostSacrificesLocked(ids, answers); err != nil {
			return err
		}
		if alt.Forage {
			g.noteForageLocked(playerID, castID)
		}
		return nil
	case alt.TapOthers != nil:
		// ADR 0135 §1: the ability's tap-others payer (#758), with the
		// spell already on the stack, so each permanent's EventTapCard
		// puts a "whenever a creature becomes tapped" trigger above the
		// spell. Nothing moves, so there is no CR 903.9 answer to carry.
		g.payTapOthersCostLocked(playerID, ids)
	}
	return nil
}

// altCostExilesFromStack reports whether the cost this spell was
// cast for replaces every stack-exit destination with exile — CR
// 702.34a's flashback clause. A spell cast for its printed cost
// always answers false, even on a card that offers flashback.
//
// The StackItem is the authority, not the catalog (ADR 0066, CR
// 400.7g): a Snapcaster'd Brainstorm was cast for a flashback cost
// the catalog has never heard of, and by the time it leaves the stack
// the permission that granted it may well be gone. So the announce
// path stamps the fact on the item and this reads it back, falling
// back to the catalog for a printed keyword — which is also what
// makes a game restored from a snapshot written before this field
// behave exactly as it did.
//
// The exits ask altCostExilesFromStackLocked, which adds the static that
// switches jump-start's exile off.
func altCostExilesFromStack(card Card, item *StackItem) bool {
	if item == nil {
		return false
	}
	if item.AltCostExiles {
		return true
	}
	alt := AlternativeCostByKey(CatalogKey(card), item.AltCost)
	return alt != nil && alt.ExileOnLeavingStack
}

// CatalogJumpStartSpellsArentExiled is the catalog hook for a permanent's
// "Spells you cast with jump-start aren't exiled" (Jiffy, Vehicle Repairer;
// S82 seam S8-09, #6479), wired at init through
// CardDef.JumpStartSpellsArentExiled. Nil, or false, means the permanent
// says nothing.
var CatalogJumpStartSpellsArentExiled func(key string) bool

// altCostExilesFromStackLocked is altCostExilesFromStack with the static
// that switches jump-start's exile off (CR 702.133a's "exile this card
// instead of putting it anywhere else any time it would leave the stack"):
// read from the battlefield as the spell leaves the stack, so it holds only
// while the spell's controller controls such a permanent (CR 604.1), and a
// jump-start Vehicle resolves onto the battlefield. A spell cast for any
// other cost is untouched.
//
// Caller must hold g.mu.
func (g *Game) altCostExilesFromStackLocked(card Card, item *StackItem) bool {
	if !altCostExilesFromStack(card, item) {
		return false
	}
	if AltCostKeyword(item.AltCost) != AltCostKeyJumpStart || CatalogJumpStartSpellsArentExiled == nil || g.Battlefield == nil {
		return true
	}
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		if src.Controller != item.Controller {
			continue
		}
		if key := catalogAbilityKeyOf(src); key != "" && CatalogJumpStartSpellsArentExiled(key) {
			return false
		}
	}
	return true
}

// TargetSpecUnderAlternativeCost applies an alternative cost's
// rewrite of the target clause: overload deletes it, cleave swaps
// it, a face-down cast has no clause to begin with (CR 708.2a: the
// spell has no text, so Gift of Doom cast for its morph cost enchants
// nothing, #9507), and anything else leaves the printed clause alone. Used at
// announce (CR 601.2c), again at resolution (CR 608.2b) so both
// checks judge the spell under the text it was actually cast with,
// and by the view layer so the client's picker shows the legal set
// each offer would produce.
func TargetSpecUnderAlternativeCost(base *TargetSpec, alt *AlternativeCost) *TargetSpec {
	if alt == nil {
		return base
	}
	if alt.ClearsTargets || alt.FaceDown != nil {
		return nil
	}
	if alt.Targets != nil {
		return alt.Targets
	}
	return base
}

// queueAltCostEntryTriggerLocked applies the clauses an alternative
// cost attaches to the permanent's ENTRY: evoke's "it's sacrificed
// when it enters" (CR 702.74a) and warp's "exile this at the
// beginning of the next end step, then you may cast it from exile on
// a later turn" (CR 702.185a).
//
// Called from the resolution path right after the permanent lands
// and its ETB hook fires, which is the last moment the StackItem —
// and so the cost that was paid — is still in hand.
//
// The two clauses use different machinery, and deliberately: evoke's
// sacrifice happens NOW and uses the stack, so it is an ordinary
// triggered ability; warp's exile happens at a later step, so it is
// a CR 603.7 delayed trigger. Neither gets a bespoke loop.
//
// The token a copy of such a spell becomes gets the same clauses (CR
// 707.10, #4783): runSpellCopyTokenAltCostTail calls this for it.
//
// No-op for a spell cast for its mana cost, and for an alternative
// cost that carries neither clause. Caller must hold g.mu.
func (g *Game) queueAltCostEntryTriggerLocked(card Card, item *StackItem) {
	if item == nil || item.AltCost == "" {
		return
	}
	alt := AlternativeCostByKey(CatalogKey(card), item.AltCost)
	if alt == nil && item.AltCost == GrantedAltCostWarp {
		// Tannuk, Steadfast Second: "cards in your hand have warp {2}{R}".
		// The offer is a static's, not the card's, so the card has no row
		// to look the key up in; the warp clause is the same one.
		alt = &AlternativeCost{Key: GrantedAltCostWarp, Label: "Warp", WarpExile: true}
	}
	if alt == nil && item.AltCost == GrantedAltCostEvoke {
		// #5428, Ashling, the Limitless: "Elemental permanent spells you
		// cast from your hand gain evoke {4} as you cast them". The spell
		// keeps the ability whatever becomes of its source (CR 610.5), so
		// the sacrifice is read off the key, as granted warp's exile is.
		alt = &AlternativeCost{Key: GrantedAltCostEvoke, Label: "Evoke", SacrificeOnEntry: true}
	}
	if alt == nil && item.AltCost == GrantedAltCostBlitz {
		// #5667, Henzie "Toolbox" Torre: "Each creature spell you cast
		// with mana value 4 or greater has blitz". CR 702.152a hangs the
		// haste, the draw and the sacrifice on "this spell's blitz cost
		// was paid", so they are read off the key, as granted evoke's
		// sacrifice is, whatever has become of Henzie.
		alt = &AlternativeCost{Key: GrantedAltCostBlitz, Label: "Blitz", Blitz: true}
	}
	if alt == nil && item.AltCost == GrantedAltCostBlitzFixed {
		// The Caldaia: "Creature spells you cast from your hand have blitz
		// {3}", read off the key as Henzie's granted blitz is.
		alt = &AlternativeCost{Key: GrantedAltCostBlitzFixed, Label: "Blitz", Blitz: true}
	}
	if alt == nil {
		return
	}
	if alt.WarpExile {
		g.scheduleWarpExileLocked(card, item, alt)
	}
	if alt.Dash {
		g.applyDashLocked(card, item, alt)
	}
	if alt.Blitz {
		g.applyBlitzLocked(card, item, alt)
	}
	if !alt.SacrificeOnEntry {
		return
	}
	label := card.Name + " — " + alt.Label + ", sacrifice it"
	pass := g.newHarvestPassLocked(Event{Kind: EventETB, Actor: item.Controller, CardID: card.InstanceID})
	// ADR 0041 P9 (#1497, tier 4): evoke's sacrifice has no catalog
	// row, so its item is keyed directly.
	//
	// It is the permanent's own enters-the-battlefield ability (CR
	// 702.74a), so a trigger suppressor stops it as it stops any other
	// (#1735). A creature evoked under Torpor Orb stays on the battlefield.
	controller, cardID := item.Controller, card.InstanceID
	g.harvestMatchLocked(&pass, card, card.Effective(), TriggeredAbility{Key: label, Build: func(_ Event, _ *Card, _ Characteristic, _ *Game) *StackItem {
		return &StackItem{
			Kind: StackItemTriggered, Controller: controller, Owner: controller,
			SourceCardID: cardID, Label: label,
			Body:   evokeSacrificeBody.Key(),
			Effect: bodyEffect(evokeSacrificeBody.Key(), EffectParams{}),
		}
	}}, triggerOfPermanent)
}

// evokeSacrificeBody is "evoke/sacrifice" (ADR 0041 P9, #1497, tier 4):
// the permanent may already have left — the trigger sat on the stack
// and anyone could answer it. Nothing to sacrifice is not an error;
// the ability simply does as much as it can (CR 608.2c). Left and COME
// BACK is the same answer (#1432, CR 400.7): an evoked creature
// flickered in response is a new object, cast for nothing in
// particular, and is not sacrificed.
//
// Assigned in init: a var initialiser would be an initialisation
// cycle through the exit primitives, the same shape
// madnessGraveyardBody's comment explains.
var evokeSacrificeBody BodyRef

func init() {
	evokeSacrificeBody = SimpleDelayedBody("evoke/sacrifice", func(g *Game, it *StackItem) error {
		// #3275: an evoked creature that can't be sacrificed stays.
		if g.AbilitySourceGoneForEffect(it) || g.cantBeSacrificedLocked(it.SourceCardID) {
			return nil
		}
		return g.sacrificePermanentLocked(it.SourceCardID)
	})
}

// applyAltCostEntryCountersLocked folds "this creature escapes with
// a +1/+1 counter on it" (CR 702.138c) into the permanent's ENTRY
// event, before the CR 614 pipeline runs.
//
// The sibling of queueAltCostEntryTriggerLocked and the reason both
// exist: an alternative cost can attach a clause to the permanent's
// entry, and the clause should use whichever existing machinery
// matches its timing. Evoke's sacrifice is a triggered ability, warp's
// exile is a delayed trigger, and "escapes with counters" is a
// replacement — so it rides the same EntersWithCounters map the CARD's
// own printed "enters with X +1/+1 counters" writes one line later
// (applyCastEntryCountersLocked, entry_counters.go), rather than an
// AddCounter after the permanent lands.
//
// The difference is observable in both directions. Under Doubling
// Season a Typhon escaping with three counters gets six, because the
// counters go on through the counter-replacement pipeline; and the
// permanent's own ETB trigger already sees them, because the map is
// drained before EventETB fires.
//
// No-op for a spell cast for its mana cost, and for an alternative
// cost that declares no counters. Caller must hold g.mu.
func (g *Game) applyAltCostEntryCountersLocked(ev *ReplacementEvent, card Card, item *StackItem) {
	if ev == nil || item == nil || item.AltCost == "" {
		return
	}
	alt := AlternativeCostByKey(CatalogKey(card), item.AltCost)
	if alt == nil {
		return
	}
	ev.AddCounterAtETB(alt.EntersWithCounterName, alt.EntersWithCounterCount)
}

// scheduleWarpExileLocked schedules warp's "exile this permanent at
// the beginning of the next end step, then you may cast it from
// exile on a later turn" (CR 702.185a).
//
// The "later turn" floor is not here: "after the current turn has ended" is
// the turn the card is exiled on, which is a turn after the cast for a
// creature warped in an end step (Vedalken Orrery). warpExile sets it.
//
// The trigger is about "the permanent this spell becomes" (CR 702.185a), so
// its body pins it: one that left and came back is a new object (CR 400.7)
// and stays.
//
// Caller must hold g.mu.
func (g *Game) scheduleWarpExileLocked(card Card, item *StackItem, alt *AlternativeCost) {
	g.ScheduleDelayedTriggerForEffect(DelayedTrigger{
		Controller:   item.Controller,
		SourceCardID: card.InstanceID,
		Label:        card.Name + " — " + alt.Label + ", exile it",
		At:           StepEnd,
		Cards:        []uuid.UUID{card.InstanceID},
		Body:         WarpExileBody,
	})
}

// WarpExileBody is the delayed trigger's body, a registered key (ADR
// 0041 phase 3, #1497). Params.Amount is a turn floor that only a trigger of
// a restore point older than #9122 carries.
// Assigned in init: a var initialiser would be an initialisation cycle
// through the exit primitives. Exported for the conformance test.
var WarpExileBody BodyRef

func init() {
	WarpExileBody = DelayedBody("warp/exile", warpExile).PinsCards(ZoneBattlefield).Removes(RemovedByExile).
		FootprintWithTurnFloor(FootprintStep{Kind: FootprintWarpExile})
}

func warpExile(g *Game, it *StackItem, p EffectParams) error {
	for _, t := range it.Targets {
		if t.Kind != TargetCard {
			continue
		}
		// The permanent may have died, been exiled by something else,
		// or bounced since the warp. Nothing to exile is not an error —
		// CR 608.2c — and the grant simply never lands.
		if g.controllerOfBattlefieldCardLocked(t.ID) == uuid.Nil {
			continue
		}
		if err := g.ExileCardWithPermissionForEffect(t.ID, CastPermission{
			// Zero Player means "the card's owner", which is what
			// warp says: YOU cast it later, and the warping player
			// owns the card.
			Duration: WhileInZoneDuration(),
			// CR 702.185a: "after the current turn has ended", the
			// turn of the exile. An older trigger's own floor is
			// never later than that one, and never brings it forward.
			NotBeforeSeq: max(p.Amount, g.Turn.Seq+1),
			Warped:       true,
			Label:        "Warp — cast it from exile",
		}); err != nil {
			return err
		}
		// "Whenever a card is exiled because it was warped" (Frie, Displaced in
		// Time): told only once the card is really in exile.
		if z := g.findCardZoneLocked(t.ID); z != nil && z.Kind == ZoneExile {
			g.EmitEvent(Event{Kind: EventWarpExiled, Actor: it.Controller, CardID: t.ID})
		}
	}
	return nil
}

// sharesAnID reports whether any ID appears in both lists — the CR
// 118.3 check that one object is not named to pay two cost components
// (#1727: an alternative cost's sacrifice and an additional cost's).
func sharesAnID(a, b []uuid.UUID) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	seen := make(map[uuid.UUID]bool, len(a))
	for _, id := range a {
		seen[id] = true
	}
	for _, id := range b {
		if seen[id] {
			return true
		}
	}
	return false
}

// altCostPlanPayments is the claimed offer's components that ride the
// cast's additional-cost plan (S9-12): its exile-a-permanent half, so the
// plan's one validator and one payer handle it as they do the mandatory
// cost's. Index -3 marks it as neither the mandatory cost (-1), an
// escalate payment (-2) nor an optional cost, so it never lands on
// PaidCost.OptionalCosts. Nil for every other offer.
func altCostPlanPayments(alt *AlternativeCost) []costPayment {
	if alt == nil || alt.ExilePermanents.Empty() {
		return nil
	}
	return []costPayment{{cost: AdditionalCost{ExilePermanents: alt.ExilePermanents, Label: alt.ExilePermanents.Label}, index: -3}}
}
