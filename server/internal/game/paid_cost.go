package game

import "github.com/google/uuid"

// paid_cost.go — #789 / #761: ONE record of what an announcement
// actually paid.
//
// Two unrelated-looking asks turned out to be the same one. A
// variable counter cost ("Remove any number of storage counters:
// Add {C} for each storage counter removed this way", Mage-Ring
// Network) has to tell the effect how many came off; converge,
// sunburst and adamant have to tell a resolving spell which mana
// paid for it. Both are the question "what did this announcement
// cost?", asked a moment after the cost was paid, and both were
// unanswerable because the payment threw its own facts away.
//
// So there is one answer, and it is DATA rather than a closure: a
// PaidCost hangs off the thing the payment announced. For a spell
// and an activated ability that is the stack item (StackItem.Paid,
// classified `carried` in snapshot_drift_test.go). For a mana
// ability there is no stack item — CR 605.3b — so the record lives
// for the length of the activation and is handed to the one
// callback that needs it (ManaAbilityShape.ProducedForPaid).
//
// What it is NOT: a log. It records what the engine charged, not
// the story of how. A payment that was waived (permissive mode) says
// so with OnPaper rather than by leaving the record empty, because
// "empty" and "nothing was paid" are different facts and CR 118.3's
// readers — "if no mana was spent to cast it" — need to tell them
// apart.

// PaidCost is what one announcement paid: the mana that left the
// pool, the counters that came off or went on, the life that was
// paid. Zero value means "nothing was paid, and that is known" — a
// free cast, a copy, a cost with no components.
//
// Every field is a FACT about the payment, never a re-derivation: an
// effect that reads CountersRemoved is reading the number the engine
// took, not a number it could recompute from the board (the counters
// are gone by then, which is the whole point).
type PaidCost struct {
	// Mana is the tokens that actually left the payer's pool, in the
	// order the solver spent them, each still carrying the Source
	// that produced it and the Restrictions it was minted with
	// (#761). Nil when no mana component was paid. Each entry is a
	// RUN (#3041): read amounts through Spent(), never len(Mana).
	//
	// Readers: converge (CR 207.2c) counts distinct colours,
	// sunburst (CR 702.44) counts them at entry, adamant counts one
	// colour, and "if no mana was spent" asks whether this is empty
	// — but only together with OnPaper, which is the difference
	// between "nothing" and "we did not charge you".
	Mana []ManaToken

	// OnPaper marks a payment the engine did NOT take in full: an
	// insufficient pool in permissive mode, and the strict-mode
	// ForceCast override, let the cast through with an
	// EventCostWarning in the log. Since #3844 the pool still pays
	// the share it can, and those tokens are in Mana; the rest was
	// paid on paper, and the engine has no record of WHAT. So Mana
	// is a lower bound on an OnPaper record, and empty when the pool
	// paid nothing.
	//
	// It exists so "no mana was spent to cast it" is never ambiguous.
	// Without it an unrecorded payment and a genuinely free cast look
	// identical, and every reader of the clause would silently fire
	// on half the casts at a permissive table. With it, the rule is
	// one line and it is the #259 direction: an OnPaper record
	// answers "unknown", and every reader treats unknown as the
	// weaker-than-printed answer — see NoManaSpent and ColorsSpent.
	OnPaper bool

	// PaperMana is how much mana an UNDECLARED waived payment paid
	// outside the pool (#3855): the shortfall's amount, colours
	// unknown. The one-click waived path asserts the rest was paid on
	// paper, so the AMOUNT is a fact even when the colours are not, and
	// Spent().Total() counts it. Always beside OnPaper; zero on a
	// declared payment, whose paper mana is in Mana as tokens with no
	// source (paper_payment.go).
	PaperMana int `json:"paperMana,omitempty"`

	// CountersRemoved is how many counters a RemoveCounters
	// component actually took off, across every permanent it took
	// them from (#789). The number the ACTIVATOR announced for a
	// variable cost, and the printed number for a fixed one.
	CountersRemoved int

	// CountersAdded is how many counters an AddCounter component put
	// on (Devoted Druid's -1/-1). Almost always 1.
	CountersAdded int

	// LifePaid is the life a Life component cost, and the life a
	// Phyrexian symbol was paid with (CR 107.4). Zero for a cost
	// with neither.
	LifePaid int

	// PhyrexianLife is how many PRINTED Phyrexian mana symbols (hybrid
	// Phyrexian included, CR 107.4f) the announcement chose to pay with
	// life (ADR 0183). Compleated reads it (CR 702.150a): life paid for
	// a {B} under K'rrik's grant, or for a fixed life cost, is in
	// LifePaid and not here.
	PhyrexianLife int `json:",omitempty"`

	// Sacrificed is how many permanents a sacrifice component
	// actually took — the source when the cost sacrificed it, and the
	// permanents the clause named (#1213).
	//
	// It exists for the VARIABLE count: Radiant Lotus's "three mana of
	// the chosen color for each artifact sacrificed this way" is read
	// at resolution, by which time the artifacts are in graveyards and
	// nothing on the board could count them. Exactly the argument
	// CountersRemoved was added under (#789), which is why it is the
	// neighbouring field of the same record rather than a second
	// mechanism.
	//
	// Recorded for a FIXED cost too, where it is simply the printed
	// number. "The engine charged N" and "the card prints N" are
	// different facts, and a record that only spoke up for the
	// interesting case would make every reader ask which it was
	// looking at.
	Sacrificed int

	// SacrificedObjects is WHICH permanents the sacrifice component
	// took (ADR 0113 §1, #2072): each as the battlefield object it was,
	// instance ID and CR 400.7 epoch, in the order named. It names
	// exactly the set Sacrificed counts, so len(SacrificedObjects) ==
	// Sacrificed on every record written since; a restore point written
	// before the field existed has the count and no list.
	//
	// It exists for the spell that reads the permanent its cost took —
	// Fling's "the sacrificed creature's power", Momentous Fall's power
	// and toughness, Corpse Cobble's "the total power of the sacrificed
	// creatures". CR 400.7j lets the effect find an object its cost
	// moved, and CR 608.2h reads it as it last existed on the
	// battlefield, which is Game.PermanentForEffect on each ref. Read
	// through Context.SacrificedPermanents, never off the event log.
	//
	// An alternative cost's sacrifice is not recorded here, as it is
	// not counted by Sacrificed: it is on AltCostObjects, the record of
	// every alternative cost's card component (ADR 0135 §4). A CR 707.10
	// copy keeps the list, because "if an effect of the copy refers to
	// objects used to pay its costs, it uses the objects used to pay
	// the costs of the original".
	SacrificedObjects []ObjectRef `json:"sacrificedObjects,omitempty"`

	// SacrificedMana is, for each permanent a MANA ability's sacrifice
	// took, the mana types it could produce as it stood on the
	// battlefield (CR 106.7), as WUBRGC letters in that order, parallel
	// to SacrificedObjects. It is written only for a mana ability whose
	// output reads the payment (ProducedForPaid): Squandered Resources'
	// "Add one mana of any type the sacrificed land could produce". The
	// land is in a graveyard by the time the mana is made, and what a
	// land could produce is a fact about the battlefield object (a
	// Forest under Urborg), so it is read before the sacrifice moves it.
	// Additive: an older record has none.
	SacrificedMana []string `json:"sacrificedMana,omitempty"`

	// AltCostObjects is WHICH objects the claimed alternative cost's
	// card component paid with (ADR 0135 §4, #2416): emerge's sacrificed
	// creature, Dread Return's three, a tapped Orim's Cure creature, a
	// pitched or discarded card — each as the object it was when named,
	// in the order named (a permanent at its CR 400.7 epoch; a card in a
	// hand or a graveyard at epoch zero). Nil when the cast claimed no
	// such offer.
	//
	// Adipose Offspring's "X is the sacrificed creature's toughness" is
	// its first reader: CR 400.7j lets an effect find the object its cost
	// moved and CR 608.2h reads it as it last existed, through
	// Context.AltCostPermanents. A CR 707.10 copy keeps it, as it keeps
	// SacrificedObjects.
	AltCostObjects []ObjectRef `json:"altCostObjects,omitempty"`

	// ReturnedObjects is WHICH permanents a ReturnToHand component
	// returned to their owners' hands (#5948): each as the battlefield
	// object it was, in the order the activator named them. CR 400.7j
	// lets the effect find an object its cost moved and CR 608.2h reads
	// it as it last existed on the battlefield, which is
	// Game.PermanentForEffect on each ref. Wonderscape Sage's "unless that
	// land had a nonbasic land type" reads it through
	// Context.ReturnedPermanents. Additive within a snapshot version.
	ReturnedObjects []ObjectRef `json:"returnedObjects,omitempty"`

	// ReturnedAttacking is what the permanent a ReturnToHand component
	// returned was ATTACKING when it was returned — the player,
	// planeswalker or battle, in Card.AttackingTarget's own overloaded
	// domain. uuid.Nil when the cost returned nothing, or returned a
	// permanent that was not attacking, which is every printed return
	// cost but one.
	//
	// The one is ninjutsu (CR 702.49a, #1227): "Return an unblocked
	// attacker you control to hand: Put this card onto the battlefield
	// from your hand tapped and attacking" — attacking THE SAME player
	// or planeswalker the returned creature was attacking. Nothing at
	// resolution could recompute that: the exit clears
	// Card.AttackingTarget (zone.go) and LKI carries no combat state,
	// so the fact has to be read BEFORE the bounce and carried here.
	// Exactly the argument CountersRemoved (#789) and Sacrificed
	// (#1213) were added under, which is why it is the neighbouring
	// field of the same record rather than a second mechanism.
	//
	// For a clause that returns more than one permanent — none is
	// printed — this is the FIRST returned permanent that was
	// attacking, in the order the activator named them. Read through
	// Context.ReturnedAttacking().
	ReturnedAttacking uuid.UUID

	// ReturnedBlocking is ReturnedAttacking's blocking twin (S10-08):
	// the attacking creature the permanent a ReturnToHand component
	// returned was BLOCKING when it was returned (Card.BlockingTarget),
	// uuid.Nil when it was blocking nothing. Reverse Ninja's Ustujnin:
	// "Return a blocking creature you control to hand: Put this card
	// onto the battlefield from your hand blocking the same creature."
	// Read before the bounce for ninjutsu's reason (the exit clears the
	// block) and read back through Context.ReturnedBlocking(). Additive
	// within a snapshot version.
	ReturnedBlocking uuid.UUID `json:"returnedBlocking,omitempty"`

	// Exiled is the cards an ExileCards component exiled (#1297), in
	// the order the activator named them — "the card exiled this way"
	// (Holistic Wisdom: "if it shares a card type with the card exiled
	// this way"; Dread Defiler: "the exiled card's power"). Nil when
	// the cost exiled nothing, which is almost every payment.
	//
	// ADR 0109 §7 (#1902): an ExileFromLibraryTop component's cards
	// follow, top first — Phyrexian Devourer's "the exiled card's mana
	// value", Storm Elemental's "if the exiled card is a snow land".
	// No printed cost has both components.
	//
	// A LIST of instance IDs rather than a count, because every reader
	// printed so far asks about the card itself, and the card is still
	// findable: it is in exile, by the same instance ID, because the
	// cost put it there. A count would be Sacrificed's shape answering
	// a question nobody on this component asks.
	Exiled []uuid.UUID `json:"exiled,omitempty"`

	// ExiledPowers is the power each creature card the cost exiled from a
	// graveyard had there as it was paid (#9535): those in Exiled, and the
	// source of an exile-this cost (scavenge). Corpse Explosion's ruling:
	// "Use the card's power as it last existed in the graveyard"
	// (CR 608.2h). A `*` that counts graveyards is another number
	// once the card is in exile, and again if a graveyard changes in
	// response. Written by an activated ability's cost and a spell's
	// additional cost; read through Context.ExiledCardPower and
	// Context.ExiledSourcePower. A CR 707.10 copy keeps it. Additive: an older
	// record has none, and its reader looks at the card where it is.
	ExiledPowers []PaidExile `json:"exiledPowers,omitempty"`

	// Processed is the cards a processing component (ExileCost.Processes:
	// "Put a card … from exile into its owner's graveyard") moved, in the
	// order paid, for an ability that reads "that card" (Jester's Scepter's
	// "Counter target spell if it has the same name as that card", S82
	// #5458). Each is the card really moved: an anonymous face-down pick is
	// the one drawn from its group (processedCardLocked). Recorded by the
	// CR 602 activation; nil for every other payment. Additive.
	Processed []uuid.UUID `json:"processed,omitempty"`

	// Milled is the cards a "Mill N cards" cost component put into the
	// payer's graveyard, in the order they came off the top (#3849;
	// ADR 0020's 2026-10-15 amendment). Charmed Pendant's "for each
	// colored mana symbol in the milled card's mana cost" reads it. A
	// card a replacement sent elsewhere (Rest in Peace) is still in it
	// (CR 701.17c: an effect that refers to the milled card finds it in
	// whatever public zone it went to; #3847). A leg parked on a CR 616
	// ordering prompt is not, and reads as "nothing milled".
	Milled []uuid.UUID `json:"milled,omitempty"`

	// ExiledObjects is WHICH battlefield permanents an ExilePermanents
	// additional cost took on a cast (#3402), each as the object it was,
	// instance ID and CR 400.7 epoch, in the order named; their IDs are
	// also in Exiled. It is the SacrificedObjects of an exile: Soul
	// Exchange's "if the exiled creature was a Thrull" reads the
	// creature as it last existed on the battlefield (CR 608.2h), which
	// is Game.PermanentForEffect on each ref. Read through
	// Context.ExiledPermanents. A CR 707.10 copy keeps the list.
	ExiledObjects []ObjectRef `json:"exiledObjects,omitempty"`

	// OptionalCosts is which of the card's optional additional costs
	// the caster chose to pay (CR 601.2b), as positions in the card's
	// OptionalCosts slice, ascending. A cost paid N times appears N
	// times, which is how multikicker records its count (CR 702.33d)
	// without a second field. Nil for an unkicked cast — and for a
	// card that offers nothing, which is nearly every card.
	//
	// "Was it kicked" is a fact about the PAYMENT, so it belongs in
	// this record rather than beside AltCost: it is the same kind of
	// thing as "which mana paid" and it is unrecomputable for the
	// same reason — by resolution the mana is gone, the sacrificed
	// creature is in a graveyard, and the catalog cannot say whether
	// a choice was taken.
	//
	// A COPY of a kicked spell IS kicked (CR 707.10 copies the
	// choices made when it was cast), which is the one place this
	// field differs from Mana above: CopySpellForEffect carries it
	// and clears the rest. Added in ADR 0073 (#664).
	OptionalCosts []int `json:"optionalCosts,omitempty"`

	// GrantedOptional is the Key of each optional cost a PERMANENT gave
	// this spell that was paid (granted_optional_cost.go, #3245) —
	// Silverquill's casualty. Kept apart from OptionalCosts, whose
	// indices name the card's own list, and read by key with
	// GrantedOptionalTimesPaid.
	GrantedOptional []string `json:"grantedOptional,omitempty"`

	// GiftOpponent is the opponent the caster chose while paying a
	// gift cost (CR 702.174a) — the player the gift was PROMISED to —
	// or uuid.Nil when no gift was promised. Non-nil is exactly CR
	// 702.174k's "that spell's gift was promised", read through
	// GiftPromised().
	//
	// A fact about the announcement for the reason OptionalCosts is:
	// "choose an opponent" is how the gift cost is paid, and by
	// resolution nothing on the board records the choice. It is the
	// same kind of fact as "was it kicked" and travels the same way —
	// a CR 707.10 copy keeps it, and CR 400.7d carries it onto the
	// permanent as CastProvenance.GiftOpponent. ADR 0089 §2.
	GiftOpponent uuid.UUID `json:"giftOpponent,omitempty"`

	// TappedOthers is what a TapOthers component tapped (#759): one
	// entry per permanent the activator named, in the order named.
	// Nil for every cost without the component, which is nearly all
	// of them.
	//
	// It exists for station (CR 702.184a), whose effect puts "charge
	// counters equal to the tapped creature's power" on the source —
	// the first printed effect that reads a fact about a permanent
	// tapped to PAY for it. Exactly the argument Sacrificed (#1213)
	// and ReturnedAttacking (#1227) were added under, which is why it
	// is a field of this record and not a second mechanism. Read
	// through PaidTapPowerForEffect, never off Power directly — see
	// PaidTap for why the number here is a fallback and not the
	// answer. ADR 0071, addendum 2026-09-23.
	TappedOthers []PaidTap `json:"tappedOthers,omitempty"`

	// UntappedOthers is what the UNTAP form of a TapOthers component
	// untapped (#6208, TapOthersCost.Untap): each as the battlefield
	// object it was when it was named, in the order named. Nil for every
	// cost without the component, which is nearly all of them, and nil
	// for the tap form, whose record is TappedOthers.
	//
	// It is an ObjectRef list rather than a PaidTap list because nothing
	// was tapped and no power was spent: the fact a reader wants is
	// WHICH permanent the cost untapped. Benthic Explorers' "Add one
	// mana of any type that land could produce" is the first — CR 400.7j
	// lets an effect find the object its cost used, and the mana is
	// computed from it a moment later in the same activation, through
	// ProducedForPaid. Exactly the argument TappedOthers (#759) and
	// ReturnedObjects (#5948) were added under, which is why it is a
	// field of this record and not a second mechanism. Additive within
	// a snapshot version.
	UntappedOthers []ObjectRef `json:"untappedOthers,omitempty"`

	// Chosen is the object a Chosen behold named (RevealCost.Chosen,
	// chosen_cost.go): Monstrous Emergence's "choose a creature you control
	// or reveal a creature card from your hand", read back as "the power of
	// the creature you chose or the card you revealed". The same PaidTap
	// record a station's tapped creature uses, rewritten on the exit by the
	// same hook (CR 608.2h) and read through ChosenPowerForEffect. Nil for
	// every cast without the component. Carried onto a copy of the spell
	// (CR 707.10).
	Chosen []PaidTap `json:"chosen,omitempty"`

	// Delved is what delve exiled from the caster's graveyard to pay
	// for the spell (CR 702.66a, ADR 0100 §1), in the order named: the
	// objects AS THEY LANDED IN EXILE, instance ID and epoch. Nil for a
	// cast that delved nothing, which is nearly every cast.
	//
	// A list of objects rather than a count because CR 607.2q links the
	// permanent the spell becomes to exactly "cards exiled to pay the
	// cost of the spell" — Murktide Regent counts the instants and
	// sorceries among them, Soulflayer reads their keywords — and a
	// card that has since left exile is a new object (CR 400.7) that
	// no longer counts. The epoch is what lets a reader tell.
	//
	// Not copied onto a CR 707.10 copy of the spell: a copy was not
	// cast, and nothing was exiled to pay for it.
	Delved []ObjectRef `json:"delved,omitempty"`

	// CostBranch is which branch of an either/or additional cost the
	// caster announced (CR 601.2b, ADR 0100 §2), as its index in the
	// card's AdditionalCost.Either PLUS ONE, so 0 keeps meaning "this
	// cast had no either/or cost" — every cast but a handful. Read by
	// key through PaidCostBranch (Lethal Throwdown's "if the modified
	// creature was sacrificed").
	//
	// A CR 707.10 copy keeps it: the copy copies "additional or
	// alternative costs", as it keeps OptionalCosts. Not carried onto
	// the permanent; no printed permanent reads it.
	CostBranch int `json:"costBranch,omitempty"`

	// Foraged marks a payment that foraged (CR 701.61a, #5184): an
	// activated ability's "Forage" cost, or a spell's forage branch of an
	// either/or additional cost (Feed the Cycle). "If you foraged" reads
	// it through ctx.Foraged. Which way the player foraged is in the
	// ordinary records: Exiled holds the three cards, SacrificedObjects
	// the Food. A CR 707.10 copy keeps it, as it keeps CostBranch.
	Foraged bool `json:"foraged,omitempty"`

	// BeholdType is the creature type the caster chose for a behold that
	// prints none (#5406, CR 601.2b): Celestial Reunion's "choose a
	// creature type and behold two creatures of that type", in its
	// canonical CR 205.3m spelling. Empty when the announcement paid no
	// such cost. "The chosen type" reads it at resolution through
	// ctx.BeheldType; a CR 707.10 copy keeps it, as it keeps CostBranch.
	BeholdType string `json:"beholdType,omitempty"`

	// Beheld is the card the caster named to behold (CR 701.4a), a
	// creature they control or a card in their hand, as it was when the
	// spell was cast: Territorial Strike's "if a Dragon creature was
	// beheld, it perpetually gets +2/+2" is that card. Empty when the
	// announcement beheld nothing (an exiling behold exiles its card and
	// records it as Exiled). Read through ctx.BeheldCards; a CR 707.10
	// copy keeps it, as it keeps CostBranch. Additive within the
	// snapshot version.
	Beheld []uuid.UUID `json:"beheld,omitempty"`

	// Discarded is the cards the additional cost discarded (ADR 0100,
	// owner decision 6), in the order named — a branch's discard, a
	// plain DiscardCost and a discarding optional cost alike. Nil for a
	// cast that discarded nothing. Grab the Prize reads it: "if the
	// discarded card wasn't a land card".
	//
	// Instance IDs, for the reason Exiled gives: the printed clause
	// asks about the card that was discarded, and the card is still
	// findable under that ID wherever it has gone since. A CR 707.10
	// copy keeps the list — "if an effect of the copy refers to objects
	// used to pay its costs, it uses the objects used to pay the costs
	// of the original spell".
	//
	// On an activated ability (ADR 0109 §8) it is every card the cost
	// discarded, and since §7 a random discard's cards follow the named
	// ones (Pyromancy's "the mana value of the discarded card").
	Discarded []uuid.UUID `json:"discarded,omitempty"`

	// Convoked is the creatures tapped to convoke the spell (CR 702.51,
	// #3172), in the order named: Lethal Scheme's "each creature that
	// convoked this spell connives". Instance IDs only, because the
	// reader asks whether each is still there to act on. Nil for a cast
	// that convoked nothing (nearly all of them), for waterbend (a
	// different keyword with no such payoff), and for a COPY of the
	// spell: a copy is not cast and was not convoked (CR 707.10), so
	// spell_copy.go does not carry it.
	Convoked []uuid.UUID `json:"convoked,omitempty"`

	// AssistedBy is the player who helped pay for the spell with assist
	// (CR 702.132a, ADR 0150 §4), and AssistPaid how much of its generic
	// mana they paid. Their mana is in Mana with the caster's, since it
	// was spent to cast the spell. Zero for a cast nobody helped with,
	// and for a COPY (CR 707.10), which spell_copy.go does not carry it
	// onto.
	AssistedBy uuid.UUID `json:"assistedBy,omitempty"`
	AssistPaid int       `json:"assistPaid,omitempty"`

	// Rolled is the kept results of the dice an activation cost rolled
	// (AbilityCost.RollDie, #5682): Clay Golem's "{6}, Roll a d8:
	// Monstrosity X, where X is the result". Written once the roll is
	// settled, which is as the ability is activated unless a replacement
	// of the roll asks its chooser which roll to ignore (dice_roll.go);
	// nothing can respond before that answer. Nil for every other cost,
	// and for a roll that was replaced with no roll at all. A CR 707.10
	// copy of the ability keeps it, as it keeps X.
	Rolled []int `json:"rolled,omitempty"`

	// XValue is the X a MANA ability announced (#6125,
	// ManaAbilityParams.XValue): Wizard's Rockets' "Add X mana",
	// Springjack Pasture's "Add X mana … You gain X life". A mana ability
	// has no stack item (CR 605.3b), so its ProducedForPaid and Rider read
	// X here. Zero on every other record, which keeps its X on the stack
	// item.
	XValue int `json:"xValue,omitempty"`

	// Revealed is the cards a mana ability's "Reveal any number of …
	// cards from your hand" revealed (#6085, ManaAbilityShape.RevealCards),
	// in the order named: what Rosheen, Roaring Prophet's ProducedForPaid
	// counts. Only a mana ability's record carries it, and that record
	// lives for the activation alone (CR 605.3b).
	Revealed []uuid.UUID `json:"revealed,omitempty"`
}

// PaidCostBranch reports whether the either/or branch keyed `key` was
// the one paid (ADR 0100 §2). `oracleID` is the catalog key of the card
// the cost belongs to — the spell for a stack item.
func (p PaidCost) PaidCostBranch(oracleID, key string) bool {
	if p.CostBranch <= 0 || key == "" {
		return false
	}
	return CostBranchKey(oracleID, p.CostBranch-1) == key
}

// PaidTap is one permanent a TapOthers cost tapped, as the payment
// record keeps it (#759).
//
// WHICH power a station ability reads is CR 608.2h's question, not
// the payment's: the effect "uses the current information of that
// object if it's in the public zone it was expected to be in", and
// its last-known information if it is not. The Edge of Eternities
// release notes say the same thing of station in so many words — the
// power is read AS THE ABILITY RESOLVES, and a creature that left
// the battlefield is read as it last existed there. So a creature
// pumped in response puts more counters on, and one shrunk in
// response puts fewer.
//
// That makes this a record of IDENTITY first and a number second:
//
//   - ID and Epoch name the object (CR 400.7). A creature that
//     leaves and comes back under the same instance ID is a new
//     object, and the epoch is what says so.
//   - Power is the power the object had when it was tapped, and it
//     is rewritten ONCE, to the power it had as it left the
//     battlefield, by the exit choke point (battlefieldExitLocked).
//     Left marks that the rewrite happened, and from then on Power
//     is the object's last-known power and final.
//
// The engine's own CR 603.10 snapshot (lastKnownBattlefield) cannot
// serve here: it lives for one mutation and is gone by the time the
// ability resolves, so the record keeps its own.
type PaidTap struct {
	ID    uuid.UUID `json:"id"`
	Epoch int       `json:"epoch,omitempty"`
	// Power is PowerForComparison — layers AND +1/+1 / -1/-1
	// counters, NOT clamped at zero, because a negative power is a
	// real answer (the release notes: "no charge counters are put
	// onto or removed from" the permanent) and clamping belongs to
	// the reader.
	Power int  `json:"power"`
	Left  bool `json:"left,omitempty"`
	// StationPower is CountedPower(CostPowerStation) beside Power, kept
	// and rewritten at the same two moments: what the object counts for
	// when it stations a Spacecraft ("as though his power were tripled",
	// Sulu, Heroic Helmsman). Clamped at zero, so zero means "the plain
	// power" (a record written before the field existed included) and the
	// reader falls back to Power. Read it through
	// PaidTapStationPowerForEffect.
	StationPower int `json:"stationPower,omitempty"`
	// StationAnyPower is StationPower for CostPowerStationAny: what the
	// object counts for when it stations any permanent (Tapestry Warden's
	// toughness), kept and rewritten at the same two moments. Zero falls
	// back to Power. Read it through PaidTapStationAnyPowerForEffect.
	StationAnyPower int `json:"stationAnyPower,omitempty"`
	// ManaValue is the card's mana value when a Chosen reveal recorded it
	// from the hand (Calamity of the Titans); zero for every other record.
	ManaValue int `json:"manaValue,omitempty"`
}

// PaidOptionalCost reports whether the optional cost at `index` was
// paid at least once.
func (p PaidCost) PaidOptionalCost(index int) bool {
	return p.OptionalCostTimes(index) > 0
}

// OptionalCostTimes is how many times the optional cost at `index`
// was paid — 0 when it was declined, and the multikicker count when
// it was taken more than once (CR 702.33d).
func (p PaidCost) OptionalCostTimes(index int) int {
	n := 0
	for _, i := range p.OptionalCosts {
		if i == index {
			n++
		}
	}
	return n
}

// ManaTokens is the tokens that paid, or nil. The accessor rather
// than the field so a caller cannot append into the record.
//
// Was ManaSpent() until #1212 gave that name to the VIEW below; a
// caller that wants the tokens still gets them, and one that wants a
// question answered asks Spent().
func (p PaidCost) ManaTokens() []ManaToken {
	return ManaSpent{tokens: p.Mana}.Tokens()
}

// ManaSpentCount is how many mana paid — adamant's "at least three"
// and Memory Deluge's "the amount spent" both count from here. Zero
// for an OnPaper payment, which is the weaker answer.
func (p PaidCost) ManaSpentCount() int {
	return p.Spent().Total()
}

// ColorsSpent is the distinct COLOURS the payment spent, in WUBRG
// order. Colourless mana is not a colour (CR 105.1), so {C} never
// appears here — which is exactly what converge and sunburst count,
// and why an Etched Oracle cast for four generic off Sol Rings
// enters as a 0/0.
//
// Empty for an OnPaper payment: an unrecorded payment claims no
// colours, so converge draws nothing and sunburst adds no counters
// rather than guessing five.
func (p PaidCost) ColorsSpent() []string {
	return p.Spent().Colors()
}

// ColorsSpentCount is len(ColorsSpent) without the allocation —
// converge's X and sunburst's counter count.
func (p PaidCost) ColorsSpentCount() int {
	return p.Spent().ColorCount()
}

// SpentOfColor is how many mana of one colour paid: adamant's "at
// least three red mana was spent" is SpentOfColor("R") >= 3. Zero
// for an OnPaper payment.
func (p PaidCost) SpentOfColor(color string) int {
	return p.Spent().Count(color)
}

// NoManaSpent reports the clause "if no mana was spent to cast it"
// (Vexing Bauble, Satoru, the Infiltrator).
//
// It is true only when the engine KNOWS nothing was spent: a cascade
// or "without paying its mana cost" free cast, a {0} alternative
// cost, a copy of a spell (CR 707.10 — mana is not an object, so
// nothing was spent to cast the copy). An OnPaper payment answers
// FALSE, because the player did pay something the engine did not
// see, and a punisher that fired on it would counter half the spells
// cast at a permissive table.
func (p PaidCost) NoManaSpent() bool {
	return p.Spent().None()
}

// Known reports whether the mana half of this record is a fact. The
// escape hatch for a reader that wants to say "unknown" out loud
// rather than fold it into the weaker answer; nothing in the catalog
// needs it yet, and the protocol view uses it to grey the pill.
func (p PaidCost) Known() bool { return !p.OnPaper }

// IsZero reports a record with nothing in it at all — no payment
// was made and none was waived. Used by the clone and snapshot
// paths to keep the common case sparse.
func (p PaidCost) IsZero() bool {
	return len(p.Mana) == 0 && !p.OnPaper && p.PaperMana == 0 &&
		p.CountersRemoved == 0 && p.CountersAdded == 0 && p.LifePaid == 0 &&
		p.Sacrificed == 0 && len(p.SacrificedObjects) == 0 && len(p.SacrificedMana) == 0 && len(p.AltCostObjects) == 0 &&
		p.ReturnedAttacking == uuid.Nil && p.ReturnedBlocking == uuid.Nil && len(p.ReturnedObjects) == 0 && len(p.OptionalCosts) == 0 &&
		len(p.TappedOthers) == 0 && len(p.UntappedOthers) == 0 && len(p.Chosen) == 0 && len(p.Exiled) == 0 && len(p.ExiledPowers) == 0 && len(p.Milled) == 0 && len(p.ExiledObjects) == 0 && len(p.Delved) == 0 &&
		p.CostBranch == 0 && len(p.Discarded) == 0 && len(p.Beheld) == 0 && len(p.Convoked) == 0 &&
		p.AssistedBy == uuid.Nil && p.AssistPaid == 0 && len(p.Rolled) == 0
}

// clonePaidCost deep-copies the record. The ManaToken slice is
// reallocated and each token's Restrictions with it: an undo
// snapshot that aliased the live backing array would let a restore
// mutate the game it was taken from.
func clonePaidCost(p PaidCost) PaidCost {
	out := p
	// ManaToken.clone deep-copies the restrictions and (#1547) the spend
	// riders, whose Applied stamps are part of this record.
	out.Mana = cloneManaTokens(p.Mana)
	if len(p.OptionalCosts) > 0 {
		out.OptionalCosts = append([]int(nil), p.OptionalCosts...)
	}
	if len(p.GrantedOptional) > 0 {
		out.GrantedOptional = append([]string(nil), p.GrantedOptional...)
	}
	if len(p.UntappedOthers) > 0 {
		out.UntappedOthers = append([]ObjectRef(nil), p.UntappedOthers...)
	}
	if len(p.TappedOthers) > 0 {
		out.TappedOthers = append([]PaidTap(nil), p.TappedOthers...)
	}
	if len(p.Chosen) > 0 {
		out.Chosen = append([]PaidTap(nil), p.Chosen...)
	}
	if len(p.Exiled) > 0 {
		out.Exiled = append([]uuid.UUID(nil), p.Exiled...)
	}
	if len(p.ExiledPowers) > 0 {
		out.ExiledPowers = append([]PaidExile(nil), p.ExiledPowers...)
	}
	if len(p.Processed) > 0 {
		out.Processed = append([]uuid.UUID(nil), p.Processed...)
	}
	if len(p.Milled) > 0 {
		out.Milled = append([]uuid.UUID(nil), p.Milled...)
	}
	if len(p.ExiledObjects) > 0 {
		out.ExiledObjects = append([]ObjectRef(nil), p.ExiledObjects...)
	}
	if len(p.Delved) > 0 {
		out.Delved = append([]ObjectRef(nil), p.Delved...)
	}
	if len(p.ReturnedObjects) > 0 {
		out.ReturnedObjects = append([]ObjectRef(nil), p.ReturnedObjects...)
	}
	if len(p.SacrificedObjects) > 0 {
		out.SacrificedObjects = append([]ObjectRef(nil), p.SacrificedObjects...)
	}
	if len(p.SacrificedMana) > 0 {
		out.SacrificedMana = append([]string(nil), p.SacrificedMana...)
	}
	if len(p.AltCostObjects) > 0 {
		out.AltCostObjects = append([]ObjectRef(nil), p.AltCostObjects...)
	}
	if len(p.Convoked) > 0 {
		out.Convoked = append([]uuid.UUID(nil), p.Convoked...)
	}
	if len(p.Discarded) > 0 {
		out.Discarded = append([]uuid.UUID(nil), p.Discarded...)
	}
	if len(p.Beheld) > 0 {
		out.Beheld = append([]uuid.UUID(nil), p.Beheld...)
	}
	if len(p.Rolled) > 0 {
		out.Rolled = append([]int(nil), p.Rolled...)
	}
	return out
}

// isColorSymbol reports whether a ManaToken's Color is one of the
// five colours. "C" is colourless and every other value is a bug.
func isColorSymbol(c string) bool {
	switch c {
	case "W", "U", "B", "R", "G":
		return true
	}
	return false
}
